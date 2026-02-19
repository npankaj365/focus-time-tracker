package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func cmdStart(minutes int, category string) {
	state, err := readState()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading state: %v\n", err)
		os.Exit(1)
	}

	if state.IsRunning {
		remaining := time.Until(time.UnixMilli(state.EndTime))
		if remaining > 0 {
			fmt.Fprintf(os.Stderr, "Timer already running (%s remaining). Stop it first.\n", formatDuration(remaining))
			os.Exit(1)
		}
		// Timer should have completed but _complete didn't fire — save session and clean up
		session := Session{
			Duration: state.Duration,
			Category: state.Category,
			EndTime:  state.EndTime,
		}
		appendSession(session)
		cleanupPlist()
		fmt.Printf("Saved missed session: %s (%s)\n", formatSeconds(state.Duration), state.Category)
	}

	now := time.Now()
	endTime := now.Add(time.Duration(minutes) * time.Minute)

	sessionID := fmt.Sprintf("%d-%d", now.UnixMilli(), rand.Intn(10000))

	newState := State{
		IsRunning: true,
		SessionID: sessionID,
		StartTime: now.UnixMilli(),
		EndTime:   endTime.UnixMilli(),
		Duration:  minutes * 60,
		Category:  category,
	}

	if err := writeState(newState); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving state: %v\n", err)
		os.Exit(1)
	}

	if err := installPlist(endTime, sessionID); err != nil {
		writeState(State{IsRunning: false})
		fmt.Fprintf(os.Stderr, "Error scheduling timer: %v\n", err)
		os.Exit(1)
	}

	enableDND()

	fmt.Printf("Timer started: %d minutes (%s)\n", minutes, category)
	fmt.Printf("Ends at %s\n", endTime.Format("15:04"))
}

func cmdStop() {
	state, err := readState()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading state: %v\n", err)
		os.Exit(1)
	}

	if !state.IsRunning {
		fmt.Fprintln(os.Stderr, "No timer running.")
		os.Exit(1)
	}

	cleanupPlist()
	writeState(State{IsRunning: false})
	disableDND()
	fmt.Println("Timer cancelled.")
}

func cmdComplete(sessionID string) {
	state, err := readState()
	if err != nil {
		os.Exit(1)
	}

	if !state.IsRunning || (sessionID != "" && state.SessionID != sessionID) {
		return
	}

	session := Session{
		Duration: state.Duration,
		Category: state.Category,
		EndTime:  time.Now().UnixMilli(),
	}

	appendSession(session)
	writeState(State{IsRunning: false})
	disableDND()
	notifyComplete(state.Duration, state.Category)
	// cleanupPlist last — bootout kills the running job
	cleanupPlist()
}

func cmdStatus() {
	state, err := readState()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading state: %v\n", err)
		os.Exit(1)
	}

	if state.IsRunning {
		remaining := time.Until(time.UnixMilli(state.EndTime))
		if remaining > 0 {
			fmt.Printf("Timer running: %s remaining (%s)\n", formatDuration(remaining), state.Category)
		} else {
			fmt.Println("Timer completed, awaiting cleanup.")
		}
	} else {
		fmt.Println("No timer running.")
	}

	sessions, err := readSessions()
	if err != nil {
		return
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var count int
	var totalSec int
	for _, s := range sessions {
		if time.UnixMilli(s.EndTime).After(todayStart) {
			count++
			totalSec += s.Duration
		}
	}

	if count > 0 {
		fmt.Printf("Today: %d sessions, %s total\n", count, formatSeconds(totalSec))
	} else {
		fmt.Println("Today: 0 sessions.")
	}
}

func cmdStats() {
	sessions, err := readSessions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading sessions: %v\n", err)
		os.Exit(1)
	}

	now := time.Now()
	loc := now.Location()

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)

	// Week starts Monday
	weekday := now.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	thisWeek := today.AddDate(0, 0, -int(weekday-time.Monday))
	lastWeek := thisWeek.AddDate(0, 0, -7)

	thisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	lastMonth := thisMonth.AddDate(0, -1, 0)

	type period struct {
		label string
		from  time.Time
		to    time.Time
	}

	periods := []period{
		{"Today", today, now},
		{"Yesterday", yesterday, today},
		{"This week", thisWeek, now},
		{"Last week", lastWeek, thisWeek},
		{"This month", thisMonth, now},
		{"Last month", lastMonth, thisMonth},
	}

	// Aggregate
	type stat struct {
		count int
		secs  int
	}
	stats := make([]stat, len(periods))
	for _, s := range sessions {
		t := time.UnixMilli(s.EndTime)
		for i, p := range periods {
			if !t.Before(p.from) && t.Before(p.to) {
				stats[i].count++
				stats[i].secs += s.Duration
			}
		}
	}

	// Print with comparison
	for i := 0; i < len(periods); i += 2 {
		cur := stats[i]
		prev := stats[i+1]

		diff := ""
		if prev.secs > 0 {
			delta := cur.secs - prev.secs
			if delta > 0 {
				diff = fmt.Sprintf("  +%s", formatSeconds(delta))
			} else if delta < 0 {
				diff = fmt.Sprintf("  -%s", formatSeconds(-delta))
			} else {
				diff = "  same"
			}
		}

		fmt.Printf("%-12s %3d sessions  %8s%s\n",
			periods[i].label, cur.count, formatSeconds(cur.secs), diff)
		fmt.Printf("%-12s %3d sessions  %8s\n",
			periods[i+1].label, prev.count, formatSeconds(prev.secs))
		if i+2 < len(periods) {
			fmt.Println()
		}
	}
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatSeconds(totalSec int) string {
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
