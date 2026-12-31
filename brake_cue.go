package main

import (
	"fmt"
	"math"
	"strings"
)

type BrakeCue struct {
	Zone       int
	Text, Kind string
	until      float64
}

// Compare the first pedal application with the active coaching lap.
// Never treat a held pedal entering the window as a new application.
func (c *Coach) brakeCue() {
	if c.T >= c.Brake.until {
		c.Brake = BrakeCue{}
	}
	n := len(c.cur)
	if n < 2 || c.B < .15 || c.cur[n-2].B >= .15 || c.InPit {
		return
	}
	for i, z := range c.Zones {
		if z.Done || c.D < z.Start || c.D > math.Min(z.End, z.Mark+65) {
			continue
		}
		for j := n - 2; j >= 0 && c.cur[j].D >= z.Start; j-- {
			if c.cur[j].B >= .15 {
				return
			}
		}
		if !compatible(c.Sample, c.ref.at(z.Mark)) {
			return
		}
		offset := c.D - z.Mark
		cue := BrakeCue{Zone: i + 1, Text: "ON MARK", Kind: "on", until: c.T + 3}
		if math.Abs(offset) >= 6 {
			cue.Kind = "early"
			if offset > 0 {
				cue.Kind = "late"
			}
			cue.Text = fmt.Sprintf("%.0f m %s", math.Abs(offset), strings.ToUpper(cue.Kind))
		}
		c.Brake = cue
		return
	}
}
