package rules

import (
	"os/exec"
	"strings"

	"github.com/graypatrick/oops/internal/command"
)

type GitCommitAmendRule struct{}

func (r *GitCommitAmendRule) Name() string  { return "git_commit_amend" }
func (r *GitCommitAmendRule) Priority() int { return 35 }

func (r *GitCommitAmendRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "git" || cmd.ExitCode == 0 {
		return false
	}
	args := cmd.Args()
	if len(args) == 0 || args[0] != "commit" {
		return false
	}
	// Confirm there is nothing staged to commit.
	c := exec.Command("git", "status", "--porcelain")
	c.Dir = cmd.Cwd
	out, err := c.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == ""
}

func (r *GitCommitAmendRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	return []Candidate{{
		Script:      cmd.Script + " --amend",
		Description: "Amend the previous commit",
		Confidence:  0.8,
		Source:      r.Name(),
	}}, nil
}
