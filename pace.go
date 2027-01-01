package main

import (
	"fmt"
	"math"
)

// Strip starts at the car. Each following cell is ten metres farther along
// the timed lap. Only the first cell uses the live speed error.
type Pace struct {
	Action, Detail, Strip string
}

func (c *Coach) pace() Pace {
	off := func(reason string) Pace { return Pace{Action: "STANDBY", Detail: reason} }
	if c.InPit || c.Invalid || c.Bad || c.V < 10 || c.Status != "Recording" {
		return off("Waiting for clean driving")
	}
	if len(c.ref) < 2 || len(c.Zones) == 0 {
		return off("Learn a clean lap")
	}
	if c.Flag != 0 && c.Flag != 7 {
		return off("Flag active")
	}
	if c.Race.Spotter != "" {
		return off("Traffic alongside")
	}
	ref := c.ref.at(c.D)
	if !compatible(c.Sample, ref) {
		return off("Conditions changed")
	}
	delta := c.V - ref.V
	strip := ""
	for i := 0; i < 12; i++ {
		d := c.D + float64(i)*10
		if d > c.ref[len(c.ref)-1].D {
			strip += "-"
			continue
		}
		s := c.ref.at(d)
		v := s.V
		if i == 0 {
			v = c.V
		}
		cell := "Y"
		if s.B >= .15 && v >= s.V-5 {
			cell = "R"
		} else if s.G >= .8 && s.B < .05 && v <= s.V+2 {
			cell = "G"
		}
		if i == 0 && (c.B > .05 || math.Abs(c.LatG) > 1.1) && cell == "G" {
			cell = "Y"
		}
		for _, z := range c.Zones {
			if z.Mark < d {
				continue
			}
			gap := z.Mark - d
			// Translate excess kinetic energy into extra braking distance.
			// Never postpone the reference marker on a slower approach.
			extra := 0.
			if i == 0 && delta > 0 && z.Model.Decel > 0 && z.Model.Spread <= 16 {
				extra = math.Min(35, (energy(c.V)-energy(ref.V))/z.Model.Decel)
			}
			if gap <= extra && v >= s.V-5 {
				cell = "R"
			} else if gap <= extra+v/3.6*.65 && cell == "G" {
				cell = "Y"
			}
			break
		}
		strip += cell
	}
	if strip[0] == '-' {
		return off("End of reference")
	}
	action := map[byte]string{'R': "BRAKE", 'Y': "MAINTAIN", 'G': "SEND IT"}[strip[0]]
	return Pace{action, fmt.Sprintf("Ref %.0f km/h   %+.0f", ref.V, delta), strip}
}
