package main

import (
	"bytes"
	"image"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecipe(t *testing.T) {
	root := t.TempDir()
	a := &app{root: root, recipe: recipeConfig{Enabled: true, Classify: true, Prefix: "EC_", Edge: 128, Quality: 85}}
	src := filepath.Join(root, "a.txt")
	os.WriteFile(src, []byte("test"), 0600)
	r := a.runRecipe(root, root, "a.txt")
	if r.State != "done" {
		t.Fatal(r)
	}
	b, e := os.ReadFile(filepath.Join(root, r.Output))
	if e != nil || string(b) != "test" {
		t.Fatal(e)
	}
	r2 := a.runRecipe(root, root, "a.txt")
	if r2.State != "done" || r2.Output == r.Output {
		t.Fatal(r2)
	}
	if b, e = os.ReadFile(src); e != nil || string(b) != "test" {
		t.Fatal("original changed")
	}
	a.recipe.JPEG = true
	f, _ := os.Create(filepath.Join(root, "p.png"))
	png.Encode(f, image.NewRGBA(image.Rect(0, 0, 256, 128)))
	f.Close()
	r = a.runRecipe(root, root, "p.png")
	if r.State != "done" {
		t.Fatal(r)
	}
	f, _ = os.Open(filepath.Join(root, r.Output))
	cfg, _, e := image.DecodeConfig(f)
	f.Close()
	if e != nil || cfg.Width != 128 || cfg.Height != 64 {
		t.Fatal(cfg, e)
	}
	os.WriteFile(filepath.Join(root, "bad.heic"), []byte("bad"), 0600)
	if r = a.runRecipe(root, root, "bad.heic"); r.State != "failed" {
		t.Fatal(r)
	}
	a.recipe.Enabled = false
	if r = a.runRecipe(root, root, "a.txt"); r.State != "disabled" {
		t.Fatal(r)
	}
}
func TestRecipeConfig(t *testing.T) {
	a := &app{cfg: filepath.Join(t.TempDir(), "cfg")}
	a.loadRecipe()
	if a.recipe.Enabled {
		t.Fatal("enabled by default")
	}
	body := `{"enabled":true,"classify":true,"edge":1280,"quality":85}`
	r := httptest.NewRequest("POST", "/api/recipe", strings.NewReader(body))
	w := httptest.NewRecorder()
	a.recipeAPI(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "/api/recipe", bytes.NewBufferString(body))
	r.RemoteAddr = "127.0.0.1:1234"
	w = httptest.NewRecorder()
	a.recipeAPI(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	a.recipe = recipeConfig{}
	a.loadRecipe()
	if !a.recipe.Enabled {
		t.Fatal("not persisted")
	}
}
func TestRecipeLink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if e := os.Symlink(outside, filepath.Join(root, "Processed")); e != nil {
		t.Skip(e)
	}
	os.WriteFile(filepath.Join(root, "x.txt"), []byte("x"), 0600)
	a := &app{recipe: recipeConfig{Enabled: true, Edge: 128, Quality: 85}}
	if r := a.runRecipe(root, root, "x.txt"); r.State != "failed" {
		t.Fatal(r)
	}
}
