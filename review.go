package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// A review process has its own loopback port and never connects to the
// simulator, starts the radio, or replaces the game's LAN listener.
func reviewHandler(host string, touch, stop func()) http.Handler {
	html := bytes.Replace(page, []byte("<html lang=en>"), []byte("<html lang=en data-review>"), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Local review only", 403)
			return
		}
		if r.URL.Path == "/exit" {
			if r.Method != "POST" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "Local request required", 403)
				return
			}
			w.Write([]byte("{}"))
			stop()
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "Read only", 405)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(html)
		case "/ping":
			w.WriteHeader(204)
		case "/app.js", "/history", "/lap", "/notes":
			dashboard(w, r)
		default:
			http.NotFound(w, r)
			return
		}
		touch()
	})
}

func runReview(port int) error {
	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	defer l.Close()
	initHistory(c.dir, false)
	if archive != nil {
		defer archive.close()
	}
	host := l.Addr().String()
	done := make(chan struct{}, 1)
	stop := func() {
		select {
		case done <- struct{}{}:
		default:
		}
	}
	idle := time.AfterFunc(15*time.Minute, stop)
	defer idle.Stop()
	server := http.Server{Handler: reviewHandler(host, func() { idle.Reset(15 * time.Minute) }, stop), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 40 * time.Second}
	failure := make(chan error, 1)
	go func() { failure <- server.Serve(l) }()
	url := "http://" + host + "/#History"
	fmt.Println("Review", url)
	open(url)
	select {
	case err := <-failure:
		return err
	case <-done:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}
