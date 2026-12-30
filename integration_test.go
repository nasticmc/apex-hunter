package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRadioAndLocalSettings(t *testing.T) {
	old := radio
	defer func() { radio = old }()
	s := httptest.NewServer(http.HandlerFunc(dashboard))
	defer s.Close()
	c.dir = t.TempDir()
	for _, origin := range []string{"https://example.com", s.URL} {
		req, _ := http.NewRequest("POST", s.URL+"/settings", strings.NewReader(`{"Zone":2,"Mode":"Corner","Detail":"Normal","Mark":340,"Label":"Test bend"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		res, err := s.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if origin != s.URL && res.StatusCode != 403 || origin == s.URL && res.StatusCode != 200 {
			t.Fatal(res.Status)
		}
	}
	coach := Coach{State: State{Zones: []Zone{{Mark: 100}, {Mark: 340}}}}
	coach.say("Zone 1. Test.")
	if coach.Seq != 0 {
		t.Fatal("wrong corner")
	}
	coach.say("Zone 2. Test.")
	if coach.Message != "Test bend. Test." {
		t.Fatal(coach.Message)
	}
	coach.alert("Car left.")
	if coach.Message != "Car left." {
		t.Fatal(coach.Message)
	}
}

func TestLANPassword(t *testing.T) {
	password = "non-secret-test-value"
	defer func() { password = "" }()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "192.168.1.4:46000"
		dashboard(w, r)
	}))
	defer s.Close()
	for _, tc := range []struct {
		method, path, password string
		status                 int
	}{
		{"GET", "/live", "", 401}, {"GET", "/live", password, 200}, {"POST", "/settings", password, 403}, {"GET", "/history", "wrong", 401},
	} {
		req, _ := http.NewRequest(tc.method, s.URL+tc.path, nil)
		req.SetBasicAuth("hunter", tc.password)
		req.Header.Set("Origin", s.URL)
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Fatal(tc, resp.Status)
		}
	}
}
