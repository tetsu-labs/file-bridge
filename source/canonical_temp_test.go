package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Test fixtures must obey the same canonical-root invariant as prepared
// application roots. Windows runners may expose TEMP via an 8.3 alias.
// Never relax production link or path checks to accommodate test fixtures.
func TestMain(m *testing.M) {
	os.Exit(runWithCanonicalTemp(m))
}

func runWithCanonicalTemp(m *testing.M) int {
	base, err := os.MkdirTemp("", "ifb-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "test temp creation:", err)
		return 1
	}
	defer os.RemoveAll(base)
	real, err := filepath.EvalSymlinks(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "test temp canonicalization:", err)
		return 1
	}
	real, err = filepath.Abs(real)
	if err != nil {
		fmt.Fprintln(os.Stderr, "test temp absolute path:", err)
		return 1
	}
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		if err := os.Setenv(key, real); err != nil {
			fmt.Fprintln(os.Stderr, "test temp environment:", err)
			return 1
		}
	}
	// Fail explicitly if the OS still returns an alias after setting TEMP.
	probe, err := os.MkdirTemp("", "probe-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "test temp probe:", err)
		return 1
	}
	defer os.Remove(probe)
	resolved, err := filepath.EvalSymlinks(probe)
	if err != nil || filepath.Clean(resolved) != filepath.Clean(probe) || !within(real, probe) {
		fmt.Fprintf(os.Stderr, "test temp is not canonical: probe=%q resolved=%q error=%v\n", probe, resolved, err)
		return 1
	}
	return m.Run()
}

func TestCanonicalFixtureRoot(t *testing.T) {
	root := t.TempDir()
	if got, err := resolve(root, ""); err != nil || got != root {
		t.Fatalf("test root not accepted: %q: %v", got, err)
	}
}
