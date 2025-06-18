package importer

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sakeththota/jobs-cli/tui/notion"
	"github.com/sakeththota/jobs-cli/tui/utils"
)

type Model struct {
	notionClient *notion.Client
}

func NewImporter(client *notion.Client) tea.Model {
	return Model{notionClient: client}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// top, right, bottom, left := constants.DocStyle.GetMargin()
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, utils.Keymap.Quit):
			return m, tea.Quit
		case key.Matches(msg, utils.Keymap.Back):
			cmd = utils.ImporterAbortCmd()
		default:
		}
	}
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return "import"
}
