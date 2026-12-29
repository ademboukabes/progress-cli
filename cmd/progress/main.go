package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ademboukabes/progress-cli/internal/api"
	"github.com/ademboukabes/progress-cli/internal/config"
	"github.com/ademboukabes/progress-cli/internal/i18n"
	"github.com/ademboukabes/progress-cli/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `progress — check your PROGRES (WebEtu) grades from the terminal

Usage:
  progress                 start the app
  progress --lang fr       start in French (en or fr; the choice is saved)
  progress --version       print the version
  progress --help          show this help

The language can also be set with PROGRESS_LANG=fr, or switched inside
the app (menu, or Ctrl+L on the login screen).

Your password is never stored. The session token is kept in
~/.config/progress-cli/session.json (readable by you only).
`

func main() {
	args := os.Args[1:]
	langFlag := ""
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch {
		case arg == "-v" || arg == "--version" || arg == "version":
			fmt.Println("progress", version)
			return
		case arg == "-h" || arg == "--help" || arg == "help":
			fmt.Print(usage)
			return
		case arg == "--lang" || arg == "-l":
			if len(args) == 0 {
				fail("--lang needs a value: en or fr")
			}
			langFlag, args = args[0], args[1:]
		case strings.HasPrefix(arg, "--lang="):
			langFlag = strings.TrimPrefix(arg, "--lang=")
		default:
			fail("unknown argument: " + arg)
		}
	}

	setLanguage(langFlag)

	ui.Version = version
	client := api.NewClient()
	model := ui.NewModel(client)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal error: %v\n", err)
		os.Exit(1)
	}
}

// setLanguage picks the interface language: the --lang flag (saved for next
// time), then PROGRESS_LANG, then the saved choice, then English.
func setLanguage(flag string) {
	settings := config.LoadSettings()
	if flag != "" {
		lang, ok := i18n.Parse(flag)
		if !ok {
			fail("unknown language: " + flag + " (use en or fr)")
		}
		i18n.Set(lang)
		settings.Lang = string(lang)
		_ = config.SaveSettings(settings)
		return
	}
	for _, s := range []string{os.Getenv("PROGRESS_LANG"), settings.Lang} {
		if lang, ok := i18n.Parse(s); ok {
			i18n.Set(lang)
			return
		}
	}
}

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "%s\n\n%s", msg, usage)
	os.Exit(2)
}
