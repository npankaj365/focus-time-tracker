# Focus CLI — Spec

## Overview

Minimal CLI Pomodoro timer for macOS. Fire-and-forget: starts a timer and exits, launchd handles the countdown, notification fires on completion. Sessions persist to a local JSON file.

No browser dependency. No TUI. No daemon.

## Commands

```
focus start [minutes] [-c category]   # Start timer (default: 25min)
focus stop                             # Cancel running timer, discard session
focus status                           # Show timer state + today's summary
```

## Architecture

```
focus start 25 -c research
    │
    ├─ Write state to ~/.focus/state.json (startTime, endTime, duration, category)
    ├─ Generate launchd plist → ~/Library/LaunchAgents/com.focus.timer.plist
    ├─ Load plist via launchctl (schedules one-shot job at endTime)
    └─ Exit immediately. Terminal is free.

[launchd fires at endTime]
    │
    ├─ Run: focus _complete (internal command)
    │   ├─ Read state.json, append session to sessions.json
    │   ├─ Clear state.json (mark as idle)
    │   ├─ Unload + delete plist
    │   ├─ Play system sound: afplay /System/Library/Sounds/Glass.aiff
    │   └─ Show macOS notification via osascript
    └─ Done.

focus stop
    │
    ├─ Read state.json → verify timer is running
    ├─ Unload + delete launchd plist
    ├─ Clear state.json (no session saved — discarded)
    └─ Print "Timer cancelled."

focus status
    │
    ├─ Read state.json → compute remaining time (endTime - now)
    ├─ Read sessions.json → filter today's sessions
    └─ Print:
        "Timer running: 14:32 remaining (research)"
        "Today: 3 sessions, 1h 15m total"
```

## Data

### `~/.focus/state.json` — Current timer state

```json
{
  "isRunning": true,
  "startTime": 1707580000000,
  "endTime": 1707581500000,
  "duration": 1500,
  "category": "research"
}
```

When idle: `{ "isRunning": false }`

### `~/.focus/sessions.json` — Completed sessions

```json
[
  {
    "duration": 1500,
    "category": "research",
    "endTime": 1707581500000
  }
]
```

Same schema as the Chrome extension's session objects for future interop.

## Behaviors

| Scenario | Behavior |
|---|---|
| `focus start` with no args | 25-minute timer, category "Uncategorized" |
| `focus start 25` while timer running | Error: "Timer already running (14:32 remaining). Stop it first." |
| `focus stop` with no timer | Error: "No timer running." |
| `focus status` with no timer | "No timer running.\nToday: 0 sessions." |
| Machine sleeps through timer end | launchd fires on wake, session recorded normally |
| Manual stop (`focus stop`) | Session discarded, not saved |
| Timer completes naturally | Session saved to sessions.json |

## Notification (on completion)

1. **macOS notification**: via `osascript -e 'display notification "25-minute focus session complete" with title "Focus"'`
2. **System sound**: `afplay /System/Library/Sounds/Glass.aiff`

Both fire from the `focus _complete` handler.

## launchd Plist

Generated at `~/Library/LaunchAgents/com.focus.timer.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "...">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.focus.timer</string>
    <key>ProgramArguments</key>
    <array>
        <string>/path/to/focus</string>
        <string>_complete</string>
    </array>
    <key>StartCalendarInterval</key>
    <dict>
        <!-- computed from endTime -->
        <key>Hour</key><integer>14</integer>
        <key>Minute</key><integer>30</integer>
    </dict>
    <key>RunAtLoad</key>
    <false/>
</dict>
</plist>
```

Note: `StartCalendarInterval` only has minute-level granularity. Timer will fire at the next matching minute boundary (up to ~59s early/late). Acceptable for Pomodoro use.

## Runtime

- **Go** — single binary, no runtime dependencies
- **stdlib only** — `encoding/json`, `os/exec`, `flag`, `fmt`, `os`, `path/filepath`, `time`
- **Build**: `go build -o focus ./cli` → copy binary to PATH

## File Structure

```
cli/
  main.go         # Entry point, command dispatch
  timer.go        # start/stop/complete/status logic
  storage.go      # JSON read/write for state.json and sessions.json
  plist.go        # launchd plist generation and launchctl exec
  notify.go       # macOS notification + sound
  go.mod
```

## Non-Goals (v1)

- No sync with Chrome extension
- No TUI/interactive mode
- No break timer / Pomodoro cycles
- No stats beyond `focus status`
- No config file (defaults are hardcoded)
- No Linux/Windows support
