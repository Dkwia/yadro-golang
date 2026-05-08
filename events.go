package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Event struct {
	AbsTime int64
	Player  int
	ID      int
	Extra   string
}

type timeTracker struct {
	day     int64
	prevRaw int64
	seen    bool
}

func parseClock(s string) (int64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("bad time format: %q", s)
	}

	h, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	sec, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, err
	}

	return int64(h*3600 + m*60 + sec), nil
}

func readEvents(path string) ([]Event, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var events []Event
	var tracker timeTracker
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		ev, err := parseEvent(line, &tracker)
		if err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func parseEvent(line string, tr *timeTracker) (Event, error) {
	if !strings.HasPrefix(line, "[") {
		return Event{}, fmt.Errorf("bad event line: %q", line)
	}
	closeIdx := strings.IndexByte(line, ']')
	if closeIdx < 0 {
		return Event{}, fmt.Errorf("bad timestamp: %q", line)
	}

	rawTS := line[1:closeIdx]
	rawSec, err := parseClock(rawTS)
	if err != nil {
		return Event{}, err
	}
	if tr.seen && rawSec < tr.prevRaw {
		tr.day++
	}
	tr.seen = true
	tr.prevRaw = rawSec
	abs := tr.day*86400 + rawSec

	rest := strings.TrimSpace(line[closeIdx+1:])
	fields := strings.Fields(rest)
	if len(fields) < 2 {
		return Event{}, fmt.Errorf("bad event payload: %q", line)
	}

	pid, err := strconv.Atoi(fields[0])
	if err != nil {
		return Event{}, err
	}
	id, err := strconv.Atoi(fields[1])
	if err != nil {
		return Event{}, err
	}

	extra := ""
	if len(fields) > 2 {
		extra = strings.Join(fields[2:], " ")
	}

	return Event{
		AbsTime: abs,
		Player:  pid,
		ID:      id,
		Extra:   extra,
	}, nil
}
