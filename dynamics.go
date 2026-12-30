package main

import (
	"fmt"
	"math"
	"sort"
)

// Distances use the game's lap spline. Durations are seconds. Efficiency is a
// percentage of the reference's energy loss per metre, not maximum tyre grip.
type Dynamics struct {
	Balance, Advice                                            string
	Under, Over, Spin, Efficiency, PeakG, PickupDelay, Limiter float64
	Gear, RefGear, Shifts, RefShifts                           int
	Comparable, PickupKnown                                    bool
}
type Training struct {
	lastLapEnd *Sample
	pace       []float64
	Setup      string
	Plans      map[string]string
}

func window(a Lap, z Zone) Lap {
	i := sort.Search(len(a), func(i int) bool { return a[i].D >= z.Start })
	j := sort.Search(len(a), func(i int) bool { return a[i].D > z.End })
	if i >= j {
		return nil
	}
	return a[i:j]
}
func countShifts(a Lap) int {
	last, n := 0, 0
	for _, p := range a {
		if p.Gear < 1 {
			continue
		}
		if last != 0 && p.Gear != last {
			n++
		}
		last = p.Gear
	}
	return n
}
func pickup(a Lap, low Sample) (float64, bool) {
	// Filter isolated throttle blips.
	start := -1.
	for _, s := range a {
		if s.D < low.D || s.G < .35 || s.B > .1 {
			start = -1
			continue
		}
		if start < 0 {
			start = s.T
		}
		if s.T-start >= .12 {
			return start - low.T, true
		}
	}
	return 0, false
}
func spinning(x Sample) bool {
	if x.G < .45 || x.V < 30 || x.B > .05 {
		return false
	}
	for _, v := range x.WheelKmh {
		if v > x.V*1.12 && v > x.V+8 {
			return true
		}
	}
	return false
}

// Compare against the same car's response on a clean lap, rather than
// assume a steering rack ratio, wheelbase or drivetrain for every car.
func balanceAt(x, y Sample) (under, over bool) {
	if x.V < 45 || math.Abs(x.V-y.V) > 10 || math.Abs(y.LatG) < .45 || math.Abs(y.Yaw) < .1 || math.Abs(y.Steer) < .04 || x.Yaw*y.Yaw <= 0 {
		return
	}
	steer := math.Abs(x.Steer) / math.Abs(y.Steer)
	yaw := math.Abs(x.Yaw) / math.Abs(y.Yaw)
	under = steer > 1.2 && yaw < .85 && x.Steer*y.Steer > 0 && math.Abs(x.LatG) < math.Abs(y.LatG)
	over = yaw > 1.3 && (steer < .9 || x.Steer*y.Steer < 0)
	return
}
func analyzeDynamics(z Zone, a, b Lap) Dynamics {
	var d Dynamics
	w, r := window(a, z), window(b, z)
	d.Balance = "No comparison"
	d.Advice = "Collect a comparable stop on the same tyres."
	if len(w) < 2 || len(r) < 2 {
		return d
	}
	d.Shifts = countShifts(w)
	d.RefShifts = countShifts(r)
	x, y, ok := event(a, z)
	u, v, refOK := event(b, z)
	d.Comparable = ok && refOK && compatible(x, u) && math.Abs(x.V-u.V) <= 12 && math.Abs(y.V-v.V) <= 10 && math.Abs(y.D-v.D) <= 35
	if d.Comparable {
		d.Gear = y.Gear
		d.RefGear = v.Gear
		d.Efficiency = 100 * ((energy(x.V) - energy(y.V)) / (y.D - x.D)) / ((energy(u.V) - energy(v.V)) / (v.D - u.D))
		ta, ao := pickup(w, y)
		tb, bo := pickup(r, v)
		if ao && bo {
			d.PickupKnown = true
			d.PickupDelay = ta - tb
		}
	}
	hasYaw := false
	for i, s := range w {
		d.PeakG = math.Max(d.PeakG, math.Hypot(s.LatG, s.LongG))
		if i == 0 {
			continue
		}
		dt := s.T - w[i-1].T
		if dt <= 0 || dt > .2 {
			continue
		}
		if spinning(s) {
			d.Spin += dt
		}
		if s.MaxRPM > 0 && s.RPM >= int(.99*float64(s.MaxRPM)) && s.G > .85 {
			d.Limiter += dt
		}
		if !d.Comparable {
			continue
		}
		q := r.at(s.D)
		if math.Abs(q.Yaw) > .1 && math.Abs(s.Yaw) > .05 {
			hasYaw = true
		}
		under, over := balanceAt(s, q)
		if under {
			d.Under += dt
		}
		if over {
			d.Over += dt
		}
	}
	if !d.Comparable {
		return d
	}
	switch {
	case !hasYaw:
		d.Balance = "Yaw unavailable"
	case d.Under >= .25 && d.Over >= .25:
		d.Balance = "Mixed balance"
	case d.Under >= .25:
		d.Balance = "Possible understeer"
	case d.Over >= .25:
		d.Balance = "Possible oversteer"
	default:
		d.Balance = "No sustained imbalance"
	}
	switch {
	case d.Spin >= .2:
		d.Advice = "Possible wheelspin. Unwind the steering as you add power."
	case d.Over >= .25:
		d.Advice = "Extra rotation. Smooth the brake release and throttle transition."
	case d.Under >= .25:
		d.Advice = "More steering but less rotation. Ease entry speed and avoid adding lock."
	case d.Limiter >= .25:
		d.Advice = "Near the rev limit. Check whether an earlier upshift improves acceleration."
	case z.Loss > .09 && d.Shifts > d.RefShifts:
		d.Advice = "Extra shifts. Try matching the reference shift count."
	case z.Loss > .09 && d.Gear > 0 && d.RefGear > 0 && d.Gear != d.RefGear:
		d.Advice = fmt.Sprintf("Compare gear %d at minimum speed in practice. Stay within the rev limit.", d.RefGear)
	case d.PickupDelay > .25 && z.Model.ExitDelta < -3:
		d.Advice = "Late throttle pickup. Aim for a straighter exit and build power progressively."
	case d.Efficiency < 85 && z.Loss > .09:
		d.Advice = "Less deceleration per metre. Compare the first brake application and release."
	default:
		d.Advice = "Repeat this line and compare exit speed."
	}
	return d
}

func training(c *Coach) Training {
	plans := map[string]string{
		"Adaptive": c.Focus, "Hotlap": "Complete a clean comparison lap, then target the biggest zone loss.",

		"Braking":   "Use a fixed marker for three laps. Aim for a five metre window.",
		"Corner":    "Select one zone. Repeat the same entry and compare exit speed.",
		"Endurance": "Drive a five-lap stint and track fuel burn and pace.",
		"Race":      "Prioritise traffic and strategy. Leave margin under braking.",
	}
	// Remember only timestamps and an identity for deduplication during reconnect.
	// Keeping ten complete telemetry traces would increase session memory.
	prev := c.Training
	if n := len(c.history); n > 0 {
		a := c.history[n-1]
		if len(a) > 0 && &a[len(a)-1] != prev.lastLapEnd {
			prev.lastLapEnd = &a[len(a)-1]
			prev.pace = append(prev.pace, prev.lastLapEnd.T)
			if len(prev.pace) > 10 {
				prev.pace = prev.pace[len(prev.pace)-10:]
			}
		}
	}
	plans["Consistency"] = fmt.Sprintf("%d/10 clean laps. Keep the spread within 0.50 s.", len(prev.pace))
	if len(prev.pace) >= 2 {
		width := span(append([]float64{}, prev.pace...))
		plans["Consistency"] = fmt.Sprintf("%d/10 clean laps span %.2f s. Aim for a 0.50 s window.", len(prev.pace), width)
		if len(prev.pace) == 10 && width <= .5 {
			plans["Consistency"] = fmt.Sprintf("Target met. Last ten clean laps span %.2f s.", width)
		}
	}
	if c.Burn > 0 {
		plans["Endurance"] = fmt.Sprintf("Target %.2f L per lap. Lift before your usual marker on clear straights.", c.Burn*.98)
	}
	if c.Plan != "" {
		plans["Race"] = c.Plan
	}
	spread, loss := 0., 0.
	for i, z := range c.Zones {
		if z.Model.Spread > spread {
			spread = z.Model.Spread
			plans["Braking"] = fmt.Sprintf("Zone %d spans %.1f m. Hold a five metre window over three stops.", i+1, spread)
		}
	}
	for i, z := range c.Last {
		if z.Done && z.Loss > loss {
			loss = z.Loss
			plans["Hotlap"] = fmt.Sprintf("Zone %d cost %.2f s. %s", i+1, z.Loss, z.Advice)
		}
	}
	// Require a recurring signal in the same zone across independent passes.
	setup := "Keep the baseline until a handling pattern repeats. Match tyres and fuel for setup tests."
	best := 0.
	for i, z := range c.Zones {
		if len(c.ref) == 0 || len(c.history) < 2 {
			continue
		}
		var under, over, slip int
		for _, a := range c.history {
			d := analyzeDynamics(z, a, c.ref)
			if !d.Comparable {
				continue
			}
			if d.Under >= .25 {
				under++
			}
			if d.Over >= .25 {
				over++
			}
			if d.Spin >= .2 {
				slip++
			}
		}
		count := max(under, over, slip)
		score := float64(count) + math.Max(0, z.Model.MedianLoss)
		if count < 2 || score <= best {
			continue
		}
		best = score
		var drill, adjust string
		switch {
		case under == over && under == count:
			drill = "Mixed rotation. Stabilise turn-in before changing setup."
			adjust = "Keep the baseline and review steering corrections."
		case slip == count:
			drill = "Possible wheelspin. Build throttle as the steering unwinds."
			adjust = "If allowed, test one more step of traction control."
		case under == count:
			drill = "Possible understeer. Ease entry speed and reduce excess lock."
			adjust = "If adjustable, test one softer front anti-roll bar setting."
		case over == count:
			drill = "Possible oversteer. Make the brake release progressive."
			adjust = "If adjustable, test one softer rear anti-roll bar setting."
		}
		plans["Adaptive"] = fmt.Sprintf("Zone %d, %d passes. %s", i+1, count, drill)
		setup = fmt.Sprintf("Zone %d. %s Try the driving drill first. %s Compare three practice laps on matched fuel and tyres. Revert if stability suffers.", i+1, drill, adjust)
	}
	prev.Setup = setup
	prev.Plans = plans
	return prev
}

func demoDynamics(s *Sensors, d, t, v, b, g float64, n int) {
	s.RaceSession = true
	s.Tank = 70
	for i := range s.Wear {
		s.Wear[i] = 100 - (float64(n%14)+d/2400)*.5
	}
	s.MaxRPM = 8000
	s.Gear = max(2, int(v/40)+1)
	s.RPM = int(160 * v / float64(s.Gear))
	s.LongG = .4*g - 1.25*b
	for i := range s.WheelKmh {
		s.WheelKmh[i] = v
	}
	for i, m := range []float64{340, 910, 1510, 2110} {
		factor := math.Max(0, 1-math.Abs(d-m-120)/80)
		if factor == 0 {
			continue
		}
		s.LatG = 1.1 * factor
		s.Yaw = .36 * factor
		s.Steer = .25 * factor
		if n > 0 {
			switch i {
			case 0:
				s.Yaw *= .7
				s.Steer *= 1.4
				s.LatG *= .8
			case 1:
				s.Yaw *= 1.45
				s.Steer *= .7
			case 2:
				if g > .5 && factor > .4 {
					s.WheelKmh[2] = 1.2 * v
					s.WheelSlip[2] = .2
				}
			}
		}
	}
}
