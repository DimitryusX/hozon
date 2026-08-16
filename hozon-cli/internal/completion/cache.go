package completion

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/DimitryusX/hozon/hozon-cli/internal/client"
	"github.com/DimitryusX/hozon/hozon-cli/internal/config"
)

const CacheTTL = 10 * time.Second

type snapshotCache struct {
	ServerURL string    `json:"server_url"`
	FetchedAt time.Time `json:"fetched_at"`
	Names     []string  `json:"names"`
}

// CachePath is where snapshot-name completion results are stored.
func CachePath() (string, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "completion-cache.json"), nil
}

type Lister interface {
	ListSnapshots(ctx context.Context) ([]client.Snapshot, error)
}

// SnapshotNames returns snapshot names for shell completion.
// Results are cached on disk for CacheTTL so each Tab (__complete process) stays fast.
func SnapshotNames(ctx context.Context, cfg *config.CLIConfig, lister Lister) ([]string, error) {
	if cfg == nil || cfg.ServerURL == "" || cfg.Token == "" || lister == nil {
		return nil, nil
	}
	now := time.Now()
	if names, ok := readCache(cfg.ServerURL, now); ok {
		return names, nil
	}
	list, err := lister.ListSnapshots(ctx)
	if err != nil {
		// Prefer stale cache over empty completion when the server is briefly unreachable.
		if names, ok := readCacheAny(cfg.ServerURL); ok {
			return names, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(list))
	for _, s := range list {
		if s.Name != "" {
			names = append(names, s.Name)
		}
	}
	_ = writeCache(cfg.ServerURL, names, now)
	return names, nil
}

func readCache(serverURL string, now time.Time) ([]string, bool) {
	c, ok := loadCache()
	if !ok || c.ServerURL != serverURL {
		return nil, false
	}
	if now.Sub(c.FetchedAt) > CacheTTL {
		return nil, false
	}
	return c.Names, true
}

func readCacheAny(serverURL string) ([]string, bool) {
	c, ok := loadCache()
	if !ok || c.ServerURL != serverURL {
		return nil, false
	}
	return c.Names, true
}

func loadCache() (*snapshotCache, bool) {
	path, err := CachePath()
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var c snapshotCache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, false
	}
	return &c, true
}

func writeCache(serverURL string, names []string, now time.Time) error {
	dir, err := config.ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path, err := CachePath()
	if err != nil {
		return err
	}
	payload, err := json.MarshalIndent(snapshotCache{
		ServerURL: serverURL,
		FetchedAt: now.UTC(),
		Names:     names,
	}, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
