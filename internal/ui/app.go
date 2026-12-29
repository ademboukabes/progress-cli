package ui

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/internal/api"
	"github.com/ademboukabes/progress-cli/internal/config"
	"github.com/ademboukabes/progress-cli/internal/i18n"
	"github.com/ademboukabes/progress-cli/internal/models"
)

type appState int

const (
	stateLogin appState = iota
	stateLoading
	stateMenu
	stateNotes  // exam grades
	stateCC     // continuous assessment
	stateBilans // semester transcripts
	stateBilanAnnuel
	stateProfile
	stateGroups
	stateSetram
	stateError
)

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

// NewModel builds the root model. When a saved session is still valid it
// starts loading the student's data right away; otherwise it shows the login
// form, with the student ID filled in when known.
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
	saved, err := config.LoadSession()
	if err == nil && saved.Username != "" {
		m.inputs[0].SetValue(saved.Username)
	}
	if err == nil && saved.Token != "" && api.TokenExpired(saved.Token, time.Now()) {
		// Do not even try: the server would answer 401.
		_ = config.ClearSession()
		m.errMsg = api.ErrUnauthorized.Error()
		if saved.Username != "" {
			m.focusIdx = 1
			m.inputs[0].Blur()
			m.inputs[1].Focus()
		}
	} else if err == nil && saved.Token != "" {
		m.token = saved.Token
		m.uuid = saved.UUID
		if !api.IsUUID(m.uuid) {
			if uuid, err := api.TokenUUID(saved.Token); err == nil {
				m.uuid = uuid
				saved.UUID = uuid
				_ = config.SaveSession(saved)
			}
		}
		m.client.SetToken(saved.Token)
		m.loading = i18n.T("Restoring your session...")
		m.state = stateLoading
	}

	return m
}

// Init starts the spinner, and either the session load or the cursor blink.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if m.state == stateLoading {
		cmds = append(cmds, m.loadSession())
	} else {
		cmds = append(cmds, textinput.Blink)
	}
	return tea.Batch(cmds...)
}

// Update handles window resizes, key presses and the results of API calls.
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

// handleKey dispatches a key press according to the current screen.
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

// fail reports an error. Without a usable session (nothing loaded yet, or the
// server rejected the token) it goes back to the login form with the message
// shown inline and the username kept; otherwise it shows the error screen,
// which leads back to the menu.
func (m Model) fail(err error) (Model, tea.Cmd) {
	if errors.Is(err, api.ErrUnauthorized) {
		err = api.ErrUnauthorized // drop wrapping context, the message says it all
		_ = config.ClearSession()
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

// loadSession fetches the identity and the enrollments, which every other
// screen needs.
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

// View renders the current screen.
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
