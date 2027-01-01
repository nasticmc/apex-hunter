package main

import (
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func open(url string) { exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start() }

var mapping = syscall.NewLazyDLL("kernel32.dll").NewProc("OpenFileMappingW")

type pageData []byte

func readPage(name string, size int) pageData {
	n, _ := syscall.UTF16PtrFromString("Local\\acpmf_" + name)
	h, _, _ := mapping.Call(4, 0, uintptr(unsafe.Pointer(n)))
	if h == 0 {
		return nil
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	addr, err := syscall.MapViewOfFile(syscall.Handle(h), 4, 0, 0, uintptr(size))
	if err != nil {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(addr)), size)
}
func (p pageData) close() {
	if p != nil {
		syscall.UnmapViewOfFile(uintptr(unsafe.Pointer(&p[0])))
	}
}
func (p pageData) i(k int) int     { return int(int32(binary.LittleEndian.Uint32(p[k:]))) }
func (p pageData) f(k int) float64 { return float64(math.Float32frombits(uint32(p.i(k)))) }
func (p pageData) str(k int) string {
	var a []uint16
	for j := 0; j < 33; j++ {
		u := binary.LittleEndian.Uint16(p[k+j*2:])
		if u == 0 {
			break
		}
		a = append(a, u)
	}
	return string(utf16.Decode(a))
}
func live() {
	for {
		connect()
		mu.Lock()
		c.Status = "Waiting for live driving"
		c.Vehicle = VehicleInfo{}
		c.vehicleData = vehicleTracker{}
		c.seen = false
		mu.Unlock()
		time.Sleep(time.Second)
	}
}
func connect() {
	s := readPage("static", 590)
	defer s.close()
	g := readPage("graphics", 284)
	defer g.close()
	// Newer game builds append wheel temperatures. Older mappings may
	// only expose brakes, or just the base dynamics channels.
	p := readPage("physics", 416)
	if p == nil {
		p = readPage("physics", 364)
	}
	if p == nil {
		p = readPage("physics", 308)
	}
	defer p.close()
	if s == nil || g == nil || p == nil {
		return
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	last := -1
	changed := time.Now()
	for range tick.C {
		id := g.i(0)
		if id == last {
			if time.Since(changed) > 2*time.Second {
				return
			}
			continue
		}
		last = id
		changed = time.Now()
		if g.i(4) != 2 {
			return
		}
		length := s.f(520)
		d := g.f(248) * length
		if !(length > 20 && length < 200000 && d >= 0 && d <= length) {
			return
		}
		name := strings.TrimSpace(s.str(134)+" "+s.str(524)) + " / " + s.str(68)
		f := Frame{Sample{d, float64(g.i(140)) / 1000, p.f(28), p.f(8), p.f(4), Sensors{X: g.f(252), Z: g.f(260), Fuel: p.f(12), Steer: p.f(24), Core: [4]float64{p.f(152), p.f(156), p.f(160), p.f(164)}, Total: g.i(172), Grip: g.f(280), Compound: g.str(176)}}, name, length, g.i(132), p.i(244) > 2 || g.i(160) != 0 || g.i(276) != 0 || g.f(264) > 0}
		readDynamics(&f.Sensors, p, s, g)
		chassis := readChassis(p)
		if g.i(0) != id || f.T < 0 {
			continue
		}
		mu.Lock()
		if !(c.seen && c.Name == name && ((f.N == c.N && c.D > length*.9 && d < 20 && f.T > 2) || (f.N == c.N+1 && d > length-20 && f.T < 1))) {
			c.vehicleData.packet = chassis
			c.feed(f)
		}
		mu.Unlock()
	}
}

func watchParent(pid uint32) {
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, pid)
	if err != nil {
		panic(err)
	}
	go func() {
		syscall.WaitForSingleObject(h, syscall.INFINITE)
		syscall.CloseHandle(h)
		os.Exit(0)
	}()
}

// Original AC shared memory. The first 308 bytes include localAngularVel[3].
// Gear 0 / 1 / 2 in AC means reverse / neutral / first.
func readDynamics(dst *Sensors, p, s, g pageData) {
	if len(g) >= 272 {
		dst.Flag = g.i(268)
	}
	dst.Gear = p.i(16) - 1
	dst.RPM = p.i(20)
	dst.MaxRPM = s.i(412)
	dst.LatG = p.f(44)
	dst.LongG = p.f(52)
	dst.Yaw = p.f(300)
	dst.Tank = s.f(416)
	dst.InPit = g.i(160) != 0 || g.i(276) != 0
	dst.RaceSession = g.i(8) == 2
	for i := range dst.Damage {
		dst.Damage[i] = p.f(224 + 4*i)
	}
	for i := range dst.Wear {
		dst.Wear[i] = p.f(120 + 4*i)
		dst.WheelSlip[i] = p.f(56 + 4*i)
		dst.WheelKmh[i] = math.Abs(p.f(104+4*i)) * s.f(436+4*i) * 3.6
	}
}
