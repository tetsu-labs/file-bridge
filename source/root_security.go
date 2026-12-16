package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Internal state must not become a new share root, including descendants.
func insideTransferState(p string) bool {
	for p = filepath.Clean(p); ; p = filepath.Dir(p) {
		name := strings.ToLower(filepath.Base(p))
		if name == trashDir || strings.HasPrefix(name, ".ifb-upload-") {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}

// Resolve custom TLS files before exposing any network routes. The paths are
// immutable for the lifetime of this server. The public certificate is also
// excluded from shares to avoid accidental management of TLS material.
func canonicalTLSPaths(paths ...string) ([]string, error) {
	var out []string
	for _, path := range paths {
		if path == "" {
			continue
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		real, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		st, err := os.Stat(real)
		if err != nil {
			return nil, err
		}
		if !st.Mode().IsRegular() {
			return nil, errors.New("TLS material must be a regular file")
		}
		out = append(out, real)
	}
	return out, nil
}

func (a *app) validateSharedRoot(root string) error {
	if !filepath.IsAbs(root) || filepath.Dir(root) == root || insideTransferState(root) || configOverlap(a.cfg, root) {
		return errors.New("root overlaps protected storage or is invalid")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil || filepath.Clean(real) != filepath.Clean(root) {
		return errors.New("root is not canonical")
	}
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return errors.New("root must be an existing directory")
	}
	for _, p := range a.protectedTLSPaths {
		if within(root, p) {
			return errors.New("root contains TLS material")
		}
	}
	return nil
}

// Reapply registration constraints on startup. Do not silently discard a
// read-only share or accept a writable alias to it after a root change.
func (a *app) loadValidatedShares() error {
	next := map[string]share{}
	if a.cfg != "" {
		path := a.cfg + ".shares.json"
		st, err := os.Lstat(path)
		if err == nil {
			// Do not follow symlinks, open special files, or read unbounded
			// configuration data before enforcing saved access policies.
			const maxShareConfig = 4 << 20
			if !st.Mode().IsRegular() || st.Size() > maxShareConfig {
				return errors.New("unsafe saved share configuration")
			}
			f, err := openRegularDownload(path)
			if err != nil {
				return err
			}
			b, readErr := io.ReadAll(io.LimitReader(f, maxShareConfig+1))
			closeErr := f.Close()
			if readErr != nil || closeErr != nil || len(b) > maxShareConfig || !unchanged(path, st) {
				return errors.New("saved share configuration unreadable or changed")
			}
			if err = json.Unmarshal(b, &next); err != nil || next == nil {
				return errors.New("invalid saved share JSON")
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	for key, s := range next {
		if !validName(key) || key != s.Name || a.validateSharedRoot(s.Root) != nil || within(a.rootPath(), s.Root) || within(s.Root, a.rootPath()) {
			return fmt.Errorf("invalid or overlapping saved share %q", key)
		}
		for other, v := range next {
			if other != key && (within(s.Root, v.Root) || within(v.Root, s.Root)) {
				return fmt.Errorf("overlapping saved shares %q and %q", key, other)
			}
		}
	}
	a.shares = next
	return nil
}

// Reject special files before opening; also detect a replacement between
// Lstat and open. Does not claim atomic protection from hostile local edits.
func openRegularDownload(path string) (*os.File, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, errors.New("regular file required")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		f.Close()
		return nil, errors.New("file changed")
	}
	return f, nil
}
