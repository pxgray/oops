package history

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type FishHistory struct {
	path string
}

func NewFishHistory() *FishHistory {
	home, _ := os.UserHomeDir()
	return &FishHistory{path: filepath.Join(home, ".local", "share", "fish", "fish_history")}
}

func (fi *FishHistory) Entries(limit int) ([]Entry, error) {
	f, err := os.Open(fi.path)
	if err != nil {
		return nil, nil //nolint:nilerr
	}
	defer f.Close()

	var entries []Entry
	var currentCmd string
	var currentTime time.Time

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "- cmd: ") {
			if currentCmd != "" {
				entries = append(entries, Entry{Command: currentCmd, When: currentTime})
			}
			currentCmd = strings.TrimPrefix(line, "- cmd: ")
			currentTime = time.Time{}
		} else if strings.HasPrefix(line, "  when: ") {
			tsStr := strings.TrimPrefix(line, "  when: ")
			if ts, err := strconv.ParseInt(tsStr, 10, 64); err == nil {
				currentTime = time.Unix(ts, 0)
			}
		}
	}
	if currentCmd != "" {
		entries = append(entries, Entry{Command: currentCmd, When: currentTime})
	}

	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	return entries, nil
}
