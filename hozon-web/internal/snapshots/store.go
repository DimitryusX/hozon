package snapshots

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("snapshot not found")
var ErrAlreadyExists = errors.New("snapshot already exists")

type Snapshot struct {
	ID             string
	UserID         string
	Name           string
	SourceFolder   string
	ObjectPath     string
	FilesCount     int
	OriginalSize   int64
	ArchiveSize    int64
	ChecksumSHA256 string
	CreatedAt      time.Time
}

type User struct {
	ID           string
	Name         string
	PasswordHash string
	CreatedAt    time.Time
}

type APIToken struct {
	ID         string
	UserID     string
	TokenHash  string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, u *User) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, name, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		u.ID, u.Name, u.PasswordHash, u.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("name already exists")
		}
		return err
	}
	return nil
}

func (s *Store) GetUserByName(ctx context.Context, name string) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, password_hash, created_at FROM users WHERE name = ? COLLATE NOCASE`, name)
	return scanUser(row)
}

func (s *Store) GetUserByID(ctx context.Context, id string) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, password_hash, created_at FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*User, error) {
	var u User
	var created string
	if err := row.Scan(&u.ID, &u.Name, &u.PasswordHash, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	t, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, created)
	}
	u.CreatedAt = t
	return &u, nil
}

func (s *Store) CreateToken(ctx context.Context, t *APIToken) error {
	var lastUsed, revoked any
	if t.LastUsedAt != nil {
		lastUsed = t.LastUsedAt.UTC().Format(time.RFC3339Nano)
	}
	if t.RevokedAt != nil {
		revoked = t.RevokedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO api_tokens (id, user_id, token_hash, created_at, last_used_at, revoked_at) VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.UserID, t.TokenHash, t.CreatedAt.UTC().Format(time.RFC3339Nano), lastUsed, revoked,
	)
	return err
}

func (s *Store) GetTokenByHash(ctx context.Context, hash string) (*APIToken, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, created_at, last_used_at, revoked_at FROM api_tokens WHERE token_hash = ?`, hash)
	var t APIToken
	var created string
	var lastUsed, revoked sql.NullString
	if err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &created, &lastUsed, &revoked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	t.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if lastUsed.Valid {
		tt, _ := time.Parse(time.RFC3339Nano, lastUsed.String)
		t.LastUsedAt = &tt
	}
	if revoked.Valid {
		tt, _ := time.Parse(time.RFC3339Nano, revoked.String)
		t.RevokedAt = &tt
	}
	return &t, nil
}

func (s *Store) TouchToken(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ?`, now, id)
	return err
}

func (s *Store) RevokeToken(ctx context.Context, hash string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.ExecContext(ctx,
		`UPDATE api_tokens SET revoked_at = ? WHERE token_hash = ? AND revoked_at IS NULL`, now, hash)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateSnapshot(ctx context.Context, snap *Snapshot) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO snapshots (id, user_id, name, source_folder, object_path, files_count, original_size, archive_size, checksum_sha256, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		snap.ID, snap.UserID, snap.Name, snap.SourceFolder, snap.ObjectPath,
		snap.FilesCount, snap.OriginalSize, snap.ArchiveSize, snap.ChecksumSHA256,
		snap.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *Store) GetSnapshotByName(ctx context.Context, userID, name string) (*Snapshot, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, name, source_folder, object_path, files_count, original_size, archive_size, checksum_sha256, created_at
		FROM snapshots WHERE user_id = ? AND name = ?`, userID, name)
	return scanSnapshot(row)
}

func (s *Store) ListSnapshots(ctx context.Context, userID string) ([]Snapshot, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, name, source_folder, object_path, files_count, original_size, archive_size, checksum_sha256, created_at
		FROM snapshots WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Snapshot
	for rows.Next() {
		snap, err := scanSnapshotRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *snap)
	}
	return out, rows.Err()
}

func (s *Store) DeleteSnapshot(ctx context.Context, userID, name string) (*Snapshot, error) {
	snap, err := s.GetSnapshotByName(ctx, userID, name)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM snapshots WHERE user_id = ? AND name = ?`, userID, name)
	if err != nil {
		return nil, err
	}
	return snap, nil
}

func scanSnapshot(row *sql.Row) (*Snapshot, error) {
	var snap Snapshot
	var created string
	err := row.Scan(
		&snap.ID, &snap.UserID, &snap.Name, &snap.SourceFolder, &snap.ObjectPath,
		&snap.FilesCount, &snap.OriginalSize, &snap.ArchiveSize, &snap.ChecksumSHA256, &created,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	snap.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return &snap, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanSnapshotRows(row scannable) (*Snapshot, error) {
	var snap Snapshot
	var created string
	err := row.Scan(
		&snap.ID, &snap.UserID, &snap.Name, &snap.SourceFolder, &snap.ObjectPath,
		&snap.FilesCount, &snap.OriginalSize, &snap.ArchiveSize, &snap.ChecksumSHA256, &created,
	)
	if err != nil {
		return nil, err
	}
	snap.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return &snap, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "UNIQUE constraint failed") || contains(msg, "constraint failed")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		})())
}
