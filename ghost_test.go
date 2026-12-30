package main

import (
	"math"
	"strings"
	"testing"
)

func TestGhostMetrics(t *testing.T) {
	old := radio
	radio = Radio{Mode: "Adaptive", Detail: "Normal"}
	defer func() { radio = old }()
	b := lap(0, 0)
	for i := range b {
		b[i].Sensors = Sensors{}
	}
	a := lap(-10, .25)
	c := Coach{seen: true, record: lap(0, .5), ghost: &archivedLap{lapSummary: lapSummary{ID: 91, Name: "GT", Length: 600}, Samples: b}}
	c.Name = "GT"
	c.Length = 600
	c.Best = 15.45
	c.Delta = -.25
	for i, s := range a {
		if s.D > 400 {
			break
		}
		c.cur = a[:i+1]
		c.Sample = s
		c.updateGhost()
	}
	g := c.Ghost
	if !g.Active || !g.Valid || g.ID != 91 || g.Zone != 1 || !g.BrakeKnown || g.BrakeOffset != -10 || math.Abs(g.ZoneLoss-.25) > .0001 || math.Abs(g.Delta-.25) > .0001 || math.Abs(g.DistanceDelta+10) > .0001 {
		t.Fatal(g)
	}
	if c.Seq != 1 || !strings.Contains(c.Message, "Ghost zone 1") {
		t.Fatal(c.Seq, c.Message)
	}
	if c.Best != 15.45 || c.Delta != -.25 || c.record[len(c.record)-1].T == b[len(b)-1].T {
		t.Fatal("changed personal reference")
	}
	c.Invalid = true
	c.updateGhost()
	if c.Ghost.Valid || !c.Ghost.Active {
		t.Fatal("invalid lap")
	}
	c.N++
	c.Invalid = false
	c.Sample = a[0]
	c.cur = a[:1]
	c.updateGhost()
	if !c.Ghost.Valid || c.Ghost.Zone != 0 || c.Ghost.Delta != 0 {
		t.Fatal("lap did not restart")
	}
	c.Name = "Other"
	c.updateGhost()
	if c.Ghost.Active || c.ghost != nil {
		t.Fatal("wrong vehicle")
	}
}

func TestGhostTimingOnly(t *testing.T) {
	a := lap(0, 0)
	for i := range a {
		a[i].B = 0
	}
	c := Coach{seen: true, cur: a[:4], ghost: &archivedLap{lapSummary: lapSummary{Name: "GT", Length: 600}, Samples: a}}
	c.Name = "GT"
	c.Length = 600
	c.Sample = a[3]
	c.updateGhost()
	if !c.Ghost.Valid || c.Ghost.Status != "Timing only" {
		t.Fatal(c.Ghost)
	}
	c.ghost = nil
	c.updateGhost()
	if c.Ghost.Active {
		t.Fatal("ghost not cleared")
	}
}
