package notion

import (
	"context"
	"fmt"
	"log"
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

func (c *Client) ReadJobs(ctx context.Context, dbId string) []JobApplication {
	var jobApplications []JobApplication

	query := &notionapi.DatabaseQueryRequest{
		PageSize: 100,
		Sorts: []notionapi.SortObject{
			{
				Property:  "Company",
				Direction: "ascending",
			},
		},
	}

	log.Printf("Querying Notion database %s", dbId)

	for {
		resp, err := c.api.Database.Query(ctx, notionapi.DatabaseID(dbId), query)
		if err != nil {
			log.Printf("Error querying Notion database %s: %v", dbId, err)
			return nil
		}

		log.Printf("Got %d results, HasMore=%v", len(resp.Results), resp.HasMore)

		for _, page := range resp.Results {
			jobApp := c.mapPageToJobApplication(page)
			jobApplications = append(jobApplications, jobApp)
		}

		if resp.HasMore {
			query.StartCursor = resp.NextCursor
			log.Printf("Fetching next page with cursor %s", query.StartCursor)
		} else {
			break
		}
	}

	log.Printf("Returning %d job applications", len(jobApplications))
	return jobApplications
}

func (c *Client) mapPageToJobApplication(page notionapi.Page) JobApplication {
	jobApp := JobApplication{}

	if titleProp, ok := page.Properties["Company"].(*notionapi.TitleProperty); ok && len(titleProp.Title) > 0 {
		jobApp.Company = titleProp.Title[0].PlainText
	} else {
		log.Printf("Warning: 'Company' property not found or not a Title type for page ID: %s", page.ID)
	}

	if richTextProp, ok := page.Properties["Position"].(*notionapi.RichTextProperty); ok && len(richTextProp.RichText) > 0 {
		var positionText string
		for _, text := range richTextProp.RichText {
			positionText += text.PlainText
		}
		jobApp.Position = positionText
	} else {
		log.Printf("Warning: 'Position' property not found or not a Rich Text type for page ID: %s", page.ID)
	}

	if selectProp, ok := page.Properties["Stage"].(*notionapi.SelectProperty); ok && selectProp.Select.Name != "" {
		jobApp.Stage = selectProp.Select.Name
	} else {
		log.Printf("Warning: 'Stage' property not found or not a Select type for page ID: %s", page.ID)
	}

	if urlProp, ok := page.Properties["Link"].(*notionapi.URLProperty); ok {
		jobApp.Link = urlProp.URL
	} else {
		log.Printf("Warning: 'Link' property not found or not a URL type for page ID: %s", page.ID)
	}

	if dateProp, ok := page.Properties["Date Applied"].(*notionapi.DateProperty); ok && dateProp.Date != nil {
		if dateProp.Date.Start != nil {
			t := time.Time(*dateProp.Date.Start)
			jobApp.DateApplied = t.Format("2006-01-02")
		} else if dateProp.Date.End != nil {
			t := time.Time(*dateProp.Date.End)
			jobApp.DateApplied = t.Format("2006-01-02")
		} else {
			jobApp.DateApplied = ""
		}
	} else {
		log.Printf("Warning: 'Date Applied' property not found or not a Date type for page ID: %s", page.ID)
	}

	return jobApp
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
