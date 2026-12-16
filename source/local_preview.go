package main

import (
	"errors"
	"net/http"
)

func storageDrivesForPreview(r *http.Request) []storageDrive {
	if r.URL.Query().Get("drive") != "" && ipOf(r).IsLoopback() {
		return storageDrives()
	}
	return nil
}

// Caller holds fsMu. A drive parameter must never fall back to a shared root.
func (a *app) previewPath(r *http.Request, drives []storageDrive) (string, error) {
	q := r.URL.Query()
	if q.Get("drive") != "" {
		if !ipOf(r).IsLoopback() || q.Get("share") != "" {
			return "", errors.New("PC only")
		}
		return a.localResolve(localLocation{Drive: q.Get("drive"), Path: q.Get("path")}, drives, false)
	}
	root := a.rootPath()
	if name := q.Get("share"); name != "" {
		s, ok := a.shares[name]
		if !ok {
			return "", errors.New("unknown share")
		}
		root = s.Root
	}
	return resolve(root, q.Get("path"))
}
