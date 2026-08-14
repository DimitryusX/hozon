package progress_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/DimitryusX/hozon/hozon-cli/internal/progress"
)

func TestBarReaderCompletes(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 1000)
	bar := progress.New("Test", int64(len(data)))
	var buf strings.Builder
	barOut := &buf
	// use Reader only — Finish flushes to stderr by default; just ensure Read works
	r := bar.Reader(bytes.NewReader(data))
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(data) {
		t.Fatalf("read %d", len(got))
	}
	bar.Finish()
	_ = barOut
}
