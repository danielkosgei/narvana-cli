// Package tui provides the interactive terminal user interface.
package tui

import "github.com/charmbracelet/lipgloss"

// ColorScheme defines the TUI color palette for accessibility and consistency.
// Implements Requirement 5.4 - Ensure consistent styling throughout the TUI.
var ColorScheme = struct {
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
	Muted      lipgloss.Color
	Background lipgloss.Color
	Foreground lipgloss.Color
}{
	Primary:    lipgloss.Color("#7C3AED"), // Purple (205 in ANSI)
	Secondary:  lipgloss.Color("#6B7280"), // Gray (240 in ANSI)
	Success:    lipgloss.Color("#10B981"), // Green (42 in ANSI)
	Warning:    lipgloss.Color("#F59E0B"), // Yellow/Orange (214 in ANSI)
	Error:      lipgloss.Color("#EF4444"), // Red (196 in ANSI)
	Muted:      lipgloss.Color("#9CA3AF"), // Light gray (241 in ANSI)
	Background: lipgloss.Color("#1F2937"), // Dark gray
	Foreground: lipgloss.Color("#F9FAFB"), // White (252 in ANSI)
}

// Styles contains pre-configured lipgloss styles for consistent UI rendering.
// Implements Requirement 5.4 - Ensure consistent styling throughout the TUI.
var Styles = struct {
	// Text styles
	Title       lipgloss.Style
	Subtitle    lipgloss.Style
	Label       lipgloss.Style
	Value       lipgloss.Style
	Muted       lipgloss.Style

	// Status styles
	Error   lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Info    lipgloss.Style

	// Interactive styles
	Focused  lipgloss.Style
	Selected lipgloss.Style
	Normal   lipgloss.Style

	// Component styles
	Button    lipgloss.Style
	Container lipgloss.Style
	Header    lipgloss.Style
	Help      lipgloss.Style
	Section   lipgloss.Style

	// Status indicator styles
	StatusRunning   lipgloss.Style
	StatusDeploying lipgloss.Style
	StatusStopped   lipgloss.Style
	StatusFailed    lipgloss.Style
	StatusStarting  lipgloss.Style
}{
	// Text styles
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Subtitle: lipgloss.NewStyle().
		Foreground(ColorScheme.Secondary),
	Label: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		Width(15),
	Value: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Muted: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),

	// Status styles
	Error: lipgloss.NewStyle().
		Foreground(ColorScheme.Error).
		Bold(true),
	Success: lipgloss.NewStyle().
		Foreground(ColorScheme.Success),
	Warning: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
	Info: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary),

	// Interactive styles
	Focused: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary).
		Bold(true),
	Selected: lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")),
	Normal: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),

	// Component styles
	Button: lipgloss.NewStyle().
		Bold(true).
		Padding(0, 2).
		BorderStyle(lipgloss.RoundedBorder()),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
	Header: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Secondary).
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ColorScheme.Secondary),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Section: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginTop(1).
		MarginBottom(1),

	// Status indicator styles
	StatusRunning: lipgloss.NewStyle().
		Foreground(ColorScheme.Success),
	StatusDeploying: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
	StatusStopped: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	StatusFailed: lipgloss.NewStyle().
		Foreground(ColorScheme.Error),
	StatusStarting: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
}

// ToastStyles contains styles for toast notifications.
var ToastStyles = struct {
	Success lipgloss.Style
	Error   lipgloss.Style
	Info    lipgloss.Style
}{
	Success: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Success).
		Background(lipgloss.Color("22")).
		Padding(0, 1),
	Error: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Error).
		Background(lipgloss.Color("52")).
		Padding(0, 1),
	Info: lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("39")).
		Background(lipgloss.Color("17")).
		Padding(0, 1),
}

// DialogStyles contains styles for dialog components.
var DialogStyles = struct {
	Title     lipgloss.Style
	Message   lipgloss.Style
	Button    lipgloss.Style
	Help      lipgloss.Style
	Container lipgloss.Style
	Error     lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Message: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground).
		MarginBottom(1),
	Button: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2).
		Width(50),
	Error: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Error),
}

// FormStyles contains styles for form components.
var FormStyles = struct {
	Title     lipgloss.Style
	Label     lipgloss.Style
	Input     lipgloss.Style
	Focused   lipgloss.Style
	Error     lipgloss.Style
	Help      lipgloss.Style
	Container lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Label: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground).
		Width(15),
	Input: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Focused: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary).
		Bold(true),
	Error: lipgloss.NewStyle().
		Foreground(ColorScheme.Error).
		Bold(true),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// ErrorDisplayStyles contains styles for error display components.
var ErrorDisplayStyles = struct {
	Title       lipgloss.Style
	Message     lipgloss.Style
	Code        lipgloss.Style
	Suggestion  lipgloss.Style
	Action      lipgloss.Style
	Selected    lipgloss.Style
	Help        lipgloss.Style
	Container   lipgloss.Style
	Warning     lipgloss.Style
	OCIFallback lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Error).
		MarginBottom(1),
	Message: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Code: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		Italic(true),
	Suggestion: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning).
		PaddingLeft(2),
	Action: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		PaddingLeft(4),
	Selected: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary).
		Bold(true).
		PaddingLeft(2),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Error).
		Padding(1, 2),
	Warning: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
	OCIFallback: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning).
		Bold(true).
		MarginTop(1),
}

// BuildProgressStyles contains styles for build progress components.
var BuildProgressStyles = struct {
	Title       lipgloss.Style
	Phase       lipgloss.Style
	PhaseActive lipgloss.Style
	PhaseDone   lipgloss.Style
	PhaseFailed lipgloss.Style
	Progress    lipgloss.Style
	Time        lipgloss.Style
	Help        lipgloss.Style
	Container   lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Phase: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	PhaseActive: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary).
		Bold(true),
	PhaseDone: lipgloss.NewStyle().
		Foreground(ColorScheme.Success),
	PhaseFailed: lipgloss.NewStyle().
		Foreground(ColorScheme.Error),
	Progress: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary),
	Time: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// PreviewStyles contains styles for preview components.
var PreviewStyles = struct {
	Title     lipgloss.Style
	Content   lipgloss.Style
	Warning   lipgloss.Style
	Help      lipgloss.Style
	Container lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Content: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Warning: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// DetectionStyles contains styles for detection result components.
var DetectionStyles = struct {
	Title      lipgloss.Style
	Label      lipgloss.Style
	Value      lipgloss.Style
	Confidence lipgloss.Style
	Warning    lipgloss.Style
	Help       lipgloss.Style
	Container  lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Label: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		Width(14),
	Value: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Confidence: lipgloss.NewStyle().
		Foreground(ColorScheme.Success),
	Warning: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// TemplateStyles contains styles for template selector components.
var TemplateStyles = struct {
	Title       lipgloss.Style
	Name        lipgloss.Style
	Description lipgloss.Style
	Selected    lipgloss.Style
	Normal      lipgloss.Style
	Help        lipgloss.Style
	Container   lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Name: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Foreground),
	Description: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	Selected: lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")),
	Normal: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// HelpStyles contains styles for help view components.
var HelpStyles = struct {
	Title     lipgloss.Style
	Section   lipgloss.Style
	Key       lipgloss.Style
	Desc      lipgloss.Style
	Help      lipgloss.Style
	Container lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginBottom(1),
	Section: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Primary).
		MarginTop(1),
	Key: lipgloss.NewStyle().
		Foreground(ColorScheme.Warning).
		Bold(true),
	Desc: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2),
}

// ConfirmStyles contains styles for confirmation dialog components.
var ConfirmStyles = struct {
	Title     lipgloss.Style
	Message   lipgloss.Style
	Option    lipgloss.Style
	Selected  lipgloss.Style
	Help      lipgloss.Style
	Container lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorScheme.Warning).
		MarginBottom(1),
	Message: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground).
		MarginBottom(1),
	Option: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	Selected: lipgloss.NewStyle().
		Foreground(ColorScheme.Primary).
		Bold(true),
	Help: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		MarginTop(1),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Warning).
		Padding(1, 2),
}

// SpinnerStyle returns the style for loading spinners.
func SpinnerStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorScheme.Primary)
}

// OverlayStyle returns the style for overlay containers.
func OverlayStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Padding(1, 2).
		Align(lipgloss.Center)
}
