package scaffold

import (
	"io/fs"
	"testing"
)

func TestEmbeddedTemplate(t *testing.T) {
	if _, err := fs.Stat(assets, "_assets/template/go.mod.tmpl"); err != nil {
		t.Fatal(err)
	}
}

func TestIgnoredSkipsLocalArtifacts(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{".env", true},
		{"tmp", true},
		{"tmp/main", true},
		{".claude/settings.local.json", true},
		{".claude/settings.json", false},
		{".claude/commands/review.md", false},
		{"internal/tmp/file.go", false},
		{"cmd/app/main.go", false},
	}
	for _, tc := range cases {
		if got := ignored(tc.path); got != tc.want {
			t.Errorf("ignored(%q) = %t, want %t", tc.path, got, tc.want)
		}
	}
}
