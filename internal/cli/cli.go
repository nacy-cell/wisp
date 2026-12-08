package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"wisp/internal/store"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2

	maxAgeDays = 36500 // 100 years; keeps duration arithmetic sane.
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return withStore(stderr, func(s *store.Store) int {
			return list(s, time.Time{}, time.Time{}, stdout, stderr)
		})
	}

	switch args[0] {
	case "done":
		return runDone(args[1:], stderr)
	case "rm":
		return runRM(args[1:], stderr)
	case "prune":
		return runPrune(args[1:], stderr)
	case "--today":
		return runToday(args[1:], stdout, stderr)
	case "--older":
		return runOlder(args[1:], stdout, stderr)
	}

	content := strings.Join(args, " ")
	if strings.TrimSpace(content) == "" {
		fmt.Fprintln(stderr, "usage: wisp <text>")
		return exitUsage
	}

	return withStore(stderr, func(s *store.Store) int {
		return add(s, content, stdout, stderr)
	})
}

func add(s *store.Store, content string, stdout, stderr io.Writer) int {
	id, err := s.Add(content)
	if err != nil {
		return failure(stderr, err)
	}
	if _, err := fmt.Fprintln(stdout, id); err != nil {
		return failure(stderr, err)
	}
	return exitOK
}

func list(s *store.Store, from, to time.Time, stdout, stderr io.Writer) int {
	items, err := s.ListOpenBetween(from, to)
	if err != nil {
		return failure(stderr, err)
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(stdout, "%d. %s\n", item.ID, item.Content); err != nil {
			return failure(stderr, err)
		}
	}
	return exitOK
}

func runDone(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: wisp done <id>")
		return exitUsage
	}

	id, err := parseID(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "wisp: %v\n", err)
		return exitUsage
	}

	return withStore(stderr, func(s *store.Store) int {
		found, err := s.MarkDone(id)
		if err != nil {
			return failure(stderr, err)
		}
		if !found {
			fmt.Fprintf(stderr, "wisp: item %d not found\n", id)
			return exitFailure
		}
		return exitOK
	})
}

func runRM(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: wisp rm <id>")
		return exitUsage
	}

	id, err := parseID(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "wisp: %v\n", err)
		return exitUsage
	}

	return withStore(stderr, func(s *store.Store) int {
		found, err := s.Delete(id)
		if err != nil {
			return failure(stderr, err)
		}
		if !found {
			fmt.Fprintf(stderr, "wisp: item %d not found\n", id)
			return exitFailure
		}
		return exitOK
	})
}

func runPrune(args []string, stderr io.Writer) int {
	if len(args) != 2 || (args[0] != "--done" && args[0] != "--open") {
		fmt.Fprintln(stderr, "usage: wisp prune --done <days>d | --open <days>d")
		return exitUsage
	}

	days, err := parseAgeDays(args[1])
	if err != nil {
		fmt.Fprintf(stderr, "wisp: %v\n", err)
		return exitUsage
	}
	cutoff := time.Now().AddDate(0, 0, -days)

	return withStore(stderr, func(s *store.Store) int {
		var pruneErr error
		if args[0] == "--done" {
			_, pruneErr = s.PruneDone(cutoff)
		} else {
			_, pruneErr = s.PruneOpen(cutoff)
		}
		if pruneErr != nil {
			return failure(stderr, pruneErr)
		}
		return exitOK
	})
}

func runToday(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: wisp --today")
		return exitUsage
	}

	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 0, 1)

	return withStore(stderr, func(s *store.Store) int {
		return list(s, from, to, stdout, stderr)
	})
}

func runOlder(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: wisp --older <days>d")
		return exitUsage
	}

	days, err := parseAgeDays(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "wisp: %v\n", err)
		return exitUsage
	}
	cutoff := time.Now().AddDate(0, 0, -days)

	return withStore(stderr, func(s *store.Store) int {
		return list(s, time.Time{}, cutoff, stdout, stderr)
	})
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id %q", value)
	}
	return id, nil
}

func parseAgeDays(value string) (int, error) {
	if !strings.HasSuffix(value, "d") {
		return 0, fmt.Errorf("invalid age %q (want <days>d)", value)
	}
	days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
	if err != nil || days <= 0 || days > maxAgeDays {
		return 0, fmt.Errorf("invalid age %q (want positive <days>d)", value)
	}
	return days, nil
}

func withStore(stderr io.Writer, fn func(*store.Store) int) int {
	path, err := store.DefaultPath()
	if err != nil {
		return failure(stderr, err)
	}
	s, err := store.Open(path)
	if err != nil {
		return failure(stderr, err)
	}
	defer s.Close()
	return fn(s)
}

func failure(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "wisp: %v\n", err)
	return exitFailure
}
