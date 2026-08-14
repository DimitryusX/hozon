package snapshots_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/DimitryusX/hozon/hozon-web/internal/database"
	"github.com/DimitryusX/hozon/hozon-web/internal/snapshots"
)

func TestSnapshotAccessByUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := snapshots.NewStore(db)
	ctx := context.Background()

	u1 := &snapshots.User{ID: uuid.NewString(), Name: "alice", PasswordHash: "x", CreatedAt: time.Now().UTC()}
	u2 := &snapshots.User{ID: uuid.NewString(), Name: "bob", PasswordHash: "x", CreatedAt: time.Now().UTC()}
	if err := store.CreateUser(ctx, u1); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(ctx, u2); err != nil {
		t.Fatal(err)
	}

	snap := &snapshots.Snapshot{
		ID: uuid.NewString(), UserID: u1.ID, Name: "mine", SourceFolder: "dir",
		ObjectPath: "p", FilesCount: 1, OriginalSize: 1, ArchiveSize: 1,
		ChecksumSHA256: "abc", CreatedAt: time.Now().UTC(),
	}
	if err := store.CreateSnapshot(ctx, snap); err != nil {
		t.Fatal(err)
	}

	if _, err := store.GetSnapshotByName(ctx, u1.ID, "mine"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetSnapshotByName(ctx, u2.ID, "mine"); err != snapshots.ErrNotFound {
		t.Fatalf("user2 should not see user1 snapshot: %v", err)
	}
	list, err := store.ListSnapshots(ctx, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("expected empty list for user2")
	}
}
