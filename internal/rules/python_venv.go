package rules

import (
	"os"
	"path/filepath"

	"github.com/graypatrick/oops/internal/command"
)

type PythonVenvRule struct{}

func (r *PythonVenvRule) Name() string  { return "python_venv" }
func (r *PythonVenvRule) Priority() int { return 40 }

func (r *PythonVenvRule) Match(cmd *command.Command) bool {
	name := cmd.CommandName()
	if name != "python" && name != "python3" && name != "python2" {
		return false
	}
	return cmd.ExitCode != 0 && venvExists(cmd.Cwd)
}

func (r *PythonVenvRule) GetNewCommands(cmd *command.Command) ([]Candidate, error) {
	venv := findVenv(cmd.Cwd)
	activate := filepath.Join(venv, "bin", "activate")
	return []Candidate{{
		Script:      "source " + activate + " && " + cmd.Script,
		Description: "Activate venv and re-run",
		Confidence:  0.8,
		Source:      r.Name(),
	}}, nil
}

func venvExists(cwd string) bool {
	for _, name := range []string{"venv", ".venv", "env"} {
		if _, err := os.Stat(filepath.Join(cwd, name, "bin", "activate")); err == nil {
			return true
		}
	}
	return false
}

func findVenv(cwd string) string {
	for _, name := range []string{"venv", ".venv", "env"} {
		p := filepath.Join(cwd, name)
		if _, err := os.Stat(filepath.Join(p, "bin", "activate")); err == nil {
			return p
		}
	}
	return "venv"
}
