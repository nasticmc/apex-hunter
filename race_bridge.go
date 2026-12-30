package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// The Python app publishes a complete, timestamped, local snapshot. Shared
// memory on its own does not provide field positions in the original AC.
type trafficFrame struct {
	at                        time.Time
	x, y, z, rx, rz, progress float64
	cars                      []trafficCar
}
type trafficCar struct {
	id                int
	x, y, z, progress float64
}

var trafficFeed atomic.Pointer[trafficFrame]

func startRaceBridge(dir string, parent uint) {
	if parent == 0 {
		return
	}
	file := filepath.Join(dir, fmt.Sprintf("traffic-%d.txt", parent))
	go func() {
		tick := time.NewTicker(70 * time.Millisecond)
		defer tick.Stop()
		for now := range tick.C {
			data, err := os.ReadFile(file)
			if err != nil || len(data) > 32768 {
				continue
			}
			frame := parseTraffic(string(data), now)
			if frame != nil {
				trafficFeed.Store(frame)
			}
		}
	}()
}

func parseTraffic(body string, now time.Time) *trafficFrame {
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) > 256 {
		return nil
	}
	var f trafficFrame
	ids := [256]bool{}
	for i, line := range lines {
		fields := strings.Fields(line)
		if (i == 0 && len(fields) != 7) || (i > 0 && len(fields) != 5) {
			return nil
		}
		var vals [7]float64
		for j, v := range fields {
			n, e := strconv.ParseFloat(v, 64)
			if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 1e11 {
				return nil
			}
			vals[j] = n
		}
		if i == 0 {
			f.at = time.Unix(int64(vals[0]), int64(math.Mod(vals[0], 1)*1e9))
			age := now.Sub(f.at)
			if age > 450*time.Millisecond || age < -100*time.Millisecond {
				return nil
			}
			f.x, f.y, f.z, f.rx, f.rz, f.progress = vals[1], vals[2], vals[3], vals[4], vals[5], vals[6]
			width := math.Hypot(f.rx, f.rz)
			if width < .5 || width > 3 || f.progress < 0 || f.progress > 1 {
				return nil
			}
			f.rx /= width
			f.rz /= width
		} else {
			id := int(vals[0])
			if id < 1 || id > 255 || float64(id) != vals[0] || ids[id] || vals[4] < 0 || vals[4] > 1 {
				return nil
			}
			ids[id] = true
			f.cars = append(f.cars, trafficCar{id, vals[1], vals[2], vals[3], vals[4]})
		}
	}
	return &f
}
