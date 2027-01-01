package main

import (
	"fmt"
	"math"
)

func (c *Coach) updateStint() {
	r, info := &c.raceData, &c.Race
	// AC carDamage is a raw impact signal. The fifth field is not a body side.
	side := []string{"front", "rear", "left", "right"}
	amount, largest, worst := 0., 0., ""
	for i, d := range c.Damage[:4] {
		if d > 0 {
			amount += d
		}
		if d > largest {
			largest, worst = d, side[i]
		}
	}
	info.DamageTip = "No body damage reported"
	if amount > 0 {
		info.DamageTip = fmt.Sprintf("Largest damage signal · %s (%.1f raw)", worst, largest)
		if r.initialized && amount > r.damage+1 && info.Spotter == "" && !c.InPit {
			c.say("Impact detected. Check the " + worst + " and steering.")
		}
	}
	r.damage = amount

	wear := 0.
	for _, v := range c.Wear {
		wear += v / 4
	}
	if !r.initialized || r.compound != c.Compound || c.InPit || r.wasInPit {
		r.cleanTimes = nil
		r.plan = racePlan{}
		r.compound = c.Compound
		r.wearStart = wear
		info.Stint = 0
	}
	if n := len(c.history); n > 0 {
		a := c.history[n-1]
		if len(a) > 0 && r.lastAccepted != &a[0] {
			r.lastAccepted = &a[0]
			if !c.InPit && a[0].Compound == c.Compound {
				if r.plan.acceptedLap+1 != c.N {
					r.cleanTimes = nil
				}
				r.plan.acceptedLap = c.N
				info.Stint++
				r.cleanTimes = append(r.cleanTimes, a[len(a)-1].T)
				if len(r.cleanTimes) > 6 {
					r.cleanTimes = r.cleanTimes[1:]
				}
			}
		}
	}
	info.WearLoss = 0
	info.TyreTip = "Wear signal unavailable"
	if wear > 0 {
		if r.wearStart == 0 {
			r.wearStart = wear
		}
		info.WearLoss = r.wearStart - wear
		info.TyreTip = fmt.Sprintf("Mean wear channel %.2f · change %+.2f since pit", wear, -info.WearLoss)
	}
	info.StopComparison = "Compare pit timing after four clean laps on this stint"
	n := len(r.cleanTimes)
	if n < 4 {
		return
	}
	t := r.cleanTimes
	delta := (t[n-2] + t[n-1] - t[0] - t[1]) / 2
	info.TyreTip += fmt.Sprintf(" · recent pace %+.2f s/lap", delta)
	if delta > .35 && info.WearLoss > 0 {
		info.TyreTip += " · possible degradation"
	}
	// Illustrative break-even, not a forecast of the rival's actual strategy.
	if c.Remaining == 1 && c.RaceSession {
		info.StopComparison = "Final lap · check finish range"
	} else if delta > .1 {
		info.StopComparison = fmt.Sprintf("One-lap undercut · up to %.2f s if fresh tyres restore pace immediately. Equal pit losses assumed.", delta)
		if g := info.Ahead; g.ID > 0 && g.Seconds > 0 {
			info.StopComparison += fmt.Sprintf(" Against car %d, %+.2f s after the estimated gap.", g.ID, delta-g.Seconds)
		}
	} else if delta < -.1 {
		info.StopComparison = fmt.Sprintf("One-lap overcut · current pace %.2f s faster than the early baseline. Only extend if fuel allows.", -delta)
	} else {
		info.StopComparison = "Pace stable · no clear advantage to stopping early"
	}
}

func (c *Coach) pitAdvice() {
	r, info := &c.raceData, &c.Race
	info.FuelTip = "Measure consumption over a clean lap"
	info.PitTip = "Learning range"
	if c.Burn <= 0 || c.Length <= 0 {
		return
	}
	info.FuelTip = fmt.Sprintf("Target %.2f L per lap for a five percent saving. Lift briefly before heavy braking.", .95*c.Burn)
	info.PitTip = fmt.Sprintf("Estimated range %.1f laps", c.Range)
	if !(c.RaceSession || c.Demo) || c.Remaining <= 0 {
		return
	}
	laps := float64(c.Remaining) - c.D/c.Length
	if laps <= 0 {
		return
	}
	target := c.Fuel / (laps + 1)
	saving := 100 * (1 - target/c.Burn)
	switch {
	case saving <= 0:
		info.FuelTip = "On target for a one-lap reserve."
	case saving <= 8:
		info.FuelTip = fmt.Sprintf("Aim for %.2f litres per lap. Lift %.0f metres before your usual brake point on long straights.", target, liftDistance(saving))
	default:
		info.FuelTip = "Plan a fuel stop for a full reserve. Lift and coast alone may be insufficient."
	}
	info.PitTip = c.Plan
	if c.Tank > 0 && c.Need > c.Tank {
		info.PitTip = fmt.Sprintf("Need %.1f L total · at least %d refuels by tank capacity. Check pit rules.", c.Need, int(math.Ceil(c.Need/c.Tank)))
	}
	if c.Pit == c.N+1 && c.Pit < c.Total && r.fuelLap != c.Pit && !c.InPit && info.Spotter == "" && c.T > 5 {
		c.say("Fuel window. Plan to pit this lap.")
		r.fuelLap = c.Pit
	}
}
