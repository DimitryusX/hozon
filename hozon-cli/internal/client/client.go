package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type APIError struct {
	Code    string
	Message string
	Status  int
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 0, // per-request via context
		},
	}
}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Snapshot struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	SourceFolder   string `json:"source_folder"`
	FilesCount     int    `json:"files_count"`
	OriginalSize   int64  `json:"original_size"`
	ArchiveSize    int64  `json:"archive_size"`
	ChecksumSHA256 string `json:"checksum_sha256"`
	CreatedAt      string `json:"created_at"`
}

type RegisterResult struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

func (c *Client) Register(ctx context.Context, name, password string) (*RegisterResult, error) {
	var out RegisterResult
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"name": name, "password": password,
	}, &out, false)
	return &out, err
}

func (c *Client) Login(ctx context.Context, name, password string) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"name": name, "password": password,
	}, &out, false)
	return out.Token, err
}

func (c *Client) Logout(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/api/v1/auth/logout", nil, nil, true)
}

func (c *Client) ListSnapshots(ctx context.Context) ([]Snapshot, error) {
	var out struct {
		Snapshots []Snapshot `json:"snapshots"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/snapshots", nil, &out, true)
	return out.Snapshots, err
}

func (c *Client) GetSnapshot(ctx context.Context, name string) (*Snapshot, error) {
	var out Snapshot
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/snapshots/"+url.PathEscape(name), nil, &out, true)
	return &out, err
}

func (c *Client) DeleteSnapshot(ctx context.Context, name string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/snapshots/"+url.PathEscape(name), nil, nil, true)
}

type UploadMeta struct {
	Name           string
	SourceFolder   string
	FilesCount     int
	OriginalSize   int64
	ChecksumSHA256 string
	ArchivePath    string
	// Progress wraps the archive file reader when set (byte progress of the file body).
	Progress func(r io.Reader, size int64) io.Reader
}

func (c *Client) UploadSnapshot(ctx context.Context, meta UploadMeta) (*Snapshot, error) {
	f, err := os.Open(meta.ArchivePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	var archiveReader io.Reader = f
	if meta.Progress != nil {
		archiveReader = meta.Progress(f, st.Size())
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	errCh := make(chan error, 1)
	go func() {
		defer pw.Close()
		_ = mw.WriteField("name", meta.Name)
		_ = mw.WriteField("source_folder", meta.SourceFolder)
		_ = mw.WriteField("files_count", strconv.Itoa(meta.FilesCount))
		_ = mw.WriteField("original_size", strconv.FormatInt(meta.OriginalSize, 10))
		_ = mw.WriteField("checksum_sha256", meta.ChecksumSHA256)
		part, err := mw.CreateFormFile("archive", filepath.Base(meta.ArchivePath))
		if err != nil {
			errCh <- err
			return
		}
		if _, err := io.Copy(part, archiveReader); err != nil {
			errCh <- err
			return
		}
		errCh <- mw.Close()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/v1/snapshots", pr)
	if err != nil {
		_ = pr.Close()
		return nil, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	writeErr := <-errCh
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if writeErr != nil && resp.StatusCode >= 400 {
		return nil, c.decodeError(resp)
	}
	if writeErr != nil {
		return nil, writeErr
	}
	if resp.StatusCode >= 400 {
		return nil, c.decodeError(resp)
	}
	var out Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DownloadSnapshot(ctx context.Context, name, destPath string, progress func(r io.Reader, size int64) io.Reader) (checksum string, size int64, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/v1/snapshots/"+url.PathEscape(name)+"/download", nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", 0, c.decodeError(resp)
	}
	checksum = resp.Header.Get("X-Hozon-Checksum-SHA256")
	out, err := os.Create(destPath)
	if err != nil {
		return "", 0, err
	}
	defer out.Close()

	var body io.Reader = resp.Body
	total := resp.ContentLength
	if progress != nil {
		body = progress(resp.Body, total)
	}
	n, err := io.Copy(out, body)
	if err != nil {
		_ = os.Remove(destPath)
		return "", 0, err
	}
	return checksum, n, out.Close()
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any, auth bool) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return c.decodeError(resp)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) decodeError(resp *http.Response) error {
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	if payload.Error.Code == "" {
		return &APIError{Code: "http_error", Message: fmt.Sprintf("HTTP %d", resp.StatusCode), Status: resp.StatusCode}
	}
	return &APIError{Code: payload.Error.Code, Message: payload.Error.Message, Status: resp.StatusCode}
}
