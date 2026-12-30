package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCatalogFiles(t *testing.T) {
	for _, manifest := range []string{"manifest.json", "example.json"} {
		raw, err := os.ReadFile("catalog/" + manifest)
		if err != nil || len(raw) > 2<<20 {
			t.Fatal(manifest, err)
		}
		entries, err := decodeManifest(raw)
		if err != nil {
			t.Fatal(manifest, err)
		}
		for _, e := range entries {
			data, err := os.ReadFile("catalog/" + e.File)
			if err != nil || len(data) > 32<<20 || fmt.Sprintf("%x", sha256.Sum256(data)) != e.SHA256 {
				t.Fatal(e.File, err)
			}
			var lap archivedLap
			if json.Unmarshal(data, &lap) != nil || !validExport(lap.Name, lap.Length, lap.Samples) || !e.matches(lap.Name, lap.Length, lap.Samples[len(lap.Samples)-1].T) {
				t.Fatal(e.File)
			}
		}
	}
}

func TestCatalogCache(t *testing.T) {
	oldDB, oldClient := archive, catalogClient
	defer func() { archive, catalogClient = oldDB, oldClient }()
	db, err := openHistory(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	archive = db
	defer db.close()
	var requests atomic.Int32
	var corrupt atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if corrupt.Load() {
			fmt.Fprint(w, "invalid")
			return
		}
		switch r.URL.Path {
		case "/catalog/example.json", "/catalog/laps/example.json":
			data, err := os.ReadFile(strings.TrimPrefix(r.URL.Path, "/"))
			if err != nil {
				t.Error(err)
			}
			w.Write(data)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	catalogClient = server.Client()
	call := func(method, path, address string, status int) []byte {
		r := httptest.NewRequest(method, path, strings.NewReader(`{"ID":"example"}`))
		r.RemoteAddr = address
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		if !catalogHTTP(w, r) || w.Code != status {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	const local = "127.0.0.1:1234"
	t.Setenv("APEX_HUNTER_CATALOG", "")
	call("GET", "/catalog", local, 200)
	call("POST", "/catalog", local, 409)
	t.Setenv("APEX_HUNTER_CATALOG", server.URL+"/catalog/example.json")
	call("GET", "/catalog", local, 200)
	call("POST", "/catalog", "192.168.1.2:4040", 403)
	call("POST", "/catalog/import", local, 404)
	if requests.Load() != 0 {
		t.Fatal("unexpected requests")
	}
	call("POST", "/catalog", local, 200)
	corrupt.Store(true)
	call("POST", "/catalog", local, 502)
	call("POST", "/catalog/import", local, 422)
	corrupt.Store(false)
	var summary lapSummary
	if json.Unmarshal(call("POST", "/catalog/import", local, 200), &summary) != nil || summary.ID == 0 || summary.Source != "import" || summary.Label != "Example (synthetic)" {
		t.Fatal(summary)
	}
	corrupt.Store(true)
	call("POST", "/catalog/import", local, 200)
	call("GET", "/catalog", local, 200)
	items, err := db.list()
	if err != nil || len(items) != 1 || items[0].Best || requests.Load() != 4 {
		t.Fatal(items, err, requests.Load())
	}
}

func TestCatalogRejectsUntrustedPaths(t *testing.T) {
	raw, err := os.ReadFile("catalog/example.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"https://other.example/laps/remote.json", "../local.json", "laps/a.json?x", "//example.org/laps/a.json", "laps/%2e%2e.json"} {
		if _, err := decodeManifest([]byte(strings.Replace(string(raw), "laps/example.json", path, 1))); err == nil {
			t.Fatal(path)
		}
	}
}
