package webui_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DimitryusX/hozon/hozon-web/internal/config"
	"github.com/DimitryusX/hozon/hozon-web/internal/database"
	"github.com/DimitryusX/hozon/hozon-web/internal/server"
	"github.com/DimitryusX/hozon/hozon-web/internal/snapshots"
)

func TestUIServesStub(t *testing.T) {
	t.Setenv("HOZON_PROJECT_URL", "https://example.com/hozon")

	dataDir := t.TempDir()
	db, err := database.Open(filepath.Join(dataDir, "hozon.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.ServerConfig{DataDir: dataDir, MaxUploadSize: 1 << 20}
	srv := server.New(cfg, snapshots.NewStore(db), slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	if !strings.Contains(html, "hozon") {
		t.Fatalf("missing brand: %s", html)
	}
	if !strings.Contains(html, "preservation") {
		t.Fatalf("missing meaning: %s", html)
	}
	if !strings.Contains(html, "hozon push") || !strings.Contains(html, "Quick start") {
		t.Fatalf("missing commands: %s", html)
	}
	if !strings.Contains(html, "https://example.com/hozon") {
		t.Fatalf("missing project link: %s", html)
	}
	if strings.Contains(html, "auth-form") || strings.Contains(html, "Register") {
		t.Fatalf("auth UI should be removed: %s", html)
	}

	css, err := http.Get(ts.URL + "/app.css")
	if err != nil {
		t.Fatal(err)
	}
	defer css.Body.Close()
	if css.StatusCode != http.StatusOK {
		t.Fatalf("css status %d", css.StatusCode)
	}
}
