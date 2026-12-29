package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ademboukabes/progress-cli/internal/config"
	"github.com/ademboukabes/progress-cli/internal/i18n"
)

func TestLanguageMenuEntry(t *testing.T) {
	defer i18n.Set(i18n.EN)
	m := setramModel(t)
	m.state, m.menuCursor = stateMenu, menuLang

	if !strings.Contains(m.View(), "Exam grades") || !strings.Contains(m.View(), "Langue : Français") {
		t.Fatal("menu should be in English with a French switch")
	}
	m, _ = m.menuSelect()
	if i18n.Current() != i18n.FR || config.LoadSettings().Lang != "fr" {
		t.Fatal("language entry should switch to French and save it")
	}
	if v := m.View(); !strings.Contains(v, "Notes d'examens") || !strings.Contains(v, "Language: English") {
		t.Error("menu should now be in French with an English switch")
	}
	m, _ = m.menuSelect()
	if i18n.Current() != i18n.EN || config.LoadSettings().Lang != "en" {
		t.Error("second press should switch back to English")
	}
}

func TestLoginLanguageShortcut(t *testing.T) {
	defer i18n.Set(i18n.EN)
	t.Setenv("HOME", t.TempDir())
	m := NewModel(nil)
	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	if v := got.(Model).View(); !strings.Contains(v, "Mot de passe") || !strings.Contains(v, "English") {
		t.Error("Ctrl+L on the login screen should switch to French")
	}
}
