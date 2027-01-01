package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// DriverIntel is the latest distance-aligned corner card, reference gear
// guidance and driving habits from accepted laps.
type DriverIntel struct {
	Gear, ShiftRPM  int
	Shift           bool
	Progress        float64
	GearHint, Title string
	Rows, Habits    [][2]string
}

type driverTracker struct {
	loaded, prepared, pbCalled bool
	lap                        int
	time                       float64
	nextReport                 int
	habits                     driverHabits
	gears                      []cornerGear
	upshifts                   map[int]int
}

type driverHabits struct {
	Stops, Early, Late, Coasting, TrailKnown, LessTrail int
	PickupKnown, EarlyPickup, SlowMinimum               int
	SteeringKnown, Corrections                          int
}

type cornerMetrics struct {
	start, low, exit               Sample
	braking, pickupKnown, steerSet bool
	peak, coast, trail, pickup     float64
	reversals                      int
}

type cornerComparison struct {
	live, ref  cornerMetrics
	comparable bool
	fast       bool
	loss       float64
}

func (c *Coach) cornerReference(z Zone) (Lap, bool) {
	// Match the benchmark's selection and tie order, including the reference.
	if z.Fast.Seconds <= 0 {
		return c.ref, false
	}
	base, minimum, ok := event(c.ref, z)
	if !ok {
		return c.ref, false
	}
	for k := -1; k < len(c.history); k++ {
		best := c.ref
		if k >= 0 {
			best = c.history[k]
		}
		if len(best) < 2 || best[0].D > z.Start || best[len(best)-1].D < z.End {
			continue
		}
		start, low, ok := event(best, z)
		if ok && start.D == z.Fast.Mark && low.D == z.Fast.Apex && compatible(start, base) &&
			math.Abs(start.V-base.V) <= 12 && math.Abs(low.V-minimum.V) <= 10 &&
			best.at(z.End).T-best.at(z.Start).T == z.Fast.Seconds {
			return best, true
		}
	}
	return c.ref, false
}

func measureCorner(a Lap, z Zone) (cornerMetrics, bool) {
	w := window(a, z)
	if len(w) < 4 || a[0].D > z.Start+5 || a[len(a)-1].D < z.End {
		return cornerMetrics{}, false
	}
	start, low, _ := event(a, z)
	m := cornerMetrics{start: start, low: low, braking: start.B >= .15, exit: a.at(z.End)}
	if !m.braking {
		m.low = m.exit
		for _, s := range w {
			if s.D >= z.Mark && s.V < m.low.V {
				m.low = s
			}
		}
	}
	m.pickup, m.pickupKnown = pickup(w, m.low)
	var lastSteer, extremeTime float64
	direction := 0
	for i, s := range w {
		if m.braking && s.D >= start.D && s.D <= m.low.D {
			m.peak = math.Max(m.peak, s.B)
		}
		if i == 0 || s.D < z.Mark {
			continue
		}
		dt := s.T - w[i-1].T
		if dt <= 0 || dt > .2 {
			continue
		}
		if s.B < .05 && s.G < .05 {
			m.coast += dt
		}
		if s.D <= m.low.D && s.B >= .05 && math.Abs(s.LatG) >= .35 {
			m.trail += dt
		}
		if s.D > m.low.D+30 {
			continue
		}
		if math.Abs(s.Steer) >= .08 {
			m.steerSet = true
		}
		step := s.Steer - lastSteer
		if direction*sign(step) > 0 {
			lastSteer, extremeTime = s.Steer, s.T
		} else if math.Abs(step) >= .1 && s.T-extremeTime >= .1 {
			if direction != 0 {
				m.reversals++
			}
			direction = sign(step)
			lastSteer, extremeTime = s.Steer, s.T
		}
	}
	return m, true
}

func sign(x float64) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

func (c *Coach) cornerReport(z Zone) (cornerComparison, bool) {
	if !z.Done || len(c.cur) < 4 || len(c.ref) < 2 {
		return cornerComparison{}, false
	}
	ref, fast := c.cornerReference(z)
	live, haveLive := measureCorner(c.cur, z)
	best, haveBest := measureCorner(ref, z)
	if !haveLive || !haveBest {
		return cornerComparison{}, false
	}
	approach, refApproach := c.cur.at(z.Mark), ref.at(z.Mark)
	ok := compatible(approach, refApproach) && math.Abs(live.low.D-best.low.D) <= 35
	return cornerComparison{
		live: live, ref: best, comparable: ok, fast: fast,
		loss: (c.cur.at(z.End).T - c.cur.at(z.Start).T) - (ref.at(z.End).T - ref.at(z.Start).T),
	}, true
}

func (r cornerComparison) rows() [][2]string {
	marker, peak := "No application recorded", "—"
	if r.live.braking && r.ref.braking {
		marker = fmt.Sprintf("%.0f m / %.0f m (%+.0f m)", r.live.start.D, r.ref.start.D, r.live.start.D-r.ref.start.D)
		peak = fmt.Sprintf("%.0f%% / %.0f%%", 100*r.live.peak, 100*r.ref.peak)
	}
	throttle := "Not measured"
	if r.live.pickupKnown && r.ref.pickupKnown {
		throttle = fmt.Sprintf("%.2f s / %.2f s (%+.2f s)", r.live.pickup, r.ref.pickup, r.live.pickup-r.ref.pickup)
	}
	comparison := "Coaching reference"
	if r.fast {
		comparison = "Quickest comparable zone"
	}
	if !r.comparable {
		comparison += " · conditions or minimum position differ"
	}
	return [][2]string{
		{"Comparison", comparison},
		{"Brake point from start line", marker},
		{"Peak pedal input", peak},
		{"Minimum speed", fmt.Sprintf("%.0f / %.0f km/h", r.live.low.V, r.ref.low.V)},
		{"Throttle pickup after minimum", throttle},
		{"Exit speed", fmt.Sprintf("%.0f / %.0f km/h", r.live.exit.V, r.ref.exit.V)},
		{"Zone time difference", fmt.Sprintf("%+.2f s", r.loss)},
	}
}

func (c *Coach) loadDriver() {
	d := &c.driverData
	if d.loaded {
		return
	}
	d.loaded = true
	if !c.Demo && c.dir != "" {
		if data, err := os.ReadFile(filepath.Join(c.dir, "driver-habits.json")); err == nil {
			var habits driverHabits
			if json.Unmarshal(data, &habits) == nil {
				d.habits = habits
			}
		}
	}
	c.Intel.Habits = d.habits.rows()
}

func (h *driverHabits) add(r cornerComparison) {
	a, b := r.live, r.ref
	if !r.comparable || !a.braking || !b.braking || math.Abs(a.start.V-b.start.V) > 12 {
		return
	}
	h.Stops++
	if a.start.D-b.start.D < -6 {
		h.Early++
	}
	if a.start.D-b.start.D > 6 {
		h.Late++
	}
	if a.coast-b.coast > .3 {
		h.Coasting++
	}
	if a.low.V-b.low.V < -6 {
		h.SlowMinimum++
	}
	if b.trail >= .2 {
		h.TrailKnown++
		if a.trail < b.trail-.15 {
			h.LessTrail++
		}
	}
	if a.pickupKnown && b.pickupKnown {
		h.PickupKnown++
		if a.pickup < b.pickup-.2 && a.exit.V < b.exit.V-4 {
			h.EarlyPickup++
		}
	}
	if a.steerSet && b.steerSet {
		h.SteeringKnown++
		if a.reversals > b.reversals+1 {
			h.Corrections++
		}
	}
}

func (h driverHabits) rows() [][2]string {
	ratio := func(n, total int) string {
		if total <= 0 {
			return "Learning"
		}
		return fmt.Sprintf("%.0f%% (%d/%d)", 100*float64(n)/float64(total), n, total)
	}
	return [][2]string{
		{"Early brake point", ratio(h.Early, h.Stops)},
		{"Late brake point", ratio(h.Late, h.Stops)},
		{"Extra coasting", ratio(h.Coasting, h.Stops)},
		{"Low minimum speed", ratio(h.SlowMinimum, h.Stops)},
		{"Shorter trail braking", ratio(h.LessTrail, h.TrailKnown)},
		{"Early throttle and slower exit", ratio(h.EarlyPickup, h.PickupKnown)},
		{"Extra steering reversals", ratio(h.Corrections, h.SteeringKnown)},
	}
}

func (c *Coach) finishDriver() {
	c.loadDriver()
	d := &c.driverData
	before := d.habits.Stops
	for _, z := range c.Zones {
		if r, ok := c.cornerReport(z); ok {
			d.habits.add(r)
		}
	}
	if d.habits.Stops == before {
		return
	}
	c.Intel.Habits = d.habits.rows()
	if !c.Demo && c.dir != "" {
		data, _ := json.Marshal(d.habits)
		file := filepath.Join(c.dir, "driver-habits.json")
		if os.WriteFile(file+".tmp", data, 0600) != nil || os.Rename(file+".tmp", file) != nil {
			c.Saved = "Could not save driving habits"
		}
	}
}

func (c *Coach) updateDriver() {
	c.loadDriver()
	d := &c.driverData
	if !d.prepared || d.lap != c.N || c.T < d.time-.5 {
		d.lap, d.prepared, d.pbCalled, d.nextReport = c.N, true, false, 0
		d.prepareGears(c)
	}
	d.time = c.T
	if c.Status == "Recording" && !c.Invalid {
		for d.nextReport < len(c.Zones) && c.Zones[d.nextReport].Done {
			i := d.nextReport
			z := c.Zones[i]
			d.nextReport++
			if card, ok := c.cornerReport(z); ok {
				c.Intel.Title = fmt.Sprintf("Zone %d · lap %d", i+1, c.N+1)
				if name := zoneName(c.Name, z.Mark); name != "" {
					c.Intel.Title = fmt.Sprintf("%s · lap %d", name, c.N+1)
				}
				c.Intel.Rows = card.rows()
			}
		}
	}
	d.updateGear(c)
	c.finalStretch()
}

func (c *Coach) finalStretch() {
	d := &c.driverData
	if d.pbCalled || c.Status != "Recording" || c.Invalid || c.Bad || c.InPit ||
		c.V < 60 || c.Length <= 0 || c.D < .88*c.Length || (c.Length-c.D)*3.6/c.V > 12 || c.Delta >= -.3 ||
		c.Flag != 0 && c.Flag != 7 || c.Race.Spotter != "" || c.B > .08 ||
		len(c.record) == 0 || len(c.ref) == 0 || &c.record[0] != &c.ref[0] ||
		!compatible(c.Sample, c.record.at(c.D)) || math.Abs(c.LatG) > .8 ||
		(radio.Mode != "Adaptive" && radio.Mode != "Hotlap") || radio.Detail == "Quiet" {
		return
	}
	for _, z := range c.Zones {
		if !z.Done {
			return
		}
	}
	d.pbCalled = true
	c.say(fmt.Sprintf("You are %.2f seconds up on your best. Keep the finish clean.", -c.Delta))
}

func (r cornerComparison) voiceCue() string {
	if !r.comparable || r.loss < .09 {
		return ""
	}
	x, ref := r.live, r.ref
	switch {
	case x.braking && ref.braking && math.Abs(x.start.V-ref.start.V) > 12:
		return "Entry speed changed. Match your approach before moving the marker."
	case x.braking && ref.braking && math.Abs(x.start.D-ref.start.D) >= 8:
		return fmt.Sprintf("Lost %.2f. Reference brake at %.0f metres, peak %.0f percent.", r.loss, ref.start.D, 100*ref.peak)
	case x.pickupKnown && ref.pickupKnown && x.pickup-ref.pickup >= .2 && x.exit.V < ref.exit.V-4:
		return fmt.Sprintf("Throttle came in %.2f seconds later. Review the exit line.", x.pickup-ref.pickup)
	case x.low.V < ref.low.V-6:
		return fmt.Sprintf("Minimum speed %.0f kilometres per hour lower. Review brake release.", ref.low.V-x.low.V)
	case x.exit.V < ref.exit.V-4:
		return fmt.Sprintf("Exit speed %.0f kilometres per hour lower. Focus on straightening the car.", ref.exit.V-x.exit.V)
	}
	return ""
}
