package main

import (
	"strings"
	"testing"
)

func TestQuickSectorAndGuide(t *testing.T) {
	ref, quick := lap(0, .3), lap(-8, 0)
	for i := range quick {
		if quick[i].B > 0 {
			quick[i].B = .78
		}
		if quick[i].D > 500 {
			quick[i].T += 1
		}
	}
	z := zones(ref)[0]
	z.Fast = benchmark(z, ref, []Lap{quick})
	if z.Fast.Mark != 192 || z.Fast.Peak != .78 {
		t.Fatal(z.Fast)
	}
	c := Coach{cur: ref, record: ref, ref: ref, bestZones: zones(ref)}
	c.compareStop(&z)
	if z.Fast.Gain < .29 || !strings.Contains(z.Advice, "78%") {
		t.Fatal(z)
	}
	c.Status = "Recording"
	c.Sample = ref.at(100)
	c.Zones = []Zone{z}
	if g := c.guide(); !g.Active || !strings.Contains(g.Countdown, "100 m") || g.Best != 0 {
		t.Fatal(g)
	}
	c.D = 199
	if c.guide().Best != 0 {
		t.Fatal("early input")
	}
	c.D = 200
	if c.guide().Best != .9 {
		t.Fatal("missing best brake")
	}
	c.Invalid = true
	if c.guide().Active {
		t.Fatal("invalid lap")
	}
}
func TestForecastConfidence(t *testing.T) {
	a := lap(0, 0)
	z := zones(a)[0]
	z.Fast = benchmark(z, a, nil)
	c := Coach{ref: a}
	c.Sample = a.at(100)
	if _, ok := c.forecast(z); ok {
		t.Fatal("untrained")
	}
	z.Model = fit(z, a, []Lap{a, a, a})
	c.V += 5
	if target, ok := c.forecast(z); !ok || target >= 200 || target < 195 {
		t.Fatal(target, ok)
	}
	c.Grip = .8
	if _, ok := c.forecast(z); ok {
		t.Fatal("different grip")
	}
}
