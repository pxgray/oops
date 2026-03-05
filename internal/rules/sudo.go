package rules

import (
	"strings"

	"github.com/graypatrick/oops/internal/command"
)

type SudoRule struct{}

func (r *SudoRule) Name() string  { return "sudo" }
func (r *SudoRule) Priority() int { return 20 }

func (r *SudoRule) Match(cmd *command.Command) bool {
	if strings.HasPrefix(cmd.Script, "sudo ") {
		return false
	}
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "permission denied") ||
		strings.Contains(out, "operation not permitted") ||
		strings.Contains(out, "eacces")
}

func (r *SudoRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	return []Candidate{{
		Script:      "sudo " + cmd.Script,
		Description: "Run with sudo",
		Confidence:  0.9,
		Source:      r.Name(),
	}}, nil
}
