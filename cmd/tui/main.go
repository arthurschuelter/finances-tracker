// Package main provides a Bubble Tea interface for viewing symbols from the API.
package main

import (
	"flag"
	"log"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	apiURL := flag.String("api", "http://localhost:8080/symbols", "URL of the symbols endpoint")
	assetsPath := flag.String("assets", "assets.json", "path to the portfolio assets file")
	lang := flag.String("lang", "", "interface language (en, pt-BR); defaults to the system locale")
	flag.Parse()

	tr := i18n.New(i18n.Resolve(*lang))
	m := tui.New(*apiURL, *assetsPath, tr)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
