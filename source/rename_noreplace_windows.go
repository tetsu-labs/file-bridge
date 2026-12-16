package main

// MoveFile does not replace an existing destination and supports directories.
func renameNoReplace(src, dst string) error { return publishFile(src, dst) }
