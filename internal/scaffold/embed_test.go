package scaffold

import (
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedTemplate(t *testing.T) {
	if _, err := fs.Stat(assets, "_assets/template/go.mod.tmpl"); err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedAssetsContainNoLegacyTemplateReferences(t *testing.T) {
	err := fs.WalkDir(assets, "_assets", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if strings.Contains(path, ".craft") {
			t.Errorf("embedded assets contain legacy .craft path %s", path)
		}
		if entry.IsDir() {
			return nil
		}

		data, err := fs.ReadFile(assets, path)
		if err != nil {
			return err
		}
		if strings.Contains(string(data), "golang-clean-architecture") {
			t.Errorf("embedded asset %s references golang-clean-architecture", path)
		}

		return nil
	})
	if err != nil {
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
