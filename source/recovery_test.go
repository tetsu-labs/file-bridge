package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRC4RecoveryReadOnly(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"normal.txt", ".ifb-upload-copy-123", ".ifb-upload-resume-123"} {
		if e := os.WriteFile(filepath.Join(root, n), []byte("keep"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.Mkdir(filepath.Join(root, trashDir), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, trashDir, ".ifb-upload-copy-456"), []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	r := inspectRecovery(context.Background(), root)
	if len(r.Candidates) != 1 || r.Candidates[0].Path != ".ifb-upload-copy-123" || r.Candidates[0].Bytes != 4 {
		t.Fatalf("%+v", r)
	}
	for _, n := range []string{"normal.txt", ".ifb-upload-copy-123", ".ifb-upload-resume-123", filepath.Join(trashDir, ".ifb-upload-copy-456")} {
		b, e := os.ReadFile(filepath.Join(root, n))
		if e != nil || string(b) != "keep" {
			t.Fatal(n, e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !inspectRecovery(ctx, root).Partial {
		t.Fatal("cancel not reported")
	}
}
