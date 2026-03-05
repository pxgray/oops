package history

import "time"

// Entry represents a single history entry.
type Entry struct {
	Command string
	When    time.Time
}

// History is the interface for shell history providers.
type History interface {
	Entries(limit int) ([]Entry, error)
}
