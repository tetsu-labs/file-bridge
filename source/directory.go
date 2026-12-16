package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Refuse internal state and links rather than silently omitting user data.
func walkDirectory(ctx context.Context, root string, visit func(string, os.FileInfo) error) error {
	count := 0
	return filepath.Walk(root, func(p string, st os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if e = ctx.Err(); e != nil {
			return e
		}
		count++
		if count > 100000 {
			return errors.New("項目数上限")
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if rel != "." && !validName(st.Name()) {
			return errors.New("内部管理項目または無効な名前")
		}
		real, e := filepath.EvalSymlinks(p)
		if e != nil || filepath.Clean(real) != filepath.Clean(p) || (!st.IsDir() && !st.Mode().IsRegular()) {
			return errors.New("リンク・特殊ファイルは対象外")
		}
		return visit(rel, st)
	})
}
func copyDirectory(ctx context.Context, src, dst string) error {
	if within(src, dst) {
		return errors.New("自身または配下にはコピーできません")
	}
	var total int64
	if e := walkDirectory(ctx, src, func(_ string, st os.FileInfo) error {
		if st.Mode().IsRegular() {
			if st.Size() > int64(^uint64(0)>>1)-total {
				return errors.New("容量上限")
			}
			total += st.Size()
		}
		return nil
	}); e != nil {
		return e
	}
	if e := checkSpace(filepath.Dir(dst), total); e != nil {
		return e
	}
	// Stage in the destination volume, with a reserved name hidden from normal file listings.
	// On failure retain the staging tree for manual recovery, never recursively delete it.
	stage, e := os.MkdirTemp(filepath.Dir(dst), ".ifb-upload-tree-")
	if e != nil {
		return e
	}
	e = walkDirectory(ctx, src, func(rel string, st os.FileInfo) error {
		if rel == "." {
			return nil
		}
		to := filepath.Join(stage, rel)
		if st.IsDir() {
			return os.Mkdir(to, 0700)
		}
		return protectedCopy(ctx, filepath.Join(src, rel), to)
	})
	if e != nil {
		return e
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	return renameNoReplace(stage, dst)
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *cancelReader) Read(b []byte) (int, error) {
	if e := c.ctx.Err(); e != nil {
		return 0, e
	}
	return c.r.Read(b)
}
