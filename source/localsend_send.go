package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Explicit local CLI only: no remotely callable API and no automatic destinations.
func lsSend(target, pin string, paths []string) error {
	return lsSendMode(target, pin, paths, true, "")
}
func lsSendMode(target, pin string, paths []string, plain bool, fingerprint string) error {
	protocol := "https"
	var cfg *tls.Config
	if plain {
		protocol = "http"
		if fingerprint != "" {
			return fmt.Errorf("fingerprint not valid in HTTP mode")
		}
	} else {
		var err error
		cfg, err = lsPinnedTLS(fingerprint)
		if err != nil {
			return err
		}
	}
	host, port, err := net.SplitHostPort(target)
	ip := net.ParseIP(host)
	p, pe := strconv.Atoi(port)
	if err != nil || pe != nil || p < 1 || p > 65535 || ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		return fmt.Errorf("use a private IP:port")
	}
	if len(paths) == 0 || len(paths) > 100 {
		return fmt.Errorf("select 1–100 files")
	}
	if pin != "" {
		for _, c := range pin {
			if c < '0' || c > '9' {
				return fmt.Errorf("invalid PIN")
			}
		}
		if len(pin) > 16 {
			return fmt.Errorf("invalid PIN")
		}
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, ResponseHeaderTimeout: 2 * time.Minute}, Timeout: 30 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	base := protocol + "://" + net.JoinHostPort(host, port) + "/api/localsend/v2/"
	type item struct {
		ID   string `json:"id"`
		Name string `json:"fileName"`
		Size int64  `json:"size"`
		Type string `json:"fileType"`
		SHA  string `json:"sha256"`
	}
	files := map[string]item{}
	handles := map[string]*os.File{}
	names := map[string]bool{}
	var total int64
	defer func() {
		for _, f := range handles {
			f.Close()
		}
	}()
	for _, path := range paths {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		id := lsRandom()
		handles[id] = f
		st, e := f.Stat()
		name := filepath.Base(path)
		if e != nil || !st.Mode().IsRegular() || !lsName(name) || names[strings.ToLower(name)] {
			return fmt.Errorf("invalid or duplicate file: %s", name)
		}
		if st.Size() > 10<<30 || total > 10<<30-st.Size() {
			return fmt.Errorf("10 GiB total limit")
		}
		total += st.Size()
		names[strings.ToLower(name)] = true
		h := sha256.New()
		n, e := io.Copy(h, f)
		if e != nil || n != st.Size() {
			return fmt.Errorf("file changed or unreadable: %s", name)
		}
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
		typ := mime.TypeByExtension(filepath.Ext(name))
		if typ == "" {
			typ = "application/octet-stream"
		}
		files[id] = item{id, name, st.Size(), typ, hex.EncodeToString(h.Sum(nil))}
	}
	info := lsInfo{Alias: "File Bridge", Version: "2.2", DeviceModel: "File Bridge", DeviceType: "desktop", Fingerprint: lsRandom(), Port: 53317, Protocol: protocol}
	data, _ := json.Marshal(map[string]any{"info": info, "files": files})
	q := url.Values{}
	if pin != "" {
		q.Set("pin", pin)
	}
	resp, e := client.Post(base+"prepare-upload?"+q.Encode(), "application/json", bytes.NewReader(data))
	if e != nil {
		return fmt.Errorf("prepare connection failed: %w", e)
	}
	var accepted struct {
		Session string            `json:"sessionId"`
		Files   map[string]string `json:"files"`
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return fmt.Errorf("prepare rejected: HTTP %d", resp.StatusCode)
	}
	e = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&accepted)
	resp.Body.Close()
	if e != nil || accepted.Session == "" {
		return fmt.Errorf("invalid session response")
	}
	completed := false
	defer func() {
		if !completed {
			r, e := client.Post(base+"cancel?"+url.Values{"sessionId": {accepted.Session}}.Encode(), "application/json", nil)
			if e == nil {
				r.Body.Close()
			}
		}
	}()
	if len(accepted.Files) == 0 {
		return fmt.Errorf("no accepted files")
	}
	for id, token := range accepted.Files {
		if _, ok := files[id]; !ok || token == "" {
			return fmt.Errorf("invalid accepted file")
		}
	}
	for id, token := range accepted.Files {
		f := handles[id]
		meta := files[id]
		st, e := f.Stat()
		if e != nil || st.Size() != meta.Size {
			return fmt.Errorf("file changed: %s", meta.Name)
		}
		query := url.Values{"sessionId": {accepted.Session}, "fileId": {id}, "token": {token}}
		h := sha256.New()
		var body io.Reader = io.TeeReader(io.NewSectionReader(f, 0, meta.Size), h)
		if meta.Size == 0 {
			body = http.NoBody
		}
		req, e := http.NewRequest("POST", base+"upload?"+query.Encode(), body)
		if e != nil {
			return e
		}
		req.ContentLength = meta.Size
		req.Header.Set("Content-Type", "application/octet-stream")
		r, e := client.Do(req)
		if e != nil {
			return fmt.Errorf("upload connection failed: %s", meta.Name)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			return fmt.Errorf("upload rejected: HTTP %d (%s)", r.StatusCode, meta.Name)
		}
		if hex.EncodeToString(h.Sum(nil)) != meta.SHA {
			return fmt.Errorf("source changed during upload: %s", meta.Name)
		}
		fmt.Printf("Sent: %s (%d bytes)\n", meta.Name, meta.Size)
	}
	completed = true
	fmt.Printf("Accepted and sent %d/%d files\n", len(accepted.Files), len(files))
	return nil
}
