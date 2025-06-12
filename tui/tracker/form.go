package tracker

import (
	"github.com/charmbracelet/huh"
	"github.com/sakeththota/jobs-cli/tui/notion"
)

func NewJobForm(job *notion.JobApplication) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Job Title").
				Value(&job.Position),
			huh.NewInput().
				Title("Company").
				Value(&job.Company),
			huh.NewSelect[string]().
				Inline(true).
				Title("Status").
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
				Title("Link").
				Value(&job.Link),
			huh.NewInput().
				Title("MM/DD/YYYY").
				Value(&job.DateApplied),
		),
	)
}
