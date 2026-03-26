package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var (
	tty      *os.File
	renderer *lipgloss.Renderer

	// printer styles
	headerStyle lipgloss.Style
	cmdStyle    lipgloss.Style
	dimStyle    lipgloss.Style
	errorStyle  lipgloss.Style

	// selector styles — initialized alongside printer styles so all share the tty renderer
	activeScriptStyle   lipgloss.Style
	inactiveScriptStyle lipgloss.Style
	barOnFilled         lipgloss.Style
	barOnEmpty          lipgloss.Style
	barOffFilled        lipgloss.Style
	barOffEmpty         lipgloss.Style
	pctOnStyle          lipgloss.Style
	pctOffStyle         lipgloss.Style
	keyBadgeStyle       lipgloss.Style
	keyDescStyle        lipgloss.Style

	// pre-rendered cursor strings
	cursorOn  string
	cursorOff string
)

func init() {
	var err error
	tty, err = os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		tty = os.Stderr
	}
	// Use a renderer tied to tty so lipgloss detects terminal color support
	// correctly even when stdout is a pipe (shell alias evals stdout).
	renderer = lipgloss.NewRenderer(tty)

	// printer
	headerStyle = renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	cmdStyle    = renderer.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	dimStyle    = renderer.NewStyle().Faint(true)
	errorStyle  = renderer.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)

	// selector
	activeScriptStyle = renderer.NewStyle().Foreground(lipgloss.Color("255")).Bold(true)
	inactiveScriptStyle = renderer.NewStyle().Foreground(lipgloss.Color("245"))
	barOnFilled         = renderer.NewStyle().Foreground(lipgloss.Color("141"))
	barOnEmpty          = renderer.NewStyle().Foreground(lipgloss.Color("57"))
	barOffFilled        = renderer.NewStyle().Foreground(lipgloss.Color("238"))
	barOffEmpty         = renderer.NewStyle().Foreground(lipgloss.Color("235"))
	pctOnStyle          = renderer.NewStyle().Foreground(lipgloss.Color("141"))
	pctOffStyle         = renderer.NewStyle().Foreground(lipgloss.Color("238"))
	keyBadgeStyle       = renderer.NewStyle().Foreground(lipgloss.Color("250")).Background(lipgloss.Color("236")).PaddingLeft(1).PaddingRight(1)
	keyDescStyle        = renderer.NewStyle().Foreground(lipgloss.Color("238"))

	cursorOn  = renderer.NewStyle().Foreground(lipgloss.Color("141")).Bold(true).Render("▶")
	cursorOff = renderer.NewStyle().Foreground(lipgloss.Color("57")).Render("▸")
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
