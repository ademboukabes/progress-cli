package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ademboukabes/progress-cli/api"
	"github.com/ademboukabes/progress-cli/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `progress — check your PROGRES (WebEtu) grades from the terminal

Usage:
  progress            start the app
  progress --version  print the version
  progress --help     show this help

Your password is never stored. The session token is kept in
~/.config/progress-cli/session.json (readable by you only).
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Println("progress", version)
			return
		case "-h", "--help", "help":
			fmt.Print(usage)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown argument: %s\n\n%s", os.Args[1], usage)
			os.Exit(2)
		}
	}

	ui.Version = version
	client := api.NewClient()
	model := ui.NewModel(client)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur critique: %v\n", err)
		os.Exit(1)
	}
}
