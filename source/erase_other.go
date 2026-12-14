//go:build !windows

package main

import (
	"errors"
	"time"
)

func eraseIdentity(string) (string, error) {
	return "", errors.New("安全消去はWindowsのみ対応")
}
func erasePlatform(string, string, int64, time.Time) error {
	return errors.New("安全消去はWindowsのみ対応")
}
