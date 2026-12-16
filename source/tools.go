package main

import (
	"archive/zip"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *app) extract(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "無効な入力")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	p, e := resolve(a.rootPath(), in.Path)
	if e != nil || !strings.EqualFold(filepath.Ext(p), ".zip") {
		fail(w, 400, "ZIPを指定してください")
		return
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		fail(w, 400, "ZIPを開けません")
		return
	}
	defer z.Close()
	if len(z.File) > 10000 {
		fail(w, 400, "最大10000件")
		return
	}
	const limit uint64 = 20 << 30
	var total uint64
	seen := map[string]bool{}
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if n == "" || len(n) > 512 || (!f.Mode().IsRegular() && !f.FileInfo().IsDir()) {
			fail(w, 400, "非対応のZIP項目")
			return
		}
		for _, part := range strings.Split(n, "/") {
			if !validName(part) {
				fail(w, 400, "危険なZIPパス")
				return
			}
		}
		key := strings.ToLower(n)
		if seen[key] || f.UncompressedSize64 > limit-total {
			fail(w, 400, "重複項目または容量上限超過")
			return
		}
		seen[key] = true
		total += f.UncompressedSize64
	}
	dir := filepath.Dir(p)
	name, e := availableName(dir, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+"_extracted")
	if e != nil {
		fail(w, 409, "名前を確保できません")
		return
	}
	tmp, e := os.MkdirTemp(dir, ".ifb-upload-")
	if e != nil {
		fail(w, 500, "保存不可")
		return
	}
	defer os.RemoveAll(tmp)
	for _, f := range z.File {
		if r.Context().Err() != nil {
			return
		}
		dst := filepath.Join(tmp, filepath.FromSlash(f.Name))
		if !within(tmp, dst) {
			fail(w, 400, "危険なZIPパス")
			return
		}
		if f.FileInfo().IsDir() {
			e = os.MkdirAll(dst, 0700)
		} else {
			e = os.MkdirAll(filepath.Dir(dst), 0700)
			if e == nil {
				e = extractEntry(f, dst)
			}
		}
		if e != nil {
			fail(w, 400, "解凍失敗: "+e.Error())
			return
		}
	}
	if e = renameNoReplace(tmp, filepath.Join(dir, name)); e != nil {
		fail(w, 500, "保存失敗")
		return
	}
	reply(w, 200, map[string]string{"name": name})
}
func extractEntry(f *zip.File, dst string) error {
	src, e := f.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	n, e := io.Copy(out, io.LimitReader(src, int64(f.UncompressedSize64)+1))
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e == nil && uint64(n) != f.UncompressedSize64 {
		e = fmt.Errorf("サイズ不一致")
	}
	return e
}
func (a *app) convertImage(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path    string `json:"path"`
		Edge    int    `json:"edge"`
		Quality int    `json:"quality"`
	}
	if decode(w, r, &in) != nil || in.Edge < 64 || in.Edge > 4096 || in.Quality < 1 || in.Quality > 100 {
		fail(w, 400, "無効な画像設定")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	p, e := resolve(a.rootPath(), in.Path)
	if e != nil {
		fail(w, 404, "画像がありません")
		return
	}
	f, e := os.Open(p)
	if e != nil {
		fail(w, 404, "画像を開けません")
		return
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > maxThumbBytes {
		fail(w, 400, "画像サイズ上限超過")
		return
	}
	select {
	case thumbSlots <- struct{}{}:
		defer func() { <-thumbSlots }()
	case <-r.Context().Done():
		return
	}
	var src image.Image
	if isHEIF(st.Name()) {
		src, e = decodeHEIF(r.Context(), f)
	} else {
		cfg, _, err := image.DecodeConfig(f)
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
			e = fmt.Errorf("非対応または巨大な画像")
		} else if _, e = f.Seek(0, 0); e == nil {
			src, _, e = image.Decode(f)
		}
	}
	if e != nil {
		fail(w, 415, "画像を解読できません: "+e.Error())
		return
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dw, dh := sw, sh
	if max(sw, sh) > in.Edge {
		if sw >= sh {
			dw = in.Edge
			dh = max(1, sh*dw/sw)
		} else {
			dh = in.Edge
			dw = max(1, sw*dh/sh)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			rr, gg, bb, aa := src.At(b.Min.X+x*sw/dw, b.Min.Y+y*sh/dh).RGBA()
			dst.SetRGBA(x, y, color.RGBA{uint8((rr + 65535 - aa) >> 8), uint8((gg + 65535 - aa) >> 8), uint8((bb + 65535 - aa) >> 8), 255})
		}
	}
	dir := filepath.Dir(p)
	name, e := availableName(dir, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+"_converted.jpg")
	if e != nil {
		fail(w, 409, "名前を確保できません")
		return
	}
	out, e := os.CreateTemp(dir, ".ifb-upload-")
	if e != nil {
		fail(w, 500, "保存不可")
		return
	}
	defer os.Remove(out.Name())
	e = jpeg.Encode(out, dst, &jpeg.Options{Quality: in.Quality})
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = renameNoReplace(out.Name(), filepath.Join(dir, name))
	}
	if e != nil {
		fail(w, 500, "変換失敗")
		return
	}
	reply(w, 200, map[string]any{"name": name, "width": dw, "height": dh})
}
