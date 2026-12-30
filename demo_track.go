package main

import "math"

// Synthetic practice circuit. Resample a closed spline by distance so position
// changes remain proportional to the speed trace through the bends.
func demoTrack() []Sample {
	type point struct{ x, z float64 }
	knots := []point{{0, 40}, {160, 25}, {345, 12}, {430, 35}, {465, 130}, {375, 180}, {270, 190}, {236, 275}, {345, 315}, {435, 290}, {485, 330}, {442, 410}, {210, 420}, {90, 350}, {-110, 330}, {-200, 240}, {-112, 190}, {55, 210}, {94, 155}, {-90, 106}, {-110, 64}}
	n := len(knots)
	var path Lap
	var length float64
	for i := 0; i < n; i++ {
		a, b, c, e := knots[(i+n-1)%n], knots[i], knots[(i+1)%n], knots[(i+2)%n]
		for j := 0; j < 100; j++ {
			t := float64(j) / 100
			blend := func(a, b, c, d float64) float64 { return b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a))) }
			x, z := blend(a.x, b.x, c.x, e.x), blend(a.z, b.z, c.z, e.z)
			if len(path) > 0 {
				prev := path[len(path)-1]
				length += math.Hypot(x-prev.X, z-prev.Z)
			}
			path = append(path, Sample{D: length, Sensors: Sensors{X: x, Z: z}})
		}
	}
	length += math.Hypot(path[len(path)-1].X-knots[0].x, path[len(path)-1].Z-knots[0].z)
	out := make([]Sample, 1200)
	for i := range out {
		p := path.at(length * float64(i) / 1200)
		p.X *= 2400 / length
		p.Z *= 2400 / length
		out[i] = p
	}
	return out
}
