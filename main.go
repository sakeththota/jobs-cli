package main

import (
	"log"
	"os"

	"github.com/sakeththota/jobs-cli/tui"
	"github.com/sakeththota/jobs-cli/tui/notion"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
)

func main() {
	f, err := os.OpenFile("debug.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, falling back to environment variables")
	}

	apiKey := os.Getenv("NOTION_API_KEY")
	if apiKey == "" {
		log.Fatal("Environment variable NOTION_API_KEY is required")
	}

	dbId := os.Getenv("NOTION_DATABASE_ID")
	if dbId == "" {
		log.Fatal("Environment variable NOTION_DATABASE_ID is required")
	}

	notionClient := notion.NewClient(apiKey, dbId)

	m := tui.NewModel(notionClient)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}
}
