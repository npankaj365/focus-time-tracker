package main

import (
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
)

var nudges = []string{
	"Take a break.",
	"Stretch now.",
	"Walk a bit.",
	"Rest your eyes.",
	"Grab some water.",
	"Step outside.",
	"Breathe deeply.",
}

func notifyComplete(_ int, _ string) {
	msg := nudges[rand.Intn(len(nudges))]

	script := `display notification "` + msg + `" with title "Focus Complete"`
	exec.Command("osascript", "-e", script).Run()

	// Look for chime.mp3 next to binary, then in ~/.focus/, else system sound
	chime := "/System/Library/Sounds/Glass.aiff"
	for _, dir := range chimeDirs() {
		candidate := filepath.Join(dir, "chime.mp3")
		if _, err := os.Stat(candidate); err == nil {
			chime = candidate
			break
		}
	}
	exec.Command("afplay", chime).Run()
}

func chimeDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, dataDir())
	return dirs
}

// enableDND turns on Do Not Disturb via macOS Shortcuts.
// Requires a one-time Shortcut named "Focus DND On" (Set Focus → DND → Turn On).
func enableDND() {
	exec.Command("shortcuts", "run", "Focus DND On").Run()
}

// disableDND turns off Do Not Disturb via macOS Shortcuts.
// Requires a one-time Shortcut named "Focus DND Off" (Set Focus → DND → Turn Off).
func disableDND() {
	exec.Command("shortcuts", "run", "Focus DND Off").Run()
}
