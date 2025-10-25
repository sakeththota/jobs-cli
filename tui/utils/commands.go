package utils

import (
	tea "github.com/charmbracelet/bubbletea"
)

type BackMsg struct{}

func BackCmd() tea.Cmd {
	return func() tea.Msg {
		return BackMsg{}
	}
}

type SelectMsg struct {
	Index int
}

func SelectCmd(index int) tea.Cmd {
	return func() tea.Msg {
		return SelectMsg{Index: index}
	}
}

type (
	JobTrackingSuccessMsg struct{}
	JobTrackingFailMsg    struct{}
	TrackerAbortMsg       struct{}
)

func TrackingCmd(success bool) tea.Cmd {
	return func() tea.Msg { return BackMsg{} }
	return func() tea.Msg {
		if success {
			return JobTrackingSuccessMsg{}
		} else {
			return JobTrackingFailMsg{}
		}
	}
}

func TrackerAbortCmd() tea.Cmd {
	return func() tea.Msg {
		return TrackerAbortMsg{}
	}
}

type ViewerAbortMsg struct{}

func ViewerAbortCmd() tea.Cmd {
	return func() tea.Msg {
		return ViewerAbortMsg{}
	}
}

type ImporterAbortMsg struct{}

func ImporterAbortCmd() tea.Cmd {
	return func() tea.Msg {
		return ImporterAbortMsg{}
	}
}
