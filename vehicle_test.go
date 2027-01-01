package main

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestChassisPacket(t *testing.T) {
	data := make([]byte, 416)
	put := func(i int, v float32) { binary.LittleEndian.PutUint32(data[i:], math.Float32bits(v)) }
	put(88, 27)
	put(100, 33)
	put(188, .125)
	put(204, .8)
	put(252, .6)
	put(272, .0625)
	put(360, 600)
	put(368, 95)
	put(388, 90)
	put(412, 78)
	p := readChassis(data)
	if p.Pressure != [4]float64{27, 0, 0, 33} || p.Travel[1] != 125 || p.TC < .79 || p.ABS < .59 || p.Ride[1] != 62.5 || p.BrakeTemp[3] != 600 || p.Inner[0] != 95 || p.Middle[1] != 90 || p.Outer[3] != 78 {
		t.Fatal(p)
	}
	if p := readChassis(data[:308]); p.BrakeTemp[3] != 0 || p.Pressure[3] != 33 {
		t.Fatal(p)
	}
	if p := readChassis(data[:364]); p.BrakeTemp[3] != 600 || p.Inner[0] != 0 {
		t.Fatal(p)
	}
	if p := readChassis(data[:100]); p != (chassisPacket{}) {
		t.Fatal(p)
	}
}

func TestGripEnvelope(t *testing.T) {
	a := lap(0, 0)
	for i := range a {
		a[i].LatG = 1.2
	}
	a[1].LatG = 4
	c := Coach{ref: a}
	c.Sample = a[4]
	c.LatG = .6
	c.updateVehicle()
	if !c.Vehicle.GripValid || c.Vehicle.GripPct != 50 {
		t.Fatal(c.Vehicle)
	}
	c.LatG = 1.5
	c.updateVehicle()
	if c.Vehicle.GripPct != 125 {
		t.Fatal(c.Vehicle)
	}
	c.Grip = .8
	c.updateVehicle()
	if c.Vehicle.GripValid || c.Vehicle.GripPct != 0 {
		t.Fatal(c.Vehicle)
	}
	c.ref = nil
	c.updateVehicle()
	if c.Vehicle.GripValid {
		t.Fatal("stale reference")
	}
	if gripEnvelope(a[:24]) != [10]float64{} {
		t.Fatal("sparse sample")
	}
}

func TestVehicleReadouts(t *testing.T) {
	c := Coach{}
	p := &c.vehicleData.packet
	p.Pressure = [4]float64{29, 29, 28, 28}
	p.Travel = [4]float64{30, 30, 40, 40}
	p.Ride = [2]float64{75, 85}
	c.updateVehicle()
	p.Pressure[0] = 30
	p.Travel[2] += 12
	p.Ride[1] = 92
	c.T = .2
	c.updateVehicle()
	check := func(key, want string) {
		t.Helper()
		for _, row := range c.Vehicle.Rows {
			if strings.HasPrefix(row[0], key) && strings.Contains(row[1], want) {
				return
			}
		}
		t.Fatalf("%s missing %s in %v", key, want, c.Vehicle.Rows)
	}
	check("Since", "+1.0 / +0.0")
	check("Lap travel", "0 / 0 / 12 / 0")
	check("Ride", "min 75 / 85")
	check("Surface", "Unavailable")
	c.InPit = true
	c.updateVehicle()
	c.InPit = false
	c.T = .5
	c.updateVehicle()
	check("Since", "+0.0 / +0.0")
	p.Pressure[3] = math.NaN()
	c.T = .8
	c.updateVehicle()
	check("Tyre pressure", "Unavailable")
	c.Demo = true
	c.T = 1.1
	c.updateVehicle()
	check("Brakes", "230")
}

func TestVehicleSlip(t *testing.T) {
	s := Sample{B: .6, V: 100, Sensors: Sensors{WheelKmh: [4]float64{45, 102, 102, 102}}}
	if slipEvent(s) != "FL · lock risk" {
		t.Fatal(slipEvent(s))
	}
	s.G, s.B = 1, 0
	s.WheelKmh[2] = 120
	if slipEvent(s) != "RL · spin risk" {
		t.Fatal(slipEvent(s))
	}
	s.V = 10
	if slipEvent(s) != "" {
		t.Fatal("low speed noise")
	}
}

func TestVehicleWarmup(t *testing.T) {
	c := Coach{ref: lap(0, 0)}
	for i := range c.ref {
		c.ref[i].Core = [4]float64{85, 85, 85, 85}
	}
	c.Core = [4]float64{55, 55, 55, 55}
	c.updateVehicle()
	c.T = 10
	c.Core = [4]float64{60, 60, 60, 60}
	c.updateVehicle()
	if got := c.vehicleData.warmup(&c); got != "25°C low · ~30 s to band" {
		t.Fatal(got)
	}
	c.InPit = true
	c.updateVehicle()
	if got := c.vehicleData.warmup(&c); got != "No comparison" {
		t.Fatal(got)
	}
}
