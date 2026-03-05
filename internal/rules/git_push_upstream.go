package rules

import (
	"os/exec"

	"github.com/graypatrick/oops/internal/command"
)

type GitPushUpstreamRule struct{}

func (r *GitPushUpstreamRule) Name() string  { return "git_push_upstream" }
func (r *GitPushUpstreamRule) Priority() int { return 30 }

func (r *GitPushUpstreamRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "git" || cmd.ExitCode == 0 {
		return false
	}
	args := cmd.Args()
	if len(args) == 0 || args[0] != "push" {
		return false
	}
	// Confirm there is no upstream configured for the current branch.
	c := exec.Command("git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	c.Dir = cmd.Cwd
	return c.Run() != nil
}

func (r *GitPushUpstreamRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	return []Candidate{{
		Script:      "git push --set-upstream origin HEAD",
		Description: "Push and set upstream to origin HEAD",
		Confidence:  0.8,
		Source:      r.Name(),
	}}, nil
}
