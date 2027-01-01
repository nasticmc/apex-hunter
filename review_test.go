package main

import (
	"net/http/httptest"
	"testing"
)

func TestReviewAccess(t *testing.T) {
	const host = "127.0.0.1:8924"
	stopped := false
	h := reviewHandler(host, func() {}, func() { stopped = true })
	for _, tc := range []struct {
		method, path, origin string
		code                 int
	}{
		{"GET", "/", "", 200}, {"GET", "/live", "", 404}, {"POST", "/import", "http://" + host, 405}, {"POST", "/exit", "https://example.org", 403}, {"POST", "/exit", "http://" + host, 200},
	} {
		r := httptest.NewRequest(tc.method, "http://"+host+tc.path, nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || stopped != (tc.path == "/exit" && tc.code == 200) {
			t.Fatal(tc, w.Code, stopped)
		}
	}
}
