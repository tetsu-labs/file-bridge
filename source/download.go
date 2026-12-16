package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
)

// Opt-in content verification avoids a full disk scan for ordinary downloads.
// Strong ETag enables conditional byte-range resume for clients that retain it.
func serveVerifiedDownload(w http.ResponseWriter, r *http.Request, f *os.File, st os.FileInfo) {
	if r.URL.Query().Get("verify") == "1" || r.Header.Get("If-Range") != "" {
		h := sha256.New()
		n, err := io.Copy(h, f)
		after, se := f.Stat()
		if err != nil || se != nil || n != st.Size() || after.Size() != st.Size() || !after.ModTime().Equal(st.ModTime()) {
			fail(w, 409, "ファイルが変更されました")
			return
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			fail(w, 500, "読込失敗")
			return
		}
		digest := hex.EncodeToString(h.Sum(nil))
		w.Header().Set("ETag", `"sha256-`+digest+`"`)
		w.Header().Set("X-IFB-SHA256", digest)
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}
