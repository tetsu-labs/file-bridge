package main

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"time"
)

// Read-only inspection: never remove a file based solely on its name or age.
// Resumable upload state and trash are deliberately excluded.
type recoveryCandidate struct {
	Path     string    `json:"path"`
	Bytes    int64     `json:"bytes"`
	Kind     string    `json:"kind"`
	Modified time.Time `json:"modified"`
}
type recoveryReport struct {
	Candidates        []recoveryCandidate    `json:"candidates"`
	Visited           int                    `json:"visited"`
	Skipped           int                    `json:"skipped"`
	Partial           bool                   `json:"partial"`
	Operations        []operationObservation `json:"operations"`
	OperationsPartial bool                   `json:"operationsPartial"`
}

func inspectRecovery(ctx context.Context, root string) recoveryReport {
	r := recoveryReport{Candidates: []recoveryCandidate{}}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		r.Visited++
		if r.Visited > 100000 {
			return fs.SkipAll
		}
		if e != nil {
			r.Skipped++
			return nil
		}
		if p == root {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			r.Skipped++
			return nil
		}
		real, e := filepath.EvalSymlinks(p)
		if e != nil || filepath.Clean(real) != filepath.Clean(p) {
			r.Skipped++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		name := strings.ToLower(d.Name())
		if d.IsDir() && strings.HasPrefix(name, ".ifb-upload-tree-") {
			rel, err := filepath.Rel(root, p)
			if err != nil {
				r.Skipped++
				return fs.SkipDir
			}
			st, err := d.Info()
			if err != nil {
				r.Skipped++
				return fs.SkipDir
			}
			if len(r.Candidates) >= 1000 {
				return fs.SkipAll
			}
			r.Candidates = append(r.Candidates, recoveryCandidate{Path: rel, Kind: "directory", Modified: st.ModTime()})
			return fs.SkipDir
		}
		if d.IsDir() && (!validName(d.Name()) || name == strings.ToLower(trashDir)) {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasPrefix(name, ".ifb-upload-copy-") {
			return nil
		}
		st, e := d.Info()
		if e != nil || !st.Mode().IsRegular() {
			r.Skipped++
			return nil
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			r.Skipped++
			return nil
		}
		if len(r.Candidates) >= 1000 {
			return fs.SkipAll
		}
		r.Candidates = append(r.Candidates, recoveryCandidate{Path: rel, Bytes: st.Size(), Kind: "file", Modified: st.ModTime()})
		return nil
	})
	r.Operations, r.OperationsPartial = inspectOperations(ctx, root)
	r.Partial = err != nil || r.Visited > 100000 || len(r.Candidates) >= 1000 || r.Skipped > 0
	return r
}
