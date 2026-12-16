package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

const diagBytes = 4 * 1024 * 1024

var diagSlot = make(chan struct{}, 2)

type diagInterface struct {
	Name      string   `json:"name"`
	Up        bool     `json:"up"`
	Addresses []string `json:"addresses"`
}

func windowsNetwork(ctx context.Context) (any, string) {
	if runtime.GOOS != "windows" {
		return nil, "Windows専用診断はこのOSでは利用不可"
	}
	script := `$ErrorActionPreference='Stop'; $r=@(Get-NetRoute -DestinationPrefix '0.0.0.0/0' | Select-Object InterfaceAlias,NextHop,RouteMetric); $f=@(Get-NetFirewallProfile | Select-Object Name,Enabled,DefaultInboundAction); @{routes=$r;firewallProfiles=$f} | ConvertTo-Json -Depth 4 -Compress`
	out, e := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Output()
	if e != nil {
		return nil, e.Error()
	}
	var v any
	if e = json.Unmarshal(out, &v); e != nil {
		return nil, e.Error()
	}
	return v, ""
}
func (a *app) diagnostics(w http.ResponseWriter, r *http.Request) {
	op := r.URL.Query().Get("op")
	if op == "download" || op == "upload" {
		if (op == "download" && r.Method != "GET") || (op == "upload" && r.Method != "POST") {
			fail(w, 405, "method")
			return
		}
		select {
		case diagSlot <- struct{}{}:
			defer func() { <-diagSlot }()
		default:
			fail(w, 429, "診断実行中")
			return
		}
		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
		_ = rc.SetReadDeadline(time.Now().Add(30 * time.Second))
		if op == "download" {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", fmt.Sprint(diagBytes))
			b := make([]byte, 65536)
			for i := 0; i < diagBytes/len(b); i++ {
				if _, e := w.Write(b); e != nil {
					return
				}
			}
			return
		}
		if r.ContentLength > diagBytes {
			fail(w, 413, "測定上限4MiB")
			return
		}
		n, e := io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, diagBytes))
		if e != nil || n != diagBytes {
			fail(w, 400, "測定データ不完全")
			return
		}
		reply(w, 200, map[string]int64{"bytes": n})
		return
	}
	if r.Method != "GET" {
		fail(w, 405, "method")
		return
	}
	if op == "ping" {
		reply(w, 200, map[string]string{"scheme": requestScheme(r)})
		return
	}
	if op != "" {
		fail(w, 400, "unknown operation")
		return
	}
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "PC側で実行してください")
		return
	}
	select {
	case diagSlot <- struct{}{}:
		defer func() { <-diagSlot }()
	default:
		fail(w, 429, "診断実行中")
		return
	}
	interfaces := []diagInterface{}
	ifs, err := net.Interfaces()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	for _, i := range ifs {
		d := diagInterface{Name: i.Name, Up: i.Flags&net.FlagUp != 0, Addresses: []string{}}
		addrs, _ := i.Addrs()
		for _, x := range addrs {
			d.Addresses = append(d.Addresses, x.String())
		}
		interfaces = append(interfaces, d)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	win, winErr := windowsNetwork(ctx)
	tcp := "OK"
	c, e := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", a.port), 2*time.Second)
	if e != nil {
		tcp = e.Error()
	} else {
		c.Close()
	}
	urls := a.connectionURLs()
	reply(w, 200, map[string]any{"time": time.Now().UTC(), "os": runtime.GOOS, "interfaces": interfaces, "windows": win, "windowsError": winErr, "localTCP": tcp, "scheme": a.baseScheme(), "lanURLs": urls, "note": "Firewall profile is not proof of an inbound port rule; test from iPhone."})
}
