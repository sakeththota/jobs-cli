package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sakeththota/jobs-cli/tui/importer"
	"github.com/sakeththota/jobs-cli/tui/menu"
	"github.com/sakeththota/jobs-cli/tui/notion"
	"github.com/sakeththota/jobs-cli/tui/tracker"
	"github.com/sakeththota/jobs-cli/tui/utils"
	"github.com/sakeththota/jobs-cli/tui/viewer"
)

type sessionState int

const (
	menuView sessionState = iota
	trackerView
	viewerView
	importerView
)

type Resettable interface {
	Reset() (tea.Model, tea.Cmd)
}
type Model struct {
	notionClient *notion.Client
	models       map[sessionState]tea.Model
	state        sessionState
}

func NewModel(client *notion.Client) tea.Model {
	return Model{
		notionClient: client,
		state:        menuView,
		models: map[sessionState]tea.Model{
			menuView:     menu.NewMenu(),
			trackerView:  tracker.NewTracker(client),
			viewerView:   viewer.NewViewer(client),
			importerView: importer.NewImporter(client),
		},
	}
}

func (m Model) Init() tea.Cmd {
	return m.models[m.state].Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case utils.SelectMsg:
		newState := sessionState(msg.Index + 1)
		if resettable, ok := m.models[newState].(Resettable); ok {
			updated, cmd := resettable.Reset()
			m.models[newState] = updated
			cmds = append(cmds, cmd)
		} else {
			cmds = append(cmds, m.models[m.state].Init())
		}
		m.state = newState
	case utils.BackMsg:
		if resettable, ok := m.models[menuView].(Resettable); ok {
			updated, cmd := resettable.Reset()
			m.models[menuView] = updated
			cmds = append(cmds, cmd)
		}
		m.state = menuView
	}

	active := m.models[m.state]
	updatedModel, updateCmd := active.Update(msg)
	m.models[m.state] = updatedModel
	cmds = append(cmds, updateCmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return m.models[m.state].View()
}
