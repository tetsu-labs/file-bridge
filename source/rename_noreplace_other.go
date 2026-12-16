//go:build !linux && !windows

package main

import "errors"

func renameNoReplace(src, dst string) error {
	return errors.New("atomic no-replace rename unsupported on this platform")
}
