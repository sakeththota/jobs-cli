package utils

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

var (
	DocStyle = lipgloss.NewStyle().Margin(1, 2)

	TitleStyle            = lipgloss.NewStyle()
	MenuItemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	SelectedMenuItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("#25A065"))
	HelpStyle             = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	PaginationStyle       = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
)

type keymap struct {
	Enter key.Binding
	Back  key.Binding
	Quit  key.Binding
}

var Keymap = keymap{
	Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Back:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	Quit:  key.NewBinding(key.WithKeys("ctrl+c", "q"), key.WithHelp("ctrl+c/q", "quit")),
}
