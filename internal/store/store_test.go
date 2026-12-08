package store_test

import (
	"os"
	"path/filepath"
	"testing"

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
