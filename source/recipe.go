package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type recipeConfig struct {
	Enabled  bool   `json:"enabled"`
	Classify bool   `json:"classify"`
	JPEG     bool   `json:"jpeg"`
	Prefix   string `json:"prefix"`
	Edge     int    `json:"edge"`
	Quality  int    `json:"quality"`
}
type recipeResult struct {
	State  string `json:"state"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

func validRecipe(c recipeConfig) bool {
	return (c.Prefix == "" || (len(c.Prefix) <= 48 && validName(c.Prefix))) && c.Edge >= 64 && c.Edge <= 4096 && c.Quality >= 1 && c.Quality <= 100
}
func (a *app) loadRecipe() {
	a.recipe = recipeConfig{Classify: true, Edge: 1280, Quality: 85}
	if a.cfg == "" {
		return
	}
	b, e := os.ReadFile(a.cfg + ".recipe.json")
	var c recipeConfig
	if e == nil && json.Unmarshal(b, &c) == nil && validRecipe(c) {
		a.recipe = c
	}
}
func (a *app) recipeAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "PC本体のみ")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if r.Method == "GET" {
		reply(w, 200, a.recipe)
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "操作不可")
		return
	}
	var c recipeConfig
	if decode(w, r, &c) != nil || !validRecipe(c) {
		fail(w, 400, "無効なレシピ設定")
		return
	}
	if a.cfg != "" {
		b, _ := json.MarshalIndent(c, "", "  ")
		f, e := os.CreateTemp(filepath.Dir(a.cfg), ".recipe-*")
		if e != nil {
			fail(w, 500, "設定保存失敗")
			return
		}
		defer os.Remove(f.Name())
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e == nil {
			e = os.Rename(f.Name(), a.cfg+".recipe.json")
		}
		if e != nil {
			fail(w, 500, "設定保存失敗")
			return
		}
	}
	a.recipe = c
	reply(w, 200, c)
}
func recipeCategory(name string) string {
	k, _ := mediaKind(name)
	if k == "image" {
		return "Images"
	}
	if k == "video" {
		return "Videos"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf", ".docx", ".xlsx", ".pptx", ".txt", ".csv", ".md":
		return "Documents"
	case ".zip", ".7z", ".rar", ".gz":
		return "Archives"
	case ".log", ".cfg", ".conf", ".json", ".yaml", ".yml":
		return "Technical"
	}
	return "Other"
}

// Called under fsMu, after the original has been committed and verified.
func (a *app) runRecipe(root, dir, name string) recipeResult {
	c := a.recipe
	if !c.Enabled {
		return recipeResult{State: "disabled"}
	}
	result := recipeResult{State: "failed"}
	err := func() error {
		real, e := filepath.EvalSymlinks(root)
		if e != nil || filepath.Clean(real) != filepath.Clean(root) {
			return fmt.Errorf("保存先が変更されました")
		}
		src := filepath.Join(dir, name)
		st, e := os.Lstat(src)
		if e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("通常ファイルのみ")
		}
		dest := dir
		folders := []string{"Processed"}
		if c.Classify {
			folders = append(folders, recipeCategory(name))
		}
		for _, part := range folders {
			dest = filepath.Join(dest, part)
			e = os.Mkdir(dest, 0700)
			if e != nil && !os.IsExist(e) {
				return e
			}
			st, e := os.Lstat(dest)
			if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("出力フォルダーが不正です")
			}
			real, e := filepath.EvalSymlinks(dest)
			if e != nil || !within(root, real) || filepath.Clean(real) != filepath.Clean(dest) {
				return fmt.Errorf("出力先が不正です")
			}
		}
		n := c.Prefix + name
		kind, _ := mediaKind(name)
		convert := c.JPEG && kind == "image"
		if convert {
			n = c.Prefix + strings.TrimSuffix(name, filepath.Ext(name)) + ".jpg"
		}
		if !validName(n) {
			return fmt.Errorf("出力名が不正です")
		}
		n, e = availableName(dest, n)
		if e != nil {
			return e
		}
		out := filepath.Join(dest, n)
		if convert {
			e = recipeJPEG(src, out, c)
		} else {
			e = copyFile(src, out)
		}
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(root, out)
		result.Output = filepath.ToSlash(rel)
		return nil
	}()
	if err != nil {
		result.Error = err.Error()
	} else {
		result.State = "done"
	}
	return result
}
func recipeJPEG(src, out string, c recipeConfig) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() > maxThumbBytes {
		return fmt.Errorf("画像容量上限超過")
	}
	select {
	case thumbSlots <- struct{}{}:
		defer func() { <-thumbSlots }()
	case <-time.After(15 * time.Second):
		return fmt.Errorf("画像処理が混雑しています")
	}
	var im image.Image
	if isHEIF(src) {
		im, e = decodeHEIF(context.Background(), f)
	} else {
		cfg, _, err := image.DecodeConfig(f)
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
			e = fmt.Errorf("非対応画像または画素数上限超過")
		} else if _, e = f.Seek(0, 0); e == nil {
			im, _, e = image.Decode(f)
		}
	}
	if e != nil {
		return e
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if max(w, h) > c.Edge {
		if w >= h {
			dw = c.Edge
			dh = max(1, h*dw/w)
		} else {
			dh = c.Edge
			dw = max(1, w*dh/h)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			r, g, bv, a := im.At(b.Min.X+x*w/dw, b.Min.Y+y*h/dh).RGBA()
			dst.SetRGBA(x, y, color.RGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((bv + 65535 - a) >> 8), 255})
		}
	}
	g, e := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	e = jpeg.Encode(g, dst, &jpeg.Options{Quality: c.Quality})
	ce := g.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(out)
	}
	return e
}
