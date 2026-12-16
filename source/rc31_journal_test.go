package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func rc31Report(t *testing.T, root, state string) operationObservation {
	t.Helper()
	r, p := inspectOperations(context.Background(), root)
	if p || len(r) != 1 || r[0].State != state {
		t.Fatalf("expected %s: %+v partial=%v", state, r, p)
	}
	return r[0]
}
func TestRC31JournalLifecycle(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "original")
	if e := journalRename(root, "rename", src, dst, func(s, d string) error { rc31Report(t, root, "source_present_only"); return renameNoReplace(s, d) }, nil); e != nil {
		t.Fatal(e)
	}
	rc30Read(t, dst, "original")
	if r, p := inspectOperations(context.Background(), root); p || len(r) != 0 {
		t.Fatal(r, p)
	}
	if e := journalRename(root, "rename", dst, src, func(s, d string) error { return errors.New("injected before rename") }, nil); e == nil {
		t.Fatal("expected error")
	}
	rc30Read(t, dst, "original")
	if r, p := inspectOperations(context.Background(), root); p || len(r) != 0 {
		t.Fatal(r, p)
	}
}
func TestRC31UncertainAndCollision(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "original")
	rc30Write(t, dst, "existing")
	if e := journalRename(root, "rename", src, dst, renameNoReplace, nil); e == nil {
		t.Fatal("collision accepted")
	}
	rc31Report(t, root, "both_present")
	rc30Read(t, src, "original")
	rc30Read(t, dst, "existing")
}
func TestRC31PostMoveFailure(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "original")
	if e := journalRename(root, "restore", src, dst, renameNoReplace, func() error { return errors.New("cleanup injection") }); e == nil {
		t.Fatal("expected error")
	}
	o := rc31Report(t, root, "destination_present_only")
	rc30Read(t, dst, "original")
	if _, e := os.Lstat(src); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(root, operationJournalDir, o.ID)); e != nil {
		t.Fatal(e)
	}
}
func TestRC31UnsafeJournal(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "original")
	rc30Write(t, filepath.Join(root, operationJournalDir), "not a directory")
	called := false
	if e := journalRename(root, "rename", src, dst, func(s, d string) error { called = true; return nil }, nil); e == nil || called {
		t.Fatal("mutation without journal")
	}
	rc30Read(t, src, "original")
	if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestRC31InvalidAndChangedRecords(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "original")
	p, e := beginOperation(root, "rename", src, dst)
	if e != nil {
		t.Fatal(e)
	}
	rc30Write(t, src, "changed content")
	rc31Report(t, root, "attributes_changed")
	rc30Write(t, p, "{broken")
	rc31Report(t, root, "invalid_record")
	rc30Read(t, src, "changed content")
}
func TestRC31CrashHelper(t *testing.T) {
	root, phase := os.Getenv("IFB_RC31_ROOT"), os.Getenv("IFB_RC31_PHASE")
	if root == "" {
		return
	}
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	e := journalRename(root, "rename", src, dst, func(s, d string) error {
		if phase == "after" {
			if e := renameNoReplace(s, d); e != nil {
				return e
			}
		}
		fmt.Println("RC31_READY")
		time.Sleep(30 * time.Second)
		return errors.New("not killed")
	}, nil)
	t.Fatal(e)
}
func TestRC31ActualProcessKill(t *testing.T) {
	for _, phase := range []string{"before", "after"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
			rc30Write(t, src, "original")
			rc30Write(t, filepath.Join(root, "keep"), "untouched")
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRC31CrashHelper$")
			cmd.Env = append(os.Environ(), "IFB_RC31_ROOT="+root, "IFB_RC31_PHASE="+phase)
			stdout, e := cmd.StdoutPipe()
			if e != nil {
				t.Fatal(e)
			}
			cmd.Stderr = cmd.Stdout
			if e = cmd.Start(); e != nil {
				t.Fatal(e)
			}
			scanner := bufio.NewScanner(stdout)
			ready := false
			for scanner.Scan() {
				if scanner.Text() == "RC31_READY" {
					ready = true
					break
				}
			}
			killErr := cmd.Process.Kill()
			waitErr := cmd.Wait()
			if !ready || killErr != nil || waitErr == nil {
				t.Fatalf("ready=%v kill=%v wait=%v", ready, killErr, waitErr)
			}
			want, file := "source_present_only", src
			if phase == "after" {
				want, file = "destination_present_only", dst
			}
			rc31Report(t, root, want)
			r := inspectRecovery(context.Background(), root)
			if len(r.Operations) != 1 || r.Operations[0].State != want {
				t.Fatal(r)
			}
			rc30Read(t, file, "original")
			rc30Read(t, filepath.Join(root, "keep"), "untouched")
		})
	}
}
