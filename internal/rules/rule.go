package rules

import (
	"sort"

	"github.com/graypatrick/oops/internal/command"
)

// Candidate is a suggested corrected command.
type Candidate struct {
	Script      string
	Description string
	Confidence  float64
	Source      string
}

// Rule is the interface that all fix rules implement.
type Rule interface {
	Name() string
	Priority() int
	Match(cmd *command.Command) bool
	GetNewCommands(cmd *command.Command) ([]Candidate, error)
}

// Registry holds all registered rules.
type Registry struct {
	rules    []Rule
	disabled map[string]bool
}

// NewRegistry creates a new Registry.
func NewRegistry(disabled []string) *Registry {
	dm := make(map[string]bool, len(disabled))
	for _, d := range disabled {
		dm[d] = true
	}
	return &Registry{disabled: dm}
}

// Register adds a rule to the registry.
func (r *Registry) Register(rule Rule) {
	if !r.disabled[rule.Name()] {
		r.rules = append(r.rules, rule)
	}
}

// SortedRules returns rules sorted by priority (ascending).
func (r *Registry) SortedRules() []Rule {
	sorted := make([]Rule, len(r.rules))
	copy(sorted, r.rules)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority() < sorted[j].Priority()
	})
	return sorted
}
