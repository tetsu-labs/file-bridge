package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Only operator-installed executables on PATH are used; no shell or user-supplied flags.
func engine(name string) (string, error) {
	p, e := exec.LookPath(name)
	if e != nil {
		return "", fmt.Errorf("%s が未導入です (WindowsのPATHを確認)", name)
	}
	return filepath.Abs(p)
}
func (a *app) processingInfo(w http.ResponseWriter, r *http.Request) {
	m := map[string]bool{}
	for _, n := range []string{"pdfunite", "pdfseparate", "tesseract", "ffmpeg"} {
		_, e := engine(n)
		m[n] = e == nil
	}
	m["heif"] = heifEngine() != ""
	reply(w, 200, m)
}
func runEngine(ctx context.Context, dir, name string, args ...string) error {
	p, e := engine(name)
	if e != nil {
		return e
	}
	c := exec.CommandContext(ctx, p, args...)
	c.Dir = dir
	c.Stdout = io.Discard
	c.Stderr = io.Discard
	if e = c.Run(); e != nil {
		return fmt.Errorf("%s の処理に失敗しました (入力形式・言語データ・空き容量を確認)", name)
	}
	return nil
}
func (a *app) processFiles(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Op    string   `json:"op"`
		Paths []string `json:"paths"`
		First int      `json:"first"`
		Last  int      `json:"last"`
		Lang  string   `json:"lang"`
		CRF   int      `json:"crf"`
	}
	if decode(w, r, &in) != nil || len(in.Paths) == 0 || len(in.Paths) > 50 {
		fail(w, 400, "1〜50件を指定してください")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	var paths []string
	for _, rel := range in.Paths {
		p, e := resolve(a.rootPath(), rel)
		if e != nil {
			fail(w, 400, "無効なファイル")
			return
		}
		st, e := os.Stat(p)
		if e != nil || !st.Mode().IsRegular() {
			fail(w, 400, "通常ファイルのみ対応")
			return
		}
		paths = append(paths, p)
	}
	dir := filepath.Dir(paths[0])
	tmp, e := os.MkdirTemp(dir, ".ifb-upload-")
	if e != nil {
		fail(w, 500, "作業領域を作れません")
		return
	}
	defer os.RemoveAll(tmp)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	stem := func(p string) string { return strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)) }
	extOK := func(p string, allowed string) bool {
		return strings.Contains(" "+allowed+" ", " "+strings.ToLower(filepath.Ext(p))+" ")
	}
	type result struct{ src, name string }
	var results []result
	switch in.Op {
	case "pdf-merge":
		if len(paths) < 2 {
			fail(w, 400, "PDFを2件以上選択してください")
			return
		}
		for _, p := range paths {
			if !extOK(p, ".pdf") {
				fail(w, 400, "PDFのみ選択してください")
				return
			}
		}
		e = runEngine(ctx, tmp, "pdfunite", append(append([]string{}, paths...), "merged.pdf")...)
		results = append(results, result{"merged.pdf", "merged.pdf"})
	case "pdf-split":
		if len(paths) != 1 || !extOK(paths[0], ".pdf") || in.First < 1 || in.Last < in.First || in.Last-in.First >= 1000 || in.Last > 100000 {
			fail(w, 400, "PDF1件と最大1000ページの範囲を指定してください")
			return
		}
		e = runEngine(ctx, tmp, "pdfseparate", "-f", strconv.Itoa(in.First), "-l", strconv.Itoa(in.Last), paths[0], "page-%d.pdf")
		for i := in.First; i <= in.Last; i++ {
			n := fmt.Sprintf("page-%d.pdf", i)
			results = append(results, result{n, stem(paths[0]) + "_" + n})
		}
	case "ocr", "video":
		if in.Op == "ocr" && in.Lang != "jpn+eng" && in.Lang != "eng" && in.Lang != "jpn" {
			fail(w, 400, "非対応言語")
			return
		}
		if in.Op == "video" && (in.CRF < 18 || in.CRF > 35) {
			fail(w, 400, "品質は18〜35")
			return
		}
		for _, p := range paths {
			if in.Op == "ocr" && !extOK(p, ".jpg .jpeg .png .tif .tiff .bmp .webp") || in.Op == "video" && !extOK(p, ".mov .mp4 .m4v .webm .mkv .avi") {
				fail(w, 400, "非対応ファイル形式")
				return
			}
		}
		for i, p := range paths {
			base := fmt.Sprintf("output-%d", i)
			if in.Op == "ocr" {
				e = runEngine(ctx, tmp, "tesseract", p, base, "-l", in.Lang)
				results = append(results, result{base + ".txt", stem(p) + "_ocr.txt"})
			} else {
				e = runEngine(ctx, tmp, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file,pipe", "-format_whitelist", "mov,matroska,webm,avi", "-i", p, "-map", "0:v:0", "-map", "0:a:0?", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-preset", "medium", "-crf", strconv.Itoa(in.CRF), "-c:a", "aac", "-movflags", "+faststart", base+".mp4")
				results = append(results, result{base + ".mp4", stem(p) + "_converted.mp4"})
			}
			if e != nil {
				break
			}
		}
	default:
		fail(w, 400, "非対応操作")
		return
	}
	if e != nil {
		fail(w, 422, e.Error())
		return
	}
	if ctx.Err() != nil {
		fail(w, 408, "処理中断")
		return
	}
	// Publish only after every requested output exists. Preserve published outputs on failure.
	var names []string
	for _, res := range results {
		st, err := os.Stat(filepath.Join(tmp, res.src))
		if err != nil || !st.Mode().IsRegular() {
			fail(w, 422, "指定範囲または出力を確認してください")
			return
		}
	}
	for _, res := range results {
		n, err := availableName(dir, res.name)
		if err == nil {
			err = renameNoReplace(filepath.Join(tmp, res.src), filepath.Join(dir, n))
		}
		if err != nil {
			// A published name may have been replaced by another process. Never delete it as rollback.
			reply(w, 409, map[string]any{"error": "一部保存済み・残りの保存失敗", "names": names})
			return
		}
		names = append(names, n)
	}
	reply(w, 200, map[string]any{"names": names})
}
