package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var version = "dev"

type Radio struct {
	Mode, Detail string
	Native       bool
	Zone         int
	Names        map[string]string
}

var radio = Radio{Mode: "Adaptive", Detail: "Normal", Zone: 1, Names: map[string]string{}}
var nativeFailed atomic.Bool
var speechQueue = make(chan string, 4)

func speakNative(m string) {
	select {
	case speechQueue <- m:
	default:
	}
}
func radioFile() string { return filepath.Join(c.dir, "radio.json") }
func initRadio() {
	radio.Native = runtime.GOOS == "windows"
	var r Radio
	if b, e := os.ReadFile(radioFile()); e == nil && json.Unmarshal(b, &r) == nil && r.Names != nil {
		radio = r
	}
	if runtime.GOOS == "windows" {
		go nativeSpeaker()
		if radio.Native {
			speakNative("Apex Hunter. Radio check.")
		}
	}
}
func markerKey(name string, d float64) string {
	return name + "|" + strconv.Itoa(int(math.Round(d/10)))
}
func zoneName(name string, d float64) string {
	for _, off := range []float64{0, -10, 10, -20, 20} {
		if n := radio.Names[markerKey(name, d+off)]; n != "" {
			return n
		}
	}
	return ""
}
func configure(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "POST" {
		var v struct {
			Mode, Detail, Label, Car string
			Native                   bool
			Zone                     int
			Mark                     float64
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&v) != nil || v.Zone < 1 || v.Zone > 500 || len(v.Label) > 64 || strings.ContainsAny(v.Label, "\r\n") || !strings.Contains("|Adaptive|Hotlap|Consistency|Braking|Corner|Endurance|Race|", "|"+v.Mode+"|") || !strings.Contains("|Normal|Quiet|Detailed|", "|"+v.Detail+"|") || strings.Contains(v.Mode+v.Detail, "|") {
			http.Error(w, "Check settings", 400)
			return
		}
		next := Radio{Mode: v.Mode, Detail: v.Detail, Native: v.Native && runtime.GOOS == "windows", Zone: v.Zone, Names: map[string]string{}}
		for k, s := range radio.Names {
			next.Names[k] = s
		}
		if v.Mark > 0 && v.Car == c.Name {
			for _, off := range []float64{0, -10, 10, -20, 20} {
				delete(next.Names, markerKey(c.Name, v.Mark+off))
			}
			if v.Label != "" {
				next.Names[markerKey(c.Name, v.Mark)] = v.Label
			}
		}
		b, _ := json.Marshal(next)
		if !c.Demo && (os.WriteFile(radioFile()+".tmp", b, 0600) != nil || os.Rename(radioFile()+".tmp", radioFile()) != nil) {
			http.Error(w, "Could not save settings", 500)
			return
		}
		radio = next
		if radio.Native {
			speakNative("Apex Hunter. Radio check.")
		} else if runtime.GOOS == "windows" {
			speakNative("")
		}
	}
	names := []string{}
	for _, z := range c.Zones {
		names = append(names, zoneName(c.Name, z.Mark))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"Mode": radio.Mode, "Detail": radio.Detail, "Native": radio.Native, "Windows": runtime.GOOS == "windows", "Zone": radio.Zone, "Names": names, "Auth": password != "", "Version": version})
}
func (c *Coach) alert(msg string) {
	c.Message = msg
	c.Seq++
	if radio.Native {
		speakNative(msg)
	}
}
func (c *Coach) say(msg string) {
	if c.Flag != 0 && c.Flag != 7 && strings.HasPrefix(msg, "Zone ") {
		return
	}
	if c.Race.Spotter != "" {
		return
	}
	if radio.Detail == "Quiet" && !strings.Contains(msg, "Past your brake") && !strings.Contains(msg, "reference lap") {
		return
	}
	if math.Abs(c.LatG) > 1.1 && !strings.Contains(msg, "Past your brake") {
		return
	}
	for i, z := range c.Zones {
		prefix := fmt.Sprintf("Zone %d.", i+1)
		if strings.HasPrefix(msg, prefix) {
			if radio.Mode == "Corner" && radio.Zone != i+1 {
				return
			}
			if n := zoneName(c.Name, z.Mark); n != "" {
				msg = n + "." + strings.TrimPrefix(msg, prefix)
			}
			break
		}
	}
	c.alert(msg)
}
func (c *Coach) lapReport() {
	if len(c.Times) < 2 {
		return
	}
	t := c.Times
	gain := t[len(t)-2] - t[len(t)-1]
	c.Summary = fmt.Sprintf("Last lap %.2f seconds. %.2f seconds %s.", t[len(t)-1], math.Abs(gain), map[bool]string{true: "faster", false: "slower"}[gain >= 0])
	if math.Abs(gain) < .1 {
		c.Summary = "Two laps within a tenth. Keep that rhythm."
	}
	if radio.Detail == "Detailed" {
		c.say(c.Summary + " " + c.Training.Plans[radio.Mode])
	}
}
func (c *Coach) feedback(i int, z Zone) {
	if radio.Mode == "Race" && math.Max(z.Loss, z.Fast.Gain) < .4 {
		return
	}
	if radio.Mode != "Endurance" && radio.Mode != "Race" && radio.Detail != "Quiet" {
		if report, ok := c.cornerReport(z); ok {
			if cue := report.voiceCue(); cue != "" {
				c.say(fmt.Sprintf("Zone %d. %s", i+1, cue))
				return
			}
		}
	}
	if z.Fast.Gain >= .09 && radio.Mode != "Endurance" {
		c.say(fmt.Sprintf("Zone %d. Lost %.2f seconds. Best stop %.0f metres, peak %.0f percent.", i+1, z.Fast.Gain, z.Fast.Mark, 100*z.Fast.Peak))
		return
	}
	advice := z.Advice
	if radio.Mode == "Endurance" && c.Race.FuelTip != "" {
		advice = c.Race.FuelTip
	}
	if (radio.Mode == "Corner" || radio.Mode == "Adaptive") && z.Dynamics.Advice != "" && z.Model.Reason == "" {
		advice = z.Dynamics.Advice
	}
	c.say(fmt.Sprintf("Zone %d. Lost %.2f seconds. %s", i+1, z.Loss, advice))
}

var lastPacket atomic.Int64

func packetAge() int64 {
	if t := lastPacket.Load(); t > 0 {
		return time.Now().UnixMilli() - t
	}
	return -1
}
