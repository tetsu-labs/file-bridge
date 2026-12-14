package main

import (
	"strings"
	"testing"
)

func TestLanguageAssets(t *testing.T) {
	ja, err := assets.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	en, err := assets.ReadFile("index_en.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		page     string
		expected []string
	}{
		{string(ja), []string{`lang="ja"`, `href="/?lang=en"`, `件選択中`, `id="dualSelection"`}},
		{string(en), []string{`lang="en"`, `href="/?lang=ja"`, `Copy to other pane`, `English preview:`, `id="dualSelection"`}},
	} {
		for _, want := range v.expected {
			if !strings.Contains(v.page, want) {
				t.Fatalf("missing %s", want)
			}
		}
	}
}
