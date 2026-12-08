package store_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"wisp/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()

	path := filepath.Join(t.TempDir(), "nested", "wisp.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s
}

func TestAddListAndMarkDone(t *testing.T) {
	s := openTestStore(t)

	firstID, err := s.Add("first thought")
	if err != nil {
		t.Fatalf("Add first: %v", err)
	}
	secondID, err := s.Add("second thought")
	if err != nil {
		t.Fatalf("Add second: %v", err)
	}
	if firstID != 1 || secondID != 2 {
		t.Fatalf("ids = %d, %d; want 1, 2", firstID, secondID)
	}

	items, err := s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d; want 2", len(items))
	}
	if items[0].ID != secondID || items[0].Content != "second thought" {
		t.Errorf("items[0] = %+v; want the second item", items[0])
	}
	if items[1].ID != firstID || items[1].Content != "first thought" {
		t.Errorf("items[1] = %+v; want the first item", items[1])
	}

	found, err := s.MarkDone(firstID)
	if err != nil {
		t.Fatalf("MarkDone: %v", err)
	}
	if !found {
		t.Fatal("MarkDone reported first item missing")
	}

	items, err = s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen after done: %v", err)
	}
	if len(items) != 1 || items[0].ID != secondID {
		t.Fatalf("items after done = %+v; want only the second item", items)
	}

	found, err = s.MarkDone(9999)
	if err != nil {
		t.Fatalf("MarkDone missing: %v", err)
	}
	if found {
		t.Fatal("MarkDone(9999) reported an existing item")
	}
}

func TestPersistenceAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wisp.db")

	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	keepID, err := s.Add("keep me")
	if err != nil {
		t.Fatalf("Add keep: %v", err)
	}
	doneID, err := s.Add("finish me")
	if err != nil {
		t.Fatalf("Add done: %v", err)
	}
	if _, err := s.MarkDone(doneID); err != nil {
		t.Fatalf("MarkDone: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := store.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Errorf("Close reopened: %v", err)
		}
	})

	items, err := reopened.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen after reopen: %v", err)
	}
	if len(items) != 1 || items[0].ID != keepID || items[0].Content != "keep me" {
		t.Fatalf("items after reopen = %+v; want only the open item", items)
	}
}

func TestDefaultPath(t *testing.T) {
	t.Run("environment override", func(t *testing.T) {
		want := filepath.Join(t.TempDir(), "custom.db")
		t.Setenv("WISP_DB_PATH", want)

		got, err := store.DefaultPath()
		if err != nil {
			t.Fatalf("DefaultPath: %v", err)
		}
		if got != want {
			t.Fatalf("DefaultPath() = %q; want %q", got, want)
		}
	})

	t.Run("home directory default", func(t *testing.T) {
		t.Setenv("WISP_DB_PATH", "")

		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatalf("UserHomeDir: %v", err)
		}
		want := filepath.Join(home, ".wisp", "wisp.db")

		got, err := store.DefaultPath()
		if err != nil {
			t.Fatalf("DefaultPath: %v", err)
		}
		if got != want {
			t.Fatalf("DefaultPath() = %q; want %q", got, want)
		}
	})
}

const testTimeLayout = "2006-01-02 15:04:05"

const testSchema = `
CREATE TABLE items (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	content    TEXT    NOT NULL,
	status     TEXT    NOT NULL DEFAULT 'open',
	created_at TEXT    NOT NULL DEFAULT (datetime('now')),
	done_at    TEXT
);`

type seedRow struct {
	content   string
	status    string
	createdAt time.Time
	doneAt    *time.Time
}

func seedDatabase(t *testing.T, path string, rows ...seedRow) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open seed database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close seed database: %v", err)
		}
	}()

	if _, err := db.Exec(testSchema); err != nil {
		t.Fatalf("create seed schema: %v", err)
	}
	for _, row := range rows {
		var doneAt any
		if row.doneAt != nil {
			doneAt = row.doneAt.UTC().Format(testTimeLayout)
		}
		if _, err := db.Exec(
			"INSERT INTO items (content, status, created_at, done_at) VALUES (?, ?, ?, ?)",
			row.content, row.status, row.createdAt.UTC().Format(testTimeLayout), doneAt,
		); err != nil {
			t.Fatalf("insert seed row %q: %v", row.content, err)
		}
	}
}

func openStoreAt(t *testing.T, path string) *store.Store {
	t.Helper()

	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s
}

func TestListOpenBetween(t *testing.T) {
	now := time.Now()
	doneAt := now.Add(-2 * time.Hour)
	path := filepath.Join(t.TempDir(), "wisp.db")
	seedDatabase(t, path,
		seedRow{content: "old", status: "open", createdAt: now.Add(-48 * time.Hour)},
		seedRow{content: "recent", status: "open", createdAt: now.Add(-time.Hour)},
		seedRow{content: "done", status: "done", createdAt: now.Add(-2 * time.Hour), doneAt: &doneAt},
	)
	s := openStoreAt(t, path)

	items, err := s.ListOpenBetween(now.Add(-24*time.Hour), time.Time{})
	if err != nil {
		t.Fatalf("ListOpenBetween from: %v", err)
	}
	if len(items) != 1 || items[0].Content != "recent" {
		t.Fatalf("items from cutoff = %+v; want only recent", items)
	}

	items, err = s.ListOpenBetween(time.Time{}, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("ListOpenBetween to: %v", err)
	}
	if len(items) != 1 || items[0].Content != "old" {
		t.Fatalf("items to cutoff = %+v; want only old", items)
	}

	items, err = s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen: %v", err)
	}
	if len(items) != 2 || items[0].Content != "recent" || items[1].Content != "old" {
		t.Fatalf("all open items = %+v; want recent then old", items)
	}
}

func TestDelete(t *testing.T) {
	s := openTestStore(t)

	id, err := s.Add("remove me")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	deleted, err := s.Delete(id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !deleted {
		t.Fatal("Delete reported an existing item missing")
	}

	items, err := s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("items after delete = %+v; want none", items)
	}

	deleted, err = s.Delete(id)
	if err != nil {
		t.Fatalf("Delete missing: %v", err)
	}
	if deleted {
		t.Fatal("Delete reported a missing item as deleted")
	}
}

func TestMarkDoneSetsDoneAt(t *testing.T) {
	s := openTestStore(t)

	id, err := s.Add("finish me")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := s.MarkDone(id); err != nil {
		t.Fatalf("MarkDone: %v", err)
	}

	pruned, err := s.PruneDone(time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("PruneDone recent cutoff: %v", err)
	}
	if pruned != 0 {
		t.Fatalf("PruneDone recent cutoff deleted %d items; want 0", pruned)
	}

	pruned, err = s.PruneDone(time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("PruneDone future cutoff: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("PruneDone future cutoff deleted %d items; want 1", pruned)
	}
}

func TestPrune(t *testing.T) {
	now := time.Now()
	oldDoneAt := now.AddDate(0, 0, -40)
	newDoneAt := now.Add(-time.Hour)
	path := filepath.Join(t.TempDir(), "wisp.db")
	seedDatabase(t, path,
		seedRow{content: "old open", status: "open", createdAt: now.AddDate(0, 0, -100)},
		seedRow{content: "new open", status: "open", createdAt: now.Add(-time.Hour)},
		seedRow{content: "old done", status: "done", createdAt: now.AddDate(0, 0, -40), doneAt: &oldDoneAt},
		seedRow{content: "new done", status: "done", createdAt: now.Add(-time.Hour), doneAt: &newDoneAt},
	)
	s := openStoreAt(t, path)

	pruned, err := s.PruneOpen(now.AddDate(0, 0, -90))
	if err != nil {
		t.Fatalf("PruneOpen: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("PruneOpen deleted %d items; want 1", pruned)
	}

	items, err := s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen: %v", err)
	}
	if len(items) != 1 || items[0].Content != "new open" {
		t.Fatalf("open items after prune = %+v; want only new open", items)
	}

	pruned, err = s.PruneDone(now.AddDate(0, 0, -30))
	if err != nil {
		t.Fatalf("PruneDone: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("PruneDone deleted %d items; want 1", pruned)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open for count: %v", err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count); err != nil {
		t.Fatalf("count items: %v", err)
	}
	if count != 2 {
		t.Fatalf("remaining items = %d; want 2", count)
	}
}

func TestMigrateFromV01Schema(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "wisp.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	if _, err := db.Exec(`
CREATE TABLE items (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	content    TEXT    NOT NULL,
	status     TEXT    NOT NULL DEFAULT 'open',
	created_at TEXT    NOT NULL DEFAULT (datetime('now'))
);`); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	createdAt := now.AddDate(0, 0, -40).UTC().Format(testTimeLayout)
	if _, err := db.Exec(
		"INSERT INTO items (content, status, created_at) VALUES ('legacy done', 'done', ?)",
		createdAt,
	); err != nil {
		t.Fatalf("insert legacy item: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy database: %v", err)
	}

	s := openStoreAt(t, path)

	items, err := s.ListOpen()
	if err != nil {
		t.Fatalf("ListOpen: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("open items = %+v; want none", items)
	}

	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open for migration check: %v", err)
	}
	defer raw.Close()
	var doneAt string
	if err := raw.QueryRow("SELECT done_at FROM items WHERE content = 'legacy done'").Scan(&doneAt); err != nil {
		t.Fatalf("read backfilled done_at: %v", err)
	}
	if doneAt != createdAt {
		t.Fatalf("done_at = %q; want backfilled %q", doneAt, createdAt)
	}

	pruned, err := s.PruneDone(now.AddDate(0, 0, -30))
	if err != nil {
		t.Fatalf("PruneDone: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("PruneDone deleted %d legacy items; want 1", pruned)
	}
}
