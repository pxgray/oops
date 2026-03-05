package shell

import (
	"os"
	"path/filepath"
	"strings"
)

// Shell represents a shell integration provider.
type Shell interface {
	Name() string
	Alias() string
}

// Detect returns the shell name from SHELL env var.
func Detect() string {
	sh := os.Getenv("SHELL")
	return filepath.Base(sh)
}

// Get returns the Shell implementation for the given name.
func Get(name string) Shell {
	switch strings.ToLower(name) {
	case "bash":
		return &Bash{}
	case "zsh":
		return &Zsh{}
	case "fish":
		return &Fish{}
	default:
		return nil
	}
}
