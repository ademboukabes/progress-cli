package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/ademboukabes/progress-cli/internal/i18n"
)

// bodySetram renders the student's tramway card.
func (m Model) bodySetram() (string, string) {
	title := i18n.T("SETRAM card")
	var nom, prenom string
	if len(m.dias) > 0 {
		dia := m.dias[m.selDia]
		title += "  —  " + dia.AnneeAcademiqueCode
		nom, prenom = dia.IndividuNomLatin, dia.IndividuPrenomLatin
	}

	labelStyle := lipgloss.NewStyle().Foreground(colorSubtle).Width(11)
	valStyle := lipgloss.NewStyle().Foreground(colorFg).Bold(true)
	field := func(label, val string) string {
		if val == "" {
			val = "—"
		}
		return labelStyle.Render(label) + " : " + valStyle.Render(val) + "\n"
	}

	var body strings.Builder
	if m.setram.QRCode == "" {
		body.WriteString(Subtle.Render(i18n.T("No SETRAM card available for this year.")))
		if m.setram.DateDemande != "" {
			paye := i18n.T("no")
			if m.setram.Paye {
				paye = i18n.T("yes")
			}
			demande, _, _ := strings.Cut(m.setram.DateDemande, "T")
			body.WriteString("\n\n" + Accent.Render(i18n.T("Transport request")) + "\n\n")
			body.WriteString(field(i18n.T("Date"), demande))
			body.WriteString(field(i18n.T("Paid"), paye))
		}
		return title, body.String()
	}

	body.WriteString(field(i18n.T("Last name"), nom))
	body.WriteString(field(i18n.T("First name"), prenom))
	// "2026-12-31T00:00:00" -> "2026-12-31"
	expire, _, _ := strings.Cut(m.setram.DateExpiration, "T")
	body.WriteString(field(i18n.T("Expires"), expire))
	body.WriteString("\n")

	qr, err := renderQR(m.setram.QRCode)
	if err != nil {
		body.WriteString(Danger.Render(i18n.T("Cannot display the QR code.")))
		return title, body.String()
	}
	// Inner width of the panel drawn by contentView: a wider QR code would be
	// wrapped, hence unreadable.
	inner := max(m.width-4, 60) - 4
	if w := lipgloss.Width(qr); w > inner {
		body.WriteString(Warning.Render(i18n.T("Window too narrow for the QR code, make it wider.")))
		return title, body.String()
	}
	if strings.Count(body.String()+qr, "\n")+1 > m.visibleHeight() {
		body.WriteString(Warning.Render(i18n.T("Make the window taller to see the whole QR code.")) + "\n\n")
	}
	body.WriteString(qr)
	return title, body.String()
}

// renderQR draws a QR code with half blocks, two modules per character cell.
// Colors are forced to black on white so it scans on any terminal theme.
func renderQR(content string) (string, error) {
	code, err := qrcode.New(content, qrcode.Low)
	if err != nil {
		return "", err
	}
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#FFFFFF"))

	bits := code.Bitmap() // true is black; includes the quiet zone
	var lines []string
	for y := 0; y < len(bits); y += 2 {
		var line strings.Builder
		for x := range bits[y] {
			top := bits[y][x]
			bottom := y+1 < len(bits) && bits[y+1][x]
			switch {
			case top && bottom:
				line.WriteRune('█')
			case top:
				line.WriteRune('▀')
			case bottom:
				line.WriteRune('▄')
			default:
				line.WriteRune(' ')
			}
		}
		lines = append(lines, style.Render(line.String()))
	}
	return strings.Join(lines, "\n"), nil
}
