package archive_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DimitryusX/hozon/hozon-cli/internal/archive"
	"github.com/DimitryusX/hozon/hozon-cli/internal/ignore"
)

func TestCreateChecksumExtract(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "hello.txt"), "hello world")
	mustWrite(t, filepath.Join(root, "sub", "a.txt"), "aaa")
	mustWrite(t, filepath.Join(root, "skip.log"), "ignored")
	mustWrite(t, filepath.Join(root, ".hozonignore"), "*.log\n")

	m, err := ignore.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	scan, err := archive.Scan(root, m)
	if err != nil {
		t.Fatal(err)
	}
	if scan.FilesCount != 3 { // hello, a.txt, .hozonignore
		t.Fatalf("files=%d", scan.FilesCount)
	}

	arch := filepath.Join(t.TempDir(), "out.tar.gz")
	if _, err := archive.Create(root, arch, m); err != nil {
		t.Fatal(err)
	}
	sum, err := archive.SHA256File(arch)
	if err != nil {
		t.Fatal(err)
	}
	if len(sum) != 64 {
		t.Fatalf("bad checksum %s", sum)
	}

	dest := filepath.Join(t.TempDir(), "restored")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := archive.Extract(arch, dest); err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(dest, "hello.txt"), "hello world")
	assertFile(t, filepath.Join(dest, "sub", "a.txt"), "aaa")
	if _, err := os.Stat(filepath.Join(dest, "skip.log")); !os.IsNotExist(err) {
		t.Fatal("ignored file should not be present")
	}
}

func TestPathTraversalRejected(t *testing.T) {
	// Build a malicious tar.gz manually via Create isn't easy; craft with archive/tar
	malicious := filepath.Join(t.TempDir(), "bad.tar.gz")
	if err := writeTraversalArchive(malicious); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "out")
	_ = os.MkdirAll(dest, 0o755)
	err := archive.Extract(malicious, dest)
	if err == nil {
		t.Fatal("expected path traversal error")
	}
	if !strings.Contains(err.Error(), "traversal") && !strings.Contains(err.Error(), "absolute") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func writeTraversalArchive(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gw := gzipWriter(f)
	tw := tarWriter(gw)
	hdr := tarHeader("../../.ssh/authorized_keys", 11)
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	if _, err := tw.Write([]byte("ssh-rsa xxx")); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gw.Close()
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Fatalf("%s: got %q want %q", path, b, want)
	}
}
