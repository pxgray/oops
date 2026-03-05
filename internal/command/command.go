package command

import (
	"os"
	"strings"
	"time"
)

// Command represents a failed shell command and its context.
type Command struct {
	Script   string
	Output   string
	ExitCode int
	Env      map[string]string
	Cwd      string
	Shell    string
	When     time.Time
}

// FromEnv reads OOPS_CMD, OOPS_OUTPUT, OOPS_EXIT, OOPS_CWD, OOPS_SHELL from the environment.
func FromEnv() *Command {
	exitCode := 0
	if v := os.Getenv("OOPS_EXIT"); v != "" {
		for _, c := range v {
			if c >= '0' && c <= '9' {
				exitCode = exitCode*10 + int(c-'0')
			}
		}
	}

	env := map[string]string{
		"PATH":  os.Getenv("PATH"),
		"HOME":  os.Getenv("HOME"),
		"PWD":   os.Getenv("PWD"),
		"SHELL": os.Getenv("SHELL"),
	}

	cwd := os.Getenv("OOPS_CWD")
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	return &Command{
		Script:   os.Getenv("OOPS_CMD"),
		Output:   os.Getenv("OOPS_OUTPUT"),
		ExitCode: exitCode,
		Env:      env,
		Cwd:      cwd,
		Shell:    os.Getenv("OOPS_SHELL"),
		When:     time.Now(),
	}
}

// CommandName returns the first token of the script.
func (c *Command) CommandName() string {
	parts := strings.Fields(c.Script)
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

// Args returns all tokens after the command name.
func (c *Command) Args() []string {
	parts := strings.Fields(c.Script)
	if len(parts) <= 1 {
		return nil
	}
	return parts[1:]
}
