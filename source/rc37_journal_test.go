package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRC37IncompleteJournal(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "a"), filepath.Join(root, "b")
	rc30Write(t, src, "")
	p, err := beginOperation(root, "rename", src, dst)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"kind", "source", "destination", "started", "size", "modified", "directory"} {
		t.Run(key, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatal(err)
			}
			delete(fields, key)
			b, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			rc30Write(t, p, string(b))
			rc31Report(t, root, "invalid_record")
			fields[key] = json.RawMessage("null")
			b, err = json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			rc30Write(t, p, string(b))
			rc31Report(t, root, "invalid_record")
			rc30Read(t, src, "")
		})
	}
	rc30Write(t, p, string(raw))
	rc31Report(t, root, "source_present_only")
}

func TestRC37NonDirectoryParent(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "file")
	rc30Write(t, parent, "keep")
	if state, _ := observeOperationPath(filepath.Join(parent, "child")); state != "unknown" {
		t.Fatal("non-directory parent classified as", state)
	}
	rc30Read(t, parent, "keep")
}
