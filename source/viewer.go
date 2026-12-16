package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var pdfViewSlots = make(chan struct{}, 1)

const textViewLimit = 1 << 20

func viewerKind(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".log", ".md", ".csv", ".json", ".xml", ".yaml", ".yml", ".ini", ".conf", ".cfg", ".go", ".py", ".js", ".html", ".css", ".sql", ".sh", ".ps1":
		return "text"
	case ".pdf":
		return "pdf"
	case ".mp3", ".wav", ".ogg", ".flac", ".m4a", ".aac":
		return "audio"
	}
	k, _ := mediaKind(name)
	return k
}
func audioMIME(name string, b []byte) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp3":
		if bytes.HasPrefix(b, []byte("ID3")) || len(b) >= 2 && b[0] == 255 && b[1]&0xe0 == 0xe0 {
			return "audio/mpeg"
		}
	case ".wav":
		if len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WAVE" {
			return "audio/wav"
		}
	case ".ogg":
		if bytes.HasPrefix(b, []byte("OggS")) {
			return "audio/ogg"
		}
	case ".flac":
		if bytes.HasPrefix(b, []byte("fLaC")) {
			return "audio/flac"
		}
	case ".m4a":
		if len(b) >= 12 && string(b[4:8]) == "ftyp" {
			return "audio/mp4"
		}
	case ".aac":
		if len(b) >= 2 && b[0] == 255 && b[1]&0xf6 == 0xf0 {
			return "audio/aac"
		}
	}
	return ""
}
func (a *app) viewerAPI(w http.ResponseWriter, r *http.Request) {
	a.viewerWithDrives(w, r, storageDrivesForPreview(r))
}
func (a *app) viewerWithDrives(w http.ResponseWriter, r *http.Request, drives []storageDrive) {
	if r.Method != "GET" {
		fail(w, 405, "操作不可")
		return
	}
	q := r.URL.Query()
	if r.URL.Query().Get("drive") != "" && !ipOf(r).IsLoopback() {
		fail(w, 403, "PC only")
		return
	}
	a.fsMu.Lock()
	p, e := a.previewPath(r, drives)
	if e != nil {
		a.fsMu.Unlock()
		fail(w, 404, "対象なし")
		return
	}
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		a.fsMu.Unlock()
		fail(w, 400, "通常ファイルのみ")
		return
	}
	f, e := os.Open(p)
	a.fsMu.Unlock()
	if e != nil {
		fail(w, 404, "読込失敗")
		return
	}
	defer f.Close()
	actual, e := f.Stat()
	if e != nil || !os.SameFile(st, actual) {
		fail(w, 409, "ファイル変更")
		return
	}
	kind := viewerKind(st.Name())
	if q.Get("op") == "info" {
		reply(w, 200, map[string]any{"name": st.Name(), "size": st.Size(), "modified": st.ModTime(), "kind": kind, "extension": filepath.Ext(st.Name())})
		return
	}
	switch kind {
	case "text":
		b, e := io.ReadAll(io.LimitReader(f, textViewLimit+1))
		if e != nil {
			fail(w, 500, "読込失敗")
			return
		}
		truncated := len(b) > textViewLimit
		if truncated {
			b = b[:textViewLimit]
			for i := 0; i < 3 && !utf8.Valid(b) && len(b) > 0; i++ {
				b = b[:len(b)-1]
			}
		}
		if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
			fail(w, 415, "UTF-8テキストのみ対応")
			return
		}
		reply(w, 200, map[string]any{"text": string(b), "truncated": truncated})
		return
	case "audio":
		b := make([]byte, 512)
		n, _ := f.Read(b)
		mime := audioMIME(st.Name(), b[:n])
		if mime == "" {
			fail(w, 415, "音声形式不一致")
			return
		}
		if _, e = f.Seek(0, 0); e != nil {
			fail(w, 500, "読込失敗")
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Content-Disposition", "inline")
		http.ServeContent(w, r, st.Name(), st.ModTime(), f)
		return
	case "pdf":
		page, e := strconv.Atoi(q.Get("page"))
		if e != nil || page < 1 || page > 10000 || st.Size() > 64<<20 {
			fail(w, 400, "PDFは64 MiB・10000ページ以内")
			return
		}
		b := make([]byte, 5)
		if _, e = io.ReadFull(f, b); e != nil || string(b) != "%PDF-" {
			fail(w, 415, "PDF形式不一致")
			return
		}
		f.Seek(0, 0)
		engine, e := exec.LookPath("pdftoppm")
		if e != nil {
			fail(w, 503, "Poppler (pdftoppm) が必要です")
			return
		}
		select {
		case pdfViewSlots <- struct{}{}:
			defer func() { <-pdfViewSlots }()
		default:
			fail(w, 429, "PDF処理中")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		n := strconv.Itoa(page)
		cmd := exec.CommandContext(ctx, engine, "-f", n, "-l", n, "-singlefile", "-scale-to", "1600", "-png", "-")
		cmd.Stdin = io.LimitReader(f, 64<<20)
		var out bytes.Buffer
		cmd.Stdout = &limitedViewerWriter{w: &out, left: 16 << 20}
		if e = cmd.Run(); e != nil || !bytes.HasPrefix(out.Bytes(), []byte("\x89PNG\r\n\x1a\n")) {
			fail(w, 415, "PDFページを表示できません（範囲外・暗号化・破損など）")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(out.Bytes())
		return
	default:
		fail(w, 415, "非対応形式")
	}
}

type limitedViewerWriter struct {
	w    io.Writer
	left int
}

func (l *limitedViewerWriter) Write(p []byte) (int, error) {
	if len(p) > l.left {
		return 0, io.ErrShortWrite
	}
	n, e := l.w.Write(p)
	l.left -= n
	return n, e
}
