// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// HelpContext represents the current screen context for help.
type HelpContext string

const (
	HelpContextDashboard      HelpContext = "dashboard"
	HelpContextAppDetail      HelpContext = "app_detail"
	HelpContextAddService     HelpContext = "add_service"
	HelpContextBuildStrategy  HelpContext = "build_strategy"
	HelpContextDetection      HelpContext = "detection"
	HelpContextPreview        HelpContext = "preview"
	HelpContextTemplates      HelpContext = "templates"
	HelpContextSecrets        HelpContext = "secrets"
	HelpContextLogs           HelpContext = "logs"
	HelpContextRollback       HelpContext = "rollback"
	HelpContextEntryPoint     HelpContext = "entry_point"
)

// HelpSection represents a section in the help content.
type HelpSection struct {
	Title string
	Items []HelpSectionItem
}

// HelpSectionItem represents a single item in a help section.
type HelpSectionItem struct {
	Key         string
	Description string
}

// HelpContent contains help text for different contexts.
var HelpContent = map[HelpContext][]HelpSection{
	HelpContextDashboard: {
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "enter", Description: "View app details"},
				{Key: "q", Description: "Quit application"},
				{Key: "esc", Description: "Cancel/close overlay"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "c", Description: "Create new application"},
				{Key: "d", Description: "Deploy selected application"},
				{Key: "x", Description: "Delete selected application"},
				{Key: "l", Description: "View logs for selected app"},
				{Key: "r", Description: "Refresh application list"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
				{Key: "F1", Description: "Show help (alternative)"},
			},
		},
	},

	HelpContextAppDetail: {
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "q", Description: "Go back to dashboard"},
				{Key: "esc", Description: "Cancel/close overlay"},
			},
		},
		{
			Title: "Service Actions",
			Items: []HelpSectionItem{
				{Key: "a", Description: "Add new service"},
				{Key: "d", Description: "Deploy selected service"},
				{Key: "s", Description: "Scale selected service"},
				{Key: "R", Description: "Restart selected service"},
				{Key: "E", Description: "Edit service build strategy"},
			},
		},
		{
			Title: "App Actions",
			Items: []HelpSectionItem{
				{Key: "r", Description: "View rollback history"},
				{Key: "e", Description: "Manage secrets"},
				{Key: "l", Description: "View logs"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
				{Key: "F1", Description: "Show help (alternative)"},
			},
		},
	},
	HelpContextAddService: {
		{
			Title: "Form Navigation",
			Items: []HelpSectionItem{
				{Key: "Tab", Description: "Move to next field"},
				{Key: "Shift+Tab", Description: "Move to previous field"},
				{Key: "enter", Description: "Submit form"},
				{Key: "esc", Description: "Cancel (with confirmation if dirty)"},
			},
		},
		{
			Title: "Quick Actions",
			Items: []HelpSectionItem{
				{Key: "D", Description: "Auto-detect build strategy"},
				{Key: "P", Description: "Preview generated flake"},
				{Key: "T", Description: "Use quick-start template"},
			},
		},
		{
			Title: "Fields",
			Items: []HelpSectionItem{
				{Key: "Name", Description: "Unique identifier (lowercase, alphanumeric)"},
				{Key: "Git Repo", Description: "URL to your git repository"},
				{Key: "Git Ref", Description: "Branch, tag, or commit hash"},
				{Key: "Flake Output", Description: "Nix flake output path"},
			},
		},
		{
			Title: "Build Strategy Options",
			Items: []HelpSectionItem{
				{Key: "flake", Description: "Use existing flake.nix in repo"},
				{Key: "auto-go", Description: "Auto-detect Go application"},
				{Key: "auto-node", Description: "Auto-detect Node.js application"},
				{Key: "auto-rust", Description: "Auto-detect Rust application"},
				{Key: "auto-python", Description: "Auto-detect Python application"},
				{Key: "dockerfile", Description: "Build using Dockerfile (OCI only)"},
				{Key: "nixpacks", Description: "Build using Nixpacks (OCI only)"},
				{Key: "auto", Description: "Let system auto-detect best strategy"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
				{Key: "F1", Description: "Show help (alternative)"},
			},
		},
	},

	HelpContextBuildStrategy: {
		{
			Title: "Build Strategies",
			Items: []HelpSectionItem{
				{Key: "flake", Description: "Use existing flake.nix - requires flake.nix in repo root"},
				{Key: "auto-go", Description: "Go apps - supports go.mod, CGO, multi-binary"},
				{Key: "auto-node", Description: "Node.js - supports npm, yarn, pnpm, Next.js"},
				{Key: "auto-rust", Description: "Rust apps - supports Cargo.toml, workspaces"},
				{Key: "auto-python", Description: "Python - supports FastAPI, Django, Flask"},
				{Key: "dockerfile", Description: "Docker build - uses Dockerfile, OCI output only"},
				{Key: "nixpacks", Description: "Nixpacks build - auto-detect, OCI output only"},
				{Key: "auto", Description: "Auto-detect - system chooses best strategy"},
			},
		},
		{
			Title: "Build Types",
			Items: []HelpSectionItem{
				{Key: "pure-nix", Description: "Native Nix build - faster, reproducible, smaller"},
				{Key: "oci", Description: "Container image - broader compatibility"},
			},
		},
		{
			Title: "Examples",
			Items: []HelpSectionItem{
				{Key: "Go API", Description: "auto-go + pure-nix + entry_point: ./cmd/api"},
				{Key: "Next.js", Description: "auto-node + pure-nix + standalone output"},
				{Key: "FastAPI", Description: "auto-python + pure-nix + app_module: main:app"},
				{Key: "Legacy", Description: "dockerfile + oci for existing Dockerfiles"},
			},
		},
	},
	HelpContextDetection: {
		{
			Title: "Detection Results",
			Items: []HelpSectionItem{
				{Key: "Strategy", Description: "Detected build strategy for your repo"},
				{Key: "Framework", Description: "Detected framework (e.g., Next.js, FastAPI)"},
				{Key: "Confidence", Description: "How confident the detection is (0-100%)"},
				{Key: "Warnings", Description: "Potential issues to be aware of"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "A", Description: "Accept detection results"},
				{Key: "M", Description: "Modify configuration manually"},
				{Key: "D", Description: "Run detection again"},
				{Key: "esc", Description: "Cancel and go back"},
			},
		},
	},
	HelpContextPreview: {
		{
			Title: "Preview Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Scroll up"},
				{Key: "↓/j", Description: "Scroll down"},
				{Key: "g", Description: "Go to top"},
				{Key: "G", Description: "Go to bottom"},
				{Key: "PgUp", Description: "Page up"},
				{Key: "PgDn", Description: "Page down"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "A", Description: "Accept and proceed with build"},
				{Key: "E", Description: "Edit configuration"},
				{Key: "esc", Description: "Cancel preview"},
			},
		},
	},

	HelpContextTemplates: {
		{
			Title: "Quick Start Templates",
			Items: []HelpSectionItem{
				{Key: "Go REST API", Description: "Standard Go REST API with auto-go strategy"},
				{Key: "Next.js App", Description: "Next.js web app with standalone output"},
				{Key: "Rust CLI", Description: "Rust command-line application"},
				{Key: "FastAPI", Description: "Python FastAPI service"},
			},
		},
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "enter", Description: "Select template"},
				{Key: "C", Description: "Custom configuration (skip template)"},
				{Key: "esc", Description: "Cancel"},
			},
		},
	},
	HelpContextSecrets: {
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "q", Description: "Go back"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "a", Description: "Add new secret"},
				{Key: "d", Description: "Delete selected secret"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
			},
		},
	},
	HelpContextLogs: {
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Scroll up"},
				{Key: "↓/j", Description: "Scroll down"},
				{Key: "g", Description: "Go to top"},
				{Key: "G", Description: "Go to bottom"},
				{Key: "PgUp", Description: "Page up"},
				{Key: "PgDn", Description: "Page down"},
				{Key: "q", Description: "Go back"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "f", Description: "Filter logs"},
				{Key: "r", Description: "Refresh logs"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
			},
		},
	},
	HelpContextRollback: {
		{
			Title: "Navigation",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "q", Description: "Go back"},
				{Key: "esc", Description: "Cancel"},
			},
		},
		{
			Title: "Actions",
			Items: []HelpSectionItem{
				{Key: "enter", Description: "Select version to rollback to"},
			},
		},
		{
			Title: "Help",
			Items: []HelpSectionItem{
				{Key: "?", Description: "Toggle this help screen"},
			},
		},
	},
	HelpContextEntryPoint: {
		{
			Title: "Entry Point Selection",
			Items: []HelpSectionItem{
				{Key: "↑/k", Description: "Move cursor up"},
				{Key: "↓/j", Description: "Move cursor down"},
				{Key: "enter", Description: "Select entry point"},
				{Key: "esc", Description: "Cancel"},
			},
		},
		{
			Title: "About Entry Points",
			Items: []HelpSectionItem{
				{Key: "Go", Description: "Entry points are cmd/* directories"},
				{Key: "Rust", Description: "Entry points are [[bin]] targets in Cargo.toml"},
				{Key: "Node", Description: "Entry points are package.json scripts"},
			},
		},
	},
}


// HelpModel displays contextual help information.
type HelpModel struct {
	context  HelpContext
	visible  bool
	viewport viewport.Model
	ready    bool
	width    int
	height   int

	// Styles
	titleStyle   lipgloss.Style
	sectionStyle lipgloss.Style
	keyStyle     lipgloss.Style
	descStyle    lipgloss.Style
	borderStyle  lipgloss.Style
	footerStyle  lipgloss.Style
}

// NewHelpModel creates a new help model for the given context.
func NewHelpModel(context HelpContext) HelpModel {
	return HelpModel{
		context: context,
		visible: false,
		width:   60,
		height:  20,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		sectionStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("252")).
			MarginTop(1),
		keyStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Width(12),
		descStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		borderStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
		footerStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
	}
}

// Init initializes the help model.
func (m HelpModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the help model.
func (m HelpModel) Update(msg tea.Msg) (HelpModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "?", "q", "f1":
			m.visible = false
			return m, nil
		}
		// Forward to viewport for scrolling
		if m.ready {
			m.viewport, cmd = m.viewport.Update(msg)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateViewport()
	}

	return m, cmd
}

// updateViewport updates the viewport dimensions.
func (m *HelpModel) updateViewport() {
	// Calculate viewport size (leave room for border and padding)
	vpWidth := min(60, m.width-4)
	vpHeight := min(20, m.height-6)

	if !m.ready {
		m.viewport = viewport.New(vpWidth, vpHeight)
		m.viewport.SetContent(m.renderContent())
		m.ready = true
	} else {
		m.viewport.Width = vpWidth
		m.viewport.Height = vpHeight
		m.viewport.SetContent(m.renderContent())
	}
}

// renderContent renders the help content for the current context.
func (m HelpModel) renderContent() string {
	sections, ok := HelpContent[m.context]
	if !ok {
		// Default to dashboard help if context not found
		sections = HelpContent[HelpContextDashboard]
	}

	var b strings.Builder

	for i, section := range sections {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(m.sectionStyle.Render(section.Title))
		b.WriteString("\n")

		for _, item := range section.Items {
			b.WriteString(m.keyStyle.Render(item.Key))
			b.WriteString(" ")
			b.WriteString(m.descStyle.Render(item.Description))
			b.WriteString("\n")
		}
	}

	return b.String()
}

// View renders the help view.
func (m HelpModel) View() string {
	if !m.visible {
		return ""
	}

	// Ensure viewport is initialized
	if !m.ready {
		m.updateViewport()
	}

	var b strings.Builder

	// Title
	title := m.getContextTitle()
	b.WriteString(m.titleStyle.Render(title))
	b.WriteString("\n\n")

	// Content (scrollable viewport)
	b.WriteString(m.viewport.View())

	// Footer
	b.WriteString("\n")
	scrollInfo := ""
	if m.viewport.TotalLineCount() > m.viewport.Height {
		scrollInfo = " • ↑/↓ scroll"
	}
	b.WriteString(m.footerStyle.Render("Press ? or esc to close" + scrollInfo))

	return m.borderStyle.Render(b.String())
}

// getContextTitle returns the title for the current context.
func (m HelpModel) getContextTitle() string {
	switch m.context {
	case HelpContextDashboard:
		return "Help: Dashboard"
	case HelpContextAppDetail:
		return "Help: Application Details"
	case HelpContextAddService:
		return "Help: Add Service"
	case HelpContextBuildStrategy:
		return "Help: Build Strategies"
	case HelpContextDetection:
		return "Help: Detection Results"
	case HelpContextPreview:
		return "Help: Preview"
	case HelpContextTemplates:
		return "Help: Templates"
	case HelpContextSecrets:
		return "Help: Secrets"
	case HelpContextLogs:
		return "Help: Logs"
	case HelpContextRollback:
		return "Help: Rollback"
	case HelpContextEntryPoint:
		return "Help: Entry Point Selection"
	default:
		return "Help"
	}
}

// Toggle shows or hides the help view.
func (m HelpModel) Toggle() HelpModel {
	m.visible = !m.visible
	if m.visible && !m.ready {
		m.updateViewport()
	}
	return m
}

// Show makes the help view visible.
func (m HelpModel) Show() HelpModel {
	m.visible = true
	if !m.ready {
		m.updateViewport()
	}
	return m
}

// Hide makes the help view invisible.
func (m HelpModel) Hide() HelpModel {
	m.visible = false
	return m
}

// IsVisible returns whether the help view is visible.
func (m HelpModel) IsVisible() bool {
	return m.visible
}

// SetContext changes the help context.
func (m *HelpModel) SetContext(context HelpContext) {
	m.context = context
	if m.ready {
		m.viewport.SetContent(m.renderContent())
		m.viewport.GotoTop()
	}
}

// GetContext returns the current help context.
func (m HelpModel) GetContext() HelpContext {
	return m.context
}

// SetSize sets the dimensions for the help view.
func (m *HelpModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	if m.ready {
		m.updateViewport()
	}
}

// GetHelpContentForContext returns the help content for a specific context.
// This is exported for testing purposes.
func GetHelpContentForContext(context HelpContext) []HelpSection {
	sections, ok := HelpContent[context]
	if !ok {
		return HelpContent[HelpContextDashboard]
	}
	return sections
}

// ViewStateToHelpContext converts a ViewState to the appropriate HelpContext.
func ViewStateToHelpContext(state ViewState) HelpContext {
	switch state {
	case ViewDashboard:
		return HelpContextDashboard
	case ViewAppDetail:
		return HelpContextAppDetail
	case ViewLogs:
		return HelpContextLogs
	case ViewSecrets:
		return HelpContextSecrets
	case ViewRollback:
		return HelpContextRollback
	default:
		return HelpContextDashboard
	}
}

// OverlayToHelpContext converts an OverlayState to the appropriate HelpContext.
func OverlayToHelpContext(overlay OverlayState) HelpContext {
	switch overlay {
	case OverlayAddService:
		return HelpContextAddService
	default:
		return HelpContextDashboard
	}
}
