package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const plistLabel = "com.focus.timer"

func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", plistLabel+".plist")
}

func installPlist(endTime time.Time, sessionID string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot determine executable path: %w", err)
	}

	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>%s</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>_complete</string>
        <string>%s</string>
    </array>
    <key>StartCalendarInterval</key>
    <dict>
        <key>Month</key>
        <integer>%d</integer>
        <key>Day</key>
        <integer>%d</integer>
        <key>Hour</key>
        <integer>%d</integer>
        <key>Minute</key>
        <integer>%d</integer>
    </dict>
    <key>StandardOutPath</key>
    <string>/tmp/focus-timer.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/focus-timer.log</string>
</dict>
</plist>`, plistLabel, exePath, sessionID,
		endTime.Month(), endTime.Day(), endTime.Hour(), endTime.Minute())

	if err := os.MkdirAll(filepath.Dir(plistPath()), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(plistPath(), []byte(plist), 0644); err != nil {
		return err
	}

	uid := os.Getuid()
	domain := fmt.Sprintf("gui/%d", uid)

	// Bootout any stale job first (ignore error if not loaded)
	exec.Command("launchctl", "bootout", domain+"/"+plistLabel).Run()

	cmd := exec.Command("launchctl", "bootstrap", domain, plistPath())
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl bootstrap failed: %s %w", string(out), err)
	}

	return nil
}

func cleanupPlist() {
	uid := os.Getuid()
	target := fmt.Sprintf("gui/%d/%s", uid, plistLabel)
	exec.Command("launchctl", "bootout", target).Run()
	os.Remove(plistPath())
}
