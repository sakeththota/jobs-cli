package notion

import (
	"context"
	"fmt"
	"time"

	"github.com/jomei/notionapi"
)

type JobApplication struct {
	Company     string `yaml:"company"`
	Position    string `yaml:"position"`
	Stage       string `yaml:"stage"`
	Link        string `yaml:"link"`
	DateApplied string `yaml:"date_applied"`
}

func (c *Client) CreateJob(ctx context.Context, dbID string, job JobApplication) error {
	parsedDate, err := time.Parse("01/02/2006", job.DateApplied)
	if err != nil {
		return fmt.Errorf("invalid date format for DateApplied: %w", err)
	}

	notionDate := notionapi.Date(parsedDate)

	props := notionapi.Properties{
		"Company": notionapi.TitleProperty{
			Title: []notionapi.RichText{
				{Text: &notionapi.Text{Content: job.Company}},
			},
		},
		"Position": notionapi.RichTextProperty{
			RichText: []notionapi.RichText{
				{Text: &notionapi.Text{Content: job.Position}},
			},
		},
		"Stage": notionapi.StatusProperty{
			Status: notionapi.Option{
				Name: job.Stage,
			},
		},
		"Link": notionapi.URLProperty{
			URL: job.Link,
		},
		"Date Applied": notionapi.DateProperty{
			Date: &notionapi.DateObject{
				Start: &notionDate,
			},
		},
	}

	page := notionapi.PageCreateRequest{
		Parent: notionapi.Parent{
			Type:       notionapi.ParentTypeDatabaseID,
			DatabaseID: notionapi.DatabaseID(dbID),
		},
		Properties: props,
	}

	_, err = c.api.Page.Create(ctx, &page)
	return err
}
