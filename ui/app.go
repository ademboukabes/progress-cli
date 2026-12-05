package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"progress-cli/api"
	"progress-cli/config"
	"progress-cli/models"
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
	stateError
)

// ---------------------------------------------------------------------------
// Async message types
// ---------------------------------------------------------------------------

type msgLoginDone struct {
	token string
	uuid  string
	debug string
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
	err    error
}

type msgGroupsDone struct {
	groups []models.Group
	err    error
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
	state     appState
	prevState appState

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

	// menu cursor
	menuCursor int

	// login form
	inputs   []textinput.Model
	focusIdx int

	// spinner
	spin    spinner.Model
	loading string // what are we loading

	// error
	errMsg   string
	errFatal bool   // true: error screen leads back to login (no usable session)
	jwtDebug string // JWT claim keys for diagnosis

	// scroll offset for content views
	scrollOffset int
}

var menuItems = []string{
	"Notes d'examens",
	"Controle continu",
	"Releve de notes semestriel",
	"Bilan annuel & decision du jury",
	"Profil & informations",
	"Section & groupe",
	"Changer d'annee universitaire",
	"Se deconnecter",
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
	u.Placeholder = "Matricule / Identifiant"
	u.CharLimit = 64
	u.Width = 36
	u.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
	u.TextStyle = lipgloss.NewStyle().Foreground(colorFg)

	// password input
	p := textinput.New()
	p.Placeholder = "Mot de passe"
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
	if creds, err := config.Load(); err == nil && creds.Token != "" {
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
		m.loading = "Restauration de la session..."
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
			m = m.fail(msg.err)
			m.jwtDebug = msg.debug
			return m, nil
		}
		m.token = msg.token
		m.uuid = msg.uuid
		m.jwtDebug = msg.debug
		m.client.SetToken(msg.token)
		m.loading = "Chargement du profil..."
		m.state = stateLoading
		return m, tea.Batch(m.spin.Tick, m.loadSession())

	case msgDiasDone:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		if len(msg.dias) == 0 {
			return m.fail(fmt.Errorf("aucune inscription universitaire trouvee pour ce compte")), nil
		}
		m.dias = msg.dias
		m.individu = msg.info
		// Default to index 0 (first / most recent DIA)
		m.selDia = 0
		m.state = stateMenu
		return m, nil

	case msgNotesDone:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.notesExamen = msg.notes
		m.state = stateNotes
		m.scrollOffset = 0
		return m, nil

	case msgCCDone:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.notesCC = msg.notes
		m.state = stateCC
		m.scrollOffset = 0
		return m, nil

	case msgBilansDone:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.bilansSem = msg.bilans
		m.bilanAnnuel = msg.bilan
		m.state = stateBilans
		m.scrollOffset = 0
		return m, nil

	case msgGroupsDone:
		if msg.err != nil {
			return m.fail(msg.err), nil
		}
		m.groups = msg.groups
		m.state = stateGroups
		m.scrollOffset = 0
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// Propagate to inputs when on login screen
	if m.state == stateLogin {
		return m.updateInputs(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {

	// ---- Login ----
	case stateLogin:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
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
			if m.menuCursor < len(menuItems)-1 {
				m.menuCursor++
			}
		case "enter", " ":
			return m.menuSelect()
		}

	// ---- Content views ----
	case stateNotes, stateCC, stateBilans, stateBilanAnnuel, stateProfile, stateGroups:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc", "b":
			m.state = stateMenu
			m.scrollOffset = 0
		case "up", "k":
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
		case "down", "j":
			m.scrollOffset++
		case "pgup":
			m.scrollOffset -= 10
			if m.scrollOffset < 0 {
				m.scrollOffset = 0
			}
		case "pgdown":
			m.scrollOffset += 10
		}

	// ---- Error ----
	case stateError:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc", "b", "enter":
			m.errMsg = ""
			if !m.errFatal {
				m.state = stateMenu
				return m, nil
			}
			m.state = stateLogin
			m.inputs[0].SetValue("")
			m.inputs[1].SetValue("")
			m.focusIdx = 0
			m.inputs[0].Focus()
			m.inputs[1].Blur()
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
	case 0: // Notes examen
		m.state = stateLoading
		m.loading = "Chargement des notes d'examens..."
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			notes, err := m.client.GetNotesExamen(dia.ID)
			return msgNotesDone{notes: notes, err: err}
		})
	case 1: // CC
		m.state = stateLoading
		m.loading = "Chargement du controle continu..."
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			notes, err := m.client.GetNotesCC(dia.ID)
			return msgCCDone{notes: notes, err: err}
		})
	case 2: // Bilans semestriels
		m.state = stateLoading
		m.loading = "Chargement du releve de notes..."
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			bilans, err := m.client.GetPeriodeBilans(m.uuid, dia.ID)
			var annuel models.BilanAnnuelEntry
			if err == nil {
				annuel, _ = m.client.GetBilanAnnuel(m.uuid, dia.ID)
			}
			return msgBilansDone{bilans: bilans, bilan: annuel, err: err}
		})
	case 3: // Bilan annuel
		m.state = stateLoading
		m.loading = "Chargement du bilan annuel..."
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			bilans, _ := m.client.GetPeriodeBilans(m.uuid, dia.ID)
			annuel, err := m.client.GetBilanAnnuel(m.uuid, dia.ID)
			return msgBilansDone{bilans: bilans, bilan: annuel, err: err}
		})
	case 4: // Profile
		m.state = stateProfile
		return m, nil
	case 5: // Groups
		m.state = stateLoading
		m.loading = "Chargement des groupes..."
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			groups, err := m.client.GetGroups(dia.ID)
			return msgGroupsDone{groups: groups, err: err}
		})
	case 6: // Change year
		m.selDia = (m.selDia + 1) % len(m.dias)
	case 7: // Logout
		_ = config.Clear()
		return m, tea.Quit
	}
	return m, nil
}

// fail switches to the error screen. The error is fatal (back to login) when
// there is no loaded session or the server rejected the token.
func (m Model) fail(err error) Model {
	m.state = stateError
	m.errMsg = err.Error()
	m.errFatal = len(m.dias) == 0 || errors.Is(err, api.ErrUnauthorized)
	if errors.Is(err, api.ErrUnauthorized) {
		_ = config.Clear()
		m.dias = nil
	}
	return m
}

// ---------------------------------------------------------------------------
// Commands (async)
// ---------------------------------------------------------------------------

func (m Model) loadSession() tea.Cmd {
	uuid := m.uuid
	return func() tea.Msg {
		if uuid == "" {
			return msgDiasDone{err: fmt.Errorf("UUID introuvable dans le token. Veuillez vous reconnecter.")}
		}
		// GetIndividu is non-fatal — some accounts may not expose it
		info, _ := m.client.GetIndividu(uuid)
		dias, err := m.client.GetDias(uuid)
		if err != nil {
			return msgDiasDone{err: fmt.Errorf("chargement des inscriptions: %w", err)}
		}
		return msgDiasDone{dias: dias, info: info, err: nil}
	}
}

func (m Model) doLogin() (Model, tea.Cmd) {
	username := strings.TrimSpace(m.inputs[0].Value())
	password := m.inputs[1].Value()

	if username == "" || password == "" {
		m.errMsg = "Veuillez remplir tous les champs"
		return m, nil
	}

	m.state = stateLoading
	m.loading = "Authentification en cours..."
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
		// Build debug string of all claim keys for error diagnosis
		keys := make([]string, 0, len(claims))
		for k := range claims {
			keys = append(keys, k)
		}
		debugInfo := fmt.Sprintf("Champs JWT: [%s]  UUID: %q", strings.Join(keys, ", "), uuid)
		_ = config.Save(config.Credentials{
			Username: username,
			Token:    token,
			UUID:     uuid,
		})
		return msgLoginDone{token: token, uuid: uuid, debug: debugInfo}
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
	case stateNotes:
		return m.viewNotes()
	case stateCC:
		return m.viewCC()
	case stateBilans, stateBilanAnnuel:
		return m.viewBilans()
	case stateProfile:
		return m.viewProfile()
	case stateGroups:
		return m.viewGroups()
	case stateError:
		return m.viewError()
	}
	return ""
}

// ---------------------------------------------------------------------------
// View — Login
// ---------------------------------------------------------------------------

func (m Model) viewLogin() string {
	w := m.width
	if w < 60 {
		w = 60
	}

	logo := Logo()

	tagline := lipgloss.NewStyle().
		Foreground(colorMuted).
		Render("Acces unifie a vos donnees universitaires PROGRES")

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
	form.WriteString(fieldLabel.Render("Identifiant") + "\n")
	form.WriteString(uStyle.Render(m.inputs[0].View()) + "\n\n")
	form.WriteString(fieldLabel.Render("Mot de passe") + "\n")
	form.WriteString(pStyle.Render(m.inputs[1].View()) + "\n")

	if m.errMsg != "" {
		form.WriteString("\n" + Danger.Render("  "+m.errMsg))
	}

	submitStyle := lipgloss.NewStyle().
		Foreground(colorBg).
		Background(colorAccent).
		Bold(true).
		Padding(0, 4).
		MarginTop(1)
	form.WriteString("\n\n" + submitStyle.Render("  Se connecter  "))

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(2, 4).
		Width(52).
		Render(
			logo + "\n\n" +
				tagline + "\n\n" +
				Divider(44) + "\n\n" +
				form.String(),
		)

	help := HelpBar(
		Key("Tab", "naviguer"),
		Key("Enter", "valider"),
		Key("Ctrl+C", "quitter"),
	)

	full := lipgloss.JoinVertical(lipgloss.Left, card, help)
	return lipgloss.Place(w, m.height, lipgloss.Center, lipgloss.Center, full)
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

	dia := m.dias[m.selDia]
	fullName := m.individu.PrenomLatin + " " + m.individu.NomLatin
	if fullName == " " {
		fullName = "Etudiant"
	}

	header := lipgloss.JoinVertical(lipgloss.Left,
		Logo(),
		Spacer(1),
		SessionBar(fullName, dia.AnneeAcademiqueCode, 52),
	)

	// Menu items
	var menuLines strings.Builder
	for i, item := range menuItems {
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
		fmt.Sprintf("Annee %d/%d : %s — %s",
			m.selDia+1, len(m.dias),
			dia.CodeNiveau,
			truncate(dia.OfLlSpecialite, 30)),
	)

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(56).
		Render(
			header + "\n\n" +
				Divider(50) + "\n\n" +
				menuLines.String() + "\n" +
				Divider(50) + "\n" +
				diaInfo,
		)

	help := HelpBar(
		Key("j/k", "naviguer"),
		Key("Enter", "selectionner"),
		Key("q", "quitter"),
	)

	full := lipgloss.JoinVertical(lipgloss.Left, card, help)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, full)
}

// ---------------------------------------------------------------------------
// View — Notes examens
// ---------------------------------------------------------------------------

func (m Model) viewNotes() string {
	title := "Notes d'examens"
	if len(m.dias) > 0 {
		title += "  —  " + m.dias[m.selDia].AnneeAcademiqueCode
	}

	cols := []Column{
		{Header: "Matiere", Width: 32},
		{Header: "Coeff", Width: 6, Right: true},
		{Header: "Session", Width: 10},
		{Header: "Note", Width: 7, Right: true},
		{Header: "Statut", Width: 18},
	}

	// Group by session
	session1 := []Row{}
	session2 := []Row{}
	for _, n := range m.notesExamen {
		sess := "S1"
		if n.IsRattrapage() {
			sess = "Rattrapage"
		}
		note := Subtle.Render("—")
		var status string
		switch {
		case n.Note == nil:
			status = Warning.Render("Absent / non saisi")
		case *n.Note >= 10:
			note = GradeStyle(*n.Note)
			status = Success.Render("Valide")
		default:
			note = GradeStyle(*n.Note)
			status = Danger.Render("Non valide")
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
		body.WriteString(Accent.Render("Session 1") + "\n\n")
		body.WriteString(Table(cols, session1))
	}
	if len(session2) > 0 {
		body.WriteString("\n" + Accent.Render("Rattrapage") + "\n\n")
		body.WriteString(Table(cols, session2))
	}
	if len(m.notesExamen) == 0 {
		body.WriteString(Subtle.Render("Aucune note disponible pour cette periode."))
	}

	return m.contentView(title, body.String())
}

// ---------------------------------------------------------------------------
// View — Controle Continu
// ---------------------------------------------------------------------------

func (m Model) viewCC() string {
	title := "Controle continu"

	cols := []Column{
		{Header: "Matiere", Width: 36},
		{Header: "Coeff", Width: 6, Right: true},
		{Header: "Note CC", Width: 8, Right: true},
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
		body.WriteString(Subtle.Render("Aucune note de controle continu disponible."))
	}

	return m.contentView(title, body.String())
}

// ---------------------------------------------------------------------------
// View — Bilans semestriels
// ---------------------------------------------------------------------------

func (m Model) viewBilans() string {
	title := "Releve de notes & Bilan annuel"

	var body strings.Builder

	for _, periode := range m.bilansSem {
		// Semester header
		semTitle := lipgloss.NewStyle().
			Foreground(colorAccentAlt).
			Bold(true).
			Render(periode.LibellePeriodeFr)

		avg := GradeStyle(periode.Moyenne)
		credits := lipgloss.NewStyle().Foreground(colorSubtle).Render(
			fmt.Sprintf("Credits acquis : %.0f", periode.CreditAcquis),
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
				{Header: "Matiere", Width: 34},
				{Header: "Coeff", Width: 5, Right: true},
				{Header: "Credits", Width: 7, Right: true},
				{Header: "Moyenne", Width: 8, Right: true},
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
		body.WriteString(Subtle.Render("Aucun releve disponible pour cette annee."))
	}

	// Annual bilan
	if m.bilanAnnuel.Moyenne > 0 || m.bilanAnnuel.TypeDecisionLibelleFr != "" {
		body.WriteString(Divider(70) + "\n")
		body.WriteString(Accent.Render("Bilan annuel") + "\n\n")

		labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(22)
		valStyle := lipgloss.NewStyle().Foreground(colorFg).Bold(true)

		body.WriteString(labelStyle.Render("Moyenne generale") +
			" : " + GradeStyle(m.bilanAnnuel.Moyenne) + "\n")
		body.WriteString(labelStyle.Render("Credits acquis") +
			" : " + valStyle.Render(fmt.Sprintf("%.0f", m.bilanAnnuel.CreditAcquis)) + "\n")
		if m.bilanAnnuel.TypeDecisionLibelleFr != "" {
			body.WriteString(labelStyle.Render("Decision du jury") +
				" : " + DecisionStyle(m.bilanAnnuel.TypeDecisionLibelleFr) + "\n")
		}
	}

	return m.contentView(title, body.String())
}

// ---------------------------------------------------------------------------
// View — Profil
// ---------------------------------------------------------------------------

func (m Model) viewProfile() string {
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
	body.WriteString(Accent.Render("Identite civile") + "\n")
	body.WriteString(Divider(50) + "\n\n")
	body.WriteString(field("Nom", info.NomLatin) + "\n")
	body.WriteString(field("Prenom", info.PrenomLatin) + "\n")
	body.WriteString(field("Nom (arabe)", info.NomArabe) + "\n")
	body.WriteString(field("Prenom (arabe)", info.PrenomArabe) + "\n")
	body.WriteString(field("Date de naissance", info.DateNaissance) + "\n")
	body.WriteString(field("Lieu de naissance", info.LieuNaissance) + "\n")
	body.WriteString(field("NSS", info.NSS) + "\n\n")

	body.WriteString(Accent.Render("Inscriptions universitaires") + "\n")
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

	return m.contentView("Profil & informations", body.String())
}

// ---------------------------------------------------------------------------
// View — Groupes
// ---------------------------------------------------------------------------

func (m Model) viewGroups() string {
	var body strings.Builder

	if len(m.groups) == 0 {
		body.WriteString(Subtle.Render("Aucune information de groupe disponible."))
		return m.contentView("Section & Groupe", body.String())
	}

	labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(16)
	valStyle := lipgloss.NewStyle().Foreground(colorFg).Bold(true)

	for _, g := range m.groups {
		body.WriteString(Accent.Render(g.CodePeriode) + "\n")
		body.WriteString(Divider(40) + "\n")
		body.WriteString(labelStyle.Render("Section") + " : " + valStyle.Render(g.LibelleSection) + "\n")
		body.WriteString(labelStyle.Render("Groupe TD/TP") + " : " + valStyle.Render(g.LibelleGroupe) + "\n\n")
	}

	return m.contentView("Section & Groupe", body.String())
}

// ---------------------------------------------------------------------------
// View — Error
// ---------------------------------------------------------------------------

func (m Model) viewError() string {
	var lines []string
	lines = append(lines, Danger.Render("Une erreur est survenue"))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(colorFg).Render(m.errMsg))

	if m.jwtDebug != "" {
		lines = append(lines, "")
		lines = append(lines, Subtle.Render(m.jwtDebug))
	}

	lines = append(lines, "")
	lines = append(lines, Subtle.Render("Appuyez sur Entree ou Echap pour revenir"))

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
	visibleH := m.height - 10
	if visibleH < 5 {
		visibleH = 5
	}

	start := m.scrollOffset
	if start >= len(lines) {
		start = len(lines) - 1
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
		scrollInfo = Subtle.Render(fmt.Sprintf("  %d%%  j/k pour defiler", pct))
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(panelW).
		Render(titleStyle.Render(title) + "\n" + Divider(panelW-8) + "\n\n" + visible)

	help := HelpBar(
		Key("j/k", "defiler"),
		Key("PgUp/PgDn", "page"),
		Key("b / Echap", "retour"),
		Key("q", "quitter"),
	) + scrollInfo

	return lipgloss.JoinVertical(lipgloss.Left, panel, help)
}

// ---------------------------------------------------------------------------
// Utility
// ---------------------------------------------------------------------------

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
