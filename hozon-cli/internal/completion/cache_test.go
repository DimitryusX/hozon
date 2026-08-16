package completion_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DimitryusX/hozon/hozon-cli/internal/client"
	"github.com/DimitryusX/hozon/hozon-cli/internal/completion"
	"github.com/DimitryusX/hozon/hozon-cli/internal/config"
)

type fakeLister struct {
	names []string
	calls int
	err   error
}

func (f *fakeLister) ListSnapshots(ctx context.Context) ([]client.Snapshot, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([]client.Snapshot, 0, len(f.names))
	for _, n := range f.names {
		out = append(out, client.Snapshot{Name: n})
	}
	return out, nil
}

func withTempConfigHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
}

func TestSnapshotNamesCachesForTTL(t *testing.T) {
	withTempConfigHome(t)

	cfg := &config.CLIConfig{ServerURL: "http://localhost:8080", Token: "hoz_t"}
	l := &fakeLister{names: []string{"alpha_1000", "beta_2000"}}

	first, err := completion.SnapshotNames(context.Background(), cfg, l)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || l.calls != 1 {
		t.Fatalf("first: names=%v calls=%d", first, l.calls)
	}

	if _, err := completion.SnapshotNames(context.Background(), cfg, l); err != nil {
		t.Fatal(err)
	}
	if l.calls != 1 {
		t.Fatalf("expected cache hit, calls=%d", l.calls)
	}
}

func TestSnapshotNamesRefetchesAfterTTL(t *testing.T) {
	withTempConfigHome(t)

	cfg := &config.CLIConfig{ServerURL: "http://localhost:8080", Token: "hoz_t"}
	l := &fakeLister{names: []string{"one_1111"}}

	if _, err := completion.SnapshotNames(context.Background(), cfg, l); err != nil {
		t.Fatal(err)
	}

	path, err := completion.CachePath()
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"server_url":"http://localhost:8080","fetched_at":"` +
		time.Now().UTC().Add(-completion.CacheTTL-time.Second).Format(time.RFC3339Nano) +
		`","names":["one_1111"]}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	l.names = []string{"one_1111", "two_2222"}
	got, err := completion.SnapshotNames(context.Background(), cfg, l)
	if err != nil {
		t.Fatal(err)
	}
	if l.calls != 2 {
		t.Fatalf("expected refetch, calls=%d", l.calls)
	}
	if len(got) != 2 {
		t.Fatalf("got=%v", got)
	}
}

func TestSnapshotNamesUsesStaleOnError(t *testing.T) {
	withTempConfigHome(t)

	cfg := &config.CLIConfig{ServerURL: "http://localhost:8080", Token: "hoz_t"}
	l := &fakeLister{names: []string{"cached_9999"}}
	if _, err := completion.SnapshotNames(context.Background(), cfg, l); err != nil {
		t.Fatal(err)
	}

	path, err := completion.CachePath()
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"server_url":"http://localhost:8080","fetched_at":"` +
		time.Now().UTC().Add(-completion.CacheTTL-time.Second).Format(time.RFC3339Nano) +
		`","names":["cached_9999"]}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	l.err = context.DeadlineExceeded
	got, err := completion.SnapshotNames(context.Background(), cfg, l)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "cached_9999" {
		t.Fatalf("got=%v", got)
	}
}
