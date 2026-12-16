// Package main provides a Bubble Tea interface for viewing symbols from the API.
package main

import (
	"flag"
	"log"

	"github.com/arthurschuelter/plutus/internal/tui"
	_ "github.com/arthurschuelter/plutus/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	apiURL := flag.String("api", "http://localhost:8080/symbols", "URL of the symbols endpoint")

	m := tui.New(*apiURL)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
