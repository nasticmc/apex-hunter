package main

import (
	"encoding/binary"
	"math"
)

// Original AC SPageFilePhysics with 4-byte packing. Values for newer
// extensions remain unavailable if the entire wheel group isn't mapped.
func readChassis(page []byte) (p chassisPacket) {
	if len(page) < 308 {
		return
	}
	f := func(offset int) float64 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(page[offset:])))
	}
	p.TC, p.ABS = f(204), f(252)
	p.Ride = [2]float64{1000 * f(268), 1000 * f(272)}
	for i := range p.Pressure {
		p.Pressure[i] = f(88 + 4*i)
		p.Travel[i] = 1000 * f(184+4*i)
		if len(page) >= 364 {
			p.BrakeTemp[i] = f(348 + 4*i)
		}
		if len(page) >= 416 {
			p.Inner[i], p.Middle[i], p.Outer[i] = f(368+4*i), f(384+4*i), f(400+4*i)
		}
	}
	return
}
