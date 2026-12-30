package main

import (
	"math"
	"testing"
)

func lap(offset, loss float64) Lap {
	var a Lap
	for d := 0.; d < 600; d += 2 {
		b, v, t := 0., 150., d/40
		if d >= 200+offset && d < 290+offset {
			b = .9
			v = 150 - (d-200-offset)*.8
		}
		if d > 250 {
			t += loss
		}
		a = append(a, Sample{d, t, v, b, 0, Sensors{Grip: 1}})
	}
	return a
}
func TestZones(t *testing.T) {
	ref := lap(0, 0)
	z := zones(ref)
	if len(z) != 1 || z[0].Mark != 200 {
		t.Fatal(z)
	}
	for _, x := range []struct {
		off  float64
		want string
	}{{-16, "Try braking 5 metres later next lap."}, {12, "Try braking 5 metres earlier next lap."}, {80, "No brake input near your marker. Check the replay."}} {
		q := assess(z[0], lap(x.off, .24), ref)
		if q.Advice != x.want || math.Abs(q.Loss-.24) > .001 {
			t.Fatal(q)
		}
	}
	if assess(z[0], lap(-16, 0), ref).Advice != "On pace. Keep this line." {
		t.Fatal("unnecessary advice")
	}
}
func TestReference(t *testing.T) {
	c := Coach{dir: t.TempDir()}
	for n := 0; n < 3; n++ {
		for _, s := range lap(0, 0) {
			c.feed(Frame{s, "car", 600, n, n == 0 && s.D == 100})
		}
		if (n < 2) != (c.Best == 0) {
			t.Fatal(n, c.Best)
		}
	}
	d := Coach{dir: c.dir}
	d.feed(Frame{Name: "car", Length: 600})
	if d.Best == 0 {
		t.Fatal("missing reference")
	}
	d.feed(Frame{Name: "other", Length: 600})
	if d.Best != 0 {
		t.Fatal("wrong profile")
	}
}

func TestModel(t *testing.T) {
	ref := lap(0, 0)
	z := zones(ref)[0]
	if fit(z, ref, []Lap{ref, ref}).Decel != 0 {
		t.Fatal("premature estimate")
	}
	z.Model = fit(z, ref, []Lap{ref, ref, ref})
	m := z.Model
	if m.Decel <= 0 || math.Abs(m.Predicted-200) > .001 || m.marker(160) >= 200 || m.marker(140) <= 200 {
		t.Fatal(m)
	}
	for _, off := range []float64{-12, 12} {
		a := lap(off, .3)
		q := assess(z, a, ref)
		refine(&q, a)
		if off < 0 && q.Advice != "Test braking 3 metres later in practice." || off > 0 && q.Advice != "Try braking 5 metres earlier next lap." {
			t.Fatal(q)
		}
	}
	noisy := fit(z, ref, []Lap{ref, lap(-12, .2), lap(12, .4)})
	if noisy.Spread != 24 || math.Abs(noisy.TimeSpread-.4) > .001 {
		t.Fatal(noisy)
	}
}
func TestPhysicsUnits(t *testing.T) {
	m := Model{TargetD: 300, Target: 72, Decel: 10}
	if math.Abs(m.marker(144)-240) > .001 {
		t.Fatal("40 to 20 m/s at 10 m/s² requires 60 metres")
	}
}
func TestUnstableStops(t *testing.T) {
	ref := lap(0, 0)
	z := zones(ref)[0]
	short := lap(0, 0)
	// A stronger stop at the same speed, within the location filter.
	for i, p := range short {
		if p.D >= 200 && p.D < 290 {
			short[i].V = math.Min(150, 80+math.Abs(p.D-256)*1.25)
		}
	}
	z.Model = fit(z, ref, []Lap{ref, ref, short})
	if z.Model.Runs != 3 || z.Model.Decel != 0 {
		t.Fatal(z.Model)
	}
	a := lap(-12, .3)
	q := assess(z, a, ref)
	refine(&q, a)
	if q.Advice != "Repeat the same marker and brake pressure before adjusting." {
		t.Fatal(q)
	}
}
