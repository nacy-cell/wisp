# wisp

One command to put a thought down and get back to what you were doing.

[简体中文](README.md) | English

wisp is a local-first, agent-agnostic "thought offloading" CLI: it only captures and crosses off, nothing else.

No priorities, tags, due dates, search, stats, sync, TUI / desktop management UI, or LLM integration.

## Usage

```sh
wisp "check the log level in auth.ts"   # capture a thought, print its id
wisp                                    # list open items, newest first
wisp done 1                             # mark #1 done

wisp --today                            # list open items created today
wisp --older 3d                         # list open items older than 3 days
wisp rm 1                               # delete #1, no confirmation
wisp prune --done 30d                   # delete items done more than 30 days ago
wisp prune --open 90d                   # delete open items older than 90 days
```

## Agent CLI entry

The repo ships a project-level Skill at `.claude/skills/wisp/`. After starting a new Claude Code session in this repo:

- `/wisp "check the log level in auth.ts"`: explicit capture;
- or explicitly say "记一下…" (remember this…);
- or run `! wisp "..."` from the input box (requires `wisp` on PATH).

The Skill's `description` hard-codes the rule: it runs only when the user explicitly asks to record something, and never auto-captures todos, ideas, or follow-ups from the conversation.

## Global hotkey (optional)

```sh
make hotkey      # builds bin/wisp-hotkey (bin/wisp-hotkey.exe on Windows)
./bin/wisp-hotkey
```

Default hotkey: **Ctrl+Alt+W** (**Ctrl+Option+W** on macOS). It opens a single-line input; press Enter to record into the same database, or cancel to discard. The daemon captures input only—no persistent list, management UI, or notifications. It also honors `WISP_DB_PATH`. Press Ctrl+C to stop.

Platform requirements:

- **Windows**: no extra dependencies; uses the system PowerShell input box.
- **macOS**: requires CGO. On first run, grant Accessibility / Input Monitoring to the terminal app in System Settings → Privacy & Security, or hotkey registration fails. Uses the system `osascript` dialog.
- **Linux**: requires X11 (or XWayland) and CGO; install `libx11-dev` to build. The dialog needs `zenity`, `yad`, or `kdialog`. Native Wayland sessions are not supported.
- If Ctrl+Alt+W is taken by another app, the daemon logs the registration failure; change the combination in `cmd/wisp-hotkey/hotkey_*.go` and rebuild.

### One-click install: wisp + Skill

macOS / Linux:

```sh
curl -fsSL https://github.com/nacy-cell/wisp/releases/latest/download/install.sh | WISP_SKILL=1 sh
```

Windows:

```powershell
$env:WISP_SKILL="1"; irm https://github.com/nacy-cell/wisp/releases/latest/download/install.ps1 | iex
```