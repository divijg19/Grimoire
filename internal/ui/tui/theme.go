package tui

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

// Theme is a named terminal palette.
type Theme struct {
	Name string

	Title    string
	Dim      string
	Error    string
	Warn     string
	Success  string
	Info     string
	Prompt   string
	Border   string
	Focus    string
	Selected string
	SelFg    string
	TabBg    string
	TabFg    string
}

var themeOrder = []string{"grimoire", "tokyonight", "mono", "parchment"}

var themes = map[string]Theme{
	"grimoire": {
		Name:  "grimoire",
		Title: "220", Dim: "244", Error: "203", Warn: "221", Success: "114", Info: "75",
		Prompt: "214", Border: "240", Focus: "214", Selected: "236", SelFg: "220",
		TabBg: "214", TabFg: "234",
	},
	"tokyonight": {
		Name:  "tokyonight",
		Title: "#7aa2f7", Dim: "#565f89", Error: "#f7768e", Warn: "#e0af68",
		Success: "#9ece6a", Info: "#7dcfff", Prompt: "#bb9af7", Border: "#3b4261",
		Focus: "#7aa2f7", Selected: "#292e42", SelFg: "#c0caf5",
		TabBg: "#7aa2f7", TabFg: "#1a1b26",
	},
	"mono": {
		Name:  "mono",
		Title: "15", Dim: "8", Error: "15", Warn: "15", Success: "15", Info: "7",
		Prompt: "15", Border: "8", Focus: "15", Selected: "8", SelFg: "15",
		TabBg: "15", TabFg: "0",
	},
	"parchment": {
		Name:  "parchment",
		Title: "130", Dim: "240", Error: "160", Warn: "136", Success: "28", Info: "25",
		Prompt: "166", Border: "250", Focus: "130", Selected: "223", SelFg: "94",
		TabBg: "130", TabFg: "230",
	},
}

// Styles is the resolved set of styles for the active theme.
type Styles struct {
	Title, Dim, Error, Warn, Success, Info, Prompt lipgloss.Style

	SidePanel, LogPanel, InventoryPanel, InputPanel, Footer lipgloss.Style
	OverlayPanel, SelectedRow, SelectedTab, OuterFrame      lipgloss.Style

	Focus string
}

// NewStyles resolves a theme into styles.
func NewStyles(t Theme) Styles {
	c := lipgloss.Color
	return Styles{
		Title:   lipgloss.NewStyle().Bold(true).Foreground(c(t.Title)),
		Dim:     lipgloss.NewStyle().Foreground(c(t.Dim)),
		Error:   lipgloss.NewStyle().Foreground(c(t.Error)),
		Warn:    lipgloss.NewStyle().Foreground(c(t.Warn)),
		Success: lipgloss.NewStyle().Foreground(c(t.Success)),
		Info:    lipgloss.NewStyle().Foreground(c(t.Info)),
		Prompt:  lipgloss.NewStyle().Foreground(c(t.Prompt)).Bold(true),

		SidePanel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(t.Border)).
			Padding(0, 1),
		LogPanel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(t.Border)).
			Padding(0, 1),
		InventoryPanel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(t.Border)).
			Padding(0),
		InputPanel: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(c(t.Border)).
			Padding(0, 1),
		Footer: lipgloss.NewStyle().Foreground(c(t.Dim)),

		OverlayPanel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(t.Focus)).
			Padding(0, 1),
		SelectedRow: lipgloss.NewStyle().
			Background(c(t.Selected)).
			Foreground(c(t.SelFg)).
			Bold(true),
		SelectedTab: lipgloss.NewStyle().
			Background(c(t.TabBg)).
			Foreground(c(t.TabFg)).
			Bold(true).
			Padding(0, 1),
		OuterFrame: lipgloss.NewStyle().
			Margin(outerMarginTop, outerMarginRight, outerMarginBottom, outerMarginLeft),
		Focus: t.Focus,
	}
}

var (
	styles       = NewStyles(themes["grimoire"])
	currentTheme = "grimoire"
)

// SetTheme switches the active palette.
func SetTheme(name string) error {
	t, ok := themes[name]
	if !ok {
		return fmt.Errorf("unknown theme %q (available: %v)", name, themeOrder)
	}
	styles = NewStyles(t)
	currentTheme = name
	return nil
}

// ThemeNames lists the available themes in display order.
func ThemeNames() []string {
	return append([]string{}, themeOrder...)
}

// CurrentTheme returns the active theme name.
func CurrentTheme() string {
	return currentTheme
}
