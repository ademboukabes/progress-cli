package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/internal/i18n"
)

// viewLoading renders the spinner with the current loading message.
func (m Model) viewLoading() string {
	content := m.spin.View() + " " +
		lipgloss.NewStyle().Foreground(colorFg).Render(m.loading)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 4).
		Render(content)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewError renders an error that does not require logging in again.
func (m Model) viewError() string {
	var lines []string
	lines = append(lines, Danger.Render(i18n.T("Something went wrong")))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(colorFg).Render(m.errMsg))

	lines = append(lines, "")
	lines = append(lines, Subtle.Render(i18n.T("Press Enter or Esc to go back")))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorDanger).
		Padding(2, 4).
		Width(70).
		Render(content)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// contentView is the frame shared by the data screens: a titled panel with a
// scrollable body and the help bar.
func (m Model) contentView(title, body string) string {
	panelW := m.width - 4
	if panelW < 60 {
		panelW = 60
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true).
		PaddingBottom(1)

	// Apply scroll
	lines := strings.Split(body, "\n")
	visibleH := m.visibleHeight()

	start := m.scrollOffset
	if maxStart := len(lines) - visibleH; start > maxStart {
		start = maxStart // the window may have grown since the last scroll
	}
	if start < 0 {
		start = 0
	}
	end := start + visibleH
	if end > len(lines) {
		end = len(lines)
	}
	visible := strings.Join(lines[start:end], "\n")

	// Scroll indicator
	scrollInfo := ""
	if len(lines) > visibleH {
		pct := int(float64(start) / float64(len(lines)-visibleH) * 100)
		scrollInfo = Subtle.Render(i18n.Tf("  %d%%  j/k to scroll", pct))
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(panelW).
		Render(titleStyle.Render(title) + "\n" + Divider(panelW-8) + "\n\n" + visible)

	help := HelpBar(
		Key("j/k", i18n.T("scroll")),
		Key("PgUp/PgDn", i18n.T("page")),
		Key(i18n.T("b / Esc"), i18n.T("back")),
		Key("q", i18n.T("quit")),
	) + scrollInfo

	return lipgloss.JoinVertical(lipgloss.Left, panel, help)
}

// isContentState reports whether the current screen is a scrollable data
// screen.
func (m Model) isContentState() bool {
	switch m.state {
	case stateNotes, stateCC, stateBilans, stateBilanAnnuel, stateProfile, stateGroups, stateSetram:
		return true
	}
	return false
}

// visibleHeight is the number of body lines that fit on screen: the panel's
// border, padding, title and divider plus the help bar take 10 lines.
func (m Model) visibleHeight() int {
	if h := m.height - 10; h > 5 {
		return h
	}
	return 5
}

// maxScroll is the largest useful scroll offset for the current screen.
func (m Model) maxScroll() int {
	_, body := m.content()
	if n := strings.Count(body, "\n") + 1 - m.visibleHeight(); n > 0 {
		return n
	}
	return 0
}

// scrollBy moves the scroll offset, kept between 0 and maxScroll.
func (m *Model) scrollBy(delta int) {
	m.scrollOffset += delta
	if mx := m.maxScroll(); m.scrollOffset > mx {
		m.scrollOffset = mx
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

// truncate shortens s to n characters, ending with an ellipsis when cut.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n < 1 {
		return ""
	}
	return string(runes[:n-1]) + "…"
}
