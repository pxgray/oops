package rules

import (
	"regexp"
	"strings"

	"github.com/graypatrick/oops/internal/command"
)

var gitPushSuggRe = regexp.MustCompile(`git push --set-upstream origin (\S+)`)

type GitPushUpstreamRule struct{}

func (r *GitPushUpstreamRule) Name() string  { return "git_push_upstream" }
func (r *GitPushUpstreamRule) Priority() int { return 30 }

func (r *GitPushUpstreamRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "git" {
		return false
	}
	args := cmd.Args()
	if len(args) == 0 || args[0] != "push" {
		return false
	}
	out := strings.ToLower(cmd.Output)
	return strings.Contains(out, "no upstream branch") ||
		strings.Contains(out, "set-upstream")
}

func (r *GitPushUpstreamRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	// Extract git's own suggestion from the output
	m := gitPushSuggRe.FindStringSubmatch(cmd.Output)
	if m != nil {
		return []Candidate{{
			Script:      m[0],
			Description: "Set upstream and push",
			Confidence:  0.95,
			Source:      r.Name(),
		}}, nil
	}
	// Fallback: construct from current branch
	return []Candidate{{
		Script:      "git push --set-upstream origin HEAD",
		Description: "Push and set upstream to origin HEAD",
		Confidence:  0.7,
		Source:      r.Name(),
	}}, nil
}
