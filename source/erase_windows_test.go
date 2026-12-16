package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Run on a disposable local NTFS test directory under Windows.
func TestWindowsEraseDisposable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "disposable.bin")
	if e := os.WriteFile(p, []byte("test data only"), 0600); e != nil {
		t.Fatal(e)
	}
	st, e := os.Stat(p)
	if e != nil {
		t.Fatal(e)
	}
	id, e := eraseIdentity(p)
	if e != nil {
		t.Fatal(e)
	}
	if e := erasePlatform(p, id+"bad", st.Size(), st.ModTime()); e == nil {
		t.Fatal("accepted mismatched identity")
	}
	got, e := os.ReadFile(p)
	if e != nil || string(got) != "test data only" {
		t.Fatal("changed before confirmation")
	}
	if e := erasePlatform(p, id, st.Size(), st.ModTime()); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("file remains", e)
	}
}
