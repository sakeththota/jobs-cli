package menu

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sakeththota/jobs-cli/tui/utils"
)

type menuItem string

func (m menuItem) Title() string       { return string(m) }
func (m menuItem) Description() string { return "" }
func (m menuItem) FilterValue() string { return string(m) }

type menuItemDelegate struct{}

func (d menuItemDelegate) Height() int                         { return 1 }
func (d menuItemDelegate) Spacing() int                        { return 0 }
func (d menuItemDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }
func (d menuItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(menuItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%s", i)

	fn := utils.MenuItemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return utils.SelectedMenuItemStyle.
				Render("➜ " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}

type Model struct {
	options list.Model
}

func NewMenu() tea.Model {
	menuItems := []list.Item{
		menuItem("new job"), menuItem("view all"), menuItem("import"),
	}

	m := Model{
		options: list.New(menuItems, menuItemDelegate{}, 0, 0),
	}

	m.options.Title = "job tracker"
	m.options.SetShowStatusBar(false)
	m.options.SetFilteringEnabled(false)
	m.options.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			utils.Keymap.Back,
			utils.Keymap.Enter,
			utils.Keymap.Quit,
		}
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
	case tea.WindowSizeMsg:
		top, right, bottom, left := utils.DocStyle.GetMargin()
		m.options.SetSize(msg.Width-left-right, msg.Height-top-bottom-1)
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, utils.Keymap.Quit):
			return m, tea.Quit
		case key.Matches(msg, utils.Keymap.Back):
			return m, nil
		case key.Matches(msg, utils.Keymap.Enter):
			index := m.options.Index()
			cmd = utils.SelectCmd(index)
		default:
			m.options, cmd = m.options.Update(msg)
		}
	}

	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return m.options.View()
}
