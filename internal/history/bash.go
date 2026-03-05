package history

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type BashHistory struct {
	path string
}

func NewBashHistory() *BashHistory {
	home, _ := os.UserHomeDir()
	return &BashHistory{path: filepath.Join(home, ".bash_history")}
}

func (b *BashHistory) Entries(limit int) ([]Entry, error) {
	f, err := os.Open(b.path)
	if err != nil {
		return nil, nil //nolint:nilerr
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		// skip timestamp lines (#1234567890)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
	}

	var entries []Entry
	start := 0
	if len(lines) > limit {
		start = len(lines) - limit
	}
	for _, line := range lines[start:] {
		entries = append(entries, Entry{Command: line, When: time.Time{}})
	}
	return entries, nil
}
