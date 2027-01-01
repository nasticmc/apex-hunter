package main

import "testing"

func TestAdaptivePace(t *testing.T) {
	a := lap(0, 0)
	for i := range a {
		if a[i].B == 0 {
			a[i].G = 1
		}
	}
	c := Coach{ref: a}
	c.Status = "Recording"
	c.Zones = zones(a)
	c.Zones[0].Model = fit(c.Zones[0], a, []Lap{a, a, a})
	check := func(want string) {
		t.Helper()
		p := c.pace()
		if p.Action != want || (want != "STANDBY" && len(p.Strip) != 12) {
			t.Fatalf("wanted %s, got %+v", want, p)
		}
	}
	c.Sample = a.at(100)
	check("SEND IT")
	if c.pace().Strip[10] != 'R' {
		t.Fatal(c.pace())
	}
	c.Sample = a.at(194)
	check("MAINTAIN")
	c.V += 10
	check("BRAKE")
	c.Sample = a.at(200)
	check("BRAKE")
	c.V -= 15
	check("MAINTAIN")
	c.Sample = a.at(100)
	c.Flag = 2
	check("STANDBY")
	c.Flag = 0
	c.Race.Spotter = "Car left."
	check("STANDBY")
	c.Race.Spotter = ""
	c.Grip = .8
	check("STANDBY")
	c.Sample = a.at(598)
	if c.pace().Strip[1:] != "-----------" {
		t.Fatal(c.pace())
	}
	c.Invalid = true
	check("STANDBY")
}
