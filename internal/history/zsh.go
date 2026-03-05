package history

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ZshHistory struct {
	path string
}

func NewZshHistory() *ZshHistory {
	home, _ := os.UserHomeDir()
	return &ZshHistory{path: filepath.Join(home, ".zsh_history")}
}

func (z *ZshHistory) Entries(limit int) ([]Entry, error) {
	f, err := os.Open(z.path)
	if err != nil {
		return nil, nil //nolint:nilerr
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		// Extended format: ": 1234567890:0;command"
		if strings.HasPrefix(line, ": ") {
			parts := strings.SplitN(line, ";", 2)
			if len(parts) == 2 {
				cmd := parts[1]
				// parse timestamp
				meta := strings.TrimPrefix(parts[0], ": ")
				tsParts := strings.SplitN(meta, ":", 2)
				var t time.Time
				if len(tsParts) == 2 {
					if ts, err := strconv.ParseInt(tsParts[0], 10, 64); err == nil {
						t = time.Unix(ts, 0)
					}
				}
				if cmd != "" {
					entries = append(entries, Entry{Command: cmd, When: t})
				}
			}
		} else {
			entries = append(entries, Entry{Command: line, When: time.Time{}})
		}
	}

	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	return entries, nil
}
