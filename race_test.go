package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestTrafficValidAndStale(t *testing.T) {
	now := time.Unix(1500000000, 0)
	packet := "1500000000 10 1 15 1.8 0 0.998\r\n1 7 1 15 0.001\r\n2 13 8 13 0.996"
	f := parseTraffic(packet, now)
	if f == nil || f.rx != 1 || len(f.cars) != 2 {
		t.Fatal(f)
	}
	for _, bad := range []string{packet + "\n2 1 1 1 1", packet + "\n3 NaN 2 3 1", "1500000000 1 2 3 0 0 .2", "1500000000 1 2 3 1 0 1.2", packet + "\n3"} {
		if parseTraffic(bad, now) != nil {
			t.Fatal("invalid snapshot accepted", bad)
		}
	}
	if parseTraffic(packet, now.Add(time.Second)) != nil {
		t.Fatal("stale data accepted")
	}
	var coach Coach
	coach.Length = 1000
	coach.V = 90
	coach.traffic(f, now)
	if coach.Message != "Car left." || coach.Race.Ahead.ID != 1 || coach.Race.Behind.ID != 2 || math.Abs(coach.Race.Ahead.Metres-3) > .01 {
		t.Fatal(coach.Race)
	}
	coach.traffic(f, now.Add(1*time.Second))
	if coach.Seq != 1 || coach.Race.Spotter != "" || coach.Race.Behind.ID != 0 {
		t.Fatal("stale data triggered clear or persisted")
	}
}

func TestTrafficDebounce(t *testing.T) {
	var coach Coach
	coach.Length = 1000
	coach.V = 150
	now := time.Unix(1500000000, 0)
	f := &trafficFrame{at: now, rx: 1, cars: []trafficCar{{1, -3, 0, 1, .01}, {2, 3, 0, 1, .01}}}
	coach.traffic(f, now)
	if !strings.Contains(coach.Message, "Three wide") {
		t.Fatal(coach.Race)
	}
	f.at = now.Add(100 * time.Millisecond)
	f.cars = f.cars[1:]
	coach.traffic(f, f.at)
	if coach.Message != "Car right." {
		t.Fatal(coach.Race)
	}
	f.at = now.Add(300 * time.Millisecond)
	f.cars[0].z = 8
	coach.traffic(f, f.at)
	if coach.Seq != 2 {
		t.Fatal("clear too soon")
	}
	f.at = now.Add(500 * time.Millisecond)
	coach.traffic(f, f.at)
	if coach.Message != "Clear." || coach.Seq != 3 {
		t.Fatal("missing clear")
	}
}
func TestTrafficCatch(t *testing.T) {
	var w gapWatch
	var gap RaceGap
	for i := 0; i <= 6; i++ {
		gap = w.measure(1, 100-2*float64(i), 3, time.Unix(int64(i), 0))
	}
	if gap.Closing != 2 || gap.Catch != 44 {
		t.Fatal(gap)
	}
	if w.measure(2, 80, 3, time.Unix(7, 0)).Catch != 0 {
		t.Fatal("gap trend inherited between cars")
	}
}

func TestRaceStrategy(t *testing.T) {
	var coach Coach
	coach.Length = 2000
	coach.Total = 10
	coach.Fuel = 21
	coach.Burn = 2
	coach.RaceSession = true
	coach.strategy()
	coach.pitAdvice()
	if !strings.Contains(coach.Race.FuelTip, "Lift") {
		t.Fatal(coach.Race)
	}
	coach.Tank = 6
	coach.Fuel = 3
	coach.strategy()
	coach.pitAdvice()
	if !strings.Contains(coach.Race.PitTip, "4 refuels") {
		t.Fatal(coach.Race)
	}
	coach.Tank = 50
	coach.RaceSession = false
	coach.pitAdvice()
	if !strings.Contains(coach.Race.PitTip, "Estimated range") {
		t.Fatal("not a lap-limited race")
	}
}

func TestStintPaceAndDamage(t *testing.T) {
	var coach Coach
	coach.Length = 2000
	coach.Wear = [4]float64{100, 100, 100, 100}
	coach.updateRace()
	for i := 1; i <= 4; i++ {
		coach.N = i
		coach.Wear[0] -= 1
		coach.history = append(coach.history, Lap{{T: 90 + float64(i)}})
		coach.updateRace()
	}
	if coach.Race.Stint != 4 || coach.Race.WearLoss != 1 || !strings.Contains(coach.Race.TyreTip, "degradation") || !strings.Contains(coach.Race.StopComparison, "undercut") {
		t.Fatal(coach.Race)
	}
	coach.Damage[3] = 8
	coach.InPit = true
	coach.updateRace()
	if coach.Race.Stint > 0 || !strings.Contains(coach.Race.DamageTip, "right") {
		t.Fatal(coach.Race)
	}
}

func TestNoClearFromMissingCar(t *testing.T) {
	var coach Coach
	coach.Length = 1000
	coach.V = 150
	now := time.Unix(1500000000, 0)
	f := &trafficFrame{at: now, rx: 1, cars: []trafficCar{{1, -3, 0, 1, .01}, {2, 3, 0, 12, .03}}}
	coach.traffic(f, now)
	f.at = now.Add(400 * time.Millisecond)
	f.cars = f.cars[1:]
	coach.traffic(f, f.at)
	if coach.Seq != 1 || coach.Race.Spotter != "" {
		t.Fatal("cannot confirm clear when the car disappears")
	}
}
