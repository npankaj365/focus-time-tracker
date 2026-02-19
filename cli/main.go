package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "start":
		minutes, category := parseStartArgs(os.Args[2:])
		cmdStart(minutes, category)
	case "stop":
		cmdStop()
	case "status":
		cmdStatus()
	case "stats":
		cmdStats()
	case "_complete":
		sid := ""
		if len(os.Args) > 2 {
			sid = os.Args[2]
		}
		cmdComplete(sid)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func parseStartArgs(args []string) (int, string) {
	minutes := 25
	category := "Research"

	i := 0
	for i < len(args) {
		if args[i] == "-c" && i+1 < len(args) {
			category = args[i+1]
			i += 2
		} else {
			if m, err := strconv.Atoi(args[i]); err == nil && m > 0 {
				minutes = m
			}
			i++
		}
	}
	return minutes, category
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  focus start [minutes] [-c category]   Start timer (default: 25min)")
	fmt.Println("  focus stop                             Cancel running timer")
	fmt.Println("  focus status                           Show timer + today's summary")
	fmt.Println("  focus stats                            Compare focus across periods")
}
