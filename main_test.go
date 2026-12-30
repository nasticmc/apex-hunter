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
			v = 150 - (d - 200 - offset)*.8
		}
		if d > 250 {
			t += loss
		}
		a = append(a, Sample{d, t, v, b, 0})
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
