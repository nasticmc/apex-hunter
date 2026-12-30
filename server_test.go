package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDashboard(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(dashboard))
	defer s.Close()
	for _, tc := range []struct {
		method, path, host string
		want               int
	}{
		{"GET", "/", "", 200}, {"GET", "/live", "", 200}, {"GET", "/live", "other.example:8777", 403}, {"POST", "/live", "", 405}, {"GET", "/driver.json", "", 404},
	} {
		r, _ := http.NewRequest(tc.method, s.URL+tc.path, nil)
		if tc.host != "" {
			r.Host = tc.host
		}
		resp, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatal(tc, resp.StatusCode)
		}
	}
}
