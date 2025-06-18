package tracker

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/sakeththota/jobs-cli/tui/notion"
)

func NewJobForm(job *notion.JobApplication) *huh.Form {
	theme := huh.ThemeBase()
	theme.Focused.Base = lipgloss.NewStyle()
	theme.Blurred.Base = lipgloss.NewStyle()

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Placeholder("Job Title").
				Prompt("").
				Value(&job.Position).
				WithWidth(32),
			huh.NewInput().
				Placeholder("Company").
				Prompt("").
				Value(&job.Company).
				WithWidth(32),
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
				Prompt("").
				Value(&job.Link).
				WithWidth(256),
			huh.NewInput().
				Placeholder("MM/DD/YYYY").
				Prompt("").
				Value(&job.DateApplied).
				WithWidth(10),
		),
	).WithTheme(theme)

	return form
}
