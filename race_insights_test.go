package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestFuelWindowAndLift(t *testing.T) {
	var c Coach
	c.RaceSession = true
	c.Length = 600
	c.Total = 10
	c.Tank = 16
	c.Fuel = 14
	c.Burn = 2
	c.strategy()
	if got := c.pitWindow(-1); got != "L3–6 · fuel limit" {
		t.Fatal(got)
	}
	if got := c.pitWindow(4); got != "L3–4 · tyre pace limit" {
		t.Fatal(got)
	}
	if got := c.pitWindow(1); !strings.Contains(got, "review tyres L1") {
		t.Fatal(got)
	}
	c.Tank = 6
	if got := c.pitWindow(-1); !strings.Contains(got, "Multiple stops") {
		t.Fatal(got)
	}
	c.Fuel = 21
	c.strategy()
	c.ref = lap(0, 0)
	c.Grip = 1
	for i := range c.ref {
		if c.ref[i].D < 200 {
			c.ref[i].G = 1
		}
	}
	c.Zones = zones(c.ref)
	z, d, lead := c.liftPoint()
	if z != 1 || d != 157 || lead != 43 {
		t.Fatal(z, d, lead)
	}
	c.ref[65].LatG = .6
	if z, _, _ := c.liftPoint(); z != 0 {
		t.Fatal("recommended coasting through turn")
	}
	c.ref[65].LatG = 0
	c.Fuel = 10
	if z, _, _ := c.liftPoint(); z != 0 {
		t.Fatal("lift target instead of refuelling")
	}
}

func TestTyrePaceHorizon(t *testing.T) {
	var c Coach
	c.Wear = [4]float64{98, 97, 97, 99}
	c.Race.WearLoss = 1
	c.raceData.cleanTimes = []float64{100, 100.25, 100.5, 100.75}
	if n, _ := c.tyreHorizon(); n != 2 {
		t.Fatal(n)
	}
	c.raceData.cleanTimes = append(c.raceData.cleanTimes, 101, 101.25)
	if n, _ := c.tyreHorizon(); n != 0 {
		t.Fatal(n)
	}
	c.raceData.cleanTimes[2] = 110
	if n, _ := c.tyreHorizon(); n != -1 {
		t.Fatal("outlier should suppress forecast")
	}
	c.raceData.cleanTimes[2] = 100.5
	c.Wear[2] = 0
	if n, _ := c.tyreHorizon(); n != -1 {
		t.Fatal("missing wear should suppress forecast")
	}
}

func TestAttackNeedsRepeatedGains(t *testing.T) {
	var c Coach
	c.ref = lap(0, 0)
	c.Zones = zones(c.ref)
	now := time.Unix(10000, 0)
	run := func(n, id int) {
		c.N = n
		for d := c.Zones[0].Start; d < c.Zones[0].End+10; d += 10 {
			c.D = d
			c.Race.Ahead = RaceGap{ID: id, Seconds: 2 - d/1000}
			now = now.Add(200 * time.Millisecond)
			c.raceData.lastFrame = now
			c.observeGain()
		}
	}
	run(1, 3)
	if z, _ := c.attack(); z != 0 {
		t.Fatal("single gain")
	}
	run(2, 4)
	if z, _ := c.attack(); z != 0 {
		t.Fatal("gain against another opponent")
	}
	run(3, 4)
	if z, g := c.attack(); z != 1 || math.Abs(g-.25) > .01 {
		t.Fatal(z, g)
	}
	c.N = 5
	if z, _ := c.attack(); z != 0 {
		t.Fatal("stale gain")
	}
}

func TestRearCallPriority(t *testing.T) {
	old := radio
	defer func() { radio = old }()
	radio = Radio{Mode: "Race"}
	var c Coach
	c.Length = 1000
	c.V = 100
	c.Race.Behind = RaceGap{ID: 1, Metres: 20, Catch: 4, Closing: 5}
	now := time.Unix(10000, 0)
	c.raceInsights(now)
	if c.Seq != 1 || !strings.Contains(c.Message, "mirrors") || len(c.Race.Rows) != 5 {
		t.Fatal(c.Race, c.Message)
	}
	c.raceInsights(now.Add(10 * time.Second))
	if c.Seq != 1 {
		t.Fatal("duplicate call")
	}
	c.Race.Spotter = "Car left."
	c.raceInsights(now.Add(25 * time.Second))
	if c.Seq != 1 || c.Race.Hint != "" {
		t.Fatal("overriding spotter")
	}
}
