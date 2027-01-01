package main

import (
	"fmt"
	"math"
	"time"
)

type RaceGap struct {
	ID                              int
	Metres, Seconds, Closing, Catch float64
}
type RaceInfo struct {
	Rows                                                                  [][2]string
	Hint                                                                  string
	Spotter, Traffic, FuelTip, TyreTip, DamageTip, PitTip, StopComparison string
	Ahead, Behind                                                         RaceGap
	WearLoss                                                              float64
	Stint                                                                 int
}

type raceTracker struct {
	plan         racePlan
	next         time.Time
	lastFrame    time.Time
	front, rear  gapWatch
	overlap      int
	adjacent     [256]bool
	clearAfter   time.Time
	damage       float64
	initialized  bool
	lastLap      int
	lastTime     float64
	lastAccepted *Sample
	wasInPit     bool
	compound     string
	wearStart    float64
	cleanTimes   []float64
	fuelLap      int
}

type gapPoint struct {
	at       time.Time
	distance float64
}
type gapWatch struct {
	id      int
	samples []gapPoint
}

func (w *gapWatch) measure(id int, d, seconds float64, t time.Time) RaceGap {
	g := RaceGap{ID: id, Metres: d, Seconds: seconds}
	if id == 0 {
		*w = gapWatch{}
		return g
	}
	if n := len(w.samples); n > 0 {
		last := w.samples[n-1]
		dt := t.Sub(last.at).Seconds()
		if id != w.id || dt > 1 || dt <= 0 || math.Abs(last.distance-d) > math.Max(12, dt*110) {
			w.samples = nil
		}
	}
	w.id = id
	w.samples = append(w.samples, gapPoint{t, d})
	for len(w.samples) > 1 && t.Sub(w.samples[0].at) > 8*time.Second {
		w.samples = w.samples[1:]
	}
	if dt := t.Sub(w.samples[0].at).Seconds(); dt >= 4 {
		g.Closing = (w.samples[0].distance - d) / dt
		if g.Closing > .5 && d/g.Closing <= 300 {
			g.Catch = d / g.Closing
		}
	}
	return g
}

// Approximate an interval from spline distances using the player's reference.
// On the first lap use current speed. Neither is an official timing gap.
func (c *Coach) gapSeconds(origin, other, d float64) float64 {
	if len(c.ref) > 0 && c.Length > 0 {
		span := math.Abs(c.ref.at(origin*c.Length).T - c.ref.at(other*c.Length).T)
		if math.Abs(origin-other) > .5 {
			span = c.ref[len(c.ref)-1].T - span
		}
		return span
	}
	if c.V >= 20 {
		return math.Abs(d) * 3.6 / c.V
	}
	return 0
}

func (c *Coach) traffic(f *trafficFrame, now time.Time) {
	r, info := &c.raceData, &c.Race
	if f == nil || now.Sub(f.at) > 500*time.Millisecond || c.InPit || c.V < 8 {
		info.Traffic = "Opponent data unavailable"
		if c.InPit || c.V < 8 {
			info.Traffic = "Spotter paused"
		}
		r.front, r.rear = gapWatch{}, gapWatch{}
		r.lastFrame = time.Time{}
		info.Ahead, info.Behind = RaceGap{}, RaceGap{}
		r.overlap = 0
		r.adjacent = [256]bool{}
		info.Spotter = ""
		return
	}
	if !f.at.After(r.lastFrame) {
		return
	}
	r.lastFrame = f.at
	info.Traffic = fmt.Sprintf("%d opponents · estimated gaps", len(f.cars))
	var ahead, behind RaceGap
	overlap := 0
	var visible, adjacent [256]bool
	for _, other := range f.cars {
		visible[other.id] = true
		// The nearest car on track can be on a different race lap.
		gap := math.Remainder(other.progress-f.progress, 1) * c.Length
		if gap > 0 && (ahead.ID == 0 || gap < ahead.Metres) {
			ahead = RaceGap{ID: other.id, Metres: gap, Seconds: c.gapSeconds(f.progress, other.progress, gap)}
		}
		if gap < 0 && (behind.ID == 0 || -gap < behind.Metres) {
			behind = RaceGap{ID: other.id, Metres: -gap, Seconds: c.gapSeconds(f.progress, other.progress, gap)}
		}
		dx, dz := other.x-f.x, other.z-f.z
		lat := dx*f.rx + dz*f.rz
		longitudinal := math.Abs(dx*f.rz - dz*f.rx)
		if math.Abs(other.y-f.y) > 2.25 || longitudinal > 5 || math.Abs(lat) > 5 || math.Abs(lat) < .8 {
			continue
		}
		adjacent[other.id] = true
		if lat < 0 {
			overlap |= 1
		} else {
			overlap |= 2
		}
	}
	info.Ahead = r.front.measure(ahead.ID, ahead.Metres, ahead.Seconds, f.at)
	info.Behind = r.rear.measure(behind.ID, behind.Metres, behind.Seconds, f.at)
	if overlap != 0 {
		r.adjacent = adjacent
		r.clearAfter = now.Add(350 * time.Millisecond)
	}
	if overlap == r.overlap || overlap == 0 && now.Before(r.clearAfter) {
		return
	}
	r.overlap = overlap
	info.Spotter = []string{"", "Car left.", "Car right.", "Three wide. Hold your line."}[overlap]
	if overlap == 0 {
		// A vanished packet or disconnected car cannot confirm clearance.
		for id, near := range r.adjacent {
			if near && !visible[id] {
				return
			}
		}
		c.alert("Clear.")
	} else {
		c.alert(info.Spotter)
	}
}

func demoTraffic(c *Coach, now time.Time) *trafficFrame {
	f := &trafficFrame{at: now, rx: 1, progress: c.D / c.Length}
	dist := 75 - 0.8*c.T
	side := 35 * math.Sin(c.D/180)
	f.cars = []trafficCar{
		{1, 20, 0, dist, math.Mod(f.progress+dist/c.Length, 1)},
		{2, -3, 0, side, math.Mod(f.progress+1+side/c.Length, 1)},
	}
	return f
}

func (c *Coach) updateRace() {
	r := &c.raceData
	if c.Length <= 0 {
		return
	}
	if r.initialized && (c.N < r.lastLap || c.N == r.lastLap && c.T < r.lastTime-1) {
		*r = raceTracker{}
		c.Race = RaceInfo{}
	}
	now := time.Now()
	if now.Before(r.next) && r.lastLap == c.N && r.wasInPit == c.InPit {
		return
	}
	r.next = now.Add(90 * time.Millisecond)
	latest := trafficFeed.Load()
	if c.Demo {
		latest = demoTraffic(c, now)
	}
	c.traffic(latest, now)
	c.updateStint()
	c.pitAdvice()
	c.raceInsights(now)
	r.lastLap, r.lastTime, r.initialized, r.wasInPit = c.N, c.T, true, c.InPit
}
