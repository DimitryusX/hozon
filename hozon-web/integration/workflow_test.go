package integration_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/DimitryusX/hozon/hozon-web/internal/config"
	"github.com/DimitryusX/hozon/hozon-web/internal/database"
	"github.com/DimitryusX/hozon/hozon-web/internal/server"
	"github.com/DimitryusX/hozon/hozon-web/internal/snapshots"
)

func TestFullWorkflow(t *testing.T) {
	dataDir := t.TempDir()
	dbPath := filepath.Join(dataDir, "hozon.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.ServerConfig{
		Addr:          "127.0.0.1:0",
		DatabasePath:  dbPath,
		DataDir:       dataDir,
		MaxUploadSize: 64 << 20,
	}
	store := snapshots.NewStore(db)
	srv := server.New(cfg, store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	token := register(t, ts.URL, "demo", "secure-password")

	archiveBytes := []byte("fake-tar-gz-payload-for-api-test")
	sum := sha256Hex(archiveBytes)

	uploadSnapshot(t, ts.URL, token, "demo-snap", "demo", 2, 100, sum, archiveBytes)

	list := listSnapshots(t, ts.URL, token)
	if len(list) != 1 || list[0].Name != "demo-snap" {
		t.Fatalf("list=%+v", list)
	}

	info := getSnapshot(t, ts.URL, token, "demo-snap")
	if info.ChecksumSHA256 != sum || info.FilesCount != 2 {
		t.Fatalf("info=%+v", info)
	}

	gotBody, hdrSum := downloadSnapshot(t, ts.URL, token, "demo-snap")
	if !bytes.Equal(gotBody, archiveBytes) {
		t.Fatal("downloaded body mismatch")
	}
	if hdrSum != sum {
		t.Fatalf("header checksum %s want %s", hdrSum, sum)
	}

	other := register(t, ts.URL, "other", "secure-password")
	status := getSnapshotStatus(t, ts.URL, other, "demo-snap")
	if status != http.StatusNotFound {
		t.Fatalf("other user status=%d", status)
	}

	deleteSnapshot(t, ts.URL, token, "demo-snap")
	if getSnapshotStatus(t, ts.URL, token, "demo-snap") != http.StatusNotFound {
		t.Fatal("snapshot should be gone")
	}
	if len(listSnapshots(t, ts.URL, token)) != 0 {
		t.Fatal("expected empty list")
	}
}

type snapDTO struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	FilesCount     int    `json:"files_count"`
	ChecksumSHA256 string `json:"checksum_sha256"`
}

func register(t *testing.T, base, name, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "password": password})
	resp, err := http.Post(base+"/api/v1/auth/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("register %d: %s", resp.StatusCode, b)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Token
}

func uploadSnapshot(t *testing.T, base, token, name, source string, files int, original int64, checksum string, archive []byte) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("name", name)
	_ = w.WriteField("source_folder", source)
	_ = w.WriteField("files_count", itoa(files))
	_ = w.WriteField("original_size", itoa64(original))
	_ = w.WriteField("checksum_sha256", checksum)
	part, err := w.CreateFormFile("archive", "snap.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(archive); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/snapshots", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("upload %d: %s", resp.StatusCode, b)
	}
}

func listSnapshots(t *testing.T, base, token string) []snapDTO {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/snapshots", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Snapshots []snapDTO `json:"snapshots"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Snapshots
}

func getSnapshot(t *testing.T, base, token, name string) snapDTO {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/snapshots/"+name, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %d", resp.StatusCode)
	}
	var out snapDTO
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func getSnapshotStatus(t *testing.T, base, token, name string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/snapshots/"+name, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func downloadSnapshot(t *testing.T, base, token, name string) ([]byte, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/snapshots/"+name+"/download", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b, resp.Header.Get("X-Hozon-Checksum-SHA256")
}

func deleteSnapshot(t *testing.T, base, token, name string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, base+"/api/v1/snapshots/"+name, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete %d", resp.StatusCode)
	}
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func itoa64(n int64) string {
	return strconv.FormatInt(n, 10)
}
