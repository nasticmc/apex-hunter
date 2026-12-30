package main

import (
	"fmt"
	"math"
	"sort"
)

// GhostInfo is a parallel timing channel. Only the selected lap's own
// samples are used here, never its comparison with a previous reference.
type GhostInfo struct {
	Label                                                  string
	ID                                                     int64
	Name, Status, Advice                                   string
	Active, Valid                                          bool
	Seconds, Delta, SpeedDelta, DistanceDelta, TargetSpeed float64
	Zone                                                   int
	ZoneLoss, BrakeOffset, ExitDelta                       float64
	BrakeKnown                                             bool

	selected                      *archivedLap
	sections                      []Zone
	lap, next, seq                int
	lastTime, quietUntil, expires float64
	pending                       string
}

func ghostDistance(a Lap, t float64) float64 {
	i := sort.Search(len(a), func(i int) bool { return a[i].T >= t })
	if i == 0 {
		return a[0].D
	}
	if i == len(a) {
		return a[i-1].D
	}
	p, q := a[i-1], a[i]
	return p.D + (q.D-p.D)*(t-p.T)/(q.T-p.T)
}

func (g *GhostInfo) compare(a, b Lap, z Zone) {
	g.Zone = g.next + 1
	start, target := a.at(z.Start), b.at(z.Start)
	finish, exit := a.at(z.End), b.at(z.End)
	g.ZoneLoss = (finish.T - start.T) - (exit.T - target.T)
	g.ExitDelta = finish.V - exit.V
	g.BrakeKnown = false
	g.BrakeOffset = 0
	w := window(a, z)
	for i, s := range w {
		if s.D > z.Mark+65 {
			break
		}
		if s.B >= .15 {
			if i > 0 {
				g.BrakeKnown = true
				g.BrakeOffset = s.D - z.Mark
			}
			break
		}
	}
	// Timing survives imports without temperature, tyre or position channels.
	// Describe measured differences rather than recommending a blind target.
	switch {
	case g.ZoneLoss < -.1:
		g.Advice = "Faster through this zone. Repeat that line."
	case g.ZoneLoss < .1:
		g.Advice = "Within a tenth. Keep the rhythm."
	case math.Abs(start.V-target.V) > 10:
		g.Advice = "Different approach speeds. Check the previous exit."
	case !g.BrakeKnown:
		g.Advice = "No clear brake onset. Review your approach."
	case g.ExitDelta < -4:
		g.Advice = "Slower exit. Check throttle pickup."
	case g.BrakeOffset > 6:
		g.Advice = fmt.Sprintf("Braked %.0f metres later. Check entry speed.", g.BrakeOffset)
	case g.BrakeOffset < -6:
		g.Advice = fmt.Sprintf("Braked %.0f metres earlier. Compare the release.", -g.BrakeOffset)
	default:
		g.Advice = "Similar brake point. Compare minimum speed."
	}
}

func (c *Coach) updateGhost() {
	b := c.ghost
	g := &c.Ghost
	if b == nil || len(b.Samples) < 2 || c.Name != b.Name || math.Abs(c.Length-b.Length) > 2 {
		*g = GhostInfo{}
		c.ghost = nil
		return
	}
	a := b.Samples
	if g.selected != b || g.lap != c.N || g.lastTime > c.T+.5 {
		sections := g.sections
		if g.selected != b {
			sections = zones(a)
		}
		// When a ghost is chosen halfway through a lap, skip earlier exits.
		next := sort.Search(len(sections), func(i int) bool { return sections[i].End > c.D })
		*g = GhostInfo{Label: b.Label, ID: b.ID, Name: b.Name, Seconds: a[len(a)-1].T, Active: true, selected: b, sections: sections, lap: c.N, next: next, seq: c.Seq, quietUntil: c.T + 3}
	}
	g.lastTime = c.T
	if !c.seen || c.Invalid || len(c.cur) == 0 {
		g.Valid = false
		g.Status = "Waiting for a clean lap"
		g.pending = ""
		return
	}
	target := a.at(c.D)
	g.Valid = true
	g.Status = "Tracking"
	if len(g.sections) == 0 {
		g.Status = "Timing only"
	}
	g.Delta = c.T - target.T
	g.TargetSpeed = target.V
	g.SpeedDelta = c.V - target.V
	g.DistanceDelta = c.D - ghostDistance(a, c.T)
	if c.Seq != g.seq {
		g.quietUntil = c.T + 4
		g.seq = c.Seq
	}
	if g.next < len(g.sections) && c.D >= g.sections[g.next].End {
		g.compare(c.cur, a, g.sections[g.next])
		g.next++
		g.pending = ""
		if g.ZoneLoss >= .15 {
			g.pending = fmt.Sprintf("Ghost zone %d. Lost %.2f seconds. %s", g.Zone, g.ZoneLoss, g.Advice)
			g.expires = c.T + 6
		}
	}
	if g.pending == "" || c.T < g.quietUntil || c.T > g.expires || c.B > .1 || math.Abs(c.LatG) > .6 || c.Race.Spotter != "" {
		return
	}
	if radio.Mode == "Race" || radio.Mode == "Corner" && radio.Zone != g.Zone {
		return
	}
	c.say(g.pending)
	g.pending = ""
	g.seq = c.Seq
	g.quietUntil = c.T + 6
}
