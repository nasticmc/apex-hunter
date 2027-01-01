package main

import (
	"fmt"
	"math"
)

type cornerGear struct {
	gear     int
	downAt   float64
	downFrom int
}

func referenceGear(a Lap, z Zone) cornerGear {
	start, low, ok := event(a, z)
	if !ok || low.Gear < 1 || low.Gear > 12 || low.RPM <= 0 {
		return cornerGear{}
	}
	var g cornerGear
	matching := 0
	for i, s := range a {
		if s.D < start.D {
			continue
		}
		if s.D > math.Min(low.D+12, z.End) {
			break
		}
		if math.Abs(s.D-low.D) < 12 && s.Gear == low.Gear && s.RPM > 0 {
			matching++
		}
		if i > 0 && s.D <= low.D && s.Gear == low.Gear && a[i-1].Gear > s.Gear && a[i-1].Gear <= 12 {
			g.downAt, g.downFrom = s.D, a[i-1].Gear
		}
	}
	if matching < 2 {
		return cornerGear{}
	}
	g.gear = low.Gear
	return g
}

func learnUpshifts(ref Lap, history []Lap) map[int]int {
	samples := make(map[int][]float64)
	count := func(a Lap) {
		for i := 1; i < len(a); i++ {
			x, y := a[i-1], a[i]
			if x.Gear < 1 || x.Gear > 11 || y.Gear != x.Gear+1 ||
				x.MaxRPM <= 0 || float64(x.RPM) < .7*float64(x.MaxRPM) || x.RPM > x.MaxRPM ||
				x.V < 35 || y.V < x.V-1 || y.RPM <= 0 || float64(y.RPM) > .97*float64(x.RPM) ||
				x.G < .8 || y.G < .8 || x.B > .05 || y.B > .05 ||
				math.Abs(x.LatG) > .65 || math.Abs(y.LatG) > .65 || y.T-x.T <= 0 || y.T-x.T > .25 {
				continue
			}
			samples[x.Gear] = append(samples[x.Gear], float64(x.RPM))
		}
	}
	for _, a := range history {
		if len(a) > 0 && len(ref) > 0 && &a[0] == &ref[0] {
			continue
		}
		count(a)
	}
	count(ref)
	out := make(map[int]int, len(samples))
	for g, observations := range samples {
		if len(observations) < 2 {
			continue
		}
		target := median(observations)
		if span(observations) <= .10*target {
			out[g] = int(math.Round(target))
		}
	}
	return out
}

func (d *driverTracker) prepareGears(c *Coach) {
	d.gears = make([]cornerGear, len(c.Zones))
	for i, z := range c.Zones {
		ref, _ := c.cornerReference(z)
		d.gears[i] = referenceGear(ref, z)
	}
	d.upshifts = learnUpshifts(c.ref, c.history)
}

func (d *driverTracker) updateGear(c *Coach) {
	out := &c.Intel
	out.Gear, out.ShiftRPM, out.Progress, out.Shift = 0, 0, 0, false
	out.GearHint = "Gear guidance paused"
	if c.Status != "Recording" || c.Invalid || c.Bad || c.InPit || c.V < 20 ||
		c.Flag != 0 && c.Flag != 7 || c.Race.Spotter != "" {
		return
	}
	out.GearHint = "Learning shift points"
	if len(c.ref) == 0 || !compatible(c.Sample, c.ref.at(c.D)) {
		return
	}
	for i, z := range c.Zones {
		if c.D >= z.End {
			continue
		}
		toBrake := z.Mark - c.D
		if toBrake > math.Min(140, math.Max(30, c.V/3.6*3)) {
			break
		}
		if i < len(d.gears) {
			g := d.gears[i]
			out.Gear = g.gear
			if g.gear > 0 {
				out.GearHint = fmt.Sprintf("Reference corner gear %d", g.gear)
				if g.downFrom == c.Gear && g.downAt >= c.D {
					out.GearHint = fmt.Sprintf("Ref downshift to %d · %.0f m", g.gear, g.downAt-c.D)
				}
			}
		}
		return
	}
	if rpm := d.upshifts[c.Gear]; rpm > 0 && c.MaxRPM >= rpm && c.RPM > 0 && c.B < .05 && math.Abs(c.LatG) < .65 {
		out.ShiftRPM = rpm
		out.Progress = math.Min(1, float64(c.RPM)/float64(rpm))
		out.Shift = c.G >= .8 && out.Progress >= 1
		out.GearHint = fmt.Sprintf("Reference shift · %d RPM", rpm)
		if out.Shift {
			out.GearHint = "Shift up"
		}
	}
}
