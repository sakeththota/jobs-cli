package tracker

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/sakeththota/jobs-cli/tui/notion"
)

func NewJobForm(job *notion.JobApplication) *huh.Form {
	theme := huh.ThemeBase()
	theme.Focused.TextInput.Prompt = lipgloss.NewStyle().SetString("➜ ").Foreground(lipgloss.Color("10")).Bold(true)
	theme.Blurred.TextInput.Prompt = lipgloss.NewStyle().SetString("➜ ").Foreground(lipgloss.Color("8"))
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Placeholder("Job Title").
				Value(&job.Position),
			huh.NewInput().
				Placeholder("Company").
				Value(&job.Company),
			huh.NewSelect[string]().
				Inline(true).
				Options(
					huh.NewOption("To Apply", "To Apply"),
					huh.NewOption("Applied", "Applied"),
					huh.NewOption("OA", "OA"),
					huh.NewOption("Technical", "Technical"),
					huh.NewOption("Behavioral", "Behavioral"),
					huh.NewOption("Offer", "Offer"),
					huh.NewOption("Rejected", "Rejected"),
				).
				Value(&job.Stage),
			huh.NewInput().
				Placeholder("Link").
				Value(&job.Link),
			huh.NewInput().
				Placeholder("MM/DD/YYYY").
				Value(&job.DateApplied),
		),
	).WithTheme(theme)

	return form
}
