package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReferenceRoundTrip(t *testing.T) {
	old, oldCoach := archive, c
	a, e := openHistory(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	archive = a
	c = Coach{State: State{Frame: Frame{Name: "test / GT", Length: 200}}}
	defer func() { a.close(); archive = old; c = oldCoach }()
	s := httptest.NewServer(http.HandlerFunc(dashboard))
	defer s.Close()
	post := func(path, body string, status int) {
		r, _ := http.NewRequest("POST", s.URL+path, strings.NewReader(body))
		r.Header.Set("Origin", s.URL)
		r.Header.Set("Content-Type", "application/json")
		resp, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != status {
			t.Fatalf("%s status %d", path, resp.StatusCode)
		}
	}
	csv := "distance_m,time_s,speed_kmh,brake,throttle"
	for i := 0; i <= 100; i++ {
		csv += fmt.Sprintf("\n%d,%.1f,72,0,1", i*2, float64(i)/10)
	}
	post("/csv", fmt.Sprintf(`{"CSV":%q,"Name":"test / GT","Length":200,"Label":"Practice"}`, csv), 200)
	laps, err := a.list()
	if err != nil || len(laps) != 1 || laps[0].Best || laps[0].Label != "Practice" {
		t.Fatal(laps, err)
	}
	post("/ghost", `{"ID":1}`, 200)
	if !c.Ghost.Active || c.Ghost.Label != "Practice" || c.record != nil {
		t.Fatal(c.Ghost)
	}
	post("/ghost", `{"ID":0}`, 200)
	if c.Ghost.Active {
		t.Fatal("still active")
	}
	c.Name = "other car"
	post("/ghost", `{"ID":1}`, 409)
	post("/csv", `{"CSV":"not a lap","Length":200}`, 400)
}
