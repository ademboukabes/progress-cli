package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestPadKeepsANSIIntact(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	g := GradeStyle(12.5)
	for _, out := range []string{padLeft(g, 7), padRight(g, 7)} {
		if w := lipgloss.Width(out); w != 7 {
			t.Errorf("visible width = %d, want 7 (%q)", w, out)
		}
	}
	if w := lipgloss.Width(padRight("Mathématiques", 15)); w != 15 {
		t.Errorf("accented width = %d, want 15", w)
	}
	if w := lipgloss.Width(padRight("Une matiere tres longue", 10)); w != 10 {
		t.Errorf("truncated width = %d, want 10", w)
	}
}
