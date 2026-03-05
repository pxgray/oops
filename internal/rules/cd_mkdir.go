package rules

import (
	"strings"

	"github.com/graypatrick/oops/internal/command"
)

type CdMkdirRule struct{}

func (r *CdMkdirRule) Name() string  { return "cd_mkdir" }
func (r *CdMkdirRule) Priority() int { return 40 }

func (r *CdMkdirRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "cd" {
		return false
	}
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "no such file or directory") ||
		strings.Contains(out, "not a directory")
}

func (r *CdMkdirRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	args := cmd.Args()
	if len(args) == 0 {
		return nil, nil
	}
	dir := args[0]
	return []Candidate{{
		Script:      "mkdir -p " + dir + " && cd " + dir,
		Description: "Create directory and cd into it",
		Confidence:  0.85,
		Source:      r.Name(),
	}}, nil
}
