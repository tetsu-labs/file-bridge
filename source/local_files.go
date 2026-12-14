package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Local locations are never registered as shares or accepted by the LAN APIs.
type localLocation struct {
	Drive string `json:"drive"`
	Share string `json:"share"`
	Path  string `json:"path"`
}

func (a *app) localResolve(l localLocation, drives []storageDrive, writable bool) (string, error) {
	var root string
	if l.Drive != "" {
		if l.Share != "" {
			return "", errors.New("ambiguous location")
		}
		for _, d := range drives {
			if strings.EqualFold(l.Drive, d.Root) && (d.Kind == "fixed" || d.Kind == "removable" || d.Kind == "ram") {
				root = d.Root
				break
			}
		}
	} else if l.Share == "" {
		root = a.rootPath()
	} else if s, ok := a.shares[l.Share]; ok && (!writable || !s.ReadOnly) {
		root = s.Root
	}
	if root == "" {
		return "", errors.New("location unavailable")
	}
	p, e := resolve(root, l.Path)
	if e != nil {
		return "", e
	}
	// A drive selector can reach the same directory as a registered share.
	// Enforce read-only policy on the resolved path, regardless of the selector.
	if writable {
		for _, s := range a.shares {
			if s.ReadOnly && within(s.Root, p) {
				return "", errors.New("read-only share")
			}
		}
	}
	if a.cfg != "" && within(filepath.Dir(a.cfg), p) {
		return "", errors.New("protected folder")
	}
	return p, nil
}
func (a *app) localFilesAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "PC only")
		return
	}
	a.localFiles(w, r, storageDrives())
}
func (a *app) localFiles(w http.ResponseWriter, r *http.Request, drives []storageDrive) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	q := r.URL.Query()
	op := q.Get("op")
	if op == "trash-list" || op == "trash-put" || op == "trash-restore" {
		a.localTrash(w, r, drives, op)
		return
	}
	if r.Method == http.MethodGet && (op == "list" || op == "download") {
		if q.Get("drive") == "" {
			fail(w, 400, "drive required")
			return
		}
		l := localLocation{Drive: q.Get("drive"), Path: q.Get("path")}
		p, e := a.localResolve(l, drives, false)
		if e != nil {
			fail(w, 403, "location unavailable")
			return
		}
		if op == "download" {
			f, e := openRegularDownload(p)
			if e != nil {
				fail(w, 404, "file unavailable")
				return
			}
			defer f.Close()
			st, e := f.Stat()
			if e != nil || !st.Mode().IsRegular() {
				fail(w, 400, "regular file required")
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+percent(st.Name()))
			serveVerifiedDownload(w, r, f, st)
			return
		}
		ds, e := os.ReadDir(p)
		if e != nil {
			fail(w, 403, "folder unavailable")
			return
		}
		out := []entry{}
		for _, d := range ds {
			if !validName(d.Name()) {
				continue
			}
			child := l
			child.Path = strings.TrimPrefix(l.Path+"/"+d.Name(), "/")
			if _, e := a.localResolve(child, drives, false); e != nil {
				continue
			}
			st, e := d.Info()
			if e == nil && (st.IsDir() || st.Mode().IsRegular()) {
				out = append(out, entry{d.Name(), st.IsDir(), st.Size(), st.ModTime()})
			}
		}
		reply(w, 200, out)
		return
	}
	if r.Method != http.MethodPost || (op != "copy" && op != "mkdir" && op != "rename" && op != "move") {
		fail(w, 405, "unsupported operation")
		return
	}
	if a.active > 0 {
		fail(w, 409, "transfer active")
		return
	}
	var in struct {
		Source           localLocation `json:"source"`
		Destination      localLocation `json:"destination"`
		Name             string        `json:"name"`
		Expected         *entry        `json:"expected"`
		AllowCrossVolume bool          `json:"allowCrossVolume"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "invalid request")
		return
	}
	if in.Source.Drive == "" && in.Destination.Drive == "" {
		fail(w, 400, "local drive required")
		return
	}
	if op == "rename" {
		if in.Source.Drive == "" || in.Source.Path == "" || in.Expected == nil || !validName(in.Name) {
			fail(w, 400, "invalid rename")
			return
		}
		src, err := a.localResolve(in.Source, drives, true)
		if err != nil || configOverlap(a.cfg, src) {
			fail(w, 403, "source unavailable or protected")
			return
		}
		st, err := os.Lstat(src)
		if err != nil || !localMatches(st, in.Expected) || (!st.Mode().IsRegular() && !st.IsDir()) {
			fail(w, 409, "source changed or unsupported")
			return
		}
		dst := filepath.Join(filepath.Dir(src), in.Name)
		if configOverlap(a.cfg, dst) || !unchanged(src, st) {
			fail(w, 409, "protected or changed")
			return
		}
		if a.localMoveProtected(src) {
			fail(w, 403, "configured folder protected")
			return
		}
		if err = localMoveChecked(r.Context(), a.rootPath(), "local-rename", src, dst, st, nil); err != nil {
			fail(w, 409, err.Error())
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	dst, e := a.localResolve(in.Destination, drives, true)
	if e != nil {
		fail(w, 403, "destination unavailable")
		return
	}
	st, e := os.Stat(dst)
	if e != nil || !st.IsDir() {
		fail(w, 400, "folder required")
		return
	}
	if op == "mkdir" {
		if !validName(in.Name) {
			fail(w, 400, "invalid name")
			return
		}
		e = os.Mkdir(filepath.Join(dst, in.Name), 0700)
	} else {
		if in.Source.Path == "" || in.Expected == nil {
			fail(w, 400, "source and expected attributes required")
			return
		}
		src, x := a.localResolve(in.Source, drives, op == "move")
		if x != nil || configOverlap(a.cfg, src) {
			fail(w, 403, "source unavailable or protected")
			return
		}
		s, x := os.Lstat(src)
		if x != nil || !localMatches(s, in.Expected) || (!s.IsDir() && !s.Mode().IsRegular()) {
			fail(w, 409, "source changed or not a regular file")
			return
		}
		target := filepath.Join(dst, s.Name())
		if configOverlap(a.cfg, target) {
			fail(w, 403, "protected destination")
			return
		}
		if op == "move" {
			if a.localMoveProtected(src) {
				fail(w, 403, "configured folder protected")
				return
			}
			e = localMoveChecked(r.Context(), a.rootPath(), "local-move", src, target, s, nil)
			if e != nil && crossDevice(e) && s.Mode().IsRegular() && in.Source.Drive != "" && in.AllowCrossVolume {
				e = a.localCrossMove(r.Context(), in.Source, drives, src, target, s)
			}
		} else if s.IsDir() {
			e = localCopyTree(r.Context(), src, target)
		} else {
			e = protectedCopy(r.Context(), src, target)
		}
	}
	if e != nil {
		fail(w, 409, e.Error())
		return
	}
	reply(w, 200, map[string]bool{"ok": true})
}

func localMatches(s os.FileInfo, expected *entry) bool {
	return expected != nil && s.Name() == expected.Name && s.IsDir() == expected.Dir && s.Size() == expected.Size && s.ModTime().Equal(expected.Modified)
}

// Keep source intact on failure; refuse internal state, links and existing destinations.
func localCopyTree(ctx context.Context, src, dst string) error {
	return copyDirectory(ctx, src, dst)
}

// Only same-filesystem moves are supported: never delete a source after a copy.
func localMoveChecked(ctx context.Context, root, kind, src, dst string, st os.FileInfo, after func() error) error {
	if within(src, dst) {
		return errors.New("same location or descendant")
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		return errors.New("destination exists or unavailable")
	}
	if st.IsDir() {
		if err := walkDirectory(ctx, src, func(string, os.FileInfo) error { return nil }); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !unchanged(src, st) {
		return errors.New("source changed")
	}
	return journalRename(root, kind, src, dst, localRenameNoReplace, after)
}

// Do not relocate a configured storage root or any ancestor of one.
func (a *app) localMoveProtected(src string) bool {
	if localSystemProtected(src) || within(src, a.rootPath()) {
		return true
	}
	for _, s := range a.shares {
		if within(src, s.Root) {
			return true
		}
	}
	return false
}
