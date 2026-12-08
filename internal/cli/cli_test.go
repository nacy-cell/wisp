package cli_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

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
