package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type catalogEntry struct {
	ID, Name, Driver, Description string
	Length, Seconds               float64
	File, SHA256                  string
}
type catalogManifest struct {
	Version int
	Entries []catalogEntry
}
type catalogView struct {
	Configured bool
	Updated    string
	Entries    []catalogEntry
}

var catalogID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,96}$`)
var catalogPath = regexp.MustCompile(`^laps/[a-zA-Z0-9_-]{1,128}\.json$`)
var catalogDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)
var catalogWrites sync.Mutex

// Never follow redirects or URLs supplied by the browser. The operator
// chooses a trusted HTTPS origin. Entries only select a relative file.
var catalogClient = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func fetchCatalog(ctx context.Context, src *url.URL, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := catalogClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New("unexpected HTTP status")
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New("oversized or unreadable catalog data")
	}
	return b, nil
}

func decodeManifest(raw []byte) ([]catalogEntry, error) {
	var m catalogManifest
	if json.Unmarshal(raw, &m) != nil || m.Version != 1 || m.Entries == nil || len(m.Entries) > 5000 {
		return nil, errors.New("invalid manifest")
	}
	seen := map[string]bool{}
	for _, e := range m.Entries {
		if !catalogID.MatchString(e.ID) || seen[e.ID] || !catalogPath.MatchString(e.File) || !catalogDigest.MatchString(e.SHA256) ||
			strings.TrimSpace(e.Driver) == "" || len(e.Driver) > 100 || len(e.Description) > 500 ||
			strings.TrimSpace(e.Name) == "" || len(e.Name) > 512 || e.Length < 20 || e.Length > 200000 || e.Seconds <= 0 || e.Seconds > 86400 {
			return nil, errors.New("invalid entry")
		}
		seen[e.ID] = true
	}
	return m.Entries, nil
}

func catalogHTTP(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/catalog" && r.URL.Path != "/catalog/import" {
		return false
	}
	if r.Method == http.MethodPost {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if !net.ParseIP(host).IsLoopback() || typ != "application/json" {
			http.Error(w, "Use the local dashboard with JSON", 403)
			return true
		}
		if !catalogWrites.TryLock() {
			http.Error(w, "Catalog busy", 409)
			return true
		}
		defer catalogWrites.Unlock()
	} else if (r.Method != "GET" && r.Method != "HEAD") || r.URL.Path != "/catalog" {
		http.Error(w, "Method not allowed", 405)
		return true
	}
	serveCatalog(w, r)
	return true
}

func serveCatalog(w http.ResponseWriter, r *http.Request) {
	respond := func(data any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(data) }
	config := strings.TrimSpace(os.Getenv("APEX_HUNTER_CATALOG"))
	view := catalogView{Configured: config != "", Entries: []catalogEntry{}}
	if !view.Configured {
		if r.Method == "POST" {
			http.Error(w, "Set APEX_HUNTER_CATALOG first", 409)
			return
		}
		respond(view)
		return
	}
	src, err := url.Parse(config)
	if err != nil || src.Scheme != "https" || src.Hostname() == "" || src.User != nil || src.Fragment != "" || src.RawQuery != "" || src.ForceQuery {
		http.Error(w, "Expected an HTTPS manifest URL without credentials, query or fragment", 400)
		return
	}
	if archive == nil {
		http.Error(w, "History unavailable", 503)
		return
	}
	db := archive.db
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS catalog_cache(origin TEXT PRIMARY KEY, updated TEXT NOT NULL, manifest BLOB NOT NULL)"); err != nil {
		http.Error(w, "Catalog storage unavailable", 500)
		return
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(config)))
	var raw []byte
	if r.Method == "POST" && r.URL.Path == "/catalog" {
		raw, err = fetchCatalog(r.Context(), src, 2<<20)
		if err == nil {
			view.Entries, err = decodeManifest(raw)
		}
		if err != nil {
			http.Error(w, "Manifest unavailable or invalid. Previous cache retained.", 502)
			return
		}
		view.Updated = time.Now().UTC().Format(time.RFC3339)
		if _, err = db.Exec("INSERT OR REPLACE INTO catalog_cache VALUES(?,?,?)", key, view.Updated, raw); err != nil {
			http.Error(w, "Could not cache manifest", 500)
			return
		}
		respond(view)
		return
	}
	err = db.QueryRow("SELECT updated,manifest FROM catalog_cache WHERE origin=?", key).Scan(&view.Updated, &raw)
	if err == nil {
		view.Entries, err = decodeManifest(raw)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Could not read cache. Refresh catalog.", 500)
		return
	}
	if r.URL.Path == "/catalog" {
		respond(view)
		return
	}
	var request struct{ ID string }
	if !historyJSON(w, r, 1024, &request) {
		return
	}
	for _, entry := range view.Entries {
		if entry.ID == request.ID {
			lap, code, msg := importCatalog(r.Context(), src, entry)
			if code != 200 {
				http.Error(w, msg, code)
				return
			}
			respond(lap)
			return
		}
	}
	http.Error(w, "Unknown entry. Refresh catalog.", 404)
}

func importCatalog(ctx context.Context, src *url.URL, e catalogEntry) (lapSummary, int, string) {
	var empty lapSummary
	session := "catalog-" + e.SHA256
	var id int64
	err := archive.db.QueryRow("SELECT id FROM laps WHERE session=? AND source='import' LIMIT 1", session).Scan(&id)
	if err == nil {
		lap, err := archive.read(id)
		if err == nil && e.matches(lap.Name, lap.Length, lap.Seconds) {
			return lap.lapSummary, 200, ""
		}
		return empty, 409, "Stored reference does not match catalog"
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, 500, "Could not read history"
	}
	raw, err := fetchCatalog(ctx, src.ResolveReference(&url.URL{Path: e.File}), 32<<20)
	if err != nil {
		return empty, 502, "Could not download lap"
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != e.SHA256 {
		return empty, 422, "Lap checksum mismatch"
	}
	var input struct {
		Name    string
		Length  float64
		Samples importedTrace
	}
	if json.Unmarshal(raw, &input) != nil || !validExport(input.Name, input.Length, Lap(input.Samples)) {
		return empty, 422, "Invalid lap export"
	}
	seconds := input.Samples[len(input.Samples)-1].T
	if !e.matches(input.Name, input.Length, seconds) {
		return empty, 422, "Lap details do not match catalog"
	}
	lap := archivedLap{lapSummary: lapSummary{Label: e.Driver, Name: input.Name, Length: input.Length, Seconds: seconds, Session: session, Source: "import", Date: time.Now().UTC(), Number: 1}, Samples: Lap(input.Samples)}
	if err := archive.insert(&lap); err != nil {
		return empty, 500, "Could not save lap"
	}
	return lap.lapSummary, 200, ""
}
func (e catalogEntry) matches(name string, length, seconds float64) bool {
	return name == e.Name && math.Abs(e.Length-length) < .01 && math.Abs(e.Seconds-seconds) < .0051
}
