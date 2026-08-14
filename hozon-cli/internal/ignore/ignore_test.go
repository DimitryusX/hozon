package ignore_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DimitryusX/hozon/hozon-cli/internal/ignore"
)

func TestHozonIgnore(t *testing.T) {
	dir := t.TempDir()
	content := `
# comment
.git/
node_modules/
*.log
build/cache/
.env
`
	if err := os.WriteFile(filepath.Join(dir, ".hozonignore"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := ignore.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{
		".hozonignore":        false,
		"src/main.go":         false,
		".git/config":         true,
		".git":                true,
		"node_modules/x/y.js": true,
		"node_modules":        true,
		"app.log":             true,
		"build/cache/a":       true,
		"build/out":           false,
		".env":                true,
	}
	for path, want := range cases {
		if got := m.Match(path); got != want {
			t.Fatalf("%s: got %v want %v", path, got, want)
		}
	}
}

func TestMissingIgnore(t *testing.T) {
	m, err := ignore.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if m.Match("anything") {
		t.Fatal("should not ignore")
	}
}
