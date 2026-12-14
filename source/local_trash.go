package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Separate from the share trash; the reserved prefix is rejected by validName.
const localTrashDir = ".ifb-upload-local-trash"

func insideLocalTrash(p string) bool {
	for p = filepath.Clean(p); ; p = filepath.Dir(p) {
		if strings.EqualFold(filepath.Base(p), localTrashDir) {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}

func (a *app) localTrashRoot(drive string, drives []storageDrive) (string, error) {
	if drive == "" {
		return "", errors.New("drive required")
	}
	for _, d := range drives {
		if strings.EqualFold(d.Root, drive) && (d.Kind == "fixed" || d.Kind == "removable") {
			root, e := a.localResolve(localLocation{Drive: d.Root}, drives, true)
			if e != nil {
				return "", e
			}
			base := filepath.Join(root, localTrashDir)
			if configOverlap(a.cfg, base) || within(base, a.rootPath()) {
				return "", errors.New("protected trash location")
			}
			for _, s := range a.shares {
				if within(base, s.Root) {
					return "", errors.New("protected trash location")
				}
			}
			return root, nil
		}
	}
	return "", errors.New("local fixed or removable drive required")
}

// Caller holds fsMu. No copy/delete fallback: data stays on the source volume.
func (a *app) localTrashPut(ctx context.Context, root, src string, before os.FileInfo) error {
	if !within(root, src) || filepath.Clean(root) == filepath.Clean(src) || configOverlap(a.cfg, src) || a.localMoveProtected(src) || insideLocalTrash(src) {
		return errors.New("protected source")
	}
	if before.IsDir() {
		if e := walkDirectory(ctx, src, func(string, os.FileInfo) error { return nil }); e != nil {
			return e
		}
	} else if !before.Mode().IsRegular() {
		return errors.New("unsupported file")
	}
	rel, e := filepath.Rel(root, src)
	if e != nil || !validTrashPath(filepath.ToSlash(rel)) {
		return errors.New("invalid trash path")
	}
	base, e := trashBaseNamed(root, true, localTrashDir)
	if e != nil {
		return e
	}
	var b [16]byte
	if _, e = rand.Read(b[:]); e != nil {
		return e
	}
	id := hex.EncodeToString(b[:])
	dir := filepath.Join(base, id)
	if e = os.Mkdir(dir, 0700); e != nil {
		return e
	}
	dataPath := filepath.Join(dir, "data")
	metaPath := filepath.Join(dir, "meta.json")
	// If an uncertain rename left data, retain both data and recovery metadata.
	defer func() {
		if _, err := os.Lstat(dataPath); os.IsNotExist(err) && unchanged(src, before) {
			os.Remove(metaPath)
			os.Remove(dir)
		}
	}()
	meta := trashItem{ID: id, Path: filepath.ToSlash(rel), Deleted: time.Now()}
	raw, e := json.Marshal(meta)
	if e != nil {
		return e
	}
	f, e := os.OpenFile(metaPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	n, e := f.Write(raw)
	if e == nil && n != len(raw) {
		e = io.ErrShortWrite
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	if e = syncTrashBeforeMove(root, base, dir); e != nil {
		return e
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	if !unchanged(src, before) {
		return errors.New("source changed")
	}
	return journalRename(a.rootPath(), "local-trash-put", src, dataPath, localRenameNoReplace, nil)
}

func (a *app) localTrash(w http.ResponseWriter, r *http.Request, drives []storageDrive, op string) {
	if op == "trash-list" {
		if r.Method != "GET" {
			fail(w, 405, "GET required")
			return
		}
		root, e := a.localTrashRoot(r.URL.Query().Get("drive"), drives)
		if e != nil {
			fail(w, 403, e.Error())
			return
		}
		base, e := trashBaseNamed(root, false, localTrashDir)
		items := []trashItem{}
		if os.IsNotExist(e) {
			reply(w, 200, items)
			return
		}
		if e != nil {
			fail(w, 409, e.Error())
			return
		}
		ds, e := os.ReadDir(base)
		if e != nil {
			fail(w, 409, e.Error())
			return
		}
		for _, d := range ds {
			if m, e := trashRead(base, d.Name()); e == nil {
				items = append(items, m)
			}
		}
		reply(w, 200, items)
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "POST required")
		return
	}
	if a.active > 0 {
		fail(w, 409, "transfer active")
		return
	}
	var in struct {
		Source   localLocation `json:"source"`
		Expected *entry        `json:"expected"`
		ID       string        `json:"id"`
	}
	if decode(w, r, &in) != nil || in.Source.Share != "" {
		fail(w, 400, "invalid request")
		return
	}
	root, e := a.localTrashRoot(in.Source.Drive, drives)
	if e != nil {
		fail(w, 403, e.Error())
		return
	}
	if op == "trash-put" {
		if in.Source.Path == "" || in.Expected == nil {
			fail(w, 400, "source required")
			return
		}
		src, e := a.localResolve(in.Source, drives, true)
		if e != nil || configOverlap(a.cfg, src) || a.localMoveProtected(src) {
			fail(w, 403, "protected or unavailable")
			return
		}
		st, e := os.Lstat(src)
		if e != nil || !localMatches(st, in.Expected) {
			fail(w, 409, "source changed")
			return
		}
		if e = a.localTrashPut(r.Context(), root, src, st); e != nil {
			fail(w, 409, e.Error())
			return
		}
	} else {
		base, e := trashBaseNamed(root, false, localTrashDir)
		if e != nil {
			fail(w, 404, "trash unavailable")
			return
		}
		m, e := trashRead(base, in.ID)
		if e != nil {
			fail(w, 404, "item unavailable")
			return
		}
		parts := strings.Split(m.Path, "/")
		name := parts[len(parts)-1]
		if !validName(name) {
			fail(w, 409, "invalid original name")
			return
		}
		parent, e := a.localResolve(localLocation{Drive: in.Source.Drive, Path: strings.Join(parts[:len(parts)-1], "/")}, drives, true)
		if e != nil {
			fail(w, 409, "original parent unavailable")
			return
		}
		dst := filepath.Join(parent, name)
		if configOverlap(a.cfg, dst) || a.localMoveProtected(dst) {
			fail(w, 403, "protected destination")
			return
		}
		dir := filepath.Join(base, m.ID)
		src := filepath.Join(dir, "data")
		st, e := os.Lstat(src)
		if e != nil || (!st.IsDir() && !st.Mode().IsRegular()) {
			fail(w, 409, "unsupported trash item")
			return
		}
		if e = localMoveChecked(r.Context(), a.rootPath(), "local-trash-restore", src, dst, st, func() error { return finishTrashRestore(src, dst, dir) }); e != nil {
			fail(w, 409, e.Error())
			return
		}
	}
	reply(w, 200, map[string]bool{"ok": true})
}

// Cross-volume move is explicitly opted into, ordinary files only. The original
// is kept in the source-volume local trash after both primary data streams match.
func (a *app) localCrossMove(ctx context.Context, l localLocation, drives []storageDrive, src, dst string, st os.FileInfo) error {
	return journalOperation(a.rootPath(), "local-copy-then-trash", src, dst, func() error { return a.localCrossMoveImpl(ctx, l, drives, src, dst, st) }, nil)
}
func (a *app) localCrossMoveImpl(ctx context.Context, l localLocation, drives []storageDrive, src, dst string, st os.FileInfo) error {
	root, e := a.localTrashRoot(l.Drive, drives)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || !unchanged(src, st) {
		return errors.New("source changed or unsupported")
	}
	if _, e = trashBaseNamed(root, true, localTrashDir); e != nil {
		return e
	}
	if e = protectedCopy(ctx, src, dst); e != nil {
		return e
	}
	keep := func(err error) error {
		return fmt.Errorf("destination copied; source retained or recoverable; move not confirmed: %w", err)
	}
	target, e := os.Lstat(dst)
	if e != nil {
		return keep(e)
	}
	h1, e := fileDigest(ctx, src)
	if e != nil {
		return keep(e)
	}
	h2, e := fileDigest(ctx, dst)
	if e != nil {
		return keep(e)
	}
	if !bytes.Equal(h1, h2) || !unchanged(src, st) || !unchanged(dst, target) {
		return keep(errors.New("verification failed or file changed"))
	}
	if e = a.localTrashPut(ctx, root, src, st); e != nil {
		return keep(e)
	}
	return nil
}
