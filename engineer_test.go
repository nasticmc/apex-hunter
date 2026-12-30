package main

import (
	"math"
	"testing"
)

func TestFuelPlan(t *testing.T) {
	c := Coach{}
	c.Length = 600
	c.D = 300
	c.Total = 12
	c.N = 2
	c.Burn = 2
	c.Fuel = 9
	c.strategy()
	if c.Pit != 6 || c.Need != 12 {
		t.Fatal(c.Strategy)
	}
	c.Total = 0
	c.strategy()
	if c.Pit != 0 {
		t.Fatal(c.Plan)
	}
}
func TestLineReview(t *testing.T) {
	a, b := lap(0, 0), lap(0, 0)
	for i := range a {
		a[i].X = a[i].D
		b[i].X = b[i].D
		a[i].Z = 1.5
		a[i].Steer = .15
	}
	r := review(a, b, zones(b)[0])
	if !r.Valid || r.Trail < 1 || r.RefTrail != 0 || math.Abs(r.MaxGap-1.5) > .01 {
		t.Fatal(r)
	}
}
func TestCompoundAndGrip(t *testing.T) {
	ref := lap(0, 0)
	cold := lap(0, 0)
	for i := range cold {
		cold[i].Core = [4]float64{20, 20, 20, 20}
	}
	z := zones(ref)[0]
	if fit(z, ref, []Lap{ref, ref, cold}).Runs != 2 {
		t.Fatal("temperature filter")
	}
	cold[0].Core = [4]float64{}
	cold[0].Grip = .9
	if compatible(cold[0], ref[0]) {
		t.Fatal("surface")
	}
	cold[0].Grip = 1
	cold[0].Compound = "Soft"
	if compatible(cold[0], ref[0]) {
		t.Fatal("compound")
	}
}
func TestIdealAndCue(t *testing.T) {
	a, b := lap(0, .3), lap(0, 0)
	c := Coach{ref: a, history: []Lap{a, b}, hints: map[int]bool{}}
	c.Length = 600
	c.Zones = zones(a)
	c.ideal()
	if math.Abs(c.Ideal-b[len(b)-1].T) > .001 {
		t.Fatal(c.Ideal)
	}
	c.Last = []Zone{{Done: true, Mark: 200, Loss: .3}}
	c.V = 144
	c.D = 20
	c.cue(0, c.Zones[0])
	c.cue(0, c.Zones[0])
	if c.Seq != 1 {
		t.Fatal(c.Message)
	}
}
func TestDriverPersistence(t *testing.T) {
	c := Coach{dir: t.TempDir(), cur: lap(0, 0)}
	c.Name = "A"
	c.Zones = []Zone{{Done: true, Mark: 200, Offset: -10}}
	c.finish()
	d := Coach{dir: c.dir}
	d.profile(false)
	if d.Driver.Early != 1 || d.Driver.Tracks != 1 {
		t.Fatal(d.Driver)
	}
}
