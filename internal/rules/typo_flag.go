package rules

import (
	"regexp"
	"strings"

	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/predictor"
)

var badFlagRe = regexp.MustCompile(`(?i)unknown (?:flag|option)[:\s]+['"]?(--?[a-zA-Z][a-zA-Z0-9_-]*)['"]?`)

type TypoFlagRule struct{}

func (r *TypoFlagRule) Name() string  { return "typo_flag" }
func (r *TypoFlagRule) Priority() int { return 50 }

func (r *TypoFlagRule) Match(cmd *command.Command) bool {
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "unknown flag") ||
		strings.Contains(out, "unrecognized option") ||
		strings.Contains(out, "invalid option") ||
		strings.Contains(out, "no such option")
}

func (r *TypoFlagRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	m := badFlagRe.FindStringSubmatch(cmd.Output)
	if m == nil {
		return nil, nil
	}
	badFlag := m[1]

	validFlags := predictor.ParseFlags(cmd.CommandName())
	if len(validFlags) == 0 {
		return nil, nil
	}

	suggs := predictor.FuzzyMatchFlag(badFlag, validFlags)
	var candidates []Candidate
	for _, s := range suggs {
		newScript := strings.Replace(cmd.Script, badFlag, s.Value, 1)
		candidates = append(candidates, Candidate{
			Script:      newScript,
			Description: "Replace " + badFlag + " with " + s.Value,
			Confidence:  s.Score * 0.8,
			Source:      r.Name(),
		})
	}
	return candidates, nil
}
