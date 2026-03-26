package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/graypatrick/oops/internal/rules"
)

// Item wraps a Candidate for display.
type Item struct {
	Candidate rules.Candidate
}

func (i Item) FilterValue() string { return i.Candidate.Script }

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(600*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// model is the bubbletea model for the selector.
type model struct {
	items    []rules.Candidate
	cursor   int
	selected *rules.Candidate
	quitting bool
	blink    bool
}

const barWidth = 8

func confBar(conf float64, active bool) string {
	filled := min(int(conf*barWidth+0.5), barWidth)
	if active {
		return barOnFilled.Render(strings.Repeat("█", filled)) +
			barOnEmpty.Render(strings.Repeat("░", barWidth-filled))
	}
	return barOffFilled.Render(strings.Repeat("█", filled)) +
		barOffEmpty.Render(strings.Repeat("░", barWidth-filled))
}

func (m model) Init() tea.Cmd { return tickCmd() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.blink = !m.blink
		return m, tickCmd()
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

	arrow := cursorOn
	if m.blink {
		arrow = cursorOff
	}

	// Compute max script width for alignment.
	maxWidth := 0
	for _, c := range m.items {
		if len(c.Script) > maxWidth {
			maxWidth = len(c.Script)
		}
	}

	for i, c := range m.items {
		padded := fmt.Sprintf("%-*s", maxWidth, c.Script)
		bar := confBar(c.Confidence, i == m.cursor)
		pct := fmt.Sprintf("%3.0f%%", c.Confidence*100)
		if i == m.cursor {
			fmt.Fprintf(&sb, " %s  %s  %s %s\n", arrow, activeScriptStyle.Render(padded), bar, pctOnStyle.Render(pct))
		} else {
			fmt.Fprintf(&sb, "    %s  %s %s\n", inactiveScriptStyle.Render(padded), bar, pctOffStyle.Render(pct))
		}
	}

	sb.WriteString("\n  ")
	sb.WriteString(keyBadgeStyle.Render("↑/↓") + " " + keyDescStyle.Render("navigate"))
	sb.WriteString("   ")
	sb.WriteString(keyBadgeStyle.Render("enter") + " " + keyDescStyle.Render("select"))
	sb.WriteString("   ")
	sb.WriteString(keyBadgeStyle.Render("q") + " " + keyDescStyle.Render("quit"))
	sb.WriteString("\n")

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
