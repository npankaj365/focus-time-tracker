package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type State struct {
	IsRunning bool   `json:"isRunning"`
	SessionID string `json:"sessionId,omitempty"`
	StartTime int64  `json:"startTime,omitempty"`
	EndTime   int64  `json:"endTime,omitempty"`
	Duration  int    `json:"duration,omitempty"`
	Category  string `json:"category,omitempty"`
}

type Session struct {
	Duration int
	Category string
	EndTime  int64
}

const csvHeader = "Start Time,End Time,Tag,Note,Tree Type,Is Success"

func dataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".focus")
}

func ensureDataDir() error {
	return os.MkdirAll(dataDir(), 0755)
}

func statePath() string {
	return filepath.Join(dataDir(), "state.json")
}

func sessionsPath() string {
	return filepath.Join(dataDir(), "sessions.csv")
}

func readState() (State, error) {
	var state State
	data, err := os.ReadFile(statePath())
	if err != nil {
		if os.IsNotExist(err) {
			return State{IsRunning: false}, nil
		}
		return state, err
	}
	err = json.Unmarshal(data, &state)
	return state, err
}

func writeState(state State) error {
	if err := ensureDataDir(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(), data, 0644)
}

func readSessions() ([]Session, error) {
	f, err := os.Open(sessionsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return []Session{}, nil
		}
		return nil, err
	}
	defer f.Close()

	var sessions []Session
	scanner := bufio.NewScanner(f)

	// Skip header
	if scanner.Scan() {
		// consumed header line
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		s, err := parseCSVLine(line)
		if err != nil {
			continue
		}
		sessions = append(sessions, s)
	}
	return sessions, scanner.Err()
}

func parseCSVLine(line string) (Session, error) {
	fields := splitCSV(line)
	if len(fields) < 6 {
		return Session{}, fmt.Errorf("too few fields")
	}

	if strings.ToLower(fields[5]) != "true" {
		return Session{}, fmt.Errorf("not a successful session")
	}

	startTime, err := parseJSDate(fields[0])
	if err != nil {
		return Session{}, fmt.Errorf("bad start time: %w", err)
	}

	endTime, err := parseJSDate(fields[1])
	if err != nil {
		return Session{}, fmt.Errorf("bad end time: %w", err)
	}

	duration := int(endTime.Sub(startTime).Seconds())
	return Session{
		Duration: duration,
		Category: fields[2],
		EndTime:  endTime.UnixMilli(),
	}, nil
}

// splitCSV splits a CSV line respecting quoted fields.
func splitCSV(line string) []string {
	var fields []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '"':
			inQuotes = !inQuotes
		case c == ',' && !inQuotes:
			fields = append(fields, current.String())
			current.Reset()
		default:
			current.WriteByte(c)
		}
	}
	fields = append(fields, current.String())
	return fields
}

func appendSession(session Session) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	path := sessionsPath()
	isNew := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		isNew = true
	}

	// Ensure file ends with newline before appending (extension exports may not)
	if !isNew {
		if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 && raw[len(raw)-1] != '\n' {
			// Open briefly to append the missing newline
			fix, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
			if err == nil {
				fix.WriteString("\n")
				fix.Close()
			}
		}
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if isNew {
		fmt.Fprintln(f, csvHeader)
	}

	startTime := time.UnixMilli(session.EndTime - int64(session.Duration)*1000)
	endTime := time.UnixMilli(session.EndTime)

	// Match the JS Date.toString() format used by the extension
	row := fmt.Sprintf("\"%s\",\"%s\",\"%s\",\"\",\"Cedar\",\"True\"",
		formatJSDate(startTime),
		formatJSDate(endTime),
		session.Category,
	)
	fmt.Fprintln(f, row)
	return nil
}

// parseJSDate parses JS Date.toString() format, stripping the parenthetical
// timezone name which can be short "(EST)" or long "(Eastern Standard Time)".
func parseJSDate(s string) (time.Time, error) {
	// Strip "(timezone name)" suffix — parse only the numeric offset
	if idx := strings.Index(s, "("); idx > 0 {
		s = strings.TrimSpace(s[:idx])
	}
	return time.Parse("Mon Jan 02 2006 15:04:05 GMT-0700", s)
}

// formatJSDate produces the same format as JavaScript's Date.toString():
// "Mon Feb 10 2026 14:30:00 GMT-0500 (EST)"
func formatJSDate(t time.Time) string {
	zone, offset := t.Zone()
	sign := "+"
	if offset < 0 {
		sign = "-"
		offset = -offset
	}
	hours := offset / 3600
	minutes := (offset % 3600) / 60
	return fmt.Sprintf("%s%s%02d%02d (%s)",
		t.Format("Mon Jan 02 2006 15:04:05 GMT"),
		sign, hours, minutes, zone)
}
