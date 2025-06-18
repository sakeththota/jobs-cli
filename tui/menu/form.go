package menu

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

func NewMenuForm(choice *MenuItem) *huh.Form {
	theme := huh.ThemeBase()
	theme.Focused.Base = lipgloss.NewStyle()
	theme.Focused.SelectSelector = lipgloss.NewStyle().SetString("→ ")
	theme.Blurred.Base = lipgloss.NewStyle()

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[MenuItem]().
				Options(
					huh.NewOption("new job\n", NewJob),
					huh.NewOption("view all\n", ViewAll),
					huh.NewOption("import", Import),
				).
				Value(choice),
		),
	).WithTheme(theme)

	return form
}
