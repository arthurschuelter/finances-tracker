package main

import (
	"flag"

	"github.com/arthurschuelter/plutus/internal/i18n"
)

type config struct {
	apiURL string
	locale i18n.Locale
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	apiURL := fs.String("api", "http://localhost:8080", "base URL of the API")
	lang := fs.String("lang", "", "interface language (en, pt-BR); defaults to the system locale")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	return config{
		apiURL: *apiURL,
		locale: i18n.Resolve(*lang),
	}, nil
}
