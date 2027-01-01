package main

import (
	"fmt"
	"math"
	"sort"
)

// Compare identical distance windows, including the exit. The fastest
// complete lap and the quickest individual corner can be different laps.
type Benchmark struct {
	Mark, Peak, Seconds, Gain, Entry, Minimum, Apex float64
}

func benchmark(z Zone, ref Lap, history []Lap) Benchmark {
	var best Benchmark
	base, low, ok := event(ref, z)
	if !ok {
		return best
	}
	for _, a := range append([]Lap{ref}, history...) {
		if len(a) < 2 || a[0].D > z.Start || a[len(a)-1].D < z.End {
			continue
		}
		x, y, valid := event(a, z)
		if !valid || !compatible(x, base) || math.Abs(x.V-base.V) > 12 || math.Abs(y.D-low.D) > 35 || math.Abs(y.V-low.V) > 10 {
			continue
		}
		dt := a.at(z.End).T - a.at(z.Start).T
		if dt <= 0 || best.Seconds > 0 && dt >= best.Seconds {
			continue
		}
		best = Benchmark{Mark: x.D, Entry: x.V, Seconds: dt, Minimum: y.V, Apex: y.D}
		for _, s := range a {
			if s.D >= x.D && s.D <= y.D {
				best.Peak = math.Max(best.Peak, s.B)
			}
		}
	}
	return best
}

func (c *Coach) compareStop(z *Zone) {
	b := &z.Fast
	if b.Seconds == 0 || !compatible(c.cur.at(z.Mark), c.ref.at(z.Mark)) {
		return
	}
	b.Gain = c.cur.at(z.End).T - c.cur.at(z.Start).T - b.Seconds
	if b.Gain >= .09 {
		z.Advice = fmt.Sprintf("Faster by %.2fs: braked at %.0fm, peak %.0f%%. %s", b.Gain, b.Mark, 100*b.Peak, z.Advice)
	}
}

// Predict speed at the historical marker from the current speed difference.
// Limit shifts and withhold predictions for unstable or unfamiliar stops.
func (c *Coach) forecast(z Zone) (float64, bool) {
	b, m := z.Fast, z.Model
	if b.Seconds == 0 || m.Decel <= 0 || m.Runs < 3 || m.Spread > 16 || c.B >= .15 || c.V < 40 || c.D >= b.Mark || !compatible(c.Sample, c.ref.at(z.Mark)) {
		return 0, false
	}
	diff := c.V - c.ref.at(c.D).V
	if math.Abs(diff) > 12 {
		return 0, false
	}
	target := b.Apex - (energy(b.Entry+diff)-energy(b.Minimum))/m.Decel
	return math.Max(b.Mark-5, math.Min(b.Mark+5, target)), true
}

type Guide struct {
	Pace           Pace
	Best           float64
	Active         bool
	Countdown, Tip string
}

func (c *Coach) guide() Guide {
	g := Guide{Pace: c.pace(), Countdown: "Learning best lap"}
	if c.Status != "Recording" || c.Invalid || c.InPit || len(c.record) == 0 || len(c.bestZones) == 0 {
		return g
	}
	g.Active = true
	// Hold the last measured pedal input until the next sample.
	i := sort.Search(len(c.record), func(i int) bool { return c.record[i].D > c.D })
	if i > 0 {
		g.Best = c.record[i-1].B
	}
	for i, z := range c.bestZones {
		if c.D >= z.End {
			continue
		}
		d := z.Mark - c.D
		g.Countdown = fmt.Sprintf("Z%d   %.0f m", i+1, d)
		if d <= 0 {
			g.Countdown = fmt.Sprintf("Z%d   +%.0f m", i+1, -d)
		} else if c.V > 10 {
			g.Countdown += fmt.Sprintf("   %.1f s", d*3.6/c.V)
		}
		for _, q := range c.Zones {
			if math.Abs(q.Mark-z.Mark) > 35 || q.Fast.Seconds == 0 || !compatible(c.Sample, c.ref.at(q.Mark)) {
				continue
			}
			b := q.Fast
			g.Tip = fmt.Sprintf("Fast zone  %.0f m  /  %.0f%% peak", b.Mark, b.Peak*100)
			if target, ok := c.forecast(q); ok && d < 250 {
				g.Tip = fmt.Sprintf("Estimate  %.0f m  /  %.0f%% peak", target, b.Peak*100)
			}
			break
		}
		return g
	}
	g.Countdown = "Lap end"
	return g
}
