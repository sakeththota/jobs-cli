package menu

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/sakeththota/jobs-cli/tui/utils"
)

type MenuItem int

const (
	NewJob MenuItem = iota
	ViewAll
	Import
)

type Model struct {
	form      *huh.Form
	choice    *MenuItem
	submitted bool
}

func NewMenu() tea.Model {
	choice := NewJob
	form := NewMenuForm(&choice)
	m := Model{
		form:   form,
		choice: &choice,
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return m.form.Init()
}

func (m Model) Reset() (tea.Model, tea.Cmd) {
	choice := NewJob
	form := NewMenuForm(&choice)

	return Model{
		form:      form,
		choice:    &choice,
		submitted: false,
	}, form.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, utils.Keymap.Quit):
			return m, tea.Quit
		case key.Matches(msg, utils.Keymap.Back):
			return m, nil
		}
	}

	updatedForm, cmd := m.form.Update(msg)
	m.form = updatedForm.(*huh.Form)

	if !m.submitted && m.form.State == huh.StateCompleted {
		m.submitted = true
		cmd = utils.SelectCmd(int(*m.choice))
	}

	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	title := lipgloss.NewStyle().
		Margin(1, 0, 0, 2).
		Padding(0, 1).
		Bold(true).
		Background(lipgloss.Color("4")).
		Foreground(lipgloss.Color("#FFFFFF")).Render("job tracker cli")

	formView := lipgloss.NewStyle().Padding(0, 2).Render(m.form.View())
	return lipgloss.JoinVertical(lipgloss.Left, title, "", formView)
}
