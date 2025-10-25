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
				Placeholder("position").
				Prompt("").
				Value(&job.Position).
				WithWidth(32),
			huh.NewInput().
				Placeholder("company").
				Prompt("").
				Value(&job.Company).
				WithWidth(32),
			huh.NewSelect[string]().
				Inline(true).
				Options(
					huh.NewOption("to apply", "To Apply"),
					huh.NewOption("applied", "Applied"),
					huh.NewOption("oa", "OA"),
					huh.NewOption("technical", "Technical"),
					huh.NewOption("behavioral", "Behavioral"),
					huh.NewOption("offer", "Offer"),
					huh.NewOption("rejected", "Rejected"),
				).
				Value(&job.Stage),
			huh.NewInput().
				Placeholder("link").
				Prompt("").
				Value(&job.Link).
				WithWidth(256),
			huh.NewInput().
				Placeholder("mm/dd/yyyy").
				Prompt("").
				Value(&job.DateApplied).
				WithWidth(10),
		),
	).WithTheme(theme)

	return form
}
