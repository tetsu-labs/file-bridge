//go:build !windows

package main

import (
	"errors"
	"os"
)

func localRenameNoReplace(src, dst string) error {
	st, e := os.Lstat(src)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() {
		return errors.New("directory move requires Windows")
	}
	return publishFile(src, dst)
}
