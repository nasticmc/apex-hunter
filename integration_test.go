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
