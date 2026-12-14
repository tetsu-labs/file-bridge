package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
)

func unchanged(path string, before os.FileInfo) bool {
	now, e := os.Lstat(path)
	return e == nil && os.SameFile(before, now) && now.Size() == before.Size() && now.ModTime().Equal(before.ModTime()) && now.Mode() == before.Mode()
}
func checkSpace(dir string, size int64) error {
	if free, ok := availableBytes(dir); ok && size >= 0 && uint64(size) > free {
		return errors.New("保存先の空き容量不足")
	}
	return nil
}
func fileDigest(ctx context.Context, path string) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, &cancelReader{ctx, f})
	return h.Sum(nil), e
}

// The final name is not exposed until the copy is flushed and verified.
func protectedCopy(ctx context.Context, src, dst string) error {
	st, e := os.Lstat(src)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() {
		return errors.New("通常ファイルのみ")
	}
	if e = checkSpace(filepath.Dir(dst), st.Size()); e != nil {
		return e
	}
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	actual, e := f.Stat()
	if e != nil || !os.SameFile(st, actual) {
		return errors.New("元ファイル変更")
	}
	g, e := os.CreateTemp(filepath.Dir(dst), ".ifb-upload-copy-*")
	if e != nil {
		return e
	}
	tmp := g.Name()
	defer os.Remove(tmp)
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(g, h), &cancelReader{ctx, f})
	if e == nil && n != st.Size() {
		e = errors.New("元ファイル容量変更")
	}
	if e == nil {
		e = g.Sync()
	}
	ce := g.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	got, e := fileDigest(ctx, tmp)
	if e != nil {
		return e
	}
	if !bytes.Equal(got, h.Sum(nil)) || !unchanged(src, st) {
		return errors.New("コピー検証失敗または元ファイル変更")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	if e = os.Chtimes(tmp, st.ModTime(), st.ModTime()); e != nil {
		return e
	}
	return publishFile(tmp, dst)
}

// Preserve the original in the source-side trash after verifying both copies.
func protectedMove(ctx context.Context, root, src, dst string) error {
	return journalOperation(root, "copy-then-trash", src, dst, func() error { return protectedMoveImpl(ctx, root, src, dst) }, nil)
}
func protectedMoveImpl(ctx context.Context, root, src, dst string) error {
	st, e := os.Lstat(src)
	if e != nil {
		return e
	}
	if e = protectedCopy(ctx, src, dst); e != nil {
		return e
	}
	a, e := fileDigest(ctx, src)
	if e != nil {
		return e
	}
	b, e := fileDigest(ctx, dst)
	if e != nil {
		return e
	}
	if !bytes.Equal(a, b) || !unchanged(src, st) {
		return errors.New("コピー済み・元ファイル変更のため移動中止")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	return trashPut(root, src)
}

// Cross-volume fallback preserves the source in trash after verifying the tree.
func protectedDirectoryMove(ctx context.Context, root, src, dst string) error {
	return journalOperation(root, "tree-copy-then-trash", src, dst, func() error { return protectedDirectoryMoveImpl(ctx, root, src, dst) }, nil)
}
func protectedDirectoryMoveImpl(ctx context.Context, root, src, dst string) error {
	if e := copyDirectory(ctx, src, dst); e != nil {
		return e
	}
	count := 0
	e := walkDirectory(ctx, src, func(rel string, st os.FileInfo) error {
		count++
		to := filepath.Join(dst, rel)
		other, e := os.Lstat(to)
		if e != nil {
			return e
		}
		if st.IsDir() != other.IsDir() {
			return errors.New("フォルダー構造不一致")
		}
		if st.IsDir() {
			return nil
		}
		if !other.Mode().IsRegular() || st.Size() != other.Size() {
			return errors.New("ファイル属性不一致")
		}
		a, e := fileDigest(ctx, filepath.Join(src, rel))
		if e != nil {
			return e
		}
		b, e := fileDigest(ctx, to)
		if e != nil {
			return e
		}
		if !bytes.Equal(a, b) || !unchanged(filepath.Join(src, rel), st) {
			return errors.New("元ファイル変更または検証不一致")
		}
		return nil
	})
	if e != nil {
		return e
	}
	actual := 0
	e = walkDirectory(ctx, dst, func(string, os.FileInfo) error { actual++; return nil })
	if e != nil {
		return e
	}
	if actual != count {
		return errors.New("項目数不一致")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	return trashPut(root, src)
}
