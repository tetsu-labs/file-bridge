package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRC36VersionedTrashRejectsMissingDigest(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	rc30Write(t, p, "original")
	if err := trashPut(root, p); err != nil {
		t.Fatal(err)
	}
	m, data := rc30Item(t, root)
	if m.Version != 1 {
		t.Fatal("new item missing schema version")
	}
	meta := filepath.Join(filepath.Dir(data), "meta.json")
	original, err := os.ReadFile(meta)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{root: root}
	for _, value := range []string{"missing", "null", "empty", "unknown-version", "oversized"} {
		t.Run(value, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(original, &fields); err != nil {
				t.Fatal(err)
			}
			switch value {
			case "missing":
				delete(fields, "integrity")
			case "null":
				fields["integrity"] = json.RawMessage("null")
			case "empty":
				fields["integrity"] = json.RawMessage(`""`)
			case "unknown-version":
				fields["version"] = json.RawMessage("2")
			}
			raw, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			if value == "oversized" {
				raw = append(raw, []byte(strings.Repeat(" ", 64<<10))...)
			}
			rc30Write(t, meta, string(raw))
			if got := rc30Restore(a, m.ID); got == 200 {
				t.Fatal("invalid metadata restored")
			}
			rc30Read(t, data, "original")
			if _, err := os.Lstat(p); !os.IsNotExist(err) {
				t.Fatal("destination unexpectedly exists", err)
			}
		})
	}
	rc30Write(t, meta, string(original))
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal("valid retry failed", got)
	}
	rc30Read(t, p, "original")
}
