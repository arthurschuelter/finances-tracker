package tui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// endpoint joins the API base URL with an endpoint path.
func endpoint(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}

// getJSON performs a GET request against url and decodes the JSON response.
func getJSON(url string, out any) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

func fetchAssets(baseURL string) tea.Cmd {
	return func() tea.Msg {
		var data assetsResponse
		if err := getJSON(endpoint(baseURL, "/assets"), &data); err != nil {
			return assetsMsg{err: fmt.Errorf("fetch assets: %w", err)}
		}
		return assetsMsg{assets: data.Assets}
	}
}

func fetchSymbols(baseURL string) tea.Cmd {
	return func() tea.Msg {
		var data symbolsResponse
		if err := getJSON(endpoint(baseURL, "/symbols"), &data); err != nil {
			return symbolsMsg{err: fmt.Errorf("fetch symbols: %w", err)}
		}
		return symbolsMsg{symbols: data.Symbols}
	}
}
