package main

import (
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type lsCandidate struct {
	Address string `json:"address"`
	Info    lsInfo `json:"info"`
}
type lsScanSet struct {
	mu    sync.Mutex
	peers map[string]lsCandidate
	self  string
}

func (s *lsScanSet) add(ip net.IP, v lsInfo) bool {
	if ip.To4() == nil || !(ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback()) || v.Port < 1 || v.Port > 65535 || v.Fingerprint == s.self || len(v.Alias) == 0 || len(v.Alias) > 256 || len(v.Fingerprint) == 0 || len(v.Fingerprint) > 128 || !strings.HasPrefix(v.Version, "2.") {
		return false
	}
	if v.Protocol != "http" && v.Protocol != "https" {
		return false
	}
	if v.Protocol == "https" {
		b, e := hex.DecodeString(v.Fingerprint)
		if e != nil || len(b) != 32 {
			return false
		}
	}
	addr := net.JoinHostPort(ip.String(), fmt.Sprint(v.Port))
	key := addr + "/" + v.Fingerprint
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.peers) >= 256 {
		return false
	}
	s.peers[key] = lsCandidate{addr, v}
	return true
}
func lsScanHandler(s *lsScanSet, self lsInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/localsend/v2/register" {
			http.NotFound(w, r)
			return
		}
		h, _, _ := net.SplitHostPort(r.RemoteAddr)
		var v lsInfo
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&v) != nil || !s.add(net.ParseIP(h), v) {
			http.Error(w, "invalid peer", 400)
			return
		}
		lsJSON(w, self)
	}
}
func lsScan(duration time.Duration) ([]lsCandidate, error) {
	if duration < time.Second || duration > 30*time.Second {
		return nil, fmt.Errorf("scan duration must be 1–30 seconds")
	}
	cert, fp, e := lsCertificate()
	if e != nil {
		return nil, e
	}
	ln, e := net.Listen("tcp4", ":0")
	if e != nil {
		return nil, e
	}
	defer ln.Close()
	self := lsInfo{Alias: "File Bridge discovery", Version: "2.2", DeviceModel: "File Bridge", DeviceType: "desktop", Fingerprint: fp, Port: ln.Addr().(*net.TCPAddr).Port, Protocol: "https", Announce: true}
	s := &lsScanSet{peers: make(map[string]lsCandidate), self: fp}
	srv := &http.Server{Handler: lsScanHandler(s, self), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, MaxHeaderBytes: 8192}
	defer srv.Close()
	go srv.Serve(tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}))
	group := &net.UDPAddr{IP: net.ParseIP("224.0.0.167"), Port: 53317}
	c, e := net.ListenMulticastUDP("udp4", nil, group)
	if e != nil {
		return nil, e
	}
	defer c.Close()
	deadline := time.Now().Add(duration)
	c.SetReadDeadline(deadline)
	out, e := net.DialUDP("udp4", nil, group)
	if e != nil {
		return nil, e
	}
	defer out.Close()
	b, _ := json.Marshal(self)
	if _, e = out.Write(b); e != nil {
		return nil, e
	}
	buf := make([]byte, 8193)
	for {
		n, a, e := c.ReadFromUDP(buf)
		if e != nil {
			if ne, ok := e.(net.Error); ok && ne.Timeout() {
				break
			}
			return nil, e
		}
		var v lsInfo
		if n <= 8192 && json.Unmarshal(buf[:n], &v) == nil {
			s.add(a.IP, v)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]lsCandidate, 0, len(s.peers))
	for _, p := range s.peers {
		result = append(result, p)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Address+result[i].Info.Fingerprint < result[j].Address+result[j].Info.Fingerprint
	})
	return result, nil
}
