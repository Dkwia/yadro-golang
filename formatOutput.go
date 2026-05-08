package main

import (
	"bufio"
	"fmt"
)

func formatClock(totalSec int64) string {
	if totalSec < 0 {
		totalSec = 0
	}
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func printLine(w *bufio.Writer, absTime int64, format string, args ...any) {
	fmt.Fprintf(w, "[%s] "+format+"\n", append([]any{formatClock(absTime)}, args...)...)
}
