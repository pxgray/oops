package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var (
	tty *os.File

	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	cmdStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	dimStyle    = lipgloss.NewStyle().Faint(true)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

func init() {
	var err error
	tty, err = os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		tty = os.Stderr
	}
}

// PrintToTTY writes to /dev/tty (visible to user, not captured by shell).
func PrintToTTY(format string, args ...interface{}) {
	fmt.Fprintf(tty, format, args...)
}

// PrintHeader prints a styled header to tty.
func PrintHeader(msg string) {
	fmt.Fprintln(tty, headerStyle.Render(msg))
}

// PrintCommand prints a styled command to tty.
func PrintCommand(cmd string) {
	fmt.Fprintln(tty, cmdStyle.Render("  → "+cmd))
}

// PrintError prints an error to tty.
func PrintError(msg string) {
	fmt.Fprintln(tty, errorStyle.Render("error: "+msg))
}

// PrintDim prints dimmed text to tty.
func PrintDim(msg string) {
	fmt.Fprintln(tty, dimStyle.Render(msg))
}

// Tty returns the tty file for direct writing.
func Tty() *os.File {
	return tty
}
