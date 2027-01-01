package main

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestReadDynamicsACPages(t *testing.T) {
	p, s, g := make(pageData, 308), make(pageData, 590), make(pageData, 284)
	put := func(page pageData, index int, n float32) {
		binary.LittleEndian.PutUint32(page[index:], math.Float32bits(n))
	}
	binary.LittleEndian.PutUint32(p[16:], 4)
	binary.LittleEndian.PutUint32(p[20:], 7680)
	binary.LittleEndian.PutUint32(s[412:], 8000)
	put(p, 44, -.75)
	put(p, 52, .5)
	put(p, 300, -.25)
	put(p, 104, 100)
	put(s, 436, .25)
	put(p, 132, 97)
	put(p, 240, 3)
	put(s, 416, 65)
	binary.LittleEndian.PutUint32(g[8:], 2)
	binary.LittleEndian.PutUint32(g[276:], 1)
	binary.LittleEndian.PutUint32(g[268:], 2)
	var out Sensors
	readDynamics(&out, p, s, g)
	if out.Flag != 2 || out.Gear != 3 || out.RPM != 7680 || out.MaxRPM != 8000 || out.LatG != -.75 || out.LongG != .5 || out.Yaw != -.25 || out.WheelKmh[0] != 90 || out.Wear[3] != 97 || out.Damage[4] != 3 || out.Tank != 65 || !out.RaceSession || !out.InPit {
		t.Fatal(out)
	}
}
