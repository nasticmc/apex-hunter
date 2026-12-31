package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryRestartAndImport(t *testing.T) {
	db := filepath.Join(t.TempDir(), "laps.sqlite")
	a, err := openHistory(db)
	if err != nil {
		t.Fatal(err)
	}
	prev := archive
	archive = a
	defer func() { archive = prev }()
	coach := Coach{}
	coach.Name = "test / GT"
	coach.Length = 600
	// Simulate a Windows clock tick shared by both sessions.
	stamp := time.Date(2026, 12, 30, 23, 14, 20, 532978900, time.UTC)
	for _, n := range []int{2, 3, 0} {
		coach.N = n
		coach.cur = lap(0, float64(n))
		recordHistoryAt(&coach, stamp)
	}
	if err = a.close(); err != nil {
		t.Fatal(err)
	}
	a, err = openHistory(db)
	if err != nil {
		t.Fatal(err)
	}
	defer a.close()
	laps, err := a.list()
	if err != nil || len(laps) != 3 {
		t.Fatal(laps, err)
	}
	if laps[0].Session == laps[1].Session || laps[1].Session != laps[2].Session || !laps[0].Best || laps[2].Best {
		t.Fatal(laps)
	}

	call := func(method, path string, body []byte, address string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.RemoteAddr = address
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.serve(w, r)
		return w
	}
	local := "127.0.0.1:55555"
	w := call("GET", "/lap?id=3&download=1", nil, local)
	var replay archivedLap
	if w.Code != 200 || w.Header().Get("Content-Disposition") == "" || json.Unmarshal(w.Body.Bytes(), &replay) != nil || replay.ID != 3 || !replay.Best || len(replay.Samples) != len(coach.cur) || replay.Samples[10].V != coach.cur[10].V {
		t.Fatal("failed replay", w.Code)
	}
	if call("POST", "/import", w.Body.Bytes(), "192.168.0.1:443").Code != 403 {
		t.Fatal("remote import")
	}
	if call("POST", "/import", []byte("{}"), local).Code != 400 {
		t.Fatal("empty file accepted")
	}
	if call("POST", "/import", w.Body.Bytes(), local).Code != 200 {
		t.Fatal("import failed")
	}
	laps, err = a.list()
	if err != nil || len(laps) != 4 || laps[0].Source != "import" || laps[0].Best || !laps[1].Best {
		t.Fatal(laps, err)
	}
	if call("POST", "/notes", []byte(`{"Name":"test","Notes":"late apex"}`), local).Code != 200 {
		t.Fatal("notes save")
	}
	if w := call("GET", "/notes?name=test", nil, local); !bytes.Contains(w.Body.Bytes(), []byte("late apex")) {
		t.Fatal(w.Body.String())
	}
}
