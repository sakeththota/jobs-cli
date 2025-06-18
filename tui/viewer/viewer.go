package viewer

import (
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
}

func NewViewer(client *notion.Client) tea.Model {
	return Model{notionClient: client, table: table.New(
		table.WithColumns([]table.Column{
			{Title: "ID", Width: 4},
			{Title: "Name", Width: 20},
			{Title: "Role", Width: 15},
		}),
		table.WithRows([]table.Row{
			{"1", "Alice", "Engineer"},
			{"2", "Bob", "Designer"},
			{"3", "Charlie", "PM"},
		}),
		table.WithFocused(true),
	)}
}

func (m Model) Init() tea.Cmd {
	return nil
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
			cmd = utils.ViewerAbortCmd()
		default:
			m.table, cmd = m.table.Update(msg)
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
		Foreground(lipgloss.Color("#FFFFFF")).Render("view all jobs")

	tableView := lipgloss.NewStyle().Padding(0, 1).Render(m.table.View())

	return lipgloss.JoinVertical(lipgloss.Left, title, "", tableView)
}
