//go:build !windows

package main

func localSystemProtected(p string) bool { return false }
