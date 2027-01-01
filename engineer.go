package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type Sensors struct {
	Flag                    int `json:",omitempty"`
	Gear, RPM, MaxRPM       int
	LatG, LongG, Yaw        float64
	WheelSlip, WheelKmh     [4]float64
	Damage                  [5]float64
	Wear                    [4]float64
	Tank                    float64
	InPit, RaceSession      bool
	X, Z, Steer, Fuel, Grip float64
	Core                    [4]float64
	Total                   int
	Compound                string
}

func (s Sensors) temp() float64 { return (s.Core[0] + s.Core[1] + s.Core[2] + s.Core[3]) / 4 }

type Review struct {
	Trace                              [][3]float64
	Trail, RefTrail, PeakShift, MaxGap float64
	Valid, Curve                       bool
	Note                               string
}
type Profile struct {
	Stops, Early, Late, Slow, LongCoast, Tracks int
	Seen                                        map[string]bool `json:",omitempty"`
}
type Strategy struct {
	Ideal, Burn, Range, Need float64
	Pit, Remaining           int
	Plan                     string
}

func (c *Coach) profile(save bool) {
	if c.Demo {
		return
	}
	fn := filepath.Join(c.dir, "driver.json")
	if !save {
		data, _ := os.ReadFile(fn)
		json.Unmarshal(data, &c.Driver)
		return
	}
	data, _ := json.Marshal(c.Driver)
	if os.WriteFile(fn+".tmp", data, 0600) != nil || os.Rename(fn+".tmp", fn) != nil {
		c.Saved = "Driver profile write failed"
	}
}
func (c *Coach) finish() {
	p := &c.Driver
	if p.Seen == nil {
		p.Seen = map[string]bool{}
	}
	p.Seen[c.Name] = true
	p.Tracks = len(p.Seen)
	for _, z := range c.Zones {
		if !z.Done || z.Offset+z.Mark < 0 {
			continue
		}
		p.Stops++
		if z.Offset < -6 {
			p.Early++
		}
		if z.Offset > 6 {
			p.Late++
		}
		if z.Model.ExitDelta < -4 {
			p.Slow++
		}
		if z.Model.Coast > .3 {
			p.LongCoast++
		}
	}
	c.profile(true)
	burn := c.cur[0].Fuel - c.cur[len(c.cur)-1].Fuel
	if burn > .01 && burn < 100 {
		c.burns = append(c.burns, burn)
		if len(c.burns) > 5 {
			c.burns = c.burns[1:]
		}
		c.Burn = median(append([]float64{}, c.burns...))
	}
}
func (c *Coach) strategy() {
	if c.Burn <= 0 {
		c.Plan = "Learning fuel use on clean laps"
		return
	}
	c.Range = c.Fuel / c.Burn
	progress := c.D / c.Length
	c.Remaining = c.Total - c.N
	c.Need = 0
	c.Pit = 0
	if c.Remaining <= 0 {
		c.Plan = "Race distance unavailable"
		return
	}
	c.Need = math.Max(0, (float64(c.Remaining)-progress+1)*c.Burn-c.Fuel)
	if c.Range+progress < 1 {
		c.Plan = "Fuel critical · may not reach the line"
		return
	}
	if c.Need < .01 {
		c.Plan = "Enough fuel including one reserve lap"
		return
	}
	c.Pit = c.N + max(1, int(math.Floor(c.Range+progress-1)))
	if c.Pit >= c.Total {
		c.Plan = "Finish possible with reduced reserve"
		return
	}
	c.Plan = fmt.Sprintf("Pit by end of lap %d · add %.1f L for one lap in reserve", c.Pit, c.Need)
}

// Compare non-overlapping sections, including the straights.
func (c *Coach) ideal() {
	c.Ideal = 0
	if len(c.history) < 2 {
		return
	}
	laps := append([]Lap{c.ref}, c.history...)
	edges := []float64{0}
	for _, z := range c.Zones {
		edges = append(edges, z.Start, z.End)
	}
	edges = append(edges, c.Length)
	for i, d := range edges[1:] {
		best := math.Inf(1)
		for _, a := range laps {
			start := a.at(edges[i]).T
			if edges[i] == 0 {
				start = 0
			}
			best = math.Min(best, a.at(d).T-start)
		}
		c.Ideal += best
	}
}
func trail(a Lap, z Zone) float64 {
	t := 0.
	for i := 1; i < len(a); i++ {
		s := a[i]
		if s.D > z.End {
			break
		}
		if s.D >= z.Start && math.Abs(s.Steer) > .08 && s.B > .05 {
			t += math.Max(0, s.T-a[i-1].T)
		}
	}
	return t
}

// Estimate the tightest bend using 24 m chords in the horizontal plane.
func bend(a Lap, z Zone) (float64, float64) {
	best, pos := 0., 0.
	for d := z.Mark + 12; d < z.End-12; d += 2 {
		p, q, r := a.at(d-12), a.at(d), a.at(d+12)
		u, v := q.X-p.X, q.Z-p.Z
		x, y := r.X-q.X, r.Z-q.Z
		if math.Hypot(u, v) < 6 || math.Hypot(x, y) < 6 {
			continue
		}
		angle := math.Abs(math.Atan2(u*y-v*x, u*x+v*y))
		if angle > best {
			best = angle
			pos = d
		}
	}
	return pos, best
}
func review(a, b Lap, z Zone) Review {
	r := Review{Trail: trail(a, z), RefTrail: trail(b, z)}
	for d := z.Start + 5; d <= z.End-5; d += 4 {
		p, q := b.at(d-5), b.at(d+5)
		dx, dz := q.X-p.X, q.Z-p.Z
		length := math.Hypot(dx, dz)
		x, y := a.at(d), b.at(d)
		if length < 4 || math.Hypot(x.X-y.X, x.Z-y.Z) > 25 {
			continue
		}
		offset := ((x.X-y.X)*dz - (x.Z-y.Z)*dx) / length
		r.MaxGap = math.Max(r.MaxGap, math.Abs(offset))
		r.Trace = append(r.Trace, [3]float64{offset, x.B, y.B})
	}
	if len(r.Trace) < 8 {
		r.Note = "Record a reference with position data"
		return r
	}
	r.Valid = true
	x, u := bend(a, z)
	y, v := bend(b, z)
	r.Curve = u > .1 && v > .1
	r.PeakShift = x - y
	switch {
	case r.Trail > r.RefTrail+.25 && z.Model.ExitDelta < -3:
		r.Note = "More brake overlap and a slower exit. Practise a smoother release."
	case r.Trail+.25 < r.RefTrail && z.Loss > .09:
		r.Note = "Less brake overlap. Compare your release at turn-in."
	case r.Curve && math.Abs(r.PeakShift) > 8:
		r.Note = "Review turn-in against the reference line."
	default:
		r.Note = "Compare brake release and line through the corner."
	}
	return r
}
func compatible(a, b Sample) bool {
	return a.Compound == b.Compound && math.Abs(a.temp()-b.temp()) <= 10 && math.Abs(a.Grip-b.Grip) <= .025
}
func (c *Coach) cue(i int, z Zone) {
	if i >= len(c.Last) || c.hints[-1-i] || c.V < 40 || c.B > .1 {
		return
	}
	last := c.Last[i]
	if !last.Done || (last.Loss < .09 && last.Fast.Gain < .09) || math.Abs(last.Mark-z.Mark) > 35 {
		return
	}
	eta := (z.Mark - c.D) * 3.6 / c.V
	if eta < 4 || eta > 5 {
		return
	}
	c.hints[-1-i] = true
	tip := "Check your marker."
	switch {
	case !compatible(c.Sample, c.ref.at(z.Mark)):
		tip = "Conditions changed. Leave margin."
	case z.Fast.Seconds > 0:
		tip = fmt.Sprintf("Fast stop at %.0f metres. Peak %.0f percent.", z.Fast.Mark, 100*z.Fast.Peak)
		if target, ok := c.forecast(z); ok {
			tip = fmt.Sprintf("Estimated marker %.0f metres. Peak %.0f percent.", target, 100*z.Fast.Peak)
		}
	case last.Model.ExitDelta < -4:
		tip = "Focus on exit speed."
	case last.Review.Valid && last.Review.Trail > last.Review.RefTrail+.25:
		tip = "Smooth brake release."
	case last.Offset > 6:
		tip = "Watch for late braking."
	case last.Offset < -6:
		tip = "Use your reference marker."
	}
	c.say(fmt.Sprintf("Zone %d. %s", i+1, tip))
}

// Prefer a recent, comparable lap when equipment or conditions change.
func (c *Coach) selectReference(f Frame) {
	c.ref = c.record
	if len(c.record) == 0 || compatible(f.Sample, c.record[0]) {
		return
	}
	var selected Lap
	for _, a := range c.history {
		if compatible(f.Sample, a[0]) && (selected == nil || a[len(a)-1].T < selected[len(selected)-1].T) {
			selected = a
		}
	}
	if selected != nil {
		c.ref = selected
	}
}
