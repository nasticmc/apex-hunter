package main

import (
	"math"
	"strings"
	"testing"
)

func sampleCorner() Lap {
	a := lap(0, 0)
	for i := range a {
		s := &a[i]
		s.Yaw = .3
		s.LatG = .8
		s.Steer = .22
		s.LongG = -.6
		s.Gear = 3
		if s.D >= 290 {
			s.G = .9
		}
	}
	return a
}
func TestDynamicsSignals(t *testing.T) {
	r := sampleCorner()
	z := zones(r)[0]
	z.Loss = .12
	under := sampleCorner()
	over := sampleCorner()
	slip := sampleCorner()
	for i := range r {
		under[i].Steer = .4
		under[i].LatG = .55
		under[i].Yaw = .2
		over[i].Steer = .1
		over[i].Yaw = .5
		slip[i].WheelKmh[2] = slip[i].V * 1.2
	}
	base := analyzeDynamics(z, r, r)
	if !base.Comparable || math.Abs(base.Efficiency-100) > .001 || base.Under != 0 || base.Over != 0 || math.Abs(base.PeakG-1) > .001 || !base.PickupKnown {
		t.Fatal(base)
	}
	if d := analyzeDynamics(z, under, r); d.Under < .25 || d.Over != 0 {
		t.Fatal(d)
	}
	if d := analyzeDynamics(z, over, r); d.Over < .25 || d.Under != 0 {
		t.Fatal(d)
	}
	if d := analyzeDynamics(z, slip, r); d.Spin < .2 || !strings.Contains(d.Advice, "wheelspin") {
		t.Fatal(d)
	}
	gears := sampleCorner()
	for i := range gears {
		gears[i].Gear = 2
	}
	if d := analyzeDynamics(z, gears, r); !strings.Contains(d.Advice, "gear 3") {
		t.Fatal(d)
	}
	for i := range under {
		under[i].Grip = .6
	}
	if d := analyzeDynamics(z, under, r); d.Comparable || d.Under > 0 {
		t.Fatal(d)
	}
}

func TestTrainingPatterns(t *testing.T) {
	ref := sampleCorner()
	c := Coach{ref: ref}
	c.Zones = zones(ref)
	for i := 1; i <= 10; i++ {
		a := sampleCorner()
		for j := range a {
			a[j].Yaw = .2
			a[j].LatG = .6
			a[j].Steer = .4
		}
		c.history = append(c.history, a)
		c.Training = training(&c)
		if i == 1 && strings.Contains(c.Training.Setup, "front anti-roll") {
			t.Fatal("premature setup recommendation")
		}
		if len(training(&c).pace) != i {
			t.Fatal("repeat counted twice")
		}
	}
	if !strings.Contains(c.Training.Setup, "front anti-roll") || !strings.Contains(c.Training.Plans["Consistency"], "Target met") {
		t.Fatal(c.Training)
	}
}
