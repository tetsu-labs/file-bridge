package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Resolve only beneath an existing, validated destination. Validate all components
// before creating anything; do not follow symlinks or accept Windows device names.
func uploadFolder(root, rel, sub string, create bool) (string, string, error) {
	dir, err := resolve(root, rel)
	if err != nil {
		return "", "", err
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return "", "", errors.New("保存先がフォルダーではありません")
	}
	if sub == "" {
		return dir, rel, nil
	}
	parts := strings.Split(sub, "/")
	if len(sub) > 4096 || len(parts) > 32 {
		return "", "", errors.New("フォルダー階層が長すぎます")
	}
	for _, p := range parts {
		if !validName(p) {
			return "", "", errors.New("不正なフォルダー名")
		}
	}
	for _, p := range parts {
		if rel == "" {
			rel = p
		} else {
			rel += "/" + p
		}
		next := filepath.Join(dir, p)
		if _, err = os.Lstat(next); os.IsNotExist(err) && create {
			if err = os.Mkdir(next, 0700); err != nil && !os.IsExist(err) {
				return "", "", err
			}
		} else if err != nil {
			return "", "", err
		}
		dir, err = resolve(root, rel)
		if err != nil {
			return "", "", err
		}
		st, err = os.Stat(dir)
		if err != nil || !st.IsDir() {
			return "", "", errors.New("フォルダー名が既存ファイルと衝突しています")
		}
	}
	return dir, rel, nil
}

// A filename/size match alone is never sufficient. Do not follow links or hash
// special files. Existing bytes are read and hashed each time, not cached.
func identicalDestination(root, rel, name string, total int64, digest string) bool {
	if rel != "" {
		rel += "/"
	}
	rel += name
	p, err := resolve(root, rel)
	if err != nil {
		return false
	}
	st, err := os.Lstat(p)
	if err != nil || !st.Mode().IsRegular() || st.Size() != total {
		return false
	}
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, total+1))
	if err != nil || n != total || hex.EncodeToString(h.Sum(nil)) != digest {
		return false
	}
	after, err := os.Lstat(p)
	return err == nil && os.SameFile(st, after) && after.Size() == total && after.ModTime().Equal(st.ModTime())
}
