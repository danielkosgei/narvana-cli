// Package tui provides the interactive terminal user interface.
package tui

import (
	"github.com/charmbracelet/bubbles/viewport"
)

// LogViewer wraps a viewport for log viewing.
type LogViewer struct {
	viewport viewport.Model
}

// NewLogViewer creates a new log viewer.
func NewLogViewer(width, height int) LogViewer {
	return LogViewer{
		viewport: viewport.New(width, height),
	}
}
