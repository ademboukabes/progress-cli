package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/internal/api"
	"github.com/ademboukabes/progress-cli/internal/config"
	"github.com/ademboukabes/progress-cli/internal/i18n"
)

// doLogin sends the credentials in the background, then saves the session:
// the token, never the password.
func (m Model) doLogin() (Model, tea.Cmd) {
	username := strings.TrimSpace(m.inputs[0].Value())
	password := m.inputs[1].Value()

	if username == "" || password == "" {
		m.errMsg = i18n.T("Please fill in all fields")
		// Put the cursor on the first empty field so typing lands there.
		m.focusIdx = 1
		if username == "" {
			m.focusIdx = 0
		}
		return m.syncFocus()
	}

	m.state = stateLoading
	m.loading = i18n.T("Logging in...")
	m.errMsg = ""

	client := m.client
	return m, tea.Batch(m.spin.Tick, func() tea.Msg {
		token, err := client.Login(username, password)
		if err != nil {
			return msgLoginDone{err: err}
		}
		uuid, err := api.TokenUUID(token)
		if err != nil {
			return msgLoginDone{err: err}
		}
		_ = config.SaveSession(config.Session{
			Username: username,
			Token:    token,
			UUID:     uuid,
		})
		return msgLoginDone{token: token, uuid: uuid}
	})
}

// syncFocus gives the keyboard focus to the field at focusIdx.
func (m Model) syncFocus() (Model, tea.Cmd) {
	for i := range m.inputs {
		if i == m.focusIdx {
			m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	return m, textinput.Blink
}

// updateInputs passes a message to both text fields.
func (m Model) updateInputs(msg tea.Msg) (Model, tea.Cmd) {
	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

// viewLogin renders the login form, compact when the terminal is short.
func (m Model) viewLogin() string {
	full := m.renderLogin(false)
	if m.height > 0 && lipgloss.Height(full) > m.height {
		full = m.renderLogin(true)
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, full)
}

// renderLogin draws the login card. compact drops blank lines and padding so
// the whole card fits in a short terminal such as 80x24.
func (m Model) renderLogin(compact bool) string {
	gap, padY := "\n\n", 2
	if compact {
		gap, padY = "\n", 0
	}

	logo := Logo()

	tagline := lipgloss.NewStyle().
		Foreground(colorMuted).
		Render(i18n.T("Your PROGRES student portal, in the terminal"))

	fieldLabel := lipgloss.NewStyle().
		Foreground(colorSubtle).
		Bold(true)

	inputStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(40)

	focusedInput := inputStyle.BorderForeground(colorAccent)
	blurredInput := inputStyle.BorderForeground(colorBorder)

	var uStyle, pStyle lipgloss.Style
	if m.focusIdx == 0 {
		uStyle = focusedInput
		pStyle = blurredInput
	} else {
		uStyle = blurredInput
		pStyle = focusedInput
	}

	form := strings.Builder{}
	form.WriteString(fieldLabel.Render(i18n.T("Student ID")) + "\n")
	form.WriteString(uStyle.Render(m.inputs[0].View()) + gap)
	form.WriteString(fieldLabel.Render(i18n.T("Password")) + "\n")
	form.WriteString(pStyle.Render(m.inputs[1].View()) + "\n")

	if m.errMsg != "" {
		form.WriteString("\n" + Danger.Render("  "+m.errMsg))
	}

	submitStyle := lipgloss.NewStyle().
		Foreground(colorBg).
		Background(colorAccent).
		Bold(true).
		Padding(0, 4)
	form.WriteString(gap + "\n" + submitStyle.Render("  "+i18n.T("Log in")+"  "))

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(padY, 4).
		Width(52).
		Render(
			logo + gap +
				tagline + gap +
				Divider(44) + gap +
				form.String(),
		)

	help := FitHelpBar(m.width,
		Key("Tab", i18n.T("next field")),
		Key("Enter", i18n.T("submit")),
		Key("Ctrl+L", langSwitchHint()),
		Key("Ctrl+C", i18n.T("quit")),
	)

	return lipgloss.JoinVertical(lipgloss.Center, card, help)
}

// langSwitchHint names the language Ctrl+L switches to, in that language.
func langSwitchHint() string {
	if i18n.Current() == i18n.FR {
		return "English"
	}
	return "Français"
}
