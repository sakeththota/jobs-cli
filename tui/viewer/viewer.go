package viewer

import (
	"context"
	"log"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sakeththota/jobs-cli/tui/notion"
	"github.com/sakeththota/jobs-cli/tui/utils"
)

type Model struct {
	notionClient *notion.Client
	table        table.Model
	loading      bool
	err          error
}

type jobsLoadedMsg []notion.JobApplication

func NewViewer(client *notion.Client) *Model {
	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Company", Width: 20},
			{Title: "Position", Width: 20},
			{Title: "Stage", Width: 15},
			{Title: "Link", Width: 30},
			{Title: "Date Applied", Width: 12},
		}),
		table.WithFocused(true),
	)

	return &Model{
		notionClient: client,
		table:        t,
		loading:      true,
	}
}

func (m *Model) Init() tea.Cmd {
	return func() tea.Msg {
		jobs := m.notionClient.ReadJobs(context.Background(), m.notionClient.DbId())
		return jobsLoadedMsg(jobs)
	}
}

func (m *Model) Reset() (tea.Model, tea.Cmd) {
	m.loading = true
	m.err = nil
	m.table.SetRows(nil)
	return m, m.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, utils.Keymap.Quit):
			return m, tea.Quit
		case key.Matches(msg, utils.Keymap.Back):
			return m, utils.BackCmd()
		default:
			m.table, cmd = m.table.Update(msg)
			cmds = append(cmds, cmd)
		}

	case jobsLoadedMsg:
		m.loading = false
		jobs := msg

		rows := make([]table.Row, 0, len(jobs))
		for _, j := range jobs {
			log.Printf(j.Stage)
			rows = append(rows, table.Row{
				j.Company,
				j.Position,
				j.Stage,
				j.Link,
				j.DateApplied,
			})
		}

		m.table.SetRows(rows)

	case error:
		m.err = msg
		m.loading = false
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) View() string {
	title := lipgloss.NewStyle().
		Margin(1, 0, 0, 2).
		Padding(0, 1).
		Bold(true).
		Background(lipgloss.Color("4")).
		Foreground(lipgloss.Color("#FFFFFF")).Render("view all jobs")

	if m.loading {
		return lipgloss.JoinVertical(lipgloss.Left, title, "\n Loading jobs...")
	}

	if m.err != nil {
		return lipgloss.JoinVertical(lipgloss.Left, title, "\n Error loading jobs: "+m.err.Error())
	}

	tableView := lipgloss.NewStyle().Padding(0, 3).Render(m.table.View())

	return lipgloss.JoinVertical(lipgloss.Left, title, "", tableView)
}
