package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type racePlan struct {
	acceptedLap int
	sector      zoneObservation
	gains       map[int]zoneGain
	quietUntil  time.Time
	lastSeq     int
}

type zoneObservation struct {
	lap, zone, id int
	start, last   float64
	at            time.Time
}

type zoneGain struct {
	lap, id              int
	mark, gain, previous float64
}

// A lap-time threshold is measurable across tyre models. The raw wear
// channel has no universal conversion to remaining competitive laps.
func (c *Coach) tyreHorizon() (int, string) {
	times := c.raceData.cleanTimes
	n := len(times)
	if n < 4 || c.raceData.plan.acceptedLap != c.N || c.InPit {
		return -1, "Need four consecutive clean laps"
	}
	if c.Race.WearLoss <= 0 {
		return -1, "No declining wear signal"
	}
	for _, v := range c.Wear {
		if v <= 0 {
			return -1, "Incomplete wear data"
		}
	}
	base := (times[0] + times[1]) / 2
	latest := (times[n-2] + times[n-1]) / 2
	slope := (latest - base) / float64(n-2)
	if base < 10 || slope < .05 {
		return -1, "No sustained pace loss"
	}
	// Reject erratic laps instead of extrapolating isolated mistakes.
	for i, t := range times {
		if math.Abs(t-(base+(float64(i)-.5)*slope)) > math.Max(.2, base*.003) {
			return -1, "Pace too variable"
		}
	}
	left := max(0, int(math.Ceil((base*1.01-latest)/slope-.5)))
	switch {
	case left == 0:
		return 0, "Estimated 1% fade reached · check tyres"
	case left > 6:
		return -1, "1% fade beyond six-lap forecast"
	default:
		return left, fmt.Sprintf("~%d lap(s) to 1%% pace loss", left)
	}
}

// Range includes fractional fuel left. Use end-of-lap numbers for pit entry.
// Keep one lap in reserve both before the stop and after the finish.
func (c *Coach) pitWindow(tyres int) string {
	if c.InPit {
		return "In pit lane"
	}
	if c.Burn <= 0 || c.Length <= 0 {
		return "Learning fuel burn"
	}
	if !(c.RaceSession || c.Demo) || c.Remaining <= 0 || c.Total <= c.N {
		return "Need a lap-count race"
	}
	reach := c.Range + c.D/c.Length
	if reach < 1 {
		return "Critical · may miss the line"
	}
	if c.Remaining == 1 {
		return "Final lap · check reserve"
	}
	if c.Need < .01 {
		if tyres >= 0 && tyres < c.Remaining {
			return fmt.Sprintf("Fuel OK · review tyres by L%d", c.N+max(1, tyres))
		}
		return "No fuel stop projected"
	}
	last := c.N + int(math.Floor(reach-1))
	if last <= c.N {
		return "This lap · below fuel reserve"
	}
	if c.Tank <= 0 {
		return fmt.Sprintf("Fuel limit L%d · tank size unknown", last)
	}
	first := max(c.N+1, c.Total+1-int(math.Floor(c.Tank/c.Burn)))
	if first > last {
		return fmt.Sprintf("Multiple stops · first by L%d", last)
	}
	reason := "fuel"
	if tyres >= 0 && c.N+max(1, tyres) < last {
		review := c.N + max(1, tyres)
		if review < first {
			return fmt.Sprintf("Fuel L%d–%d · review tyres L%d", first, last, review)
		}
		last, reason = review, "tyre pace"
	}
	return fmt.Sprintf("L%d–%d · %s limit", first, last, reason)
}

func liftDistance(saving float64) float64 { return math.Min(60, 20+5*saving) }

// Suggest a trial coast only on an observed straight leading into a
// substantial stop. Recheck burn after driving, since drag and fuel cut vary.
func (c *Coach) liftPoint() (zone int, mark, lead float64) {
	if c.Burn <= 0 || len(c.ref) == 0 || c.Length <= 0 || c.InPit || c.Invalid || c.Race.Spotter != "" || (c.Flag != 0 && c.Flag != 7) {
		return
	}
	saving := 5.
	if (c.RaceSession || c.Demo) && c.Remaining > 0 {
		saving = 100 * (1 - c.Fuel/((float64(c.Remaining)+1-c.D/c.Length)*c.Burn))
		if saving <= 0 || saving > 8 {
			return
		}
	} else if radio.Mode != "Endurance" {
		return
	}
	lead = math.Round(liftDistance(saving))
	for i, z := range c.Zones {
		start := z.Mark - lead
		if start <= c.D || start < 50 {
			continue
		}
		p := c.ref.at(z.Mark)
		if p.V < 130 || !compatible(c.Sample, p) {
			continue
		}
		straight := true
		first := sort.Search(len(c.ref), func(i int) bool { return c.ref[i].D >= start-50 })
		for _, s := range c.ref[first:] {
			if s.D >= z.Mark-5 {
				break
			}
			if math.Abs(s.LatG) > .35 || s.G < .8 || s.B > .05 {
				straight = false
				break
			}
		}
		if straight && first < len(c.ref) && c.ref[first].D <= start-45 {
			return i + 1, start, lead
		}
	}
	return 0, 0, 0
}

// Compare gaps in reference seconds rather than metres so a concertina
// under braking does not automatically count as a gain.
func (c *Coach) observeGain() {
	p := &c.raceData.plan
	g := c.Race.Ahead
	if g.ID == 0 || g.Seconds <= 0 || g.Seconds > 5 || c.Invalid || c.InPit || len(c.ref) == 0 || c.Race.Spotter != "" || (c.Flag != 0 && c.Flag != 7) {
		p.sector = zoneObservation{}
		return
	}
	at := c.raceData.lastFrame
	if !at.After(p.sector.at) {
		return
	}
	if o := p.sector; o.id != 0 {
		p.sector = zoneObservation{}
		if o.lap != c.N || o.id != g.ID || o.zone > len(c.Zones) || at.Sub(o.at) > 350*time.Millisecond || math.Abs(g.Seconds-o.last) > .5 {
			return
		}
		z := c.Zones[o.zone-1]
		if c.D < z.End {
			o.at, o.last = at, g.Seconds
			p.sector = o
			return
		}
		if c.D > z.End+20 {
			return
		}
		prev := p.gains[o.zone]
		next := zoneGain{lap: c.N, id: g.ID, mark: z.Mark, gain: o.start - g.Seconds}
		if prev.lap == c.N-1 && prev.id == g.ID && math.Abs(prev.mark-z.Mark) < 15 {
			next.previous = prev.gain
		}
		if p.gains == nil {
			p.gains = make(map[int]zoneGain)
		}
		p.gains[o.zone] = next
	}
	for i, z := range c.Zones {
		if c.D >= z.Start && c.D < z.Start+15 && c.D < z.End {
			p.sector = zoneObservation{lap: c.N, zone: i + 1, id: g.ID, start: g.Seconds, last: g.Seconds, at: at}
			return
		}
	}
}

func (c *Coach) attack() (int, float64) {
	best, zone := 0., 0
	for i, z := range c.Zones {
		g := c.raceData.plan.gains[i+1]
		if g.id != c.Race.Ahead.ID || g.lap < c.N-1 || math.Abs(z.Mark-g.mark) >= 15 || g.previous < .1 || g.gain < .1 {
			continue
		}
		if mean := (g.previous + g.gain) / 2; mean > best {
			best, zone = mean, i+1
		}
	}
	return zone, best
}

func (c *Coach) raceInsights(now time.Time) {
	info, p := &c.Race, &c.raceData.plan
	c.observeGain()
	tyres, life := c.tyreHorizon()
	window := c.pitWindow(tyres)
	lift, point, lead := c.liftPoint()
	coast := "No lift target"
	if lift > 0 {
		coast = fmt.Sprintf("Z%d · %.0f m from start · %.0f m early", lift, point, lead)
	}
	attack := "Need two laps behind the same car"
	if info.Ahead.ID == 0 {
		attack = "No forward gap"
	}
	zone, gain := c.attack()
	if zone > 0 {
		attack = fmt.Sprintf("Z%d · gained %.2f s vs car %d on average", zone, gain, info.Ahead.ID)
	}
	rear := info.Behind
	threat := rear.Catch > 0 && rear.Catch <= 6 && rear.Closing >= 2 && rear.Metres <= 80
	defence := "No closing alert"
	if info.Behind.ID == 0 {
		defence = "No rear gap"
	}
	if threat {
		defence = fmt.Sprintf("Car %d closing %.1f m/s · ~%.1f s to catch", rear.ID, rear.Closing, rear.Catch)
	}
	info.Rows = [][2]string{{"Pit window estimate", window}, {"Tyre pace estimate", life}, {"Lift trial", coast}, {"Repeated gain", attack}, {"Rear pressure", defence}}
	info.Hint = ""
	if p.lastSeq != c.Seq {
		p.lastSeq = c.Seq
		if now.Add(4 * time.Second).After(p.quietUntil) {
			p.quietUntil = now.Add(4 * time.Second)
		}
	}
	if c.InPit || info.Spotter != "" || c.V < 20 || c.Invalid || (c.Flag != 0 && c.Flag != 7) {
		return
	}
	call := ""
	switch {
	case threat:
		info.Hint = fmt.Sprintf("Rear closing %.1f m/s", rear.Closing)
		call = "Car behind closing fast. Check mirrors."
	case c.Burn > 0 && c.Range+c.D/c.Length < 1:
		info.Hint = "Fuel critical"
		call = "Fuel critical. Check range."
	case c.Pit == c.N+1 && c.Pit < c.Total && (c.RaceSession || c.Demo):
		info.Hint = "Fuel window this lap"
	case lift > 0 && point-c.D < c.V/3.6*7:
		info.Hint = fmt.Sprintf("Z%d lift in %.0f m", lift, point-c.D)
		if point-c.D > c.V/3.6*4 {
			call = fmt.Sprintf("Fuel target. Lift %.0f metres before your marker.", lead)
		}
	case zone > 0 && c.Race.Ahead.Seconds <= 2 && c.Zones[zone-1].Mark > c.D:
		info.Hint = fmt.Sprintf("Z%d gain ~%.2f s", zone, gain)
		if eta := (c.Zones[zone-1].Mark - c.D) * 3.6 / c.V; eta >= 6 && eta <= 9 {
			call = fmt.Sprintf("Zone %d. You gained %.1f seconds here. Watch the car ahead.", zone, gain)
		}
	case tyres == 0:
		info.Hint = "Est. 1% fade - check tyres"
		if c.T >= 6 && c.T < 8 {
			call = "Possible pace fade. Check the tyres."
		}
	}
	if call != "" && !now.Before(p.quietUntil) && c.B < .1 && math.Abs(c.LatG) < .7 && (radio.Mode == "Race" || radio.Mode == "Endurance") {
		c.say(call)
		p.lastSeq = c.Seq
		p.quietUntil = now.Add(20 * time.Second)
	}
}
