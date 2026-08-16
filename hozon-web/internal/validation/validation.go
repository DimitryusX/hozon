package validation

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	snapshotNameRe = regexp.MustCompile(`^[\p{L}\p{N}._-]+$`)
	userNameRe     = regexp.MustCompile(`^[a-z0-9]+$`)
)

const (
	MinSnapshotNameLen = 1
	MaxSnapshotNameLen = 120
	MinUserNameLen     = 3
	MaxUserNameLen     = 32
)

func ValidateSnapshotName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("snapshot name is required")
	}
	n := utf8.RuneCountInString(name)
	if n < MinSnapshotNameLen || n > MaxSnapshotNameLen {
		return fmt.Errorf("snapshot name must be %d–%d characters", MinSnapshotNameLen, MaxSnapshotNameLen)
	}
	if !snapshotNameRe.MatchString(name) {
		return fmt.Errorf("snapshot name may only contain letters, digits, dot, underscore, and hyphen")
	}
	return nil
}

// SanitizeFolderName cleans a folder name for use in an automatic snapshot name.
func SanitizeFolderName(folder string) string {
	base := filepath.Base(folder)
	if base == "." || base == string(filepath.Separator) || base == "" {
		base = "snapshot"
	}

	var b strings.Builder
	for _, r := range base {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('_')
		default:
			if (r >= 0x0400 && r <= 0x04FF) ||
				(r > 127 && isLetterOrDigit(r)) {
				b.WriteRune(r)
			} else {
				b.WriteRune('_')
			}
		}
	}
	out := strings.Trim(b.String(), "._-")
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	if out == "" {
		out = "snapshot"
	}
	if utf8.RuneCountInString(out) > 80 {
		runes := []rune(out)
		out = string(runes[:80])
		out = strings.Trim(out, "._-")
		if out == "" {
			out = "snapshot"
		}
	}
	return out
}

func isLetterOrDigit(r rune) bool {
	return snapshotNameRe.MatchString(string(r))
}

// GenerateSnapshotName builds "<folder>_<NNNN>" with a random 4-digit suffix.
// Creation time is stored separately on the server, so it is not part of the name.
func GenerateSnapshotName(folder string) string {
	base := SanitizeFolderName(folder)
	suffix := fmt.Sprintf("%04d", rand.IntN(10000))
	name := base + "_" + suffix
	if err := ValidateSnapshotName(name); err != nil {
		name = "snapshot_" + suffix
	}
	return name
}

// NormalizeUserName lowercases and trims a username.
func NormalizeUserName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// ValidateUserName checks latin letters + digits only, length 3–32.
func ValidateUserName(name string) error {
	name = NormalizeUserName(name)
	if name == "" {
		return fmt.Errorf("name is required")
	}
	n := len(name)
	if n < MinUserNameLen || n > MaxUserNameLen {
		return fmt.Errorf("name must be %d–%d characters", MinUserNameLen, MaxUserNameLen)
	}
	if !userNameRe.MatchString(name) {
		return fmt.Errorf("name may only contain latin letters and digits")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if len(password) > 128 {
		return fmt.Errorf("password is too long")
	}
	return nil
}
