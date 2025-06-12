package notion

import (
	"github.com/jomei/notionapi"
)

type Client struct {
	api        *notionapi.Client
	databaseId string
}

func NewClient(apiKey string, dbId string) *Client {
	client := notionapi.NewClient(notionapi.Token(apiKey))
	return &Client{api: client, databaseId: dbId}
}

func (c *Client) Raw() *notionapi.Client {
	return c.api
}
