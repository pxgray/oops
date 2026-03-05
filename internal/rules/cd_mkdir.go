package rules

import "github.com/graypatrick/oops/internal/command"

type CdMkdirRule struct{}

func (r *CdMkdirRule) Name() string  { return "cd_mkdir" }
func (r *CdMkdirRule) Priority() int { return 40 }

func (r *CdMkdirRule) Match(cmd *command.Command) bool {
	return cmd.CommandName() == "cd" && cmd.ExitCode != 0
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
