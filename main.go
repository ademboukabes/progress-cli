package main

import (
	"encoding/json"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"progress-cli/api"
	"progress-cli/ui"
)

func main() {
	// --debug-login <user> <pass>  : print raw JWT claims and exit
	if len(os.Args) == 4 && os.Args[1] == "--debug-login" {
		debugLogin(os.Args[2], os.Args[3])
		return
	}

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

// debugLogin performs login and dumps all JWT claims to stdout for diagnosis.
func debugLogin(username, password string) {
	client := api.NewClient()
	token, err := client.Login(username, password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur login: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Token JWT obtenu.")

	claims, err := api.ParseJWTClaims(token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur parsing JWT: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n=== Claims JWT brutes ===")
	for k, v := range claims {
		fmt.Printf("  %-25s = %s\n", k, string(v))
	}
	fmt.Println()

	// Pretty-print the full payload
	pretty, _ := json.MarshalIndent(claims, "", "  ")
	fmt.Println("=== Payload complet ===")
	fmt.Println(string(pretty))
}
