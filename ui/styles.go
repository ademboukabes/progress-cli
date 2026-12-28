package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Version is shown in the logo. It is set by main from the build version.
var Version = "dev"

// ---------------------------------------------------------------------------
// Palette
// ---------------------------------------------------------------------------

var (
	// Indigo / violet accent — distinctive, non-AI-generic
	colorAccent    = lipgloss.Color("#6C63FF")
	colorAccentAlt = lipgloss.Color("#9D96FF")
	colorSuccess   = lipgloss.Color("#4ADE80")
	colorWarning   = lipgloss.Color("#FBBF24")
	colorDanger    = lipgloss.Color("#F87171")
	colorMuted     = lipgloss.Color("#64748B")
	colorSubtle    = lipgloss.Color("#94A3B8")
	colorFg        = lipgloss.Color("#E2E8F0")
	colorBg        = lipgloss.Color("#0F1117")
	colorSurface   = lipgloss.Color("#1E2130")
	colorBorder    = lipgloss.Color("#2D3348")
	colorBorderFoc = lipgloss.Color("#6C63FF")
	colorHighlight = lipgloss.Color("#1A1D2E")
)

// ---------------------------------------------------------------------------
// Base styles
// ---------------------------------------------------------------------------

var (
	Bold = lipgloss.NewStyle().Bold(true)

	Faint = lipgloss.NewStyle().Foreground(colorMuted)

	Subtle = lipgloss.NewStyle().Foreground(colorSubtle)

	Accent = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	AccentAlt = lipgloss.NewStyle().
			Foreground(colorAccentAlt)

	Success = lipgloss.NewStyle().
		Foreground(colorSuccess).
		Bold(true)

	Warning = lipgloss.NewStyle().
		Foreground(colorWarning).
		Bold(true)

	Danger = lipgloss.NewStyle().
		Foreground(colorDanger).
		Bold(true)

	// Primary text
	Text = lipgloss.NewStyle().Foreground(colorFg)
)

// ---------------------------------------------------------------------------
// Layout helpers
// ---------------------------------------------------------------------------

// Panel renders a titled bordered box.
func Panel(title, content string, width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true).
		PaddingLeft(1).
		PaddingRight(1)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(width)

	var body string
	if title != "" {
		body = titleStyle.Render(title) + "\n\n" + content
	} else {
		body = content
	}
	return boxStyle.Render(body)
}

// FocusedPanel renders a panel with a highlighted border (for active views).
func FocusedPanel(title, content string, width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colorAccentAlt).
		Bold(true).
		PaddingLeft(1).
		PaddingRight(1)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorderFoc).
		Padding(1, 2).
		Width(width)

	var body string
	if title != "" {
		body = titleStyle.Render(title) + "\n\n" + content
	} else {
		body = content
	}
	return boxStyle.Render(body)
}

// ---------------------------------------------------------------------------
// Wordmark / Brand
// ---------------------------------------------------------------------------

// Logo renders the application header.
func Logo() string {
	badge := lipgloss.NewStyle().
		Foreground(colorBg).
		Background(colorAccent).
		Bold(true).
		Padding(0, 2).
		Render("PROGRES")

	sub := lipgloss.NewStyle().
		Foreground(colorMuted).
		Render(" WebEtu CLI  —  " + Version)

	return badge + sub
}

// ---------------------------------------------------------------------------
// Grade colouring
// ---------------------------------------------------------------------------

// GradeStyle returns a styled string for a numeric grade.
func GradeStyle(note float64) string {
	s := lipgloss.NewStyle().Bold(true)
	switch {
	case note >= 14:
		s = s.Foreground(colorSuccess)
	case note >= 10:
		s = s.Foreground(colorAccentAlt)
	case note >= 7:
		s = s.Foreground(colorWarning)
	default:
		s = s.Foreground(colorDanger)
	}
	return s.Render(fmt.Sprintf("%.2f", note))
}

// DecisionStyle colours a jury decision string.
func DecisionStyle(decision string) string {
	switch {
	case strings.Contains(strings.ToUpper(decision), "ADMIS"):
		return Success.Render(decision)
	case strings.Contains(strings.ToUpper(decision), "AJOURN"):
		return Danger.Render(decision)
	default:
		return Warning.Render(decision)
	}
}

// ---------------------------------------------------------------------------
// Divider
// ---------------------------------------------------------------------------

// Divider renders a horizontal line of the given width.
func Divider(width int) string {
	line := strings.Repeat("─", width)
	return lipgloss.NewStyle().Foreground(colorBorder).Render(line)
}

// Spacer returns n newlines.
func Spacer(n int) string {
	return strings.Repeat("\n", n)
}

// ---------------------------------------------------------------------------
// Help bar
// ---------------------------------------------------------------------------

// HelpBar renders a consistent keyboard shortcut hint bar.
func HelpBar(hints ...string) string {
	style := lipgloss.NewStyle().
		Foreground(colorMuted).
		PaddingTop(1)

	return style.Render(strings.Join(hints, "   "))
}

// FitHelpBar is HelpBar for a terminal of the given width: it drops hints
// from the end until the bar fits, so it never widens the screen.
func FitHelpBar(width int, hints ...string) string {
	for n := len(hints); n > 1; n-- {
		if bar := HelpBar(hints[:n]...); width <= 0 || lipgloss.Width(bar) <= width {
			return bar
		}
	}
	return HelpBar(hints[:min(1, len(hints))]...)
}

// Key renders a keyboard shortcut label.
func Key(k, desc string) string {
	keyStyle := lipgloss.NewStyle().
		Foreground(colorBg).
		Background(colorMuted).
		Padding(0, 1)

	descStyle := lipgloss.NewStyle().
		Foreground(colorSubtle)

	return keyStyle.Render(k) + " " + descStyle.Render(desc)
}
