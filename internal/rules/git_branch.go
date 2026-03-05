package rules

import (
	"os/exec"
	"strings"

	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/predictor"
)

type GitBranchRule struct{}

func (r *GitBranchRule) Name() string  { return "git_branch" }
func (r *GitBranchRule) Priority() int { return 30 }

func (r *GitBranchRule) Match(cmd *command.Command) bool {
	if cmd.CommandName() != "git" || cmd.ExitCode == 0 {
		return false
	}
	args := cmd.Args()
	return len(args) >= 2 && (args[0] == "checkout" || args[0] == "switch")
}

func (r *GitBranchRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	args := cmd.Args()
	if len(args) < 2 {
		return nil, nil
	}
	badBranch := args[len(args)-1]

	c := exec.Command("git", "branch", "-a")
	c.Dir = cmd.Cwd
	out, err := c.Output()
	if err != nil {
		return nil, nil
	}
	var branches []string
	for _, line := range strings.Split(string(out), "\n") {
		branch := strings.TrimSpace(strings.TrimPrefix(line, "*"))
		if idx := strings.LastIndex(branch, "/"); idx >= 0 {
			branch = branch[idx+1:]
		}
		if branch != "" {
			branches = append(branches, branch)
		}
	}

	suggs := predictor.FuzzyMatch(badBranch, branches, 3)
	var candidates []Candidate
	for _, s := range suggs {
		newArgs := make([]string, len(args))
		copy(newArgs, args)
		newArgs[len(newArgs)-1] = s.Value
		candidates = append(candidates, Candidate{
			Script:      "git " + strings.Join(newArgs, " "),
			Description: "Switch to branch " + s.Value,
			Confidence:  s.Score * 0.85,
			Source:      r.Name(),
		})
	}
	return candidates, nil
}
