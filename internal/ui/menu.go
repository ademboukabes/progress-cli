package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/internal/config"
	"github.com/ademboukabes/progress-cli/internal/i18n"
	"github.com/ademboukabes/progress-cli/internal/models"
)

// Menu entries, in display order.
const (
	menuNotes = iota
	menuCC
	menuTranscript
	menuAnnual
	menuProfile
	menuGroups
	menuSetram
	menuYear
	menuLang
	menuLogout
	menuCount
)

// menuItems returns the menu labels in the current language. The language
// entry is written in the other language, so it can be found by someone who
// does not read the current one.
func menuItems() []string {
	lang := "Langue : Français"
	if i18n.Current() == i18n.FR {
		lang = "Language: English"
	}
	return []string{
		i18n.T("Exam grades"),
		i18n.T("Continuous assessment"),
		i18n.T("Semester transcript"),
		i18n.T("Annual summary & jury decision"),
		i18n.T("Profile"),
		i18n.T("Section & group"),
		i18n.T("SETRAM card (tram)"),
		i18n.T("Switch academic year"),
		lang,
		i18n.T("Log out"),
	}
}

// toggleLang switches between English and French and saves the choice.
func toggleLang() {
	next := i18n.FR
	if i18n.Current() == i18n.FR {
		next = i18n.EN
	}
	i18n.Set(next)
	s := config.LoadSettings()
	s.Lang = string(next)
	_ = config.SaveSettings(s)
}

// menuSelect runs the highlighted menu entry: most load a data screen.
func (m Model) menuSelect() (Model, tea.Cmd) {
	if len(m.dias) == 0 {
		return m, nil
	}
	dia := m.dias[m.selDia]
	switch m.menuCursor {
	case menuNotes:
		m.state = stateLoading
		m.loading = i18n.T("Loading exam grades...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			notes, err := m.client.GetNotesExamen(dia.ID)
			return msgNotesDone{notes: notes, err: err}
		})
	case menuCC:
		m.state = stateLoading
		m.loading = i18n.T("Loading continuous assessment...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			notes, err := m.client.GetNotesCC(dia.ID)
			return msgCCDone{notes: notes, err: err}
		})
	case menuTranscript:
		m.state = stateLoading
		m.loading = i18n.T("Loading transcript...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			bilans, err := m.client.GetPeriodeBilans(m.uuid, dia.ID)
			var annuel models.BilanAnnuelEntry
			if err == nil {
				annuel, _ = m.client.GetBilanAnnuel(m.uuid, dia.ID)
			}
			return msgBilansDone{bilans: bilans, bilan: annuel, err: err}
		})
	case menuAnnual:
		m.state = stateLoading
		m.loading = i18n.T("Loading annual summary...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			bilans, _ := m.client.GetPeriodeBilans(m.uuid, dia.ID)
			annuel, err := m.client.GetBilanAnnuel(m.uuid, dia.ID)
			return msgBilansDone{bilans: bilans, bilan: annuel, toEnd: true, err: err}
		})
	case menuProfile:
		m.state = stateProfile
		return m, nil
	case menuGroups:
		m.state = stateLoading
		m.loading = i18n.T("Loading groups...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			groups, err := m.client.GetGroups(dia.ID)
			return msgGroupsDone{groups: groups, err: err}
		})
	case menuSetram:
		m.state = stateLoading
		m.loading = i18n.T("Loading SETRAM card...")
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			card, err := m.client.GetSetramCard(m.uuid, dia.ID)
			return msgSetramDone{card: card, err: err}
		})
	case menuYear:
		m.selDia = (m.selDia + 1) % len(m.dias)
	case menuLang:
		toggleLang()
	case menuLogout:
		_ = config.ClearSession()
		return m, tea.Quit
	}
	return m, nil
}

// viewMenu renders the main menu, compact when the terminal is short.
func (m Model) viewMenu() string {
	if len(m.dias) == 0 {
		return m.viewLoading()
	}
	full := m.renderMenu(false)
	if m.height > 0 && lipgloss.Height(full) > m.height {
		full = m.renderMenu(true)
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, full)
}

// renderMenu draws the main menu card; compact works like in renderLogin.
func (m Model) renderMenu(compact bool) string {
	gap, padY := "\n\n", 1
	if compact {
		gap, padY = "\n", 0
	}

	dia := m.dias[m.selDia]
	fullName := m.individu.PrenomLatin + " " + m.individu.NomLatin
	if fullName == " " {
		fullName = i18n.T("Student")
	}

	header := lipgloss.JoinVertical(lipgloss.Left,
		Logo(),
		Spacer(1),
		SessionBar(fullName, dia.AnneeAcademiqueCode, 50),
	)

	// Menu items
	var menuLines strings.Builder
	for i, item := range menuItems() {
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(colorFg).PaddingLeft(1)
		if i == m.menuCursor {
			cursor = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true).
				Render(" >")
			style = style.
				Foreground(colorAccentAlt).
				Bold(true).
				Background(colorHighlight)
		}
		line := cursor + " " + style.Width(42).Render(item)
		menuLines.WriteString(line + "\n")
	}

	// DIA selector
	diaInfo := lipgloss.NewStyle().Foreground(colorMuted).Render(
		i18n.Tf("Year %d/%d: %s — %s",
			m.selDia+1, len(m.dias),
			dia.CodeNiveau,
			truncate(dia.OfLlSpecialite, 30)),
	)

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(padY, 2).
		Width(56).
		Render(
			header + gap +
				Divider(50) + gap +
				menuLines.String() + strings.TrimPrefix(gap, "\n") +
				Divider(50) + "\n" +
				diaInfo,
		)

	help := FitHelpBar(m.width,
		Key("j/k", i18n.T("navigate")),
		Key("Enter", i18n.T("select")),
		Key("q", i18n.T("quit")),
	)

	return lipgloss.JoinVertical(lipgloss.Center, card, help)
}
