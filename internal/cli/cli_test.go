package cli_test

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"wisp/internal/cli"
)

func useTempDB(t *testing.T) {
	t.Helper()
	t.Setenv("WISP_DB_PATH", filepath.Join(t.TempDir(), "wisp.db"))
}

func run(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = cli.Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestAddListDoneFlow(t *testing.T) {
	useTempDB(t)

	code, stdout, stderr := run("检查 auth.ts 的日志级别")
	if code != 0 || stdout != "1\n" || stderr != "" {
		t.Fatalf("add: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run()
	if want := "1. 检查 auth.ts 的日志级别\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = run("done", "1")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("done: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run()
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("list after done: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestListNewestFirst(t *testing.T) {
	useTempDB(t)

	if code, _, stderr := run("first"); code != 0 {
		t.Fatalf("add first: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := run("second"); code != 0 {
		t.Fatalf("add second: code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := run()
	if want := "2. second\n1. first\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}
}

func TestAddJoinsArguments(t *testing.T) {
	useTempDB(t)

	code, stdout, stderr := run("check", "auth.ts", "logs")
	if code != 0 || stdout != "1\n" || stderr != "" {
		t.Fatalf("add: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run()
	if want := "1. check auth.ts logs\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}
}

func TestContentStoredVerbatim(t *testing.T) {
	useTempDB(t)

	content := `he said "check auth.ts"`
	if code, _, stderr := run(content); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, stderr)
	}

	_, stdout, stderr := run()
	if want := "1. " + content + "\n"; stdout != want || stderr != "" {
		t.Fatalf("list: stdout=%q stderr=%q; want stdout %q", stdout, stderr, want)
	}
}

func TestEmptyContentRejected(t *testing.T) {
	useTempDB(t)

	for _, args := range [][]string{{""}, {"   "}} {
		code, stdout, stderr := run(args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, "usage") {
			t.Fatalf("add %q: code=%d stdout=%q stderr=%q; want usage error", args, code, stdout, stderr)
		}
	}
}

func TestDoneErrors(t *testing.T) {
	useTempDB(t)

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{name: "missing id", args: []string{"done"}, wantCode: 2, wantStderr: "usage"},
		{name: "non-numeric id", args: []string{"done", "abc"}, wantCode: 2, wantStderr: "invalid id"},
		{name: "non-positive id", args: []string{"done", "0"}, wantCode: 2, wantStderr: "invalid id"},
		{name: "extra arguments", args: []string{"done", "1", "2"}, wantCode: 2, wantStderr: "usage"},
		{name: "missing item", args: []string{"done", "999"}, wantCode: 1, wantStderr: "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := run(tt.args...)
			if code != tt.wantCode {
				t.Fatalf("code = %d; want %d", code, tt.wantCode)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q; want empty", stdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Fatalf("stderr = %q; want it to contain %q", stderr, tt.wantStderr)
			}
		})
	}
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

func seedCLIDB(t *testing.T, rows ...seedRow) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "wisp.db")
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

	t.Setenv("WISP_DB_PATH", path)
	return path
}

func countItems(t *testing.T, path string) int {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open for count: %v", err)
	}
	defer db.Close()

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count); err != nil {
		t.Fatalf("count items: %v", err)
	}
	return count
}

func TestRM(t *testing.T) {
	useTempDB(t)

	if code, _, stderr := run("first"); code != 0 {
		t.Fatalf("add first: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := run("second"); code != 0 {
		t.Fatalf("add second: code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := run("rm", "1")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("rm: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run()
	if want := "2. second\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list after rm: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = run("rm", "1")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "not found") {
		t.Fatalf("rm missing: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestRMErrors(t *testing.T) {
	useTempDB(t)

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{name: "missing id", args: []string{"rm"}, wantCode: 2, wantStderr: "usage"},
		{name: "non-numeric id", args: []string{"rm", "abc"}, wantCode: 2, wantStderr: "invalid id"},
		{name: "non-positive id", args: []string{"rm", "0"}, wantCode: 2, wantStderr: "invalid id"},
		{name: "extra arguments", args: []string{"rm", "1", "2"}, wantCode: 2, wantStderr: "usage"},
		{name: "missing item", args: []string{"rm", "999"}, wantCode: 1, wantStderr: "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := run(tt.args...)
			if code != tt.wantCode {
				t.Fatalf("code = %d; want %d", code, tt.wantCode)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q; want empty", stdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Fatalf("stderr = %q; want it to contain %q", stderr, tt.wantStderr)
			}
		})
	}
}

func TestTodayAndOlder(t *testing.T) {
	now := time.Now()
	oldDoneAt := now.AddDate(0, 0, -10)
	seedCLIDB(t,
		seedRow{content: "old open", status: "open", createdAt: now.AddDate(0, 0, -2)},
		seedRow{content: "new open", status: "open", createdAt: now},
		seedRow{content: "old done", status: "done", createdAt: now.AddDate(0, 0, -10), doneAt: &oldDoneAt},
	)

	code, stdout, stderr := run("--older", "1d")
	if want := "1. old open\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("--older: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = run("--today")
	if want := "2. new open\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("--today: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = run()
	if want := "2. new open\n1. old open\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}
}

func TestPruneCLI(t *testing.T) {
	now := time.Now()
	oldDoneAt := now.AddDate(0, 0, -40)
	newDoneAt := now.Add(-time.Hour)
	path := seedCLIDB(t,
		seedRow{content: "old open", status: "open", createdAt: now.AddDate(0, 0, -100)},
		seedRow{content: "new open", status: "open", createdAt: now.Add(-time.Hour)},
		seedRow{content: "old done", status: "done", createdAt: now.AddDate(0, 0, -40), doneAt: &oldDoneAt},
		seedRow{content: "new done", status: "done", createdAt: now.Add(-time.Hour), doneAt: &newDoneAt},
	)

	code, stdout, stderr := run("prune", "--open", "90d")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("prune open: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = run()
	if want := "2. new open\n"; code != 0 || stdout != want || stderr != "" {
		t.Fatalf("list after prune open: code=%d stdout=%q stderr=%q; want stdout %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = run("prune", "--done", "30d")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("prune done: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if got := countItems(t, path); got != 2 {
		t.Fatalf("remaining items = %d; want 2", got)
	}
}

func TestV03ArgumentErrors(t *testing.T) {
	useTempDB(t)

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{name: "prune missing arguments", args: []string{"prune"}, wantCode: 2, wantStderr: "usage"},
		{name: "prune missing age", args: []string{"prune", "--done"}, wantCode: 2, wantStderr: "usage"},
		{name: "prune unknown flag", args: []string{"prune", "--all", "30d"}, wantCode: 2, wantStderr: "usage"},
		{name: "prune age without d", args: []string{"prune", "--done", "30"}, wantCode: 2, wantStderr: "invalid age"},
		{name: "prune zero age", args: []string{"prune", "--done", "0d"}, wantCode: 2, wantStderr: "invalid age"},
		{name: "prune negative age", args: []string{"prune", "--done", "-30d"}, wantCode: 2, wantStderr: "invalid age"},
		{name: "prune extra arguments", args: []string{"prune", "--done", "30d", "x"}, wantCode: 2, wantStderr: "usage"},
		{name: "prune both modes", args: []string{"prune", "--done", "30d", "--open", "90d"}, wantCode: 2, wantStderr: "usage"},
		{name: "today extra arguments", args: []string{"--today", "x"}, wantCode: 2, wantStderr: "usage"},
		{name: "older missing age", args: []string{"--older"}, wantCode: 2, wantStderr: "usage"},
		{name: "older age without d", args: []string{"--older", "3"}, wantCode: 2, wantStderr: "invalid age"},
		{name: "older zero age", args: []string{"--older", "0d"}, wantCode: 2, wantStderr: "invalid age"},
		{name: "older extra arguments", args: []string{"--older", "3d", "x"}, wantCode: 2, wantStderr: "usage"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := run(tt.args...)
			if code != tt.wantCode {
				t.Fatalf("code = %d; want %d", code, tt.wantCode)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q; want empty", stdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Fatalf("stderr = %q; want it to contain %q", stderr, tt.wantStderr)
			}
		})
	}
}
