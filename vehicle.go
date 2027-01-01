package main

import (
	"fmt"
	"math"
	"sort"
)

// Supplementary live channels stay out of the high-rate saved lap format.
type chassisPacket struct {
	Pressure, Travel, BrakeTemp, Inner, Middle, Outer [4]float64
	Ride                                              [2]float64
	TC, ABS                                           float64
}

type VehicleInfo struct {
	GripPct   float64
	GripValid bool
	Rows      [][2]string
}

type vehicleTracker struct {
	packet                                 chassisPacket
	warmStart, warmTemp, degreesPerSec     float64
	prevTravel                             [4]float64
	bumpUntil                              float64
	bump                                   string
	grip                                   [10]float64
	lastRef                                *Sample
	baseline                               [4]float64
	compound                               string
	lap                                    int
	lastT, rowsAt, slipUntil, balanceSince float64
	slip, balance                          string
	minRide                                [2]float64
	minTravel, maxTravel                   [4]float64
}

// Estimate a high observed load separately for each speed range. Neighbouring
// bins overlap to reduce jumps. Sparse bins and cruising alone cannot train it.
func gripEnvelope(ref Lap) (result [10]float64) {
	var loads [10][]float64
	for _, s := range ref {
		g := math.Hypot(s.LatG, s.LongG)
		if !(s.V >= 25 && s.V < 600 && g >= .45 && g < 6) || s.InPit {
			continue
		}
		bin := min(9, int(s.V/40))
		for i := max(0, bin-1); i <= min(9, bin+1); i++ {
			loads[i] = append(loads[i], g)
		}
	}
	for i, values := range loads {
		if len(values) < 25 {
			continue
		}
		sort.Float64s(values)
		result[i] = values[(len(values)-1)*98/100]
	}
	return result
}

func (c *Coach) updateVehicle() {
	t := &c.vehicleData
	v := &c.Vehicle
	v.GripPct, v.GripValid = 0, false
	var start *Sample
	if len(c.ref) > 0 {
		start = &c.ref[0]
	}
	if start != t.lastRef {
		t.grip = gripEnvelope(c.ref)
		t.lastRef = start
	}
	if start != nil && !c.Invalid && !c.InPit && c.V >= 25 && c.V < 600 && compatible(c.Sample, c.ref.at(c.D)) {
		peak := t.grip[min(9, int(c.V/40))]
		g := math.Hypot(c.LatG, c.LongG)
		if peak > 0 && g < 6 {
			v.GripPct, v.GripValid = g*100/peak, true
		}
	}
	p := t.packet
	if c.Demo {
		p = demoChassis(c.Sample)
	}
	reset := t.lap != c.N || c.T < t.lastT || len(v.Rows) == 0 || c.InPit || c.Compound != t.compound
	if c.InPit || c.Compound != t.compound || c.N < t.lap {
		t.baseline = [4]float64{}
	}
	if reset {
		t.prevTravel = [4]float64{}
		t.bumpUntil = 0
		t.warmStart, t.warmTemp, t.degreesPerSec = c.T, c.temp(), 0
	} else if c.T-t.warmStart >= 10 {
		t.degreesPerSec = (c.temp() - t.warmTemp) / (c.T - t.warmStart)
		t.warmStart, t.warmTemp = c.T, c.temp()
	}
	if reset {
		t.minRide = [2]float64{}
		t.minTravel, t.maxTravel = [4]float64{}, [4]float64{}
		t.slipUntil, t.balanceSince = 0, c.T
		t.slip, t.balance = "", ""
	}
	dt := c.T - t.lastT
	t.lap, t.lastT, t.compound = c.N, c.T, c.Compound
	if validWheel(p.Pressure, 1, 100) && !c.InPit && t.baseline == [4]float64{} {
		t.baseline = p.Pressure
	}
	if validWheel(p.Travel, -500, 500) {
		if t.minTravel == [4]float64{} {
			t.minTravel, t.maxTravel = p.Travel, p.Travel
		}
		for i, val := range p.Travel {
			if dt > 0 && dt <= .06 && t.prevTravel != [4]float64{} && math.Abs(val-t.prevTravel[i]) >= 25 {
				t.bump = [4]string{"FL", "FR", "RL", "RR"}[i] + " · sharp movement"
				t.bumpUntil = c.T + 1.5
			}
			t.minTravel[i] = math.Min(t.minTravel[i], val)
			t.maxTravel[i] = math.Max(t.maxTravel[i], val)
		}
	}
	t.prevTravel = p.Travel
	if validRide(p.Ride) {
		for i, val := range p.Ride {
			if t.minRide[i] == 0 || val < t.minRide[i] {
				t.minRide[i] = val
			}
		}
	}
	if hint := slipEvent(c.Sample); hint != "" && !c.InPit {
		t.slip, t.slipUntil = hint, c.T+1
	}
	balance := ""
	if v.GripValid {
		under, over := balanceAt(c.Sample, c.ref.at(c.D))
		if under {
			balance = "Possible understeer"
		} else if over {
			balance = "Possible oversteer"
		}
	}
	if balance != t.balance {
		t.balance, t.balanceSince = balance, c.T
	}
	if !reset && c.T < t.rowsAt {
		return
	}
	t.rowsAt = c.T + .15
	rows := make([][2]string, 0, 14)
	row := func(key, value string) { rows = append(rows, [2]string{key, value}) }
	row("Tyre pressure · psi", wheelReadout(p.Pressure, 1, 100, "%.1f"))
	trend := "Waiting for pressure"
	if t.baseline != [4]float64{} && validWheel(p.Pressure, 1, 100) {
		trend = wheelText(wheelDiff(p.Pressure, t.baseline), "%+.1f")
	}
	row("Since stint start · psi", trend)
	row("Core vs reference", t.warmup(c))
	row("Surface middle · °C", wheelReadout(p.Middle, 1, 300, "%.0f"))
	spread := "Unavailable"
	if validWheel(p.Inner, 1, 300) && validWheel(p.Outer, 1, 300) {
		spread = wheelText(wheelDiff(p.Inner, p.Outer), "%+.0f")
	}
	row("Inner − outer · °C", spread)
	row("Brakes · °C", wheelReadout(p.BrakeTemp, 1, 2000, "%.0f"))
	row("Suspension · mm", wheelReadout(p.Travel, -500, 500, "%.0f"))
	span := "Unavailable"
	if validWheel(p.Travel, -500, 500) {
		span = wheelText(wheelDiff(t.maxTravel, t.minTravel), "%.0f")
	}
	row("Lap travel range · mm", span)
	height := "Unavailable"
	if validRide(p.Ride) {
		height = fmt.Sprintf("%.0f / %.0f · min %.0f / %.0f", p.Ride[0], p.Ride[1], t.minRide[0], t.minRide[1])
	}
	row("Ride F/R · mm", height)
	platform := "No travel alert"
	switch {
	case !validWheel(p.Travel, -500, 500):
		platform = "Unavailable"
	case validRide(p.Ride) && min(p.Ride[0], p.Ride[1]) < 5:
		platform = "Low ride · check floor"
	case c.T < t.bumpUntil:
		platform = t.bump
	}
	row("Platform check", platform)
	row("ABS / TC · raw", fmt.Sprintf("%s / %s", assist(p.ABS), assist(p.TC)))
	slip := "No slip alert"
	if c.T < t.slipUntil {
		slip = t.slip
	}
	row("Wheel speed check", slip)
	row("Yaw", fmt.Sprintf("%+.1f°/s", c.Yaw*180/math.Pi))
	if !v.GripValid {
		balance = "No comparison"
	} else if balance == "" || c.T-t.balanceSince < .25 {
		balance = "No sustained alert"
	}
	row("Balance vs reference", balance)
	v.Rows = rows
}

func validWheel(w [4]float64, low, high float64) bool {
	for _, x := range w {
		if !(x >= low && x <= high) {
			return false
		}
	}
	return w != [4]float64{}
}
func validRide(w [2]float64) bool { return w[0] > 0 && w[0] < 1000 && w[1] > 0 && w[1] < 1000 }
func wheelDiff(a, b [4]float64) [4]float64 {
	for i := range a {
		a[i] -= b[i]
	}
	return a
}
func wheelText(w [4]float64, f string) string {
	return fmt.Sprintf(f+" / "+f+" / "+f+" / "+f, w[0], w[1], w[2], w[3])
}
func wheelReadout(w [4]float64, low, high float64, f string) string {
	if !validWheel(w, low, high) {
		return "Unavailable"
	}
	return wheelText(w, f)
}
func assist(v float64) string {
	if !(v >= 0 && v <= 100) {
		return "—"
	}
	return fmt.Sprintf("%.2f", v)
}
func slipEvent(s Sample) string {
	if s.V < 30 || !validWheel(s.WheelKmh, 0, 700) {
		return ""
	}
	for i, speed := range s.WheelKmh {
		wheel := [4]string{"FL", "FR", "RL", "RR"}[i]
		if s.B >= .2 && speed < .65*s.V {
			return wheel + " · lock risk"
		}
		if s.G > .45 && s.B < .05 && speed > math.Max(1.12*s.V, s.V+8) {
			return wheel + " · spin risk"
		}
	}
	return ""
}

func demoChassis(s Sample) chassisPacket {
	var p chassisPacket
	p.Ride = [2]float64{61 - 10*s.B, 74 + 6*s.B}
	for i := range p.Travel {
		p.Pressure[i] = 25 + .04*s.Core[i] + .4*math.Sin(s.D/250)
		p.Travel[i] = 32 + 12*s.B + math.Sin(s.D/15+float64(i))*6
		p.Inner[i], p.Middle[i], p.Outer[i] = s.Core[i]+4, s.Core[i]+1, s.Core[i]-2
		p.BrakeTemp[i] = 230 + 320*s.B + float64(i)*4
	}
	return p
}

// Compare with a temperature previously observed in this car, never a
// hard-coded ideal temperature for all tyres.
func (t *vehicleTracker) warmup(c *Coach) string {
	if len(c.ref) == 0 || c.InPit || !validWheel(c.Core, 1, 250) {
		return "No comparison"
	}
	ref := c.ref.at(c.D)
	if ref.Compound != c.Compound || !validWheel(ref.Core, 1, 250) {
		return "No comparison"
	}
	gap := ref.temp() - c.temp()
	if gap > 10 && t.degreesPerSec >= .05 && t.degreesPerSec <= 2 {
		if eta := (gap - 10) / t.degreesPerSec; eta >= 1 && eta <= 180 {
			return fmt.Sprintf("%.0f°C low · ~%.0f s to band", gap, eta)
		}
	}
	return fmt.Sprintf("%+.1f°C", -gap)
}
