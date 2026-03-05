package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/graypatrick/oops/internal/rules"
)

// Item wraps a Candidate for display.
type Item struct {
	Candidate rules.Candidate
}

func (i Item) FilterValue() string { return i.Candidate.Script }

// model is the bubbletea model for the selector.
type model struct {
	items    []rules.Candidate
	cursor   int
	selected *rules.Candidate
	quitting bool
}

var (
	selectedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	unselectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	confStyle       = lipgloss.NewStyle().Faint(true)
)

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter", " ":
			c := m.items[m.cursor]
			m.selected = &c
			m.quitting = true
			return m, tea.Quit
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(headerStyle.Render("oops — select a fix:") + "\n\n")
	for i, c := range m.items {
		conf := fmt.Sprintf("(%.0f%%)", c.Confidence*100)
		line := fmt.Sprintf("  %s  %s  %s",
			c.Script,
			confStyle.Render(conf),
			confStyle.Render("["+c.Source+"]"),
		)
		if i == m.cursor {
			sb.WriteString(selectedStyle.Render("▶ "+line) + "\n")
		} else {
			sb.WriteString(unselectedStyle.Render("  "+line) + "\n")
		}
	}
	sb.WriteString("\n" + dimStyle.Render("↑/↓ navigate · enter select · q quit"))
	return sb.String()
}

// Select shows an interactive selector and returns the chosen candidate.
// Output is written to /dev/tty.
func Select(candidates []rules.Candidate) (*rules.Candidate, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	if len(candidates) == 1 {
		return &candidates[0], nil
	}

	m := model{items: candidates}
	p := tea.NewProgram(m,
		tea.WithInput(tty),
		tea.WithOutput(tty),
	)
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	final := result.(model)
	return final.selected, nil
}
