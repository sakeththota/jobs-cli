package tracker

import (
	"context"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/sakeththota/jobs-cli/tui/notion"
	"github.com/sakeththota/jobs-cli/tui/utils"
)

type Model struct {
	notionClient *notion.Client
	form         *huh.Form
	job          *notion.JobApplication
	submitted    bool
}

func NewTracker(client *notion.Client) tea.Model {
	var job notion.JobApplication
	form := NewJobForm(&job)
	form.Init()
	m := Model{
		form:         form,
		job:          &job,
		notionClient: client,
	}

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Reset() (tea.Model, tea.Cmd) {
	var job notion.JobApplication
	form := NewJobForm(&job)

	updated := Model{
		form:         form,
		job:          &job,
		submitted:    false,
		notionClient: m.notionClient, // preserve dependencies
	}

	return updated, form.Init()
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
			return m, utils.BackCmd()
		}
	}

	updatedForm, cmd := m.form.Update(msg)
	m.form = updatedForm.(*huh.Form)

	if !m.submitted && m.form.State == huh.StateCompleted {
		m.submitted = true
		err := m.notionClient.CreateJob(context.Background(), m.notionClient.DbId(), *m.job)
		if err != nil {
			cmd = utils.TrackingCmd(false)
		} else {
			cmd = utils.TrackingCmd(true)
		}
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
		Foreground(lipgloss.Color("#FFFFFF")).Render("track new job")

	formView := lipgloss.NewStyle().Padding(0, 4).Render(m.form.View())
	return lipgloss.JoinVertical(lipgloss.Left, title, "", formView)
}
