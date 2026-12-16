package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const operationJournalDir = ".ifb-upload-operation-journal"

// Intent is written before a destructive name change. It is not a backup or
// proof of identity across restarts. Inspection never changes user data.
type operationIntent struct {
	Kind        string    `json:"kind"`
	Source      string    `json:"source"`
	Destination string    `json:"destination"`
	Started     time.Time `json:"started"`
	Size        int64     `json:"size"`
	Modified    time.Time `json:"modified"`
	Directory   bool      `json:"directory"`
}
type operationObservation struct {
	ID     string           `json:"id"`
	Intent *operationIntent `json:"intent,omitempty"`
	State  string           `json:"state"`
}

func operationPathOK(p string) bool {
	return filepath.IsAbs(p) && filepath.Clean(p) == p && filepath.Dir(p) != p
}
func operationBase(root string, create bool) (string, error) {
	return trashBaseNamed(root, create, operationJournalDir)
}

func beginOperation(root, kind, src, dst string) (string, error) {
	if !operationPathOK(src) || !operationPathOK(dst) || src == dst {
		return "", errors.New("invalid operation paths")
	}
	st, e := os.Lstat(src)
	if e != nil {
		return "", e
	}
	if !st.Mode().IsRegular() && !st.IsDir() {
		return "", errors.New("unsupported operation source")
	}
	base, e := operationBase(root, true)
	if e != nil {
		return "", e
	}
	// Synchronize the directory entry before any mutation.
	if e = syncResumeDir(root); e != nil {
		return "", e
	}
	raw, e := json.Marshal(operationIntent{kind, src, dst, time.Now().UTC(), st.Size(), st.ModTime(), st.IsDir()})
	if e != nil {
		return "", e
	}
	if len(raw) > 64<<10 {
		return "", errors.New("operation intent too large")
	}
	f, e := os.CreateTemp(base, "intent-*.json")
	if e != nil {
		return "", e
	}
	p := f.Name()
	n, e := f.Write(raw)
	if e == nil && n != len(raw) {
		e = io.ErrShortWrite
	}
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e == nil {
		e = syncResumeDir(base)
	}
	// Even incomplete intent is retained for inspection. No mutation has begun.
	if e != nil {
		return "", e
	}
	return p, nil
}
func finishOperation(p string) error {
	if e := os.Remove(p); e != nil {
		return e
	}
	return syncResumeDir(filepath.Dir(p))
}

// Paths are observations only. Refuse symlinks and aliases, and distinguish
// inaccessible parents from an observed missing leaf. Never read file contents.
func observeOperationPath(p string) (string, os.FileInfo) {
	if !operationPathOK(p) {
		return "unknown", nil
	}
	parent := filepath.Dir(p)
	real, e := filepath.EvalSymlinks(parent)
	if e != nil || filepath.Clean(real) != parent {
		return "unknown", nil
	}
	parentInfo, e := os.Stat(parent)
	if e != nil || !parentInfo.IsDir() {
		return "unknown", nil
	}
	st, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return "missing", nil
	}
	if e != nil {
		return "unknown", nil
	}
	real, e = filepath.EvalSymlinks(p)
	if e != nil || filepath.Clean(real) != p || (!st.Mode().IsRegular() && !st.IsDir()) {
		return "unknown", nil
	}
	return "present", st
}
func operationState(in operationIntent) string {
	s, ss := observeOperationPath(in.Source)
	d, ds := observeOperationPath(in.Destination)
	if s == "unknown" || d == "unknown" {
		return "unknown"
	}
	match := func(st os.FileInfo) bool {
		return st != nil && st.IsDir() == in.Directory && st.Size() == in.Size && st.ModTime().Equal(in.Modified)
	}
	switch {
	case s == "present" && d == "missing":
		if match(ss) {
			return "source_present_only"
		}
	case s == "missing" && d == "present":
		if match(ds) {
			return "destination_present_only"
		}
	case s == "present" && d == "present":
		return "both_present"
	case s == "missing" && d == "missing":
		return "neither_present"
	}
	return "attributes_changed"
}

// For simple rename, a known failure with unchanged source and absent target
// can be cleared. Otherwise keep the record, even when the caller sees error.
// Never try to undo a rename by deleting/overwriting either path.
func journalRename(root, kind, src, dst string, rename func(string, string) error, after func() error) error {
	return journalOperation(root, kind, src, dst, func() error { return rename(src, dst) }, after)
}
func journalOperation(root, kind, src, dst string, action func() error, after func() error) error {
	before, e := os.Lstat(src)
	if e != nil {
		return e
	}
	p, e := beginOperation(root, kind, src, dst)
	if e != nil {
		return fmt.Errorf("operation journal unavailable: %w", e)
	}
	if !unchanged(src, before) {
		return errors.New("source changed; operation journal retained")
	}
	if e = action(); e != nil {
		d, _ := observeOperationPath(dst)
		if d == "missing" && unchanged(src, before) {
			if ce := finishOperation(p); ce == nil {
				return e
			}
		}
		// Do not wrap a cross-device error on uncertain state: callers must not fall back to copy.
		return fmt.Errorf("operation not confirmed; journal retained: %v", e)
	}
	if e = syncTrashAfterMove(src, dst); e != nil {
		return fmt.Errorf("operation performed; synchronization failed; journal retained: %v", e)
	}
	if after != nil {
		if e = after(); e != nil {
			return fmt.Errorf("operation performed; cleanup failed; journal retained: %v", e)
		}
	}
	if e = finishOperation(p); e != nil {
		return fmt.Errorf("operation performed; journal cleanup unconfirmed: %v", e)
	}
	return nil
}

func inspectOperations(ctx context.Context, root string) ([]operationObservation, bool) {
	out := []operationObservation{}
	base, e := operationBase(root, false)
	if os.IsNotExist(e) {
		return out, false
	}
	if e != nil {
		return out, true
	}
	f, e := os.Open(base)
	if e != nil {
		return out, true
	}
	defer f.Close()
	for len(out) < 1000 {
		if ctx.Err() != nil {
			return out, true
		}
		ds, e := f.ReadDir(1)
		if e == io.EOF {
			return out, false
		}
		if e != nil {
			return out, true
		}
		if len(ds) != 1 {
			return out, true
		}
		d := ds[0]
		o := operationObservation{ID: d.Name(), State: "invalid_record"}
		if strings.HasPrefix(d.Name(), "intent-") && strings.HasSuffix(d.Name(), ".json") && d.Type().IsRegular() {
			p := filepath.Join(base, d.Name())
			st, se := d.Info()
			if se == nil && st.Size() <= 64<<10 {
				r, re := openRegularDownload(p)
				if re == nil {
					raw, re := io.ReadAll(io.LimitReader(r, 64<<10+1))
					r.Close()
					var in operationIntent
					if re == nil && len(raw) <= 64<<10 && unchanged(p, st) && decodeOperationIntent(raw, &in) {
						o.Intent = &in
						o.State = operationState(in)
					}
				}
			}
		}
		out = append(out, o)
	}
	return out, true
}

// A truncated but syntactically valid record must not acquire zero-value
// attributes and appear to describe a legitimate operation.
func decodeOperationIntent(raw []byte, in *operationIntent) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return false
	}
	for _, key := range []string{"kind", "source", "destination", "started", "size", "modified", "directory"} {
		value, ok := fields[key]
		if !ok || string(value) == "null" {
			return false
		}
	}
	return json.Unmarshal(raw, in) == nil && in.Kind != "" &&
		!in.Started.IsZero() && !in.Modified.IsZero() && in.Size >= 0 &&
		operationPathOK(in.Source) && operationPathOK(in.Destination) && in.Source != in.Destination
}
