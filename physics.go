package main

import (
	"fmt"
	"math"
	"sort"
)

// All speeds on the wire are km/h. Work per unit mass is in J/kg.
func energy(v float64) float64 { return v * v / (2 * 3.6 * 3.6) }

type Model struct {
	Drill                                            []float64
	Coast, ExitDelta                                 float64
	Measured                                         bool
	Runs                                             int
	Spread, TimeSpread, ExitSpread, MedianLoss       float64
	Target, TargetD, Entry, Decel, Predicted, Actual float64
	Reason                                           string
}

func median(xs []float64) float64 {
	sort.Float64s(xs)
	return (xs[len(xs)/2] + xs[(len(xs)-1)/2]) / 2
}
func span(xs []float64) float64 { sort.Float64s(xs); return xs[len(xs)-1] - xs[0] }
func event(a Lap, z Zone) (start, low Sample, ok bool) {
	i := sort.Search(len(a), func(i int) bool { return a[i].D >= z.Start })
	for ; i < len(a) && a[i].D <= math.Min(z.End, z.Mark+65); i++ {
		if a[i].B < .15 {
			continue
		}
		if i == 0 || a[i-1].B >= .15 {
			return
		}
		start = a[i]
		low = start
		for _, s := range a[i:] {
			if s.D > z.End {
				break
			}
			if s.V < low.V {
				low = s
			}
		}
		ok = low.D-start.D >= 18 && start.V-low.V >= 18 && low.V > 10 && low.D < z.End-5
		return
	}
	return
}
func (m Model) marker(v float64) float64 {
	return m.TargetD - (energy(v)-energy(m.Target))/m.Decel
}
func fit(z Zone, ref Lap, history []Lap) Model {
	m := Model{Reason: "Collecting comparable stops"}
	entry, low, ok := event(ref, z)
	if !ok {
		m.Reason = "No clear speed minimum"
		return m
	}
	m.Target, m.TargetD, m.Entry = low.V, low.D, entry.V
	var marks, times, exits, rates []float64
	base := ref.at(z.End).T - ref.at(z.Start).T
	for _, a := range history {
		x, y, valid := event(a, z)
		if !valid || !compatible(x, entry) || math.Abs(y.D-low.D) > 35 || math.Abs(x.V-entry.V) > 12 || math.Abs(y.V-low.V) > 10 {
			continue
		}
		rate := (energy(x.V) - energy(y.V)) / (y.D - x.D)
		if rate < 1.5 || rate > 35 {
			continue
		}
		rates = append(rates, rate)
		marks = append(marks, x.D)
		times = append(times, a.at(z.End).T-a.at(z.Start).T-base)
		exits = append(exits, a.at(z.End).V)
	}
	m.Runs = len(rates)
	if m.Runs < 3 {
		return m
	}
	m.Drill = append([]float64(nil), marks[len(marks)-3:]...)
	m.Spread = span(marks)
	m.TimeSpread = span(times)
	m.ExitSpread = span(exits)
	m.MedianLoss = median(times)
	rate := median(rates)
	if span(rates) > .25*rate {
		m.Reason = "Braking varies too much"
		return m
	}
	m.Decel = rate
	m.Predicted = m.marker(m.Entry)
	m.Reason = ""
	return m
}
func refine(z *Zone, a Lap) {
	m := &z.Model
	if m.Decel == 0 {
		if m.Runs >= 3 && z.Mark+z.Offset >= 0 {
			z.Advice = "Repeat the same marker and brake pressure before adjusting."
		}
		return
	}
	x, y, ok := event(a, *z)
	if !ok || math.Abs(y.V-m.Target) > 10 || math.Abs(x.V-m.Entry) > 12 || math.Abs(y.D-m.TargetD) > 35 {
		m.Reason = "Stop outside model range"
		if ok || z.Mark+z.Offset >= 0 {
			z.Advice = "Check approach and braking trace before moving the marker."
		}
		return
	}
	m.Entry = x.V
	m.Actual = x.D
	m.Predicted = m.marker(x.V)
	gap := m.Predicted - x.D
	switch {
	case m.Spread > 16:
		z.Advice = "Use one fixed trackside marker for three laps."
	case y.V > m.Target+6:
		z.Advice = "Minimum speed high. Check brake pressure before moving the marker."
	case m.Coast > .3 && z.Loss >= .09 && m.ExitDelta < -3:
		z.Advice = "Long coast and slow exit. Review your line and throttle pickup."
	case math.Abs(gap) < 6:
		if math.Abs(z.Offset) >= 6 {
			z.Advice = "Hold the brake point. Check release and exit speed."
		}
	case gap < 0 && z.Loss >= .09:
		z.Advice = fmt.Sprintf("Try braking %.0f metres earlier next lap.", math.Min(5, -gap/2))
	case gap > 0 && z.Loss >= .09 && y.V <= m.Target+2 && m.Spread <= 10:
		z.Advice = "Test braking 3 metres later in practice."
	default:
		z.Advice = "Keep this marker until the exit is repeatable."
	}
}
func (c *Coach) train() {
	c.Focus = "Complete three clean laps to compare braking consistency."
	c.Times = nil
	for _, a := range c.history {
		c.Times = append(c.Times, a[len(a)-1].T)
	}
	priority := -1.
	for i := range c.Zones {
		z := &c.Zones[i]
		m := fit(*z, c.ref, c.history)
		z.Model = m
		z.Fast = benchmark(*z, c.ref, c.history)
		if m.Runs < 3 {
			continue
		}
		score := m.MedianLoss
		tip := fmt.Sprintf("Review the exit. Median loss %.2f s.", score)
		if score < .09 {
			score = 0
			tip = "Hold your pace for three laps."
		}
		if m.Spread > 10 {
			score += .1
			tip = fmt.Sprintf("Brake points span %.0f m. Aim for a 5 m window over three laps.", m.Spread)
		}
		if score > priority {
			priority = score
			c.Focus = fmt.Sprintf("Zone %d · %s", i+1, tip)
		}
	}
}
