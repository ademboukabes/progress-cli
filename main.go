package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"progress-cli/api"
	"progress-cli/ui"
)

func main() {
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
