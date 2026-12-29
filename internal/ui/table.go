package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ---------------------------------------------------------------------------
// Table renderer — no external dependency, hand-crafted for the design system
// ---------------------------------------------------------------------------

// Column defines a table column.
type Column struct {
	Header string
	Width  int
	Right  bool // right-align numbers
}

// Row is a slice of cell strings.
type Row []string

// Table renders a styled data table.
func Table(cols []Column, rows []Row) string {
	headerStyle := lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	cellStyle := lipgloss.NewStyle().Foreground(colorFg)

	mutedCell := lipgloss.NewStyle().Foreground(colorSubtle)

	separatorStyle := lipgloss.NewStyle().Foreground(colorBorder)

	// Build header
	headerCells := make([]string, len(cols))
	for i, col := range cols {
		label := col.Header
		if col.Right {
			label = padLeft(label, col.Width)
		} else {
			label = padRight(label, col.Width)
		}
		headerCells[i] = headerStyle.Render(label)
	}

	// Separator line
	sepParts := make([]string, len(cols))
	for i, col := range cols {
		sepParts[i] = strings.Repeat("─", col.Width)
	}

	var sb strings.Builder
	sb.WriteString(strings.Join(headerCells, separatorStyle.Render("  ")))
	sb.WriteString("\n")
	// one underline per column, separated like the cells so they line up
	sb.WriteString(separatorStyle.Render(strings.Join(sepParts, "  ")))
	sb.WriteString("\n")

	for ri, row := range rows {
		cells := make([]string, len(cols))
		for i, col := range cols {
			var val string
			if i < len(row) {
				val = row[i]
			}
			if col.Right {
				val = padLeft(val, col.Width)
			} else {
				val = padRight(val, col.Width)
			}
			if ri%2 == 0 {
				cells[i] = cellStyle.Render(val)
			} else {
				cells[i] = mutedCell.Render(val)
			}
		}
		sb.WriteString(strings.Join(cells, separatorStyle.Render("  ")))
		sb.WriteString("\n")
	}

	return sb.String()
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// padRight / padLeft measure the visible width (ignoring ANSI colour codes and
// counting multi-byte runes correctly) so styled cells and accented text align.
func padRight(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return ansi.Truncate(s, n, "")
	}
	return s + strings.Repeat(" ", n-w)
}

func padLeft(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return ansi.Truncate(s, n, "")
	}
	return strings.Repeat(" ", n-w) + s
}

// FormatFloat returns a string with 2 decimal places.
func FormatFloat(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

// SessionBar renders a compact top bar with user info.
func SessionBar(name, year string, width int) string {
	nameStyle := lipgloss.NewStyle().
		Foreground(colorAccentAlt).
		Bold(true)

	yearStyle := lipgloss.NewStyle().
		Foreground(colorMuted)

	barStyle := lipgloss.NewStyle().
		Background(colorSurface).
		Padding(0, 2).
		Width(width)

	left := nameStyle.Render(name)
	right := yearStyle.Render(year)
	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 6
	if gap < 1 {
		gap = 1
	}
	return barStyle.Render(left + strings.Repeat(" ", gap) + right)
}
