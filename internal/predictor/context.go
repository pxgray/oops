package predictor

import (
	"os"
	"path/filepath"
)

// ContextSignals contains signals about the current working directory.
type ContextSignals struct {
	IsGitRepo    bool
	HasMakefile  bool
	HasPyproject bool
	HasVenv      bool
	HasNodePkg   bool
}

// DetectContext detects context signals in the given directory.
func DetectContext(cwd string) ContextSignals {
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(cwd, name))
		return err == nil
	}
	return ContextSignals{
		IsGitRepo:    exists(".git"),
		HasMakefile:  exists("Makefile") || exists("makefile"),
		HasPyproject: exists("pyproject.toml") || exists("setup.py"),
		HasVenv:      exists("venv") || exists(".venv"),
		HasNodePkg:   exists("package.json"),
	}
}

// ConfidenceBoost returns a confidence boost based on context.
func (cs ContextSignals) ConfidenceBoost(source string) float64 {
	switch source {
	case "git_branch", "git_push_upstream", "git_commit_amend":
		if cs.IsGitRepo {
			return 0.05
		}
	case "python_venv":
		if cs.HasVenv || cs.HasPyproject {
			return 0.05
		}
	}
	return 0
}
