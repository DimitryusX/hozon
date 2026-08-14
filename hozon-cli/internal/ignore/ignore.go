package ignore

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"
)

// Matcher decides whether a relative path should be ignored.
type Matcher struct {
	gi *gitignore.GitIgnore
}

// Load reads .hozonignore from rootDir if present.
// Missing file is not an error — returns a matcher that ignores nothing.
func Load(rootDir string) (*Matcher, error) {
	path := filepath.Join(rootDir, ".hozonignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Matcher{}, nil
		}
		return nil, err
	}
	lines := parseLines(string(data))
	if len(lines) == 0 {
		return &Matcher{}, nil
	}
	gi := gitignore.CompileIgnoreLines(lines...)
	return &Matcher{gi: gi}, nil
}

func parseLines(content string) []string {
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := sc.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// Match returns true if relPath (slash-separated, relative to root) should be ignored.
// The .hozonignore file itself is never ignored.
func (m *Matcher) Match(relPath string) bool {
	relPath = filepath.ToSlash(relPath)
	if relPath == ".hozonignore" {
		return false
	}
	if m == nil || m.gi == nil {
		return false
	}
	if m.gi.MatchesPath(relPath) {
		return true
	}
	// Directory patterns like "node_modules/" often require a trailing slash.
	if !strings.HasSuffix(relPath, "/") && m.gi.MatchesPath(relPath+"/") {
		return true
	}
	return false
}
