//go:build !windows && !linux

package main

func availableBytes(dir string) (uint64, bool) { return 0, false }
