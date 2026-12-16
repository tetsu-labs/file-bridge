package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Independent implementation of LocalSend v2 upload protocol. Explicit opt-in,
// PIN authorization and isolated inbox; never exposes File Bridge file APIs.
type lsInfo struct {
	Alias       string `json:"alias"`
	Version     string `json:"version"`
	DeviceModel string `json:"deviceModel"`
	DeviceType  string `json:"deviceType"`
	Fingerprint string `json:"fingerprint"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Download    bool   `json:"download"`
	Announce    bool   `json:"announce"`
}
type lsFile struct {
	ID         string `json:"id"`
	Name       string `json:"fileName"`
	Size       int64  `json:"size"`
	SHA        string `json:"sha256"`
	token      string
	busy, done bool
}
type lsReceiver struct {
	mu                     sync.Mutex
	root, pin, session, ip string
	info                   lsInfo
	expiry                 time.Time
	failures               int
	files                  map[string]*lsFile
	slots                  chan struct{}
}

func lsRandom() string {
	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func lsName(s string) bool {
	if s == "" || len(s) > 180 || strings.ContainsAny(s, "/\\:<>\"|?*\x00") || strings.TrimSpace(s) != s || strings.HasSuffix(s, ".") {
		return false
	}
	for _, c := range s {
		if c < 32 {
			return false
		}
	}
	stem := strings.ToUpper(strings.Split(s, ".")[0])
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return s != "." && s != ".."
}
func lsIP(r *http.Request) string { h, _, _ := net.SplitHostPort(r.RemoteAddr); return h }
func lsJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func (a *lsReceiver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ip := net.ParseIP(lsIP(r))
	if ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		http.Error(w, "LAN only", 403)
		return
	}
	if r.URL.Path == "/api/localsend/v2/info" && r.Method == "GET" {
		lsJSON(w, a.info)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	switch r.URL.Path {
	case "/api/localsend/v2/register":
		var peer lsInfo
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&peer) != nil {
			http.Error(w, "metadata", 400)
			return
		}
		lsJSON(w, a.info)
	case "/api/localsend/v2/prepare-upload":
		a.prepare(w, r)
	case "/api/localsend/v2/upload":
		a.upload(w, r)
	case "/api/localsend/v2/cancel":
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.session == "" || a.ip != lsIP(r) || a.session != r.URL.Query().Get("sessionId") {
			http.Error(w, "session", 403)
			return
		}
		a.session = ""
		a.files = nil
	default:
		http.NotFound(w, r)
	}
}
func (a *lsReceiver) prepare(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failures >= 10 {
		http.Error(w, "restart receiver", 429)
		return
	}
	if subtle.ConstantTimeCompare([]byte(a.pin), []byte(r.URL.Query().Get("pin"))) != 1 {
		a.failures++
		http.Error(w, "PIN required", 401)
		return
	}
	if a.session != "" && time.Now().Before(a.expiry) {
		http.Error(w, "busy", 409)
		return
	}
	var in struct {
		Info  lsInfo             `json:"info"`
		Files map[string]*lsFile `json:"files"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil || len(in.Files) == 0 || len(in.Files) > 100 {
		http.Error(w, "manifest", 400)
		return
	}
	var total int64
	names := map[string]bool{}
	tokens := map[string]string{}
	for id, f := range in.Files {
		if f == nil || id == "" || id != f.ID || !lsName(f.Name) || f.Size < 0 || f.Size > 10<<30 || names[strings.ToLower(f.Name)] {
			http.Error(w, "invalid file", 400)
			return
		}
		total += f.Size
		if total > 10<<30 {
			http.Error(w, "size limit", 400)
			return
		}
		if f.SHA != "" {
			b, e := hex.DecodeString(f.SHA)
			if e != nil || len(b) != 32 {
				http.Error(w, "checksum", 400)
				return
			}
		}
		names[strings.ToLower(f.Name)] = true
		f.token = lsRandom()
		tokens[id] = f.token
	}
	a.session = lsRandom()
	a.ip = lsIP(r)
	a.expiry = time.Now().Add(30 * time.Minute)
	a.files = in.Files
	lsJSON(w, map[string]any{"sessionId": a.session, "files": tokens})
}
func (a *lsReceiver) upload(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.mu.Lock()
	f := a.files[q.Get("fileId")]
	if a.session == "" || a.session != q.Get("sessionId") || a.ip != lsIP(r) || time.Now().After(a.expiry) || f == nil || f.token != q.Get("token") {
		a.mu.Unlock()
		http.Error(w, "token", 403)
		return
	}
	if f.busy || f.done {
		a.mu.Unlock()
		http.Error(w, "busy", 409)
		return
	}
	select {
	case a.slots <- struct{}{}:
	default:
		a.mu.Unlock()
		http.Error(w, "busy", 409)
		return
	}
	f.busy = true
	a.mu.Unlock()
	defer func() { <-a.slots; a.mu.Lock(); f.busy = false; a.mu.Unlock() }()
	tmp, e := os.CreateTemp(a.root, ".ls-part-*")
	if e != nil {
		http.Error(w, "storage", 500)
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r.Body, f.Size+1))
	if e != nil || n != f.Size || (f.SHA != "" && !strings.EqualFold(f.SHA, hex.EncodeToString(h.Sum(nil)))) {
		http.Error(w, "size or checksum", 422)
		return
	}
	if tmp.Sync() != nil || tmp.Close() != nil {
		http.Error(w, "storage", 500)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session != q.Get("sessionId") || time.Now().After(a.expiry) {
		http.Error(w, "cancelled", 403)
		return
	}
	if publishFile(tmp.Name(), filepath.Join(a.root, f.Name)) != nil {
		http.Error(w, "destination exists or storage error", 500)
		return
	}
	f.done = true
	all := true
	for _, x := range a.files {
		all = all && x.done
	}
	if all {
		a.session = ""
		a.files = nil
	}
	w.WriteHeader(200)
}
func startLS(root string, port int, plain bool) (*http.Server, error) {
	n, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		return nil, e
	}
	pin := fmt.Sprintf("%06d", n.Int64())
	ln, e := net.Listen("tcp4", fmt.Sprintf(":%d", port))
	if e != nil {
		return nil, e
	}
	a := &lsReceiver{root: root, pin: pin, slots: make(chan struct{}, 2), info: lsInfo{Alias: "File Bridge", Version: "2.2", DeviceModel: "File Bridge", DeviceType: "desktop", Fingerprint: lsRandom(), Port: ln.Addr().(*net.TCPAddr).Port, Protocol: "http"}}
	s := &http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Minute, WriteTimeout: 30 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	if !plain {
		cert, fingerprint, err := lsCertificate()
		if err != nil {
			ln.Close()
			return nil, err
		}
		a.info.Protocol = "https"
		a.info.Fingerprint = fingerprint
		s.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
		ln = tls.NewListener(ln, s.TLSConfig)
	}
	fmt.Printf("LocalSend %s inbox: %s; PIN: %s; port: %d\nFingerprint: %s\n", a.info.Protocol, root, pin, a.info.Port, a.info.Fingerprint)
	go func() {
		if err := s.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Println("LocalSend server:", err)
		}
	}()
	if c, err := lsDiscovery(a.info); err == nil {
		s.RegisterOnShutdown(func() { c.Close() })
	} else {
		fmt.Println("LocalSend multicast unavailable:", err)
	}
	return s, nil
}

// Default-interface IPv4 multicast; HTTP register remains available on failure.
func lsDiscovery(info lsInfo) (*net.UDPConn, error) {
	group := &net.UDPAddr{IP: net.ParseIP("224.0.0.167"), Port: 53317}
	c, e := net.ListenMulticastUDP("udp4", nil, group)
	if e != nil {
		return nil, e
	}
	send := func(announce bool) {
		v := info
		v.Announce = announce
		b, _ := json.Marshal(v)
		out, err := net.DialUDP("udp4", nil, group)
		if err == nil {
			out.Write(b)
			out.Close()
		}
	}
	go func() {
		buf := make([]byte, 8192)
		for {
			n, _, err := c.ReadFromUDP(buf)
			if err != nil {
				return
			}
			var peer lsInfo
			if json.Unmarshal(buf[:n], &peer) == nil && peer.Announce && peer.Fingerprint != "" && peer.Fingerprint != info.Fingerprint {
				send(false)
			}
		}
	}()
	send(true)
	return c, nil
}
