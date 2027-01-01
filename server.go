package main

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed app.js
var appJS []byte
var password string

func dashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" && !(r.Method == "POST" && (r.URL.Path == "/import" || r.URL.Path == "/settings" || r.URL.Path == "/notes" || r.URL.Path == "/ghost" || r.URL.Path == "/csv" || r.URL.Path == "/catalog" || r.URL.Path == "/catalog/import")) {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Read only", 405)
		return
	}
	local := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || port != strconv.Itoa(local.Port) || !(local.IP.Equal(net.ParseIP(host)) || host == "localhost" && local.IP.IsLoopback()) {
		http.Error(w, "Use the dashboard IP address", 403)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	remote, _, _ := net.SplitHostPort(r.RemoteAddr)
	localOnly := net.ParseIP(remote).IsLoopback()
	if !localOnly && password != "" {
		user, pw, ok := r.BasicAuth()
		if !ok || user != "hunter" || subtle.ConstantTimeCompare([]byte(pw), []byte(password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Apex Hunter"`)
			http.Error(w, "Sign in required", 401)
			return
		}
	}
	if r.Method == "POST" && (!localOnly || r.Header.Get("Origin") != "http://"+r.Host || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
		http.Error(w, "Use the local dashboard on the gaming PC", 403)
		return
	}
	if r.Method == "POST" && (r.URL.Path == "/csv" || r.URL.Path == "/ghost") {
		if archive == nil {
			http.Error(w, "History unavailable", 503)
			return
		}
		if r.URL.Path == "/csv" {
			importCSV(w, r)
		} else {
			selectGhost(w, r)
		}
		return
	}
	if r.URL.Path == "/dash" || strings.HasPrefix(r.URL.Path, "/dash/") {
		dashPage(w, r)
		return
	}
	if catalogHTTP(w, r) || historyHTTP(w, r) {
		return
	}
	switch r.URL.Path {
	case "/app.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(appJS)
	case "/settings":
		configure(w, r)
	case "/reference":
		mu.Lock()
		a := c.ref
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(a)

	case "/live":
		mu.Lock()
		data, err := json.Marshal(struct {
			State
			Guide       Guide
			FlagLabel   string
			Age         int64
			NativeError bool
		}{c.State, c.guide(), flagLabel(c.Flag), packetAge(), nativeFailed.Load()})
		mu.Unlock()
		if err != nil {
			http.Error(w, "Telemetry unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	default:
		http.NotFound(w, r)
	}
}

func addresses(bind string, port int) []string {
	if bind != "0.0.0.0" {
		return []string{net.JoinHostPort(bind, strconv.Itoa(port))}
	}
	result := []string{"127.0.0.1:" + strconv.Itoa(port)}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ip, _, _ := net.ParseCIDR(a.String())
		if ip.To4() != nil && ip.IsPrivate() {
			result = append(result, net.JoinHostPort(ip.String(), strconv.Itoa(port)))
		}
	}
	return result
}

// A small local text snapshot works with AC's embedded Python without socket extensions.
type hudData struct {
	FlagLabel, StrategyHint, GearHint          string
	GearTarget                                 int
	Shift                                      bool
	ShiftProgress                              float64
	Grip                                       *float64
	Guide                                      Guide
	MaxRPM                                     int
	Range, Tyres                               string
	Status, Message, Address, Lap, Delta, Fuel string
	Spotter                                    bool
	Brake                                      BrakeCue
}

func hudSnapshot(s State, age int64, addr, problem string) hudData {
	h := hudData{Address: addr, Status: "STANDBY", Message: s.Status}
	if problem != "" {
		h.Status = "OFFLINE"
		h.Message = problem
		return h
	}
	if age < 0 || age >= 500 {
		h.Message = "Waiting for live telemetry"
		return h
	}
	h.FlagLabel = flagLabel(s.Flag)

	if s.Vehicle.GripValid {
		h.Grip = &s.Vehicle.GripPct
	}
	if !s.Invalid && !s.InPit && s.Race.Spotter == "" && (s.Flag == 0 || s.Flag == 7) {
		h.StrategyHint = s.Race.Hint
		h.GearTarget = s.Intel.Gear
		h.GearHint = s.Intel.GearHint
		h.Shift = s.Intel.Shift
		h.ShiftProgress = s.Intel.Progress
	}
	h.MaxRPM = s.MaxRPM
	h.Fuel = fmt.Sprintf("%.1f", s.Fuel)
	if s.Range > 0 {
		h.Range = fmt.Sprintf("%.1f", s.Range)
	}
	if s.Core != [4]float64{} {
		h.Tyres = fmt.Sprintf("%.0f / %.0f    %.0f / %.0f", s.Core[0], s.Core[1], s.Core[2], s.Core[3])
	}
	if s.Status == "Recording" || s.Status == "Learning reference" {
		h.Lap = strconv.Itoa(s.N + 1)
		h.Status = "LEARNING"
		if s.Status == "Recording" {
			h.Status = "LIVE"
			h.Delta = fmt.Sprintf("%+.2f", s.Delta)
			h.Brake = s.Brake
			h.Message = s.Message
			switch h.Message {
			case "Car left.", "Car right.", "Three wide. Hold your line.":
				h.Message = ""
			}
		}
	}
	if s.Race.Spotter != "" {
		h.Spotter = true
		h.Message = s.Race.Spotter
	}
	return h
}

func publishHUD(path, addr, problem string) {
	for {
		mu.Lock()
		h := hudSnapshot(c.State, packetAge(), addr, problem)
		if h.Status == "LIVE" {
			h.Guide = c.guide()
		}
		mu.Unlock()
		data, _ := json.Marshal(h)
		if os.WriteFile(path+".tmp", data, 0600) == nil {
			os.Rename(path+".tmp", path)
		}
		if problem != "" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
func main() {
	bind := flag.String("bind", "0.0.0.0", "IPv4 address for the dashboard")
	port := flag.Int("port", 8777, "dashboard TCP port")
	parent := flag.Uint("parent", 0, "Assetto Corsa process ID")
	review := flag.Bool("review", false, "open saved laps on this PC without the simulator")
	flag.BoolVar(&c.Demo, "demo", false, "synthetic telemetry")
	flag.Parse()
	password = os.Getenv("APEX_HUNTER_PASSWORD")
	if net.ParseIP(*bind).To4() == nil {
		panic("Expected an IPv4 bind address")
	}
	dir, _ := os.UserConfigDir()
	c.dir = filepath.Join(dir, "ApexCoach")
	if err := os.MkdirAll(c.dir, 0700); err != nil {
		panic(err)
	}
	if *review || len(os.Args) == 1 {
		if *parent != 0 || c.Demo {
			panic("Review cannot run with --demo or --parent")
		}
		reviewPort := 0
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "port" {
				reviewPort = *port
			}
		})
		if err := runReview(reviewPort); err != nil {
			panic(err)
		}
		return
	}
	c.Status = "Waiting for Assetto Corsa"
	path := filepath.Join(c.dir, fmt.Sprintf("hud-%d.txt", *parent))
	l, err := net.Listen("tcp4", net.JoinHostPort(*bind, strconv.Itoa(*port)))
	if err != nil {
		if *parent != 0 {
			publishHUD(path, "", fmt.Sprintf("Cannot open port %d. Close other Apex instances.", *port))
			return
		}
		panic(err)
	}
	initHistory(c.dir, c.Demo)
	initRadio()
	go secureDash(*bind)
	urls := addresses(*bind, l.Addr().(*net.TCPAddr).Port)
	for _, addr := range urls {
		fmt.Println("Apex Hunter http://" + addr)
	}
	if *parent != 0 {
		watchParent(uint32(*parent))
		startRaceBridge(c.dir, *parent)
		go publishHUD(path, urls[len(urls)-1], "")
	} else {
		fmt.Println("Close this window to stop.")
		open("http://" + urls[0])
	}
	if c.Demo {
		go demo()
	} else {
		go live()
	}
	server := http.Server{Handler: http.HandlerFunc(dashboard), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 30 * time.Second}
	panic(server.Serve(l))
}
