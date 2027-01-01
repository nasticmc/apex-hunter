package main

import (
	"math"
	"strings"
	"testing"
)

func TestDriverCornerCardAndPersistence(t *testing.T) {
	reference := lap(0, .25)
	quick := lap(0, 0)
	driven := lap(-10, .4)
	z := zones(reference)[0]
	z.Fast = benchmark(z, reference, []Lap{quick})
	z = assess(z, driven, reference)
	c := Coach{dir: t.TempDir(), cur: driven, ref: reference, history: []Lap{quick}}
	c.Zones = []Zone{z}
	c.Status = "Recording"
	c.D = z.End
	c.updateDriver()
	if c.Intel.Title == "" || !strings.Contains(c.Intel.Rows[0][1], "Quickest") ||
		!strings.Contains(c.Intel.Rows[1][1], "-10 m") || c.Intel.Rows[6][1] != "+0.40 s" {
		t.Fatalf("unexpected corner card: %+v", c.Intel)
	}
	comparison, ok := c.cornerReport(z)
	if !ok || math.Abs(comparison.loss-.4) > .001 || !strings.Contains(comparison.voiceCue(), "peak 90 percent") {
		t.Fatalf("unexpected contextual cue: %+v", comparison)
	}
	if c.driverData.habits.Stops != 0 {
		t.Fatal("online card modified persistent habits")
	}
	c.finishDriver()
	restarted := Coach{dir: c.dir}
	restarted.loadDriver()
	if restarted.driverData.habits.Stops != 1 || restarted.Intel.Habits[0][1] != "100% (1/1)" {
		t.Fatalf("unexpected saved habits: %+v", restarted.Intel)
	}
}

func TestDriverGearSignals(t *testing.T) {
	ref := lap(0, 0)
	for i := range ref {
		ref[i].Gear, ref[i].RPM, ref[i].MaxRPM = 4, 6800, 8000
		if ref[i].D >= 220 {
			ref[i].Gear = 3
		}
	}
	c := Coach{ref: ref}
	c.Status = "Recording"
	c.Zones = zones(ref)
	c.Sample = ref.at(212)
	c.updateDriver()
	if c.Intel.Gear != 3 || c.Intel.GearHint != "Ref downshift to 3 · 8 m" {
		t.Fatal(c.Intel)
	}
	up := func(rpm int) Lap {
		return Lap{
			{V: 100, G: .98, Sensors: Sensors{Gear: 3, RPM: rpm, MaxRPM: 8000}},
			{T: .03, V: 101, G: .9, Sensors: Sensors{Gear: 4, RPM: 6000, MaxRPM: 8000}},
		}
	}
	if got := learnUpshifts(nil, []Lap{up(7770)}); got[3] != 0 {
		t.Fatal("upshift target from one observation")
	}
	d := &c.driverData
	d.upshifts = learnUpshifts(nil, []Lap{up(7770), up(7830)})
	c.Sample = Sample{D: 30, V: 101, G: .99, Sensors: Sensors{Gear: 3, RPM: 7820, MaxRPM: 8000, Grip: 1}}
	d.updateGear(&c)
	if !c.Intel.Shift || c.Intel.Progress != 1 || c.Intel.ShiftRPM != 7800 {
		t.Fatal(c.Intel)
	}
	c.Race.Spotter = "Car right."
	d.updateGear(&c)
	if c.Intel.Shift || c.Intel.Gear != 0 {
		t.Fatal(c.Intel)
	}
}
