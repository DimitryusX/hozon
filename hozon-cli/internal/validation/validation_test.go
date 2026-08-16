package validation_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/DimitryusX/hozon/hozon-cli/internal/validation"
)

func TestValidateSnapshotName(t *testing.T) {
	ok := []string{"before-unity-update", "test-name_2026-08-03_01-51-24", "а-б", "a.b_c-1"}
	for _, n := range ok {
		if err := validation.ValidateSnapshotName(n); err != nil {
			t.Fatalf("%q should be valid: %v", n, err)
		}
	}
	runes := make([]rune, 121)
	for i := range runes {
		runes[i] = 'a'
	}
	bad := []string{"", "has space", "bad/name", "a@b", string(runes)}
	for _, n := range bad {
		if err := validation.ValidateSnapshotName(n); err == nil {
			t.Fatalf("%q should be invalid", n)
		}
	}
}

func TestGenerateSnapshotName(t *testing.T) {
	re := regexp.MustCompile(`^test-name_\d{4}$`)
	got := validation.GenerateSnapshotName("/tmp/test-name")
	if !re.MatchString(got) {
		t.Fatalf("got %q, want test-name_NNNN", got)
	}
	if err := validation.ValidateSnapshotName(got); err != nil {
		t.Fatalf("generated name invalid: %v", err)
	}
}

func TestSanitizeFolderName(t *testing.T) {
	got := validation.SanitizeFolderName("/tmp/My Project!")
	if err := validation.ValidateSnapshotName(got); err != nil {
		t.Fatalf("sanitized name invalid: %q (%v)", got, err)
	}
	if got != "My_Project" {
		t.Fatalf("got %q want My_Project", got)
	}
}

func TestValidateUserName(t *testing.T) {
	ok := []string{"abc", "dmytro", "User123", "a1b2"}
	for _, n := range ok {
		if err := validation.ValidateUserName(n); err != nil {
			t.Fatalf("%q should be valid: %v", n, err)
		}
	}
	if got := validation.NormalizeUserName("DmYtro"); got != "dmytro" {
		t.Fatalf("normalize: %q", got)
	}
	bad := []string{"", "ab", "has space", "bad_name", "имя", "a@b", strings.Repeat("a", 33)}
	for _, n := range bad {
		if err := validation.ValidateUserName(n); err == nil {
			t.Fatalf("%q should be invalid", n)
		}
	}
}
