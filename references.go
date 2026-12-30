package main

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Selections are session-local. Imported laps are never written to record or ref.
func selectGhost(w http.ResponseWriter, r *http.Request) {
	var req struct{ ID *int64 }
	if !historyJSON(w, r, 1024, &req) {
		return
	}
	if req.ID == nil || *req.ID < 0 {
		http.Error(w, "Choose a saved lap", 400)
		return
	}
	var selected *archivedLap
	if *req.ID != 0 {
		lap, e := archive.read(*req.ID)
		if e != nil || !validExport(lap.Name, lap.Length, lap.Samples) {
			http.Error(w, "Lap unavailable", 404)
			return
		}
		selected = &lap
	}
	mu.Lock()
	if selected != nil && (selected.Name != c.Name || math.Abs(selected.Length-c.Length) > 2) {
		mu.Unlock()
		http.Error(w, "Load the same car and track layout before enabling this ghost.", 409)
		return
	}
	c.ghost = selected
	c.updateGhost()
	result := c.Ghost
	mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func importCSV(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Name, Label, CSV string
		Length           float64
	}
	if !historyJSON(w, r, 64<<20, &v) {
		return
	}
	if len(v.Label) > 160 || strings.ContainsAny(v.Label, "\r\n") || len(v.CSV) > 32<<20 || v.Length < 20 || v.Length > 200000 {
		http.Error(w, "Check track length, file size and lap label", 400)
		return
	}
	samples, err := parseCSV([]byte(v.CSV), v.Length)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if !validExport(v.Name, v.Length, samples) {
		http.Error(w, "Supply one complete timed lap with a matching car and layout.", 400)
		return
	}
	now := time.Now().UTC()
	lap := archivedLap{lapSummary: lapSummary{Name: v.Name, Length: v.Length, Label: strings.TrimSpace(v.Label), Source: "import", Date: now, Session: "import-" + strconv.FormatInt(now.UnixNano(), 10), Number: 1, Seconds: samples[len(samples)-1].T}, Samples: samples}
	if err = archive.insert(&lap); err != nil {
		http.Error(w, "Could not save lap", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lap.lapSummary)
}
