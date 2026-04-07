package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleQuestion = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	stylePrompt   = lipgloss.NewStyle().Bold(true)
	styleHint     = lipgloss.NewStyle().Faint(true)
	styleAnswer   = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
)

type confirmModel struct {
	prompt string
	answer bool
	done   bool
	abort  bool
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			m.answer = true
			m.done = true
			return m, tea.Quit
		case "n", "N", "enter", "esc":
			m.done = true
			return m, tea.Quit
		case "ctrl+c":
			m.abort = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	q := styleQuestion.Render("?")
	p := stylePrompt.Render(m.prompt)
	if m.done || m.abort {
		answer := styleAnswer.Render("No")
		if m.answer {
			answer = styleAnswer.Render("Yes")
		}
		return fmt.Sprintf("%s %s %s\n", q, p, answer)
	}
	return fmt.Sprintf("%s %s %s ", q, p, styleHint.Render("(y/N)"))
}

func confirm(prompt string) bool {
	m, err := tea.NewProgram(confirmModel{prompt: prompt}).Run()
	if err != nil {
		return false
	}
	cm := m.(confirmModel)
	if cm.abort {
		fmt.Println()
		os.Exit(1)
	}
	return cm.answer
}
