package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func dashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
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
	switch r.URL.Path {
	case "/live":
		mu.Lock()
		data, err := json.Marshal(c.State)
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
func publishHUD(path, addr, problem string) {
	for {
		mu.Lock()
		status, msg := c.Status, c.Message
		if status == "Recording" {
			status = fmt.Sprintf("Lap %d    %+.2f s    %.1f L", c.N+1, c.Delta, c.Fuel)
		} else {
			msg = ""
		}
		mu.Unlock()
		if problem != "" {
			status = "Dashboard unavailable"
			msg = problem
		}
		data := []byte(status + "\n" + msg + "\n" + addr)
		if os.WriteFile(path+".tmp", data, 0600) == nil {
			os.Rename(path+".tmp", path)
		}
		if problem != "" {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}
func main() {
	bind := flag.String("bind", "0.0.0.0", "IPv4 address for the read-only dashboard")
	port := flag.Int("port", 8777, "dashboard TCP port")
	parent := flag.Uint("parent", 0, "Assetto Corsa process ID")
	flag.BoolVar(&c.Demo, "demo", false, "synthetic telemetry")
	flag.Parse()
	if net.ParseIP(*bind).To4() == nil {
		panic("Expected an IPv4 bind address")
	}
	dir, _ := os.UserConfigDir()
	c.dir = filepath.Join(dir, "ApexCoach")
	if err := os.MkdirAll(c.dir, 0700); err != nil {
		panic(err)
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
	urls := addresses(*bind, l.Addr().(*net.TCPAddr).Port)
	for _, addr := range urls {
		fmt.Println("Apex Coach http://" + addr)
	}
	if *parent != 0 {
		watchParent(uint32(*parent))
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
	server := http.Server{Handler: http.HandlerFunc(dashboard), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	panic(server.Serve(l))
}
