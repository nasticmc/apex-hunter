package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type lapSummary struct {
	Label         string
	ID            int64
	Session, Name string
	Length        float64
	Number        int
	Seconds       float64
	Date          time.Time
	Source        string
	Best          bool
}
type archivedLap struct {
	lapSummary
	Samples Lap
	Zones   []Zone
}
type lapArchive struct {
	db       *sql.DB
	pending  chan archivedLap
	done     chan struct{}
	previous lapSummary
}

var archive *lapArchive

func initHistory(dir string, demo bool) {
	path := filepath.Join(dir, "history.sqlite")
	if demo {
		path = ":memory:"
	}
	var err error
	archive, err = openHistory(path)
	if err != nil {
		log.Printf("History disabled: %v", err)
		c.Saved = "History unavailable"
	}
}
func openHistory(path string) (*lapArchive, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	// Single SQLite connection keeps the in-memory demo isolated and ensures
	// every request shares the same busy timeout and durability settings.
	db.SetMaxOpenConns(1)
	for _, stmt := range []string{
		"PRAGMA busy_timeout=2500",
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=FULL",
		`CREATE TABLE IF NOT EXISTS laps(
          id INTEGER PRIMARY KEY,session TEXT NOT NULL,name TEXT NOT NULL,
          length REAL NOT NULL,number INTEGER NOT NULL,seconds REAL NOT NULL,
          stamp TEXT NOT NULL,source TEXT NOT NULL,trace BLOB NOT NULL)`,
		"CREATE INDEX IF NOT EXISTS fastest ON laps(name,source,seconds,id)",
		"CREATE TABLE IF NOT EXISTS garage(name TEXT PRIMARY KEY, notes TEXT NOT NULL)",
	} {
		if _, err = db.Exec(stmt); err != nil {
			db.Close()
			return nil, err
		}
	}
	var hasLabel int
	if err = db.QueryRow("SELECT count(*) FROM pragma_table_info('laps') WHERE name='label'").Scan(&hasLabel); err == nil && hasLabel == 0 {
		_, err = db.Exec("ALTER TABLE laps ADD COLUMN label TEXT NOT NULL DEFAULT ''")
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	a := &lapArchive{db: db, pending: make(chan archivedLap, 8), done: make(chan struct{})}
	go func() {
		defer close(a.done)
		for lap := range a.pending {
			if err := a.insert(&lap); err != nil {
				log.Printf("Lap archive write failed: %v", err)
				mu.Lock()
				c.Saved = "History write failed"
				mu.Unlock()
			}
		}
	}()
	return a, nil
}
func (a *lapArchive) close() error {
	close(a.pending)
	<-a.done
	return a.db.Close()
}

// Called under the telemetry lock. Finished laps and zone slices are immutable.
// The writer compresses each trace outside the lock before a single atomic insert.
func recordHistory(coach *Coach) {
	recordHistoryAt(coach, time.Now().UTC())
}

func recordHistoryAt(coach *Coach, now time.Time) {
	a := archive
	if a == nil || len(coach.cur) == 0 {
		return
	}
	prev := a.previous
	session := prev.Session
	if session == "" || prev.Name != coach.Name || prev.Number > coach.N || now.Sub(prev.Date) > 30*time.Minute {
		session = rand.Text()
	}
	source := "live"
	if coach.Demo {
		source = "demo"
	}
	a.previous = lapSummary{Name: coach.Name, Length: coach.Length, Session: session, Number: coach.N + 1, Date: now, Source: source, Seconds: coach.cur[len(coach.cur)-1].T}
	select {
	case a.pending <- archivedLap{a.previous, coach.cur, coach.Zones}:
	default:
		coach.Saved = "History busy, lap skipped"
	}
}

func (a *lapArchive) insert(l *archivedLap) error {
	if len(l.Zones) == 0 {
		l.Zones = zones(l.Samples)
	}
	if l.Zones == nil {
		l.Zones = []Zone{}
	}
	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err := json.NewEncoder(gz).Encode(l); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	result, err := a.db.Exec("INSERT INTO laps(session,name,length,number,seconds,stamp,source,trace,label) VALUES(?,?,?,?,?,?,?,?,?)", l.Session, l.Name, l.Length, l.Number, l.Seconds, l.Date.Format(time.RFC3339Nano), l.Source, buf.Bytes(), l.Label)
	if err != nil {
		return err
	}
	l.ID, err = result.LastInsertId()
	return err
}

const bestLapSQL = `source!='import' AND id=(SELECT id FROM laps b WHERE b.name=l.name AND b.source=l.source ORDER BY seconds,id LIMIT 1)`
const summaryQuery = `SELECT id,session,name,length,number,seconds,stamp,source,label,` + bestLapSQL + ` FROM laps l`

func (a *lapArchive) list() ([]lapSummary, error) {
	rows, err := a.db.Query(summaryQuery + " ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []lapSummary{}
	for rows.Next() {
		var s lapSummary
		var stamp string
		if err = rows.Scan(&s.ID, &s.Session, &s.Name, &s.Length, &s.Number, &s.Seconds, &stamp, &s.Source, &s.Label, &s.Best); err != nil {
			return nil, err
		}
		s.Date, err = time.Parse(time.RFC3339Nano, stamp)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
func (a *lapArchive) read(id int64) (archivedLap, error) {
	var l archivedLap
	var raw []byte
	var best bool
	if err := a.db.QueryRow("SELECT trace,"+bestLapSQL+" FROM laps l WHERE id=?", id).Scan(&raw, &best); err != nil {
		return l, err
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return l, err
	}
	defer gz.Close()
	data, err := io.ReadAll(gz)
	if err != nil {
		return l, err
	}
	err = json.Unmarshal(data, &l)
	l.ID = id
	l.Best = best
	return l, err
}

func historyHTTP(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/history", "/lap", "/notes", "/import":
	default:
		return false
	}
	if archive == nil {
		http.Error(w, "History unavailable", 503)
		return true
	}
	archive.serve(w, r)
	return true
}

func (a *lapArchive) serve(w http.ResponseWriter, r *http.Request) {
	write := r.Method == http.MethodPost
	path := r.URL.Path
	if write {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if !net.ParseIP(host).IsLoopback() || typ != "application/json" {
			http.Error(w, "Save only from this PC with JSON", 403)
			return
		}
	}
	if (!write && r.Method != "GET" && r.Method != "HEAD") || (write && path != "/notes" && path != "/import") || (!write && path == "/import") {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var result any
	var err error
	switch path {
	case "/history":
		result, err = a.list()
	case "/lap":
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		result, err = a.read(id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err == nil && r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="apex-lap-%d.json"`, id))
		}
	case "/notes":
		var note struct{ Name, Notes string }
		if write {
			if !historyJSON(w, r, 64<<10, &note) {
				return
			}
		} else {
			note.Name = r.URL.Query().Get("name")
		}
		if strings.TrimSpace(note.Name) == "" || len(note.Name) > 512 || len(note.Notes) > 16000 {
			http.Error(w, "Invalid name or notes over 16000 bytes", 400)
			return
		}
		if write {
			_, err = a.db.Exec("INSERT INTO garage(name,notes) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET notes=excluded.notes", note.Name, note.Notes)
		} else {
			err = a.db.QueryRow("SELECT notes FROM garage WHERE name=?", note.Name).Scan(&note.Notes)
			if errors.Is(err, sql.ErrNoRows) {
				err = nil
			}
		}
		result = note
	case "/import":
		// Rebuild metadata and zones instead of trusting the supplied driver record.
		var input struct {
			Name, Label string
			Length      float64
			Samples     importedTrace
		}
		if !historyJSON(w, r, 32<<20, &input) {
			return
		}
		if len(input.Label) > 160 || strings.ContainsAny(input.Label, "\r\n") || !validExport(input.Name, input.Length, Lap(input.Samples)) {
			http.Error(w, "Expected a full Apex Hunter lap export", 400)
			return
		}
		now := time.Now().UTC()
		lap := archivedLap{lapSummary: lapSummary{Name: input.Name, Label: input.Label, Length: input.Length, Source: "import", Session: "import-" + rand.Text(), Date: now, Number: 1, Seconds: input.Samples[len(input.Samples)-1].T}, Samples: Lap(input.Samples)}
		err = a.insert(&lap)
		result = lap.lapSummary
	}
	if err != nil {
		log.Print(err)
		http.Error(w, "Could not access history", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
func historyJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	if dec.Decode(dst) != nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		http.Error(w, "Invalid or oversized JSON", 400)
		return false
	}
	return true
}
func validExport(name string, length float64, a Lap) bool {
	if len(name) > 512 || strings.TrimSpace(name) == "" || length < 20 || length > 200000 || len(a) < 51 || len(a) > 120000 {
		return false
	}
	if a[0].D > 18 || a[0].T > 2 || a[len(a)-1].D < length-18 || a[len(a)-1].T <= 0 {
		return false
	}
	for i, p := range a {
		if p.D < 0 || p.D > length || p.T < 0 || p.T > 86400 || p.V < 0 || p.V > 1500 || p.B < 0 || p.B > 1 || p.G < 0 || p.G > 1 {
			return false
		}
		if i > 0 && (p.D <= a[i-1].D || p.T < a[i-1].T) {
			return false
		}
	}
	return true
}

// Bound sample allocations even when a small file contains many empty objects.
type importedTrace Lap

func (a *importedTrace) UnmarshalJSON(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return errors.New("expected samples")
	}
	for dec.More() {
		if len(*a) >= 120000 {
			return errors.New("too many samples")
		}
		var p Sample
		if err := dec.Decode(&p); err != nil {
			return err
		}
		*a = append(*a, p)
	}
	_, err := dec.Token()
	return err
}
