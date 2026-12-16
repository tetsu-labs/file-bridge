package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var thumbDiskMu sync.Mutex

const thumbBudget int64 = 512 << 20
const thumbMaxEntries = 20000

func (a *app) thumbPath(p string, st os.FileInfo, edge int) string {
	if a.cfg == "" {
		return ""
	}
	// Never store inside a shared media directory by design.
	key := sha256.Sum256([]byte(fmt.Sprintf("rc16-v1\x00%s\x00%d\x00%d\x00%d", p, st.Size(), st.ModTime().UnixNano(), edge)))
	return filepath.Join(filepath.Dir(a.cfg), "media-cache-v1", fmt.Sprintf("%x.jpg", key))
}
func cachedThumb(p string) []byte {
	if p == "" {
		return nil
	}
	thumbDiskMu.Lock()
	defer thumbDiskMu.Unlock()
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 2<<20 || time.Since(st.ModTime()) > 7*24*time.Hour {
		return nil
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return nil
	}
	if _, e = jpeg.DecodeConfig(bytes.NewReader(b)); e != nil {
		return nil
	}
	return b
}
func storeThumb(p string, b []byte) {
	if p == "" || len(b) > 2<<20 {
		return
	}
	thumbDiskMu.Lock()
	defer thumbDiskMu.Unlock()
	dir := filepath.Dir(p)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return
	}
	type item struct {
		p string
		s int64
		t time.Time
	}
	var items []item
	var total int64
	for _, v := range entries {
		if !strings.HasSuffix(v.Name(), ".jpg") {
			continue
		}
		s, e := v.Info()
		if e != nil || !s.Mode().IsRegular() {
			continue
		}
		f := filepath.Join(dir, v.Name())
		if time.Since(s.ModTime()) > 7*24*time.Hour && os.Remove(f) == nil {
			continue
		}
		items = append(items, item{f, s.Size(), s.ModTime()})
		total += s.Size()
	}
	sort.Slice(items, func(i, j int) bool { return items[i].t.Before(items[j].t) })
	count := len(items)
	for _, v := range items {
		if total+int64(len(b)) <= thumbBudget && count < thumbMaxEntries {
			break
		}
		if os.Remove(v.p) == nil {
			total -= v.s
			count--
		}
	}
	if total+int64(len(b)) > thumbBudget || count >= thumbMaxEntries {
		return
	}
	f, e := os.CreateTemp(dir, ".thumb-")
	if e != nil {
		return
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e == nil && ce == nil {
		_ = os.Rename(f.Name(), p)
	}
}
func videoThumb(ctx context.Context, f *os.File, edge int) ([]byte, error) {
	p, e := engine("ffmpeg")
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "-nostdin", "-v", "error", "-threads", "1", "-protocol_whitelist", "pipe", "-format_whitelist", "mov,matroska,webm", "-i", "pipe:0", "-map", "0:v:0", "-an", "-sn", "-frames:v", "1", "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease", edge, edge), "-threads", "1", "-f", "image2pipe", "-vcodec", "mjpeg", "pipe:1")
	c.Stdin = io.LimitReader(f, 128<<20)
	c.Stderr = io.Discard
	b, e := c.Output()
	if e != nil {
		return nil, e
	}
	if len(b) > 2<<20 {
		return nil, fmt.Errorf("thumbnail too large")
	}
	if _, e = jpeg.DecodeConfig(bytes.NewReader(b)); e != nil {
		return nil, e
	}
	return b, nil
}
