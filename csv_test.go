package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func sampleCSV(head, row string) []byte {
	var b strings.Builder
	b.WriteString(head + "\n")
	for i := 0; i <= 100; i++ {
		fmt.Fprintf(&b, row+"\n", i, i)
	}
	return []byte(b.String())
}
func TestCSVFormats(t *testing.T) {
	tests := []struct {
		name, head, row string
		end, speed      float64
	}{
		{"Apex", "distance_m,time_s,speed_kmh,brake,throttle,x,z,steer,fuel_l,fl_c,fr_c,rl_c,rr_c,grip", "%d,%d,72,0.5,0.75,4,9,0.1,20,80,88,86,89,0.99", 100, 72},
		{"SRT", "\ufeffSession;Test\nLap Distance (m);Lap Time (ms);Speed (m/s);Brake (%);Throttle (%)", "%d;%d00;20,0;50;75", 10, 72},
		{"MoTeC", `"Format","MoTeC CSV File"
"Venue","test"

"Time","Distance","Ground Speed","Brake Pos","Throttle Pos"
"s","m","mph","%","%"`, "%d,%d,60,50,75", 100, 96.56064},
		{"tab", "Lap Distance %\tTime\tVehicle Speed\tBrake Pedal\tGas", "%d\t1%03d\t72\t50\t75", 100, 72},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := sampleCSV(test.head, test.row)
			l, err := parseCSV(data, 100)
			if err != nil {
				t.Fatal(err)
			}
			p := l[100]
			if math.Abs(p.V-test.speed) > 1e-6 || p.T != test.end || p.B != .5 || p.G != .75 || p.D != 100 {
				t.Fatal(p)
			}
			if test.name == "Apex" && (p.Core[1] != 88 || p.Steer != .1 || p.X != 4 || p.Fuel != 20) {
				t.Fatal(p)
			}
		})
	}
}
func TestBadCSV(t *testing.T) {
	for _, row := range []string{"%d,%d,NaN,50,0", "%d,%d,250,105,0", "%d,%d,-80,0,0", "%d,%d,45,0"} {
		if _, e := parseCSV(sampleCSV("distance,time,speed,brake,throttle", row), 100); e == nil {
			t.Fatal(row)
		}
	}
	for _, head := range []string{"time,distance,speed,brake pressure,throttle", "time,distance,speed,brake (bar),throttle"} {
		if _, e := parseCSV(sampleCSV(head, "%d,%d,72,0,1"), 100); e == nil {
			t.Fatal(head)
		}
	}
	d := sampleCSV("time,distance,speed,brake,throttle", "%d,%d,72,0,1")
	if _, e := parseCSV(d, 200); e == nil {
		t.Fatal("incomplete")
	}
	if _, e := parseCSV(append(d, []byte("0,0,72,0,1")...), 100); e == nil {
		t.Fatal("multiple laps")
	}
}
