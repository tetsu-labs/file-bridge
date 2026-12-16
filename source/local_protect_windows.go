package main

import (
	"os"
	"path/filepath"
)

// Basic defense against destructive operations on common Windows system locations.
func localSystemProtected(p string) bool {
	for _, key := range []string{"SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramData"} {
		if root := os.Getenv(key); root != "" && (within(root, p) || within(p, root)) {
			return true
		}
	}
	vol := filepath.VolumeName(p)
	if vol != "" {
		for _, name := range []string{"$Recycle.Bin", "System Volume Information", "Recovery", "Boot", "EFI"} {
			root := filepath.Join(vol+`\`, name)
			if within(root, p) || within(p, root) {
				return true
			}
		}
	}
	if home, e := os.UserHomeDir(); e == nil && within(p, home) {
		return true
	}
	return false
}
