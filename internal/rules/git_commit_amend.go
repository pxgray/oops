package rules

import (
	"strings"

	"github.com/graypatrick/oops/internal/command"
)

type GitCommitAmendRule struct{}

func (r *GitCommitAmendRule) Name() string  { return "git_commit_amend" }
func (r *GitCommitAmendRule) Priority() int { return 35 }

func (r *GitCommitAmendRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "git" {
		return false
	}
	args := cmd.Args()
	if len(args) == 0 || args[0] != "commit" {
		return false
	}
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "nothing to commit") ||
		strings.Contains(out, "nothing added to commit")
}

func (r *GitCommitAmendRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	return []Candidate{{
		Script:      cmd.Script + " --amend",
		Description: "Amend the previous commit",
		Confidence:  0.8,
		Source:      r.Name(),
	}}, nil
}
