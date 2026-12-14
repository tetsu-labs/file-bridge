package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Limit simultaneous decoding and memory use, even with multiple clients.
var thumbSlots = make(chan struct{}, 2)

const maxThumbBytes = 64 << 20
const maxPixels = 50_000_000
const thumbEdge = 256

func mediaKind(name string) (kind, mime string) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image", "image/jpeg"
	case ".png":
		return "image", "image/png"
	case ".gif":
		return "image", "image/gif"
	case ".webp":
		return "image", "image/webp"
	case ".heic":
		return "image", "image/heic"
	case ".heif":
		return "image", "image/heif"
	case ".mp4", ".m4v":
		return "video", "video/mp4"
	case ".mov":
		return "video", "video/quicktime"
	case ".webm":
		return "video", "video/webm"
	}
	return "", ""
}

// Validate the media header, not just the extension. No SVG/HTML is served inline.
func validMedia(f *os.File, mime string) bool {
	b := make([]byte, 512)
	n, _ := f.Read(b)
	b = b[:n]
	if _, e := f.Seek(0, io.SeekStart); e != nil {
		return false
	}
	detected := http.DetectContentType(b)
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return detected == mime
	case "video/webm":
		return len(b) >= 4 && bytes.Equal(b[:4], []byte{0x1a, 0x45, 0xdf, 0xa3})
	case "video/mp4", "video/quicktime", "image/heic", "image/heif":
		if len(b) < 16 || string(b[4:8]) != "ftyp" {
			return false
		}
		brand := string(b[8:12])
		if mime == "image/heic" || mime == "image/heif" {
			return heifHeader(b)
		}
		return mime == "video/quicktime" && brand == "qt  " || strings.Contains("|isom|iso2|iso4|iso5|iso6|mp41|mp42|avc1|M4V |qt  |", "|"+brand+"|")
	}
	return false
}

func (a *app) media(w http.ResponseWriter, r *http.Request, thumb bool) {
	a.mediaWithDrives(w, r, thumb, storageDrivesForPreview(r))
}
func (a *app) mediaWithDrives(w http.ResponseWriter, r *http.Request, thumb bool, drives []storageDrive) {
	if r.URL.Query().Get("drive") != "" && !ipOf(r).IsLoopback() {
		fail(w, 403, "PC only")
		return
	}
	a.fsMu.Lock()
	p, e := a.previewPath(r, drives)
	if e != nil {
		a.fsMu.Unlock()
		fail(w, 404, "ファイルがありません")
		return
	}
	before, e := os.Lstat(p)
	if e != nil || !before.Mode().IsRegular() {
		a.fsMu.Unlock()
		fail(w, 400, "regular file required")
		return
	}
	f, e := os.Open(p)
	a.fsMu.Unlock()
	if e != nil {
		fail(w, 404, "ファイルを開けません")
		return
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || !os.SameFile(before, st) {
		fail(w, 400, "ファイルのみ表示できます")
		return
	}
	kind, mime := mediaKind(st.Name())
	if kind == "" || !validMedia(f, mime) {
		fail(w, 415, "非対応の形式です")
		return
	}
	heif := isHEIF(st.Name())
	if !thumb && (!heif || heifEngine() == "" || r.URL.Query().Get("raw") == "1") {
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Content-Disposition", "inline")
		http.ServeContent(w, r, st.Name(), st.ModTime(), f)
		return
	}
	if (!thumb || kind != "video") && (kind != "image" || st.Size() > maxThumbBytes) {
		fail(w, 415, "サムネイル非対応です")
		return
	}
	edge := thumbEdge
	if thumb && r.URL.Query().Get("edge") == "512" {
		edge = 512
	}
	if !thumb {
		edge = 2048
	}
	cache := ""
	if thumb {
		cache = a.thumbPath(p, st, edge)
	}
	serve := func(b []byte) {
		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeContent(w, r, "thumbnail.jpg", st.ModTime(), bytes.NewReader(b))
	}
	if b := cachedThumb(cache); b != nil {
		serve(b)
		return
	}
	// Browser-specific image formats use browser decoding instead of Go decoding.
	if mime == "image/webp" || (heif && heifEngine() == "") {
		w.Header().Set("Content-Type", mime)
		http.ServeContent(w, r, st.Name(), st.ModTime(), f)
		return
	}
	select {
	case thumbSlots <- struct{}{}:
		defer func() { <-thumbSlots }()
	case <-r.Context().Done():
		return
	}
	if b := cachedThumb(cache); b != nil {
		serve(b)
		return
	}
	if kind == "video" {
		b, err := videoThumb(r.Context(), f, edge)
		if err != nil {
			fail(w, 415, "video thumbnail unavailable")
			return
		}
		if after, err := f.Stat(); err == nil && after.Size() == st.Size() && after.ModTime().Equal(st.ModTime()) {
			storeThumb(cache, b)
		}
		serve(b)
		return
	}
	var src image.Image
	if heif {
		src, e = decodeHEIF(r.Context(), f)
	} else {
		cfg, _, err := image.DecodeConfig(io.LimitReader(f, maxThumbBytes))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
			e = fmt.Errorf("画像が大きすぎるか破損しています")
		} else if _, e = f.Seek(0, io.SeekStart); e == nil {
			src, _, e = image.Decode(io.LimitReader(f, maxThumbBytes))
		}
	}
	if e != nil {
		fail(w, 415, "画像を読み込めません: "+e.Error())
		return
	}

	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dw, dh := sw, sh
	if sw > edge || sh > edge {
		if sw >= sh {
			dw = edge
			dh = max(1, sh*edge/sw)
		} else {
			dh = edge
			dw = max(1, sw*edge/sh)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	// Nearest-neighbour scaling, compositing transparency over white for JPEG.
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			rr, gg, bb, aa := src.At(b.Min.X+x*sw/dw, b.Min.Y+y*sh/dh).RGBA()
			dst.SetRGBA(x, y, color.RGBA{uint8((rr + 65535 - aa) >> 8), uint8((gg + 65535 - aa) >> 8), uint8((bb + 65535 - aa) >> 8), 255})
		}
	}
	var buf bytes.Buffer
	if e = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}); e != nil {
		fail(w, 500, "画像を生成できません")
		return
	}
	if after, err := f.Stat(); err == nil && after.Size() == st.Size() && after.ModTime().Equal(st.ModTime()) {
		storeThumb(cache, buf.Bytes())
	}
	serve(buf.Bytes())
}
