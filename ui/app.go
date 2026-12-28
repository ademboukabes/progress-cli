package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/api"
	"github.com/ademboukabes/progress-cli/config"
	"github.com/ademboukabes/progress-cli/i18n"
	"github.com/ademboukabes/progress-cli/models"
)

// ---------------------------------------------------------------------------
// App state enumeration
// ---------------------------------------------------------------------------

type appState int

const (
	stateLogin appState = iota
	stateLoading
	stateMenu
	stateNotes  // exam notes list
	stateCC     // continuous assessment
	stateBilans // semester transcripts
	stateBilanAnnuel
	stateProfile
	stateGroups
	stateSetram
	stateError
)

// ---------------------------------------------------------------------------
// Async message types
// ---------------------------------------------------------------------------

type msgLoginDone struct {
	token string
	uuid  string
	err   error
}

type msgDiasDone struct {
	dias []models.Dia
	info models.IndividuInfo
	err  error
}

type msgNotesDone struct {
	notes []models.NoteExamen
	err   error
}

type msgCCDone struct {
	notes []models.NoteCC
	err   error
}

type msgBilansDone struct {
	bilans []models.PeriodeBilan
	bilan  models.BilanAnnuelEntry
	toEnd  bool // open scrolled to the annual summary at the bottom
	err    error
}

type msgGroupsDone struct {
	groups []models.Group
	err    error
}

type msgSetramDone struct {
	card models.SetramCard
	err  error
}

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

// Model is the root Bubbletea model.
type Model struct {
	// dimensions
	width  int
	height int

	// state machine
	state appState

	// api
	client *api.Client
	token  string

	// session
	uuid     string
	individu models.IndividuInfo
	dias     []models.Dia
	selDia   int // index into dias

	// loaded data
	notesExamen []models.NoteExamen
	notesCC     []models.NoteCC
	bilansSem   []models.PeriodeBilan
	bilanAnnuel models.BilanAnnuelEntry
	groups      []models.Group
	setram      models.SetramCard

	// menu cursor
	menuCursor int

	// login form
	inputs   []textinput.Model
	focusIdx int

	// spinner
	spin    spinner.Model
	loading string // what are we loading

	// error
	errMsg string

	// scroll offset for content views
	scrollOffset int
}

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

// ---------------------------------------------------------------------------
// Init
// ---------------------------------------------------------------------------

func NewModel(client *api.Client) Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(colorAccent)

	// username input
	u := textinput.New()
	u.Placeholder = i18n.T("Student ID")
	u.CharLimit = 64
	u.Width = 36
	u.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
	u.TextStyle = lipgloss.NewStyle().Foreground(colorFg)

	// password input
	p := textinput.New()
	p.Placeholder = i18n.T("Password")
	p.EchoMode = textinput.EchoPassword
	p.EchoCharacter = '•'
	p.CharLimit = 64
	p.Width = 36
	p.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
	p.TextStyle = lipgloss.NewStyle().Foreground(colorFg)

	u.Focus()

	m := Model{
		client: client,
		state:  stateLogin,
		inputs: []textinput.Model{u, p},
		spin:   sp,
		width:  100,
		height: 30,
	}

	// Try to restore saved session
	creds, err := config.Load()
	if err == nil && creds.Username != "" {
		m.inputs[0].SetValue(creds.Username)
	}
	if err == nil && creds.Token != "" && tokenExpired(creds.Token) {
		// Do not even try: the server would answer 401.
		_ = config.Clear()
		m.errMsg = api.ErrUnauthorized.Error()
		if creds.Username != "" {
			m.focusIdx = 1
			m.inputs[0].Blur()
			m.inputs[1].Focus()
		}
	} else if err == nil && creds.Token != "" {
		m.token = creds.Token
		m.uuid = creds.UUID
		if !looksLikeUUID(m.uuid) {
			if claims, err := api.ParseJWTClaims(creds.Token); err == nil {
				m.uuid = extractUUID(claims)
				creds.UUID = m.uuid
				_ = config.Save(creds)
			}
		}
		m.client.SetToken(creds.Token)
		m.loading = i18n.T("Restoring your session...")
		m.state = stateLoading
	}

	return m
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if m.state == stateLoading {
		cmds = append(cmds, m.loadSession())
	} else {
		cmds = append(cmds, textinput.Blink)
	}
	return tea.Batch(cmds...)
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case msgLoginDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.token = msg.token
		m.uuid = msg.uuid
		m.client.SetToken(msg.token)
		m.loading = i18n.T("Loading your profile...")
		m.state = stateLoading
		return m, tea.Batch(m.spin.Tick, m.loadSession())

	case msgDiasDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		if len(msg.dias) == 0 {
			return m.fail(errors.New(i18n.T("no university enrollment found for this account")))
		}
		m.dias = msg.dias
		m.individu = msg.info
		// Default to index 0 (first / most recent DIA)
		m.selDia = 0
		m.state = stateMenu
		return m, nil

	case msgNotesDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.notesExamen = msg.notes
		m.state = stateNotes
		m.scrollOffset = 0
		return m, nil

	case msgCCDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.notesCC = msg.notes
		m.state = stateCC
		m.scrollOffset = 0
		return m, nil

	case msgBilansDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.bilansSem = msg.bilans
		m.bilanAnnuel = msg.bilan
		m.state = stateBilans
		m.scrollOffset = 0
		if msg.toEnd {
			m.scrollOffset = m.maxScroll()
		}
		return m, nil

	case msgGroupsDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.groups = msg.groups
		sort.SliceStable(m.groups, func(i, j int) bool {
			return m.groups[i].CodePeriode < m.groups[j].CodePeriode
		})
		m.state = stateGroups
		m.scrollOffset = 0
		return m, nil

	case msgSetramDone:
		if msg.err != nil {
			return m.fail(msg.err)
		}
		m.setram = msg.card
		m.state = stateSetram
		m.scrollOffset = 0
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.isContentState() && msg.Action == tea.MouseActionPress {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.scrollBy(-3)
				return m, nil
			case tea.MouseButtonWheelDown:
				m.scrollBy(3)
				return m, nil
			}
		}
	}

	// Propagate to inputs when on login screen
	if m.state == stateLogin {
		return m.updateInputs(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {

	// ---- Loading: requests can take a while, always allow quitting ----
	case stateLoading:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

	// ---- Login ----
	case stateLogin:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "ctrl+l":
			toggleLang()
			m.inputs[0].Placeholder = i18n.T("Student ID")
			m.inputs[1].Placeholder = i18n.T("Password")
			return m, nil
		case "tab", "down":
			m.focusIdx = (m.focusIdx + 1) % len(m.inputs)
			return m.syncFocus()
		case "shift+tab", "up":
			m.focusIdx = (m.focusIdx - 1 + len(m.inputs)) % len(m.inputs)
			return m.syncFocus()
		case "enter":
			if m.focusIdx == 0 {
				m.focusIdx = 1
				return m.syncFocus()
			}
			return m.doLogin()
		}
		return m.updateInputs(msg)

	// ---- Menu ----
	case stateMenu:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.menuCursor > 0 {
				m.menuCursor--
			}
		case "down", "j":
			if m.menuCursor < menuCount-1 {
				m.menuCursor++
			}
		case "enter", " ":
			return m.menuSelect()
		}

	// ---- Content views ----
	case stateNotes, stateCC, stateBilans, stateBilanAnnuel, stateProfile, stateGroups, stateSetram:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc", "b":
			m.state = stateMenu
			m.scrollOffset = 0
		case "up", "k":
			m.scrollBy(-1)
		case "down", "j":
			m.scrollBy(1)
		case "pgup":
			m.scrollBy(-m.visibleHeight())
		case "pgdown":
			m.scrollBy(m.visibleHeight())
		case "home", "g":
			m.scrollOffset = 0
		case "end", "G":
			m.scrollOffset = m.maxScroll()
		}

	// ---- Error ----
	case stateError:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc", "b", "enter":
			m.errMsg = ""
			m.state = stateMenu
		}
	}

	return m, nil
}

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
		_ = config.Clear()
		return m, tea.Quit
	}
	return m, nil
}

// fail reports an error. Without a usable session (nothing loaded yet, or the
// server rejected the token) it goes back to the login form with the message
// shown inline and the username kept; otherwise it shows the error screen,
// which leads back to the menu.
func (m Model) fail(err error) (Model, tea.Cmd) {
	if errors.Is(err, api.ErrUnauthorized) {
		err = api.ErrUnauthorized // drop wrapping context, the message says it all
		_ = config.Clear()
		m.dias = nil
		m.token = ""
		m.client.SetToken("")
	}
	if len(m.dias) == 0 {
		m.state = stateLogin
		m.errMsg = err.Error()
		m.inputs[1].SetValue("")
		m.focusIdx = 0
		if strings.TrimSpace(m.inputs[0].Value()) != "" {
			m.focusIdx = 1
		}
		return m.syncFocus()
	}
	m.state = stateError
	m.errMsg = err.Error()
	return m, nil
}

// ---------------------------------------------------------------------------
// Commands (async)
// ---------------------------------------------------------------------------

func (m Model) loadSession() tea.Cmd {
	uuid := m.uuid
	return func() tea.Msg {
		if uuid == "" {
			return msgDiasDone{err: errors.New(i18n.T("UUID not found in the token, please log in again"))}
		}
		// GetIndividu is non-fatal — some accounts may not expose it
		info, _ := m.client.GetIndividu(uuid)
		dias, err := m.client.GetDias(uuid)
		if err != nil {
			return msgDiasDone{err: fmt.Errorf(i18n.T("loading enrollments: %w"), err)}
		}
		return msgDiasDone{dias: dias, info: info, err: nil}
	}
}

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
		claims, err := api.ParseJWTClaims(token)
		if err != nil {
			return msgLoginDone{err: err}
		}
		// PROGRES JWT: try multiple candidate fields for the UUID
		uuid := extractUUID(claims)
		_ = config.Save(config.Credentials{
			Username: username,
			Token:    token,
			UUID:     uuid,
		})
		return msgLoginDone{token: token, uuid: uuid}
	})
}

// ---------------------------------------------------------------------------
// Focus management
// ---------------------------------------------------------------------------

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

func (m Model) updateInputs(msg tea.Msg) (Model, tea.Cmd) {
	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

// ---------------------------------------------------------------------------
// View — dispatcher
// ---------------------------------------------------------------------------

func (m Model) View() string {
	switch m.state {
	case stateLogin:
		return m.viewLogin()
	case stateLoading:
		return m.viewLoading()
	case stateMenu:
		return m.viewMenu()
	case stateNotes, stateCC, stateBilans, stateBilanAnnuel, stateProfile, stateGroups, stateSetram:
		title, body := m.content()
		return m.contentView(title, body)
	case stateError:
		return m.viewError()
	}
	return ""
}

// ---------------------------------------------------------------------------
// View — Login
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// View — Loading
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// View — Menu
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// View — Notes examens
// ---------------------------------------------------------------------------

func (m Model) bodyNotes() (string, string) {
	title := i18n.T("Exam grades")
	if len(m.dias) > 0 {
		title += "  —  " + m.dias[m.selDia].AnneeAcademiqueCode
	}

	cols := []Column{
		{Header: i18n.T("Subject"), Width: 32},
		{Header: i18n.T("Coef"), Width: 6, Right: true},
		{Header: i18n.T("Session"), Width: 10},
		{Header: i18n.T("Grade"), Width: 7, Right: true},
		{Header: i18n.T("Status"), Width: 20},
	}

	// Group by session
	session1 := []Row{}
	session2 := []Row{}
	for _, n := range m.notesExamen {
		sess := "S1"
		if n.IsRattrapage() {
			sess = i18n.T("Make-up")
		}
		note := Subtle.Render("—")
		var status string
		switch {
		case n.Note == nil:
			status = Warning.Render(i18n.T("Absent / not entered"))
		case *n.Note >= 10:
			note = GradeStyle(*n.Note)
			status = Success.Render(">= 10")
		default:
			note = GradeStyle(*n.Note)
			status = Danger.Render("< 10")
		}

		row := Row{
			truncate(strings.TrimSpace(n.LibelleMatiere), 32),
			FormatFloat(n.Coefficient),
			sess,
			note,
			status,
		}
		if n.IsRattrapage() {
			session2 = append(session2, row)
		} else {
			session1 = append(session1, row)
		}
	}

	var body strings.Builder
	if len(session1) > 0 {
		body.WriteString(Accent.Render(i18n.T("Session 1")) + "\n\n")
		body.WriteString(Table(cols, session1))
	}
	if len(session2) > 0 {
		body.WriteString("\n" + Accent.Render(i18n.T("Make-up")) + "\n\n")
		body.WriteString(Table(cols, session2))
	}
	if len(m.notesExamen) == 0 {
		body.WriteString(Subtle.Render(i18n.T("No grades available for this period.")))
	}

	return title, body.String()
}

// ---------------------------------------------------------------------------
// View — Controle Continu
// ---------------------------------------------------------------------------

func (m Model) bodyCC() (string, string) {
	title := i18n.T("Continuous assessment")

	cols := []Column{
		{Header: i18n.T("Subject"), Width: 36},
		{Header: i18n.T("Coef"), Width: 6, Right: true},
		{Header: i18n.T("CC grade"), Width: 8, Right: true},
	}

	rows := make([]Row, 0, len(m.notesCC))
	for _, n := range m.notesCC {
		rows = append(rows, Row{
			truncate(n.LibelleMatiere, 36),
			FormatFloat(n.Coefficient),
			GradeStyle(n.NoteCC),
		})
	}

	var body strings.Builder
	if len(rows) > 0 {
		body.WriteString(Table(cols, rows))
	} else {
		body.WriteString(Subtle.Render(i18n.T("No continuous assessment grades available.")))
	}

	return title, body.String()
}

// ---------------------------------------------------------------------------
// View — Bilans semestriels
// ---------------------------------------------------------------------------

func (m Model) bodyBilans() (string, string) {
	title := i18n.T("Transcript & annual summary")

	var body strings.Builder

	for _, periode := range m.bilansSem {
		// Semester header
		semTitle := lipgloss.NewStyle().
			Foreground(colorAccentAlt).
			Bold(true).
			Render(periode.LibellePeriodeFr)

		avg := GradeStyle(periode.Moyenne)
		credits := lipgloss.NewStyle().Foreground(colorSubtle).Render(
			i18n.Tf("Credits earned: %.0f", periode.CreditAcquis),
		)

		body.WriteString(semTitle + "   " + avg + "   " + credits + "\n")
		body.WriteString(Divider(70) + "\n\n")

		// UE breakdown
		for _, ue := range periode.UEs {
			ueLabel := lipgloss.NewStyle().
				Foreground(colorMuted).
				Bold(true).
				Render(truncate(ue.LibelleUE, 40))
			ueAvg := GradeStyle(ue.Moyenne)
			ueNature := Subtle.Render(ue.NatureUE)
			body.WriteString("  " + ueLabel + "  " + ueNature + "   " + ueAvg + "\n")

			cols := []Column{
				{Header: i18n.T("Subject"), Width: 34},
				{Header: i18n.T("Coef"), Width: 5, Right: true},
				{Header: i18n.T("Credits"), Width: 7, Right: true},
				{Header: i18n.T("Average"), Width: 8, Right: true},
			}
			rows := make([]Row, 0, len(ue.Matieres))
			for _, mat := range ue.Matieres {
				rows = append(rows, Row{
					truncate(mat.LibelleMatiere, 34),
					FormatFloat(mat.Coefficient),
					FormatFloat(mat.CreditObtenu),
					GradeStyle(mat.MoyenneGenerale),
				})
			}
			body.WriteString(Table(cols, rows))
			body.WriteString("\n")
		}
		body.WriteString("\n")
	}

	if len(m.bilansSem) == 0 && m.bilanAnnuel.Moyenne == 0 && m.bilanAnnuel.TypeDecisionLibelleFr == "" {
		body.WriteString(Subtle.Render(i18n.T("No transcript available for this year.")))
	}

	// Annual bilan
	if m.bilanAnnuel.Moyenne > 0 || m.bilanAnnuel.TypeDecisionLibelleFr != "" {
		body.WriteString(Divider(70) + "\n")
		body.WriteString(Accent.Render(i18n.T("Annual summary")) + "\n\n")

		labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(22)
		valStyle := lipgloss.NewStyle().Foreground(colorFg).Bold(true)

		body.WriteString(labelStyle.Render(i18n.T("Overall average")) +
			" : " + GradeStyle(m.bilanAnnuel.Moyenne) + "\n")
		body.WriteString(labelStyle.Render(i18n.T("Credits earned")) +
			" : " + valStyle.Render(fmt.Sprintf("%.0f", m.bilanAnnuel.CreditAcquis)) + "\n")
		if m.bilanAnnuel.TypeDecisionLibelleFr != "" {
			body.WriteString(labelStyle.Render(i18n.T("Jury decision")) +
				" : " + DecisionStyle(m.bilanAnnuel.TypeDecisionLibelleFr) + "\n")
		}
	}

	return title, body.String()
}

// ---------------------------------------------------------------------------
// View — Profil
// ---------------------------------------------------------------------------

func (m Model) bodyProfile() (string, string) {
	info := m.individu

	labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(20)
	valStyle := lipgloss.NewStyle().Foreground(colorFg)

	field := func(label, val string) string {
		if val == "" {
			val = "—"
		}
		return labelStyle.Render(label) + " : " + valStyle.Render(val)
	}

	var body strings.Builder
	body.WriteString(Accent.Render(i18n.T("Civil identity")) + "\n")
	body.WriteString(Divider(50) + "\n\n")
	body.WriteString(field(i18n.T("Last name"), info.NomLatin) + "\n")
	body.WriteString(field(i18n.T("First name"), info.PrenomLatin) + "\n")
	body.WriteString(field(i18n.T("Last name (Arabic)"), info.NomArabe) + "\n")
	body.WriteString(field(i18n.T("First name (Arabic)"), info.PrenomArabe) + "\n")
	body.WriteString(field(i18n.T("Date of birth"), info.DateNaissance) + "\n")
	body.WriteString(field(i18n.T("Place of birth"), info.LieuNaissance) + "\n")
	body.WriteString(field(i18n.T("Social security no."), info.NSS) + "\n\n")

	body.WriteString(Accent.Render(i18n.T("University enrollments")) + "\n")
	body.WriteString(Divider(50) + "\n\n")

	for i, dia := range m.dias {
		marker := "  "
		if i == m.selDia {
			marker = AccentAlt.Render(" *")
		}
		line := fmt.Sprintf("%s  %s — %s",
			marker,
			valStyle.Render(dia.AnneeAcademiqueCode),
			Subtle.Render(dia.CodeNiveau),
		)
		body.WriteString(line + "\n")
		spec := dia.OfLlSpecialite
		if spec == "" {
			spec = dia.OfLlFiliere
		}
		if spec != "" {
			body.WriteString("      " + Faint.Render(spec) + "\n")
		}
		body.WriteString("      " + Faint.Render(dia.NiveauLibelleLongLt) + "\n")
	}

	return i18n.T("Profile"), body.String()
}

// ---------------------------------------------------------------------------
// View — Groupes
// ---------------------------------------------------------------------------

func (m Model) bodyGroups() (string, string) {
	var body strings.Builder

	if len(m.groups) == 0 {
		body.WriteString(Subtle.Render(i18n.T("No group information available.")))
		return i18n.T("Section & group"), body.String()
	}

	labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(16)
	valStyle := lipgloss.NewStyle().Foreground(colorFg).Bold(true)

	for _, g := range m.groups {
		body.WriteString(Accent.Render(g.CodePeriode) + "\n")
		body.WriteString(Divider(40) + "\n")
		body.WriteString(labelStyle.Render(i18n.T("Section")) + " : " + valStyle.Render(g.LibelleSection) + "\n")
		body.WriteString(labelStyle.Render(i18n.T("Tutorial group")) + " : " + valStyle.Render(g.LibelleGroupe) + "\n\n")
	}

	return i18n.T("Section & group"), body.String()
}

// ---------------------------------------------------------------------------
// View — Error
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// contentView — shared layout for data screens
// ---------------------------------------------------------------------------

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

// content returns the title and body of the current data screen.
func (m Model) content() (string, string) {
	switch m.state {
	case stateNotes:
		return m.bodyNotes()
	case stateCC:
		return m.bodyCC()
	case stateBilans, stateBilanAnnuel:
		return m.bodyBilans()
	case stateProfile:
		return m.bodyProfile()
	case stateGroups:
		return m.bodyGroups()
	case stateSetram:
		return m.bodySetram()
	}
	return "", ""
}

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

// ---------------------------------------------------------------------------
// Utility
// ---------------------------------------------------------------------------

// tokenExpired reports whether the JWT's exp claim is in the past. A token
// whose expiry cannot be read is left to the server to judge.
func tokenExpired(token string) bool {
	claims, err := api.ParseJWTClaims(token)
	if err != nil {
		return false
	}
	var exp float64
	if json.Unmarshal(claims["exp"], &exp) != nil || exp == 0 {
		return false
	}
	return time.Now().After(time.Unix(int64(exp), 0))
}

// langSwitchHint names the language Ctrl+L switches to, in that language.
func langSwitchHint() string {
	if i18n.Current() == i18n.FR {
		return "English"
	}
	return "Français"
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}

// extractUUID tries every known JWT field that PROGRES might use to store the student UUID.
// The field name varies across API versions. Priority order matches the PROGRES API docs.
func extractUUID(claims map[string]json.RawMessage) string {
	// Priority: explicit uuid field first, then sub (which might be username), then others
	priority := []string{
		"uuid",        // Explicitly documented in PROGRES API
		"sub",         // RFC 7519 subject — may be username OR uuid depending on server
		"identifiant", // PROGRES-specific variant
		"userId",
		"user_id",
		"uid",
		"id",
	}

	type candidate struct {
		key string
		val string
	}
	var found []candidate

	for _, key := range priority {
		raw, ok := claims[key]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			found = append(found, candidate{key, s})
		}
		var n int64
		if json.Unmarshal(raw, &n) == nil && n != 0 {
			found = append(found, candidate{key, fmt.Sprintf("%d", n)})
		}
	}

	// Prefer UUID-shaped values (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx)
	for _, c := range found {
		if looksLikeUUID(c.val) {
			return c.val
		}
	}

	// Fallback: return first non-empty value found
	if len(found) > 0 {
		return found[0].val
	}
	return ""
}

// looksLikeUUID returns true when s is in standard UUID format (36 chars with dashes at 8,13,18,23).
func looksLikeUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	return s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-'
}
