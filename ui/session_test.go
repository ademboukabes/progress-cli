package ui

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ademboukabes/progress-cli/api"
	"github.com/ademboukabes/progress-cli/config"
	"github.com/ademboukabes/progress-cli/models"
)

func fakeJWT(t *testing.T, exp time.Time) string {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{
		"uuid": "00000000-0000-4000-8000-000000000000",
		"exp":  exp.Unix(),
	})
	return "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
}

func TestTokenExpired(t *testing.T) {
	if !tokenExpired(fakeJWT(t, time.Now().Add(-time.Minute))) {
		t.Error("past exp should be expired")
	}
	if tokenExpired(fakeJWT(t, time.Now().Add(time.Hour))) {
		t.Error("future exp should not be expired")
	}
	if tokenExpired("not-a-jwt") {
		t.Error("unreadable token is left to the server")
	}
}

func TestRestoreValidSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = config.Save(config.Credentials{Username: "u1", Token: fakeJWT(t, time.Now().Add(time.Hour))})
	m := NewModel(api.NewClient())
	if m.state != stateLoading || m.uuid == "" {
		t.Fatalf("state=%v uuid=%q, want loading with uuid from token", m.state, m.uuid)
	}
}

func TestRestoreExpiredSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = config.Save(config.Credentials{Username: "u1", Token: fakeJWT(t, time.Now().Add(-time.Hour))})
	m := NewModel(api.NewClient())
	if m.state != stateLogin || m.errMsg == "" {
		t.Fatalf("state=%v err=%q, want login with message", m.state, m.errMsg)
	}
	if m.inputs[0].Value() != "u1" || m.focusIdx != 1 {
		t.Errorf("username should be prefilled and password focused")
	}
	if _, err := config.Load(); err == nil {
		t.Error("expired session file should be removed")
	}
}

func TestLoginErrorStaysOnForm(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := NewModel(api.NewClient())
	m.inputs[0].SetValue("u1")
	m.inputs[1].SetValue("bad")
	m.state = stateLoading
	got, _ := m.Update(msgLoginDone{err: errString("wrong student ID or password")})
	m = got.(Model)
	if m.state != stateLogin || m.errMsg != "wrong student ID or password" {
		t.Fatalf("state=%v err=%q", m.state, m.errMsg)
	}
	if m.inputs[0].Value() != "u1" || m.inputs[1].Value() != "" || m.focusIdx != 1 {
		t.Error("username kept, password cleared and focused")
	}
}

func TestUnauthorizedClearsSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = config.Save(config.Credentials{Username: "u1", Token: fakeJWT(t, time.Now().Add(time.Hour))})
	m := NewModel(api.NewClient())
	m.dias = []models.Dia{{ID: 1}}
	m.state = stateLoading
	got, _ := m.Update(msgNotesDone{err: api.ErrUnauthorized})
	m = got.(Model)
	if m.state != stateLogin || m.dias != nil || m.token != "" {
		t.Fatalf("state=%v, want login with session dropped", m.state)
	}
	if _, err := config.Load(); err == nil {
		t.Error("session file should be removed")
	}
}

func TestOtherErrorReturnsToMenu(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := NewModel(api.NewClient())
	m.dias = []models.Dia{{ID: 1}}
	got, _ := m.Update(msgNotesDone{err: errString("requête échouée")})
	m = got.(Model)
	if m.state != stateError {
		t.Fatalf("state=%v, want error screen", m.state)
	}
	got, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got.(Model).state != stateMenu {
		t.Error("Enter on error screen should go back to the menu")
	}
}

func TestCtrlCWhileLoading(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := NewModel(api.NewClient())
	m.state = stateLoading
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("Ctrl+C while loading should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected tea.Quit")
	}
}

func TestScrollIsClamped(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := NewModel(api.NewClient())
	m.height = 20
	m.dias = []models.Dia{{ID: 1}}
	for i := 0; i < 40; i++ {
		v := float64(i)
		m.notesExamen = append(m.notesExamen, models.NoteExamen{LibelleMatiere: "M", Note: &v, SessionIntitule: "session_1"})
	}
	m.state = stateNotes
	for i := 0; i < 500; i++ {
		got, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
		m = got.(Model)
	}
	if m.scrollOffset != m.maxScroll() || m.maxScroll() == 0 {
		t.Fatalf("offset=%d max=%d", m.scrollOffset, m.maxScroll())
	}
	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if got.(Model).scrollOffset != m.maxScroll()-1 {
		t.Error("one k after overscroll should move up immediately")
	}
	if strings.Contains(m.View(), "100%") == false {
		t.Error("indicator should read 100% at the bottom")
	}
}

type errString string

func (e errString) Error() string { return string(e) }
