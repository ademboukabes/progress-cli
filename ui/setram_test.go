package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ademboukabes/progress-cli/api"
	"github.com/ademboukabes/progress-cli/models"
)

func setramModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	m := NewModel(api.NewClient())
	m.width, m.height = 100, 50
	m.dias = []models.Dia{{ID: 1, IndividuNomLatin: "NOM", IndividuPrenomLatin: "PRENOM"}}
	m.state = stateLoading
	return m
}

func TestMenuOrder(t *testing.T) {
	m := setramModel(t)
	m.dias = append(m.dias, models.Dia{ID: 2})
	for i, item := range menuItems {
		m.state, m.menuCursor, m.selDia = stateMenu, i, 0
		switch item {
		case "Carte SETRAM (tramway)":
			if got, _ := m.menuSelect(); !strings.Contains(got.loading, "SETRAM") {
				t.Errorf("SETRAM entry loads %q", got.loading)
			}
		case "Changer d'annee universitaire":
			if got, _ := m.menuSelect(); got.selDia != 1 {
				t.Error("year entry should change the year")
			}
		case "Se deconnecter":
			_, cmd := m.menuSelect()
			if cmd == nil {
				t.Fatal("logout should quit")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Error("logout should quit")
			}
		}
	}
}

func TestSetramCard(t *testing.T) {
	m := setramModel(t)
	got, _ := m.Update(msgSetramDone{card: models.SetramCard{QRCode: "TEST-123", DateExpiration: "2027-08-31T00:00:00"}})
	m = got.(Model)
	view := m.View()
	for _, want := range []string{"NOM", "PRENOM", "2027-08-31", "▀"} {
		if !strings.Contains(view, want) {
			t.Errorf("view should contain %q", want)
		}
	}
	if strings.Contains(view, "T00:00") || strings.Contains(view, "Agrandissez") {
		t.Error("unexpected time or resize warning")
	}
	m.height = 15
	if !strings.Contains(m.View(), "Agrandissez") {
		t.Error("small window should show the resize warning")
	}
}

func TestSetramNoCard(t *testing.T) {
	got, _ := setramModel(t).Update(msgSetramDone{})
	if !strings.Contains(got.(Model).View(), "Aucune carte SETRAM") {
		t.Error("missing card should be explained")
	}
}

func TestSetramRequestWithoutCard(t *testing.T) {
	got, _ := setramModel(t).Update(msgSetramDone{card: models.SetramCard{DateDemande: "2026-01-02T00:00:00"}})
	view := got.(Model).View()
	for _, want := range []string{"Aucune carte SETRAM", "2026-01-02", "non"} {
		if !strings.Contains(view, want) {
			t.Errorf("view should contain %q", want)
		}
	}
}
