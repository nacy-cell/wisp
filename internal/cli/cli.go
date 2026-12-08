package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"wisp/internal/store"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return withStore(stderr, func(s *store.Store) int {
			return list(s, stdout, stderr)
		})
	}

	if args[0] == "done" {
		return runDone(args[1:], stderr)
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

func list(s *store.Store, stdout, stderr io.Writer) int {
	items, err := s.ListOpen()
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

	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id <= 0 {
		fmt.Fprintf(stderr, "wisp: invalid id %q\n", args[0])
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
