package main

import (
	"embed"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed dash/*
var instruments embed.FS

// Keep histories, traces and setup notes off the fast polling path.
func dashPage(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/dash":
		http.Redirect(w, r, "/dash/", http.StatusTemporaryRedirect)
	case "/dash/live":
		mu.Lock()
		snapshot := struct {
			Frame
			Age                                       int64
			Status, FlagName, Spotter, Hint, GearHint string
			Shift, Demo, Valid, GripValid             bool
			Delta, Best, Range, GripPct               float64
			Guide                                     Guide
			Brake                                     BrakeCue
			Pressure                                  [4]float64
		}{
			Frame: c.Frame, Age: packetAge(), Status: c.Status, FlagName: flagLabel(c.Flag),
			Spotter: c.Race.Spotter, Hint: c.Race.Hint, GearHint: c.Intel.GearHint,
			Shift: c.Intel.Shift, Demo: c.Demo, Valid: !c.Invalid && c.Status == "Recording",
			GripValid: c.Vehicle.GripValid, GripPct: c.Vehicle.GripPct, Delta: c.Delta,
			Best: c.Best, Range: c.Range, Guide: c.guide(), Brake: c.Brake,
		}
		pressure := c.vehicleData.packet.Pressure
		if c.Demo {
			pressure = demoChassis(c.Sample).Pressure
		}
		if validWheel(pressure, 1, 100) {
			snapshot.Pressure = pressure
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(snapshot)
	default:
		file := strings.TrimPrefix(r.URL.Path, "/")
		if file == "dash/" {
			file += "index.html"
		}
		body, err := instruments.ReadFile(file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch {
		case strings.HasSuffix(file, ".webmanifest"):
			w.Header().Set("Content-Type", "application/manifest+json")
		case strings.HasSuffix(file, ".js"):
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case strings.HasSuffix(file, ".png"):
			w.Header().Set("Content-Type", "image/png")
		default:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		w.Write(body)
	}
}

// Optional second listener for trusted Android installations. Restrict the
// HTTPS endpoint to GETs so remote devices cannot change pit wall settings.
func secureDash(bind string) {
	cert, key := os.Getenv("APEX_HUNTER_TLS_CERT"), os.Getenv("APEX_HUNTER_TLS_KEY")
	if cert == "" && key == "" {
		return
	}
	port := os.Getenv("APEX_HUNTER_TLS_PORT")
	if port == "" {
		port = "8778"
	}
	srv := http.Server{Addr: net.JoinHostPort(bind, port), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 40 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" && r.Method != "HEAD" {
				http.Error(w, "Read only", 405)
				return
			}
			dashboard(w, r)
		})}
	if err := srv.ListenAndServeTLS(cert, key); err != nil {
		os.WriteFile(c.dir+"/https-error.txt", []byte(err.Error()), 0600)
	}
}
