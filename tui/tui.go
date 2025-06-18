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

type Model struct {
	notionClient *notion.Client
	menu         tea.Model
	tracker      tea.Model
	viewer       tea.Model
	importer     tea.Model
	state        sessionState
}

func NewModel(client *notion.Client) tea.Model {
	m := Model{
		notionClient: client,
		menu:         menu.NewMenu(),
		tracker:      tracker.NewTracker(client),
		viewer:       viewer.NewViewer(client),
		importer:     importer.NewImporter(client),
	}

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case utils.TrackerAbortMsg:
		m.tracker = tracker.NewTracker(m.notionClient)
		m.menu = menu.NewMenu()
		m.state = menuView
	case utils.ViewerAbortMsg:
		m.viewer = viewer.NewViewer(m.notionClient)
		m.menu = menu.NewMenu()
		m.state = menuView
	case utils.ImporterAbortMsg:
		m.importer = importer.NewImporter(m.notionClient)
		m.menu = menu.NewMenu()
		m.state = menuView
	case utils.SelectMsg:
		m.state = sessionState(msg.Index + 1)
	case utils.JobTrackingFailMsg:
		m.tracker = tracker.NewTracker(m.notionClient)
		m.state = sessionState(0)
		// status message for error
	case utils.JobTrackingSuccessMsg:
		m.tracker = tracker.NewTracker(m.notionClient)
		m.state = sessionState(0)
		// status message for success
	}

	switch m.state {
	case menuView:
		newMenu, newCmd := m.menu.Update(msg)
		menuModel, ok := newMenu.(menu.Model)
		if !ok {
			panic("could not perform assertion on menu model")
		}
		m.menu = menuModel
		cmd = newCmd
	case trackerView:
		newTracker, newCmd := m.tracker.Update(msg)
		trackerModel, ok := newTracker.(tracker.Model)
		if !ok {
			panic("could not perform assertion on tracker model")
		}
		m.tracker = trackerModel
		cmd = newCmd
	case viewerView:
		newViewer, newCmd := m.viewer.Update(msg)
		viewerModel, ok := newViewer.(viewer.Model)
		if !ok {
			panic("could not perform assertion on tracker model")
		}
		m.viewer = viewerModel
		initCmd := m.viewer.Init()
		cmd = tea.Batch(newCmd, initCmd)
	case importerView:
		newImporter, newCmd := m.importer.Update(msg)
		importerModel, ok := newImporter.(importer.Model)
		if !ok {
			panic("could not perform assertion on tracker model")
		}
		m.importer = importerModel
		cmd = newCmd
	}
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	switch m.state {
	case trackerView:
		return m.tracker.View()
	case viewerView:
		return m.viewer.View()
	case importerView:
		return m.importer.View()
	default:
		return m.menu.View()
	}
}
