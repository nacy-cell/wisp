package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const timestampLayout = "2006-01-02 15:04:05"

const schema = `
CREATE TABLE IF NOT EXISTS items (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	content    TEXT    NOT NULL,
	status     TEXT    NOT NULL DEFAULT 'open',
	created_at TEXT    NOT NULL DEFAULT (datetime('now')),
	done_at    TEXT
);`

type Item struct {
	ID      int64
	Content string
}

type Store struct {
	db *sql.DB
}

func DefaultPath() (string, error) {
	if path := os.Getenv("WISP_DB_PATH"); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}
	return filepath.Join(home, ".wisp", "wisp.db"), nil
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("configure database: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize schema: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	hasDoneAt, err := hasColumn(db, "items", "done_at")
	if err != nil {
		return err
	}
	if !hasDoneAt {
		if _, err := db.Exec("ALTER TABLE items ADD COLUMN done_at TEXT"); err != nil {
			exists, checkErr := hasColumn(db, "items", "done_at")
			if checkErr != nil {
				return checkErr
			}
			if !exists {
				return fmt.Errorf("add done_at column: %w", err)
			}
		}
	}

	if _, err := db.Exec("UPDATE items SET done_at = created_at WHERE status = 'done' AND done_at IS NULL"); err != nil {
		return fmt.Errorf("backfill done_at: %w", err)
	}
	return nil
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, fmt.Errorf("inspect %s schema: %w", table, err)
	}
	defer rows.Close()

	found := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return false, fmt.Errorf("scan %s schema: %w", table, err)
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate %s schema: %w", table, err)
	}
	return found, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Add(content string) (int64, error) {
	result, err := s.db.Exec("INSERT INTO items (content) VALUES (?)", content)
	if err != nil {
		return 0, fmt.Errorf("insert item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id: %w", err)
	}
	return id, nil
}

func (s *Store) ListOpen() ([]Item, error) {
	return s.ListOpenBetween(time.Time{}, time.Time{})
}

func (s *Store) ListOpenBetween(from, to time.Time) ([]Item, error) {
	query := "SELECT id, content FROM items WHERE status = 'open'"
	args := make([]any, 0, 2)
	if !from.IsZero() {
		query += " AND created_at >= ?"
		args = append(args, timestamp(from))
	}
	if !to.IsZero() {
		query += " AND created_at < ?"
		args = append(args, timestamp(to))
	}
	query += " ORDER BY created_at DESC, id DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.Content); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate items: %w", err)
	}
	return items, nil
}

func (s *Store) MarkDone(id int64) (bool, error) {
	result, err := s.db.Exec(
		"UPDATE items SET status = 'done', done_at = COALESCE(done_at, datetime('now')) WHERE id = ?",
		id,
	)
	if err != nil {
		return false, fmt.Errorf("mark item done: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read affected rows: %w", err)
	}
	return affected > 0, nil
}

func (s *Store) Delete(id int64) (bool, error) {
	result, err := s.db.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return false, fmt.Errorf("delete item: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read affected rows: %w", err)
	}
	return affected > 0, nil
}

// PruneDone deletes done items completed before the given time.
func (s *Store) PruneDone(before time.Time) (int64, error) {
	result, err := s.db.Exec(
		"DELETE FROM items WHERE status = 'done' AND done_at IS NOT NULL AND done_at < ?",
		timestamp(before),
	)
	if err != nil {
		return 0, fmt.Errorf("prune done items: %w", err)
	}
	return result.RowsAffected()
}

func (s *Store) PruneOpen(before time.Time) (int64, error) {
	result, err := s.db.Exec(
		"DELETE FROM items WHERE status = 'open' AND created_at < ?",
		timestamp(before),
	)
	if err != nil {
		return 0, fmt.Errorf("prune open items: %w", err)
	}
	return result.RowsAffected()
}

func timestamp(t time.Time) string {
	return t.UTC().Format(timestampLayout)
}
