package main

import "testing"

func TestDashTelemetryLifetime(t *testing.T) {
	s := State{Status: "Recording", Intel: DriverIntel{Gear: 3, Shift: true, Progress: 1}, Vehicle: VehicleInfo{GripValid: true, GripPct: 108}}
	s.Race.Hint = "Fuel critical"
	h := hudSnapshot(s, 10, "", "")
	if h.FlagLabel != "NO FLAG" || !h.Shift || h.GearTarget != 3 || h.Grip == nil || *h.Grip != 108 || h.StrategyHint != "Fuel critical" {
		t.Fatal(h)
	}
	s.Flag = 2
	h = hudSnapshot(s, 10, "", "")
	if h.FlagLabel != "YELLOW" || h.Shift || h.GearTarget != 0 {
		t.Fatal(h)
	}
	h = hudSnapshot(s, 500, "", "")
	if h.FlagLabel != "" || h.StrategyHint != "" || h.Grip != nil || h.Shift {
		t.Fatal(h)
	}
	if flagLabel(-2) != "UNKNOWN" || flagLabel(100) != "UNKNOWN" {
		t.Fatal("unknown flag")
	}
}
