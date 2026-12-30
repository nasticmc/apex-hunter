package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

type Sample struct {
	D, T, V, B, G float64
	Sensors
}
type Lap []Sample
type Frame struct {
	Sample
	Name   string
	Length float64
	N      int
	Bad    bool
}
type Zone struct {
	Review                         Review
	Model                          Model
	Start, End, Mark, Loss, Offset float64
	Advice                         string
	Done                           bool
}
type State struct {
	Strategy
	Driver Profile
	Times  []float64
	Focus  string
	Frame
	Status, Message string
	Best, Delta     float64
	Zones, Last     []Zone
	Demo, Invalid   bool
	Seq             int
	Saved           string
}
type Coach struct {
	State
	burns            []float64
	history          []Lap
	ref, cur, record Lap
	dir              string
	seen             bool
	hints            map[int]bool
}

func (a Lap) at(d float64) Sample {
	i := sort.Search(len(a), func(i int) bool { return a[i].D >= d })
	if i == len(a) {
		return a[i-1]
	}
	if i == 0 {
		return a[0]
	}
	x, y := a[i-1], a[i]
	k := (d - x.D) / (y.D - x.D)
	return Sample{d, x.T + k*(y.T-x.T), x.V + k*(y.V-x.V), y.B, y.G, y.Sensors}
}
func zones(a Lap) (out []Zone) {
	for i := 1; i < len(a); i++ {
		s := a[i]
		if s.B < .15 || a[i-1].B >= .15 || s.D < 10 {
			continue
		}
		if len(out) > 0 && s.D-out[len(out)-1].Mark < 110 {
			continue
		}
		min := s
		for _, p := range a[i:] {
			if p.D > s.D+260 {
				break
			}
			if p.V < min.V {
				min = p
			}
		}
		if s.V-min.V < 18 {
			continue
		}
		out = append(out, Zone{Start: math.Max(0, s.D-70), Mark: s.D, End: math.Min(min.D+85, a[len(a)-1].D)})
	}
	for i := 1; i < len(out); i++ {
		p := &out[i-1]
		p.End = math.Min(p.End, out[i].Start)
	}
	return
}
func assess(z Zone, a, b Lap) Zone {
	z.Done = true
	x, y := a.at(z.Start), b.at(z.Start)
	z.Model.ExitDelta = a.at(z.End).V - b.at(z.End).V
	z.Model.Measured = true
	for i := len(a) - 1; i > 0 && a[i].D >= z.Mark; i-- {
		if a[i].D <= z.End && a[i].B < .05 && a[i].G < .05 {
			z.Model.Coast += math.Max(0, a[i].T-a[i-1].T)
		}
	}
	z.Loss = a.at(z.End).T - x.T - b.at(z.End).T + y.T
	mark := -1.
	for _, s := range a {
		if s.D >= z.Start && s.D <= math.Min(z.End, z.Mark+65) && s.B >= .15 {
			mark = s.D
			break
		}
	}
	z.Offset = mark - z.Mark
	switch {
	case math.Abs(x.V-y.V) > 9:
		z.Advice = "Approach speed differs. Match entry conditions first."
	case mark < 0:
		z.Advice = "No brake input near your marker. Check the replay."
	case z.Loss < .09:
		z.Advice = "On pace. Keep this line."
	case math.Abs(z.Offset) >= 6:
		dir := "earlier"
		if z.Offset < 0 {
			dir = "later"
		}
		z.Advice = fmt.Sprintf("Try braking %.0f metres %s next lap.", math.Min(5, math.Abs(z.Offset)/2), dir)
	case a.at(z.End).V+4 < b.at(z.End).V:
		z.Advice = "Slow exit. Aim for a straighter exit before adding power."
	default:
		z.Advice = "Brake point close. Review release and corner speed."
	}
	return z
}
func (c *Coach) file() string {
	h := sha256.Sum256([]byte(c.Name))
	return filepath.Join(c.dir, "v3-"+hex.EncodeToString(h[:10])+".json")
}
func (c *Coach) say(m string) { c.Message = m; c.Seq++ }
func (c *Coach) feed(f Frame) {
	if f.Name != c.Name || math.Abs(f.Length-c.Length) > 2 {
		*c = Coach{dir: c.dir, State: State{Frame: f, Demo: c.Demo, Seq: c.Seq}}
		if !c.Demo {
			c.profile(false)
			data, _ := os.ReadFile(c.file())
			var a Lap
			if json.Unmarshal(data, &a) == nil && len(a) > 10 && math.Abs(a[len(a)-1].D-f.Length) < 18 {
				if a[0].Sensors != (Sensors{}) {
					c.record = a
				}
			}
		}
	}
	if !c.seen || f.N != c.N || f.T < c.T-.5 {
		if c.seen && f.N == c.N+1 && !c.Invalid && c.D > c.Length-18 && len(c.cur) > 50 {
			c.finish()
			c.Last = c.Zones
			c.history = append(c.history, c.cur)
			if len(c.history) > 6 {
				c.history = c.history[1:]
			}
			if !c.Demo {
				var buf bytes.Buffer
				buf.WriteString("distance_m,time_s,speed_kmh,brake,throttle,x,z,steer,fuel_l,fl_c,fr_c,rl_c,rr_c,grip\n")
				for _, p := range c.cur {
					fmt.Fprintf(&buf, "%.2f,%.3f,%.2f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.2f,%.2f,%.2f,%.2f,%.3f\n", p.D, p.T, p.V, p.B, p.G, p.X, p.Z, p.Steer, p.Fuel, p.Core[0], p.Core[1], p.Core[2], p.Core[3], p.Grip)
				}
				label := strings.Map(func(r rune) rune {
					if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
						return r
					}
					return '_'
				}, c.Name)
				filename := fmt.Sprintf("%s_%s_lap%d.csv", time.Now().Format("20060102_150405"), label, c.N+1)
				if os.WriteFile(filepath.Join(c.dir, filename), buf.Bytes(), 0600) != nil {
					c.Saved = "CSV write failed"
				}
			}
			if len(c.record) == 0 || c.T < c.record[len(c.record)-1].T {
				c.record = c.cur
				if !c.Demo {
					data, _ := json.Marshal(c.record)
					fn := c.file()
					if os.WriteFile(fn+".tmp", data, 0600) != nil || os.Rename(fn+".tmp", fn) != nil {
						c.Saved = "Reference in memory only"
					} else {
						c.Saved = "Reference saved"
					}
				}
				c.say("New reference lap.")
			}
		}
		c.seen = true
		c.cur = nil
		c.Invalid = f.D > 18 || f.T > 2
		c.hints = map[int]bool{}
		c.selectReference(f)
		c.Zones = zones(c.ref)
		c.train()
		c.ideal()
		if len(c.ref) > 0 {
			c.Best = c.ref[len(c.ref)-1].T
		}
	} else if f.D < c.D-5 || f.D > c.D+35 || f.T > c.T+.6 {
		c.Invalid = true
	}
	c.Frame = f
	c.strategy()
	c.Status = "Recording"
	if f.Bad {
		c.Invalid = true
	}
	if c.Invalid {
		c.Status = "Waiting for a clean lap start"
		return
	}
	if len(c.cur) > 0 && f.D <= c.cur[len(c.cur)-1].D {
		return
	}
	c.cur = append(c.cur, f.Sample)
	if len(c.ref) == 0 {
		c.Status = "Learning reference"
		return
	}
	c.Delta = f.T - c.ref.at(f.D).T
	for i, z := range c.Zones {
		if z.Done {
			continue
		}
		c.cue(i, z)
		if f.D >= z.End {
			z = assess(z, c.cur, c.ref)
			refine(&z, c.cur)
			z.Review = review(c.cur, c.ref, z)
			if !compatible(c.cur.at(z.Mark), c.ref.at(z.Mark)) {
				z.Advice = "Tyres or grip differ. Leave margin and recalibrate."
				z.Model.Reason = "Conditions differ from reference"
			}
			c.Zones[i] = z
			if z.Loss >= .09 {
				c.say(fmt.Sprintf("Zone %d. Lost %.2f seconds. %s", i+1, z.Loss, z.Advice))
			}
		} else if !c.hints[i] && f.D >= z.Mark+10 && f.D < z.Mark+25 && f.V > c.ref.at(f.D).V+4 {
			c.hints[i] = true
			missed := true
			for j := len(c.cur) - 1; j >= 0 && c.cur[j].D >= z.Start; j-- {
				if c.cur[j].B >= .15 {
					missed = false
					break
				}
			}
			if missed {
				c.say(fmt.Sprintf("Zone %d. Past your brake marker.", i+1))
			}
		}
	}
}

var mu sync.Mutex
var c Coach

func demo() {
	for n := 0; ; n++ {
		t := 0.
		for d := 0.; d < 2400; d += 2 {
			angle := 2 * math.Pi * d / 2400
			radius := 382 + float64(n%4)*.55*math.Sin(angle*8)
			sensor := Sensors{X: radius * math.Cos(angle), Z: radius * math.Sin(angle), Fuel: 36 - 2.3*(float64(n%14)+d/2400), Total: n + 20, Grip: .99, Core: [4]float64{84, 87, 89, 90}, Compound: "Medium"}
			v, b, g := 190., 0., 1.
			for i, m := range []float64{340, 910, 1510, 2110} {
				if n > 0 {
					m += []float64{-8, 8, float64((n%3)-1) * 12, -4}[i] + float64(n%3)*2
					if n%4 == 3 && i == 0 {
						m -= 10
					}
				}
				x := d - m
				if x >= 0 && x < 240 {
					v = 90 + math.Abs(x-120)*100/120
					if x < 120 {
						b = .84 * math.Min(1, (120-x)/40)
						if x > 70+float64(n%3)*10 {
							sensor.Steer = .24
						}
						g = 0
					}
					if n > 0 && i != 2 {
						v -= 4
					}
				}
			}
			mu.Lock()
			c.feed(Frame{Sample{d, t, v, b, g, sensor}, "Demo circuit / GT", 2400, n, false})
			mu.Unlock()
			t += 7.2 / v
			if n >= 3 {
				time.Sleep(16 * time.Millisecond)
			}
		}
	}
}
func main() {
	dir, _ := os.UserConfigDir()
	c.dir = filepath.Join(dir, "ApexCoach")
	os.MkdirAll(c.dir, 0700)
	c.Status = "Waiting for Assetto Corsa"
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	url := "http://" + l.Addr().String()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.URL.Path == "/live" {
			mu.Lock()
			defer mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(c.State)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	c.Demo = len(os.Args) > 1 && os.Args[1] == "--demo"
	fmt.Println("Apex Coach", url, " Close this window to stop.")
	if c.Demo {
		go demo()
	} else {
		go live()
	}
	open(url)
	panic(http.Serve(l, nil))
}
