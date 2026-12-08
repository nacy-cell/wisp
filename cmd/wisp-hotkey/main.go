// Command wisp-hotkey listens for a global hotkey, shows a single-line input
// box, and records the entered text into the same SQLite queue as wisp.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.design/x/hotkey"
	"golang.design/x/hotkey/mainthread"

	"wisp/internal/store"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("wisp-hotkey: ")
	mainthread.Init(run)
}

func run() {
	path, err := store.DefaultPath()
	if err != nil {
		log.Fatalf("database path: %v", err)
	}
	s, err := store.Open(path)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer s.Close()

	hk := newHotkey()
	if err := hk.Register(); err != nil {
		log.Fatalf("register %s: %v (%s)", hotkeyLabel, err, hotkeyHint)
	}
	defer func() {
		if err := hk.Unregister(); err != nil {
			log.Printf("unregister: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("listening on %s; press Ctrl+C to stop", hotkeyLabel)
	for {
		select {
		case <-ctx.Done():
			return
		case <-hk.Keydown():
			content, err := promptText()
			if err != nil {
				log.Printf("input: %v", err)
				drainEvents(hk)
				continue
			}
			content = strings.TrimRight(content, "\r\n")
			if strings.TrimSpace(content) == "" {
				drainEvents(hk)
				continue
			}
			id, err := s.Add(content)
			if err != nil {
				log.Printf("record: %v", err)
			} else {
				log.Printf("recorded #%d", id)
			}
			drainEvents(hk)
		case <-hk.Keyup():
		}
	}
}

// drainEvents discards hotkey events that arrived while the input box was open
// so one press does not open a backlog of dialogs.
func drainEvents(hk *hotkey.Hotkey) {
	for {
		select {
		case <-hk.Keydown():
		case <-hk.Keyup():
		default:
			return
		}
	}
}
