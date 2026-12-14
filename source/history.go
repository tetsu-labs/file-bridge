package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type transferRecord struct {
	Check  *fileCheck    `json:"check,omitempty"`
	Recipe *recipeResult `json:"recipe,omitempty"`
	Time   time.Time     `json:"time"`
	Name   string        `json:"name"`
	Share  string        `json:"share"`
	Path   string        `json:"path"`
	Size   int64         `json:"size"`
	SHA256 string        `json:"sha256"`
}

// Called with fsMu held.
func (a *app) recordTransfer(t transferRecord) {
	a.history = append(a.history, t)
	if len(a.history) > 1000 {
		a.history = a.history[len(a.history)-1000:]
	}
	if e := a.saveHistory(); e != nil {
		a.historyError = e.Error()
		log.Printf("History save failed: %v", e)
	} else {
		a.historyError = ""
	}
}
func (a *app) historyAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "PC本体のみ")
		return
	}
	if r.Method != "GET" {
		fail(w, 405, "操作不可")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	out := append([]transferRecord{}, a.history...)
	if a.historyError != "" {
		w.Header().Set("X-IFB-History-Warning", "persistence failure")
	}
	if r.URL.Query().Get("export") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="transfer-history.json"`)
	}
	reply(w, 200, out)
}

func (a *app) loadHistory() {
	if a.cfg == "" {
		return
	}
	b, e := os.ReadFile(a.cfg + ".history.json")
	if os.IsNotExist(e) {
		return
	}
	if e == nil {
		e = json.Unmarshal(b, &a.history)
	}
	if e != nil {
		a.history = nil
		a.historyError = e.Error()
		log.Printf("History read failed: %v", e)
	}
	if len(a.history) > 1000 {
		a.history = a.history[len(a.history)-1000:]
	}
}
func (a *app) saveHistory() error {
	if a.cfg == "" {
		return nil
	}
	dst := a.cfg + ".history.json"
	b, e := json.MarshalIndent(a.history, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(dst), ".history-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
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
	return os.Rename(f.Name(), dst)
}
