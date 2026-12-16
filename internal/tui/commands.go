package tui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func fetchSymbols(url string) tea.Cmd {
	return func() tea.Msg {
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			return symbolsMsg{err: fmt.Errorf("fetch symbols: %w", err)}
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return symbolsMsg{err: fmt.Errorf("fetch symbols: HTTP %s", resp.Status)}
		}
		var data symbolsResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return symbolsMsg{err: fmt.Errorf("decode symbols: %w", err)}
		}
		return symbolsMsg{symbols: data.Symbols}
	}
}

func loadAssets(path string) (map[string]Asset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var assets []Asset
	if err := json.Unmarshal(data, &assets); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	bySymbol := make(map[string]Asset, len(assets))
	for _, asset := range assets {
		bySymbol[strings.ToUpper(asset.Symbol)] = asset
	}
	return bySymbol, nil
}
