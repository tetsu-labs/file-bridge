package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

// Digest the primary data streams and relative tree structure in lexical walk
// order. JSON records provide unambiguous framing; empty directories count.
// This is an integrity check, not a signed manifest or filesystem snapshot.
func trashDigest(ctx context.Context, root string) (string, error) {
	h := sha256.New()
	enc := json.NewEncoder(h)
	err := walkDirectory(ctx, root, func(rel string, st os.FileInfo) error {
		rel = filepath.ToSlash(rel)
		if !utf8.ValidString(rel) {
			return errors.New("invalid UTF-8 in trash tree")
		}
		if st.IsDir() {
			return enc.Encode([]string{"dir", rel})
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil || !actual.Mode().IsRegular() || !os.SameFile(actual, st) {
			return errors.New("trash file changed before reading")
		}
		fh := sha256.New()
		n, err := io.Copy(fh, &cancelReader{ctx, f})
		if err != nil {
			return err
		}
		if n != st.Size() || !unchanged(p, st) {
			return errors.New("trash file changed while reading")
		}
		return enc.Encode([]string{"file", rel, hex.EncodeToString(fh.Sum(nil))})
	})
	if err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	return "sha256-tree-v1:" + hex.EncodeToString(h.Sum(nil)), nil
}

func verifyTrashIntegrity(ctx context.Context, src string, m trashItem) (os.FileInfo, error) {
	st, err := validateTrashData(ctx, src)
	if err != nil {
		return nil, err
	}
	// Pre-RC34 items have no digest; preserve their legacy restore behavior.
	if m.Integrity != "" {
		got, err := trashDigest(ctx, src)
		if err != nil {
			return nil, err
		}
		if got != m.Integrity || !unchanged(src, st) {
			return nil, errors.New("trash integrity mismatch; data retained")
		}
	}
	return st, nil
}
