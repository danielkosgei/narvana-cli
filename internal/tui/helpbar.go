// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// HelpItem represents a single keyboard shortcut in the help bar.
type HelpItem struct {
	Key  string
	Desc string
}

// HelpBarModel displays context-sensitive keyboard shortcuts.
type HelpBarModel struct {
	Items []HelpItem

	// Styles
	keyStyle  lipgloss.Style
	descStyle lipgloss.Style
	sepStyle  lipgloss.Style
}

// NewHelpBarModel creates a new help bar model.
func NewHelpBarModel(items []HelpItem) HelpBarModel {
	return HelpBarModel{
		Items: items,

		keyStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")),
		descStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		sepStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("238")),
	}
}

// View renders the help bar.
func (m HelpBarModel) View() string {
	if len(m.Items) == 0 {
		return ""
	}

	var parts []string
	for _, item := range m.Items {
		part := m.keyStyle.Render(item.Key) + " " + m.descStyle.Render(item.Desc)
		parts = append(parts, part)
	}

	return strings.Join(parts, m.sepStyle.Render(" • "))
}

// SetItems updates the help bar items.
func (m *HelpBarModel) SetItems(items []HelpItem) {
	m.Items = items
}

// GetItems returns the current help items.
func (m HelpBarModel) GetItems() []HelpItem {
	return m.Items
}

// DashboardHelpItems returns help items for the dashboard view.
func DashboardHelpItems() []HelpItem {
	return []HelpItem{
		{Key: "↑/k", Desc: "up"},
		{Key: "↓/j", Desc: "down"},
		{Key: "enter", Desc: "details"},
		{Key: "c", Desc: "create"},
		{Key: "d", Desc: "deploy"},
		{Key: "x", Desc: "delete"},
		{Key: "l", Desc: "logs"},
		{Key: "r", Desc: "refresh"},
		{Key: "?", Desc: "help"},
		{Key: "q", Desc: "quit"},
	}
}

// AppDetailHelpItems returns help items for the app detail view.
func AppDetailHelpItems() []HelpItem {
	return []HelpItem{
		{Key: "↑/k", Desc: "up"},
		{Key: "↓/j", Desc: "down"},
		{Key: "d", Desc: "deploy"},
		{Key: "r", Desc: "rollback"},
		{Key: "s", Desc: "scale"},
		{Key: "R", Desc: "restart"},
		{Key: "e", Desc: "secrets"},
		{Key: "l", Desc: "logs"},
		{Key: "?", Desc: "help"},
		{Key: "q", Desc: "back"},
	}
}

// SecretsViewHelpItems returns help items for the secrets view.
func SecretsViewHelpItems() []HelpItem {
	return []HelpItem{
		{Key: "↑/k", Desc: "up"},
		{Key: "↓/j", Desc: "down"},
		{Key: "a", Desc: "add"},
		{Key: "d", Desc: "delete"},
		{Key: "?", Desc: "help"},
		{Key: "q", Desc: "back"},
	}
}

// LogViewerHelpItems returns help items for the log viewer.
func LogViewerHelpItems() []HelpItem {
	return []HelpItem{
		{Key: "↑/k", Desc: "scroll up"},
		{Key: "↓/j", Desc: "scroll down"},
		{Key: "g", Desc: "top"},
		{Key: "G", Desc: "bottom"},
		{Key: "f", Desc: "filter"},
		{Key: "?", Desc: "help"},
		{Key: "q", Desc: "back"},
	}
}

// RollbackViewHelpItems returns help items for the rollback view.
func RollbackViewHelpItems() []HelpItem {
	return []HelpItem{
		{Key: "↑/k", Desc: "up"},
		{Key: "↓/j", Desc: "down"},
		{Key: "enter", Desc: "select"},
		{Key: "?", Desc: "help"},
		{Key: "q", Desc: "back"},
		{Key: "esc", Desc: "cancel"},
	}
}
