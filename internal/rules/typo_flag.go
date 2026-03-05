package rules

import (
	"strings"

	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/predictor"
)

type TypoFlagRule struct{}

func (r *TypoFlagRule) Name() string  { return "typo_flag" }
func (r *TypoFlagRule) Priority() int { return 50 }

// Match always returns false: this rule requires error output to identify the
// bad flag, which is not available in the current shell hook design.
func (r *TypoFlagRule) Match(_ *command.Command) bool { return false }

func (r *TypoFlagRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	return nil, nil
}

// FuzzyMatchFlag finds the closest valid flag to badFlag.
// Retained for use if output capture is added in future.
func fuzzyMatchFlag(badFlag string, validFlags []string) []predictor.Suggestion {
	stripped := strings.TrimLeft(badFlag, "-")
	return predictor.FuzzyMatch(stripped, validFlags, 3)
}
