package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/DimitryusX/hozon/hozon-web/internal/auth"
	"github.com/DimitryusX/hozon/hozon-web/internal/config"
	"github.com/DimitryusX/hozon/hozon-web/internal/snapshots"
	"github.com/DimitryusX/hozon/hozon-web/internal/validation"
	"github.com/DimitryusX/hozon/hozon-web/internal/webui"
)

type contextKey string

const userContextKey contextKey = "user"

type Server struct {
	cfg    config.ServerConfig
	store  *snapshots.Store
	logger *slog.Logger
	mux    *http.ServeMux
}

func New(cfg config.ServerConfig, store *snapshots.Store, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{cfg: cfg, store: store, logger: logger, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.logging(s.mux)
}

func (s *Server) routes() {
	webui.Mount(s.mux)
	s.mux.HandleFunc("POST /api/v1/auth/register", s.handleRegister)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.requireAuth(s.handleLogout))
	s.mux.HandleFunc("GET /api/v1/account", s.requireAuth(s.handleAccount))
	s.mux.HandleFunc("POST /api/v1/snapshots", s.requireAuth(s.handleCreateSnapshot))
	s.mux.HandleFunc("GET /api/v1/snapshots", s.requireAuth(s.handleListSnapshots))
	s.mux.HandleFunc("GET /api/v1/snapshots/{name}", s.requireAuth(s.handleGetSnapshot))
	s.mux.HandleFunc("GET /api/v1/snapshots/{name}/download", s.requireAuth(s.handleDownloadSnapshot))
	s.mux.HandleFunc("DELETE /api/v1/snapshots/{name}", s.requireAuth(s.handleDeleteSnapshot))
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		s.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Missing or invalid authorization.")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Missing or invalid authorization.")
			return
		}
		hash := auth.HashToken(token)
		tok, err := s.store.GetTokenByHash(r.Context(), hash)
		if err != nil || tok.RevokedAt != nil {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Invalid or revoked token.")
			return
		}
		if s.cfg.TokenTTL > 0 {
			exp := tok.CreatedAt.Add(time.Duration(s.cfg.TokenTTL) * time.Second)
			if time.Now().UTC().After(exp) {
				WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Token expired.")
				return
			}
		}
		user, err := s.store.GetUserByID(r.Context(), tok.UserID)
		if err != nil {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Invalid token.")
			return
		}
		_ = s.store.TouchToken(r.Context(), tok.ID)
		ctx := context.WithValue(r.Context(), userContextKey, user)
		ctx = context.WithValue(ctx, contextKey("token_hash"), hash)
		next(w, r.WithContext(ctx))
	}
}

func currentUser(r *http.Request) *snapshots.User {
	u, _ := r.Context().Value(userContextKey).(*snapshots.User)
	return u
}

type registerRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := jsonDecode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "Invalid JSON body.")
		return
	}
	req.Name = validation.NormalizeUserName(req.Name)
	if err := validation.ValidateUserName(req.Name); err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, err.Error())
		return
	}
	if err := validation.ValidatePassword(req.Password); err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("hash password", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	user := &snapshots.User{
		ID:           uuid.NewString(),
		Name:         req.Name,
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.store.CreateUser(r.Context(), user); err != nil {
		if strings.Contains(err.Error(), "name already exists") {
			WriteError(w, http.StatusConflict, CodeNameAlreadyExists, "Name is already taken.")
			return
		}
		s.logger.Error("create user", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	plain, tokenHash, err := auth.GenerateToken()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	tok := &snapshots.APIToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.CreateToken(r.Context(), tok); err != nil {
		s.logger.Error("create token", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{
		"token": plain,
		"user": map[string]string{
			"id":   user.ID,
			"name": user.Name,
		},
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := jsonDecode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "Invalid JSON body.")
		return
	}
	req.Name = validation.NormalizeUserName(req.Name)
	user, err := s.store.GetUserByName(r.Context(), req.Name)
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		WriteError(w, http.StatusUnauthorized, CodeInvalidCredentials, "Invalid name or password.")
		return
	}
	plain, tokenHash, err := auth.GenerateToken()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	tok := &snapshots.APIToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.CreateToken(r.Context(), tok); err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"token": plain})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	hash, _ := r.Context().Value(contextKey("token_hash")).(string)
	_ = s.store.RevokeToken(r.Context(), hash)
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAccount(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	WriteJSON(w, http.StatusOK, map[string]any{
		"id":         user.ID,
		"name":       user.Name,
		"created_at": user.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadSize+1024*1024) // small overhead for multipart

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			WriteError(w, http.StatusRequestEntityTooLarge, CodeUploadTooLarge, "Upload exceeds maximum allowed size.")
			return
		}
		WriteError(w, http.StatusBadRequest, CodeValidationError, "Invalid multipart form.")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	name := strings.TrimSpace(r.FormValue("name"))
	sourceFolder := strings.TrimSpace(r.FormValue("source_folder"))
	checksum := strings.TrimSpace(strings.ToLower(r.FormValue("checksum_sha256")))
	filesCount, _ := strconv.Atoi(r.FormValue("files_count"))
	originalSize, _ := strconv.ParseInt(r.FormValue("original_size"), 10, 64)

	if err := validation.ValidateSnapshotName(name); err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, err.Error())
		return
	}
	if sourceFolder == "" {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "source_folder is required")
		return
	}
	if len(checksum) != 64 {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "checksum_sha256 must be a SHA-256 hex digest")
		return
	}
	if _, err := s.store.GetSnapshotByName(r.Context(), user.ID, name); err == nil {
		WriteError(w, http.StatusConflict, CodeSnapshotAlreadyExists, "Snapshot with this name already exists.")
		return
	} else if !errors.Is(err, snapshots.ErrNotFound) {
		s.logger.Error("check snapshot", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}

	file, header, err := r.FormFile("archive")
	if err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "archive file is required")
		return
	}
	defer file.Close()

	if header.Size > 0 && header.Size > s.cfg.MaxUploadSize {
		WriteError(w, http.StatusRequestEntityTooLarge, CodeUploadTooLarge, "Upload exceeds maximum allowed size.")
		return
	}

	snapshotID := uuid.NewString()
	finalPath := s.cfg.SnapshotDir(user.ID, snapshotID)
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		s.logger.Error("mkdir snapshot", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}

	tmp, err := os.CreateTemp(filepath.Dir(finalPath), "upload-*.tmp")
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		_ = tmp.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	limited := io.LimitReader(file, s.cfg.MaxUploadSize+1)
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), limited)
	if err != nil {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "Failed to read archive.")
		return
	}
	if n > s.cfg.MaxUploadSize {
		WriteError(w, http.StatusRequestEntityTooLarge, CodeUploadTooLarge, "Upload exceeds maximum allowed size.")
		return
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != checksum {
		WriteError(w, http.StatusBadRequest, CodeChecksumMismatch, "Archive checksum does not match.")
		return
	}
	if err := tmp.Close(); err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		// fallback copy if rename across devices
		if copyErr := copyFile(tmpPath, finalPath); copyErr != nil {
			s.logger.Error("move archive", "err", err, "copy_err", copyErr)
			WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
			return
		}
		_ = os.Remove(tmpPath)
	}
	cleanup = false

	objectPath := filepath.ToSlash(filepath.Join("users", user.ID, "snapshots", snapshotID+".tar.gz"))
	snap := &snapshots.Snapshot{
		ID:             snapshotID,
		UserID:         user.ID,
		Name:           name,
		SourceFolder:   sourceFolder,
		ObjectPath:     objectPath,
		FilesCount:     filesCount,
		OriginalSize:   originalSize,
		ArchiveSize:    n,
		ChecksumSHA256: checksum,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.CreateSnapshot(r.Context(), snap); err != nil {
		_ = os.Remove(finalPath)
		if errors.Is(err, snapshots.ErrAlreadyExists) {
			WriteError(w, http.StatusConflict, CodeSnapshotAlreadyExists, "Snapshot with this name already exists.")
			return
		}
		s.logger.Error("create snapshot meta", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}

	WriteJSON(w, http.StatusCreated, snapshotResponse(snap))
}

func (s *Server) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	list, err := s.store.ListSnapshots(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list snapshots", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	items := make([]map[string]any, 0, len(list))
	for i := range list {
		items = append(items, snapshotResponse(&list[i]))
	}
	WriteJSON(w, http.StatusOK, map[string]any{"snapshots": items})
}

func (s *Server) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	name := r.PathValue("name")
	snap, err := s.store.GetSnapshotByName(r.Context(), user.ID, name)
	if err != nil {
		if errors.Is(err, snapshots.ErrNotFound) {
			WriteError(w, http.StatusNotFound, CodeSnapshotNotFound, "Snapshot was not found.")
			return
		}
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	WriteJSON(w, http.StatusOK, snapshotResponse(snap))
}

func (s *Server) handleDownloadSnapshot(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	name := r.PathValue("name")
	snap, err := s.store.GetSnapshotByName(r.Context(), user.ID, name)
	if err != nil {
		if errors.Is(err, snapshots.ErrNotFound) {
			WriteError(w, http.StatusNotFound, CodeSnapshotNotFound, "Snapshot was not found.")
			return
		}
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	path := s.cfg.SnapshotDir(user.ID, snap.ID)
	f, err := os.Open(path)
	if err != nil {
		s.logger.Error("open archive", "err", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Archive missing.")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	w.Header().Set("X-Hozon-Checksum-SHA256", snap.ChecksumSHA256)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.tar.gz"`, snap.Name))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

func (s *Server) handleDeleteSnapshot(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	name := r.PathValue("name")
	snap, err := s.store.DeleteSnapshot(r.Context(), user.ID, name)
	if err != nil {
		if errors.Is(err, snapshots.ErrNotFound) {
			WriteError(w, http.StatusNotFound, CodeSnapshotNotFound, "Snapshot was not found.")
			return
		}
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error.")
		return
	}
	path := s.cfg.SnapshotDir(user.ID, snap.ID)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		s.logger.Error("delete archive file", "path", path, "err", err)
		// metadata already gone; log for diagnostics
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func snapshotResponse(snap *snapshots.Snapshot) map[string]any {
	return map[string]any{
		"id":              snap.ID,
		"name":            snap.Name,
		"source_folder":   snap.SourceFolder,
		"files_count":     snap.FilesCount,
		"original_size":   snap.OriginalSize,
		"archive_size":    snap.ArchiveSize,
		"checksum_sha256": snap.ChecksumSHA256,
		"created_at":      snap.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func jsonDecode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
