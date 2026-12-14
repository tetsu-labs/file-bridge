package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRC19NoReplace(t *testing.T) {
	for _, dir := range []bool{false, true} {
		root := t.TempDir()
		src := filepath.Join(root, "src")
		dst := filepath.Join(root, "dst")
		if dir {
			if err := os.Mkdir(src, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(dst, 0700); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.WriteFile(src, []byte("source"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dst, []byte("destination"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := renameNoReplace(src, dst); err == nil {
			t.Fatal("overwrote existing destination")
		}
		if _, err := os.Stat(src); err != nil {
			t.Fatal(err)
		}
		if !dir {
			b, err := os.ReadFile(dst)
			if err != nil || string(b) != "destination" {
				t.Fatal("destination changed", err)
			}
		}
		if err := os.Remove(dst); err != nil {
			t.Fatal(err)
		}
		if err := renameNoReplace(src, dst); err != nil {
			t.Fatal(err)
		}
	}
}

type stagePauseContext struct {
	context.Context
	root string
}

func (c *stagePauseContext) Err() error {
	stages, _ := filepath.Glob(filepath.Join(c.root, ".ifb-upload-tree-*"))
	if len(stages) > 0 {
		if _, err := os.Stat(filepath.Join(stages[0], "a.txt")); err == nil {
			if err := os.WriteFile(filepath.Join(c.root, "paused"), []byte("ready"), 0600); err != nil {
				panic(err)
			}
			for {
				time.Sleep(time.Second)
			}
		}
	}
	return c.Context.Err()
}
func TestRC19DirectoryCrashRecovery(t *testing.T) {
	if root := os.Getenv("IFB_RC19_CRASH_HELPER"); root != "" {
		err := copyDirectory(&stagePauseContext{context.Background(), root}, filepath.Join(root, "src"), filepath.Join(root, "dst"))
		t.Fatalf("unexpected return: %v", err)
	}
	root := t.TempDir()
	src := filepath.Join(root, "src")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(src, n), []byte(n), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRC19DirectoryCrashRecovery$")
	cmd.Env = append(os.Environ(), "IFB_RC19_CRASH_HELPER="+root)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, "paused")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pause timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if _, err := os.Stat(filepath.Join(root, "dst")); !os.IsNotExist(err) {
		t.Fatal("partial destination visible", err)
	}
	for _, n := range []string{"a.txt", "b.txt"} {
		b, err := os.ReadFile(filepath.Join(src, n))
		if err != nil || string(b) != n {
			t.Fatal("source changed", err)
		}
	}
	r := inspectRecovery(context.Background(), root)
	if len(r.Candidates) != 1 {
		t.Fatalf("missing recovery candidate: %+v", r)
	}
	b, err := os.ReadFile(filepath.Join(root, r.Candidates[0].Path, "a.txt"))
	if err != nil || string(b) != "a.txt" {
		t.Fatal("staged copy lost", err)
	}
	if err := copyDirectory(context.Background(), src, filepath.Join(root, "dst")); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a.txt", "b.txt"} {
		b, err := os.ReadFile(filepath.Join(root, "dst", n))
		if err != nil || string(b) != n {
			t.Fatal("retry failed", err)
		}
	}
}
