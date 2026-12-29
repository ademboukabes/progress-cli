package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ademboukabes/progress-cli/internal/i18n"
)

// bodyNotes renders the exam grades, regular session then make-up session.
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

// bodyCC renders the continuous assessment grades.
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

// bodyBilans renders the semester transcripts, by teaching unit and subject,
// followed by the annual summary.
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

// bodyProfile renders the student's identity and university enrollments.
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

// bodyGroups renders the section and tutorial group of each semester.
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
