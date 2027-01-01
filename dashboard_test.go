package main

import (
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDrivingDash(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(dashboard))
	defer srv.Close()
	for path, typ := range map[string]string{"/dash/": "text/html", "/dash/sw.js": "text/javascript", "/dash/app.webmanifest": "application/manifest+json", "/dash/192.png": "image/png", "/dash/512.png": "image/png", "/dash/live": "application/json"} {
		r, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), typ) || r.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %s %v", path, r.Status, r.Header)
		}
		switch typ {
		case "image/png":
			cfg, e := png.DecodeConfig(r.Body)
			if e != nil || cfg.Height != cfg.Width || path != fmt.Sprintf("/dash/%d.png", cfg.Width) {
				t.Fatal(path, e)
			}
		case "application/manifest+json":
			var m struct {
				Start          string `json:"start_url"`
				Display, Scope string
			}
			if json.NewDecoder(r.Body).Decode(&m) != nil || m.Start != "/dash/" || m.Scope != m.Start || m.Display != "fullscreen" {
				t.Fatal(m)
			}
		case "application/json":
			var data map[string]any
			if json.NewDecoder(r.Body).Decode(&data) != nil || data["Age"] == nil || data["Pressure"] == nil || data["Zones"] != nil {
				t.Fatal("invalid live payload")
			}
		}
	}
}
