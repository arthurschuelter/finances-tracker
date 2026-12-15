// Package main provides a Bubble Tea interface for viewing symbols from the API.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/api/cache"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Asset struct {
	Symbol    string  `json:"symbol"`
	Quantity  int     `json:"quantity"`
	TotalCost float64 `json:"totalCost"`
}

type symbolsResponse struct {
	Symbols []cache.Symbol `json:"symbols"`
}

type symbolsMsg struct {
	symbols []cache.Symbol
	err     error
}

type screen int

const (
	screenMenu screen = iota
	screenStocks
)

var menuItems = []string{"Stocks", "Quit"}

type model struct {
	url        string
	assets     map[string]Asset
	symbols    []cache.Symbol
	err        error
	loading    bool
	screen     screen
	menuCursor int
	cursor     int
	height     int
}

var (
	titleStyle            = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	menuItemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	menuSelectedStyle     = lipgloss.NewStyle().PaddingLeft(2).Bold(true).Foreground(lipgloss.Color("205"))
	subtitleStyle         = lipgloss.NewStyle().Faint(true)
	headerStyle           = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	selectedStyle         = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)
	selectedPositiveStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("42"))
	selectedNegativeStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("196"))
	footerStyle           = lipgloss.NewStyle().Faint(true)
	separatorStyle        = lipgloss.NewStyle().Faint(true)
	totalStyle            = lipgloss.NewStyle().Bold(true)
	errorStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	positiveStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	negativeStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

const (
	prefixColumns  = "%-8s %6s %12s %12s "
	variationWidth = 26
	tableWidth     = 68
)

func main() {
	apiURL := flag.String("api", "http://localhost:8080/symbols", "URL of the symbols endpoint")
	assetsPath := flag.String("assets", "assets.json", "path to the portfolio assets file")
	flag.Parse()

	assets, err := loadAssets(*assetsPath)
	if err != nil {
		log.Fatal(err)
	}

	m := model{url: *apiURL, assets: assets, loading: true}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		log.Fatal(err)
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

func (m model) Init() tea.Cmd {
	return fetchSymbols(m.url)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case symbolsMsg:
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.symbols = msg.symbols
			m.cursor = clamp(m.cursor, 0, len(m.symbols)-1)
		}
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		if m.screen == screenMenu {
			return m.updateMenu(msg)
		}
		return m.updateStocks(msg)
	}
	return m, nil
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.menuCursor = clamp(m.menuCursor-1, 0, len(menuItems)-1)
	case "down", "j":
		m.menuCursor = clamp(m.menuCursor+1, 0, len(menuItems)-1)
	case "enter", " ":
		if m.menuCursor == 0 {
			m.screen = screenStocks
		} else {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) updateStocks(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = screenMenu
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.symbols)-1 {
			m.cursor++
		}
	case "pgup":
		m.cursor -= m.visibleRows()
	case "pgdown":
		m.cursor += m.visibleRows()
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = max(0, len(m.symbols)-1)
	case "r":
		m.loading = true
		m.err = nil
		return m, fetchSymbols(m.url)
	}
	m.cursor = clamp(m.cursor, 0, len(m.symbols)-1)
	return m, nil
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (m model) visibleRows() int {
	// Reserve space for the title, table header, separator, total row, and footer.
	visible := m.height - 6
	if visible < 1 {
		return len(m.symbols)
	}
	return visible
}

func (m model) View() string {
	if m.screen == screenMenu {
		return m.viewMenu()
	}
	return m.viewStocks()
}

func (m model) viewMenu() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Plutus"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("Portfolio navigator"))
	b.WriteString("\n\n")
	for i, item := range menuItems {
		if i == m.menuCursor {
			b.WriteString(menuSelectedStyle.Render("> " + item))
		} else {
			b.WriteString(menuItemStyle.Render(item))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(footerStyle.Render("↑/↓ or j/k select • enter open • q quit"))
	b.WriteString("\n")
	return b.String()
}

func (m model) viewStocks() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Plutus"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("Listing all stocks"))
	b.WriteString("\n\n")

	if m.loading {
		b.WriteString("Loading symbols...\n")
	} else if m.err != nil {
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	} else if len(m.symbols) == 0 {
		b.WriteString("No symbols returned by the API.\n")
	} else {
		b.WriteString(headerStyle.Render(fmt.Sprintf("%s%*s", fmt.Sprintf(prefixColumns, "Symbol", "Qty", "Avg Price", "Price"), variationWidth, "Variation (R$ / %)")))
		b.WriteString("\n")

		visible := m.visibleRows()
		start := 0
		if m.cursor >= visible {
			start = m.cursor - visible + 1
		}
		end := min(len(m.symbols), start+visible)
		for i := start; i < end; i++ {
			b.WriteString(m.renderRow(m.symbols[i], i == m.cursor))
			b.WriteString("\n")
		}

		b.WriteString(separatorStyle.Render(strings.Repeat("─", tableWidth)))
		b.WriteString("\n")
		b.WriteString(m.renderTotalRow())
		b.WriteString("\n")
	}

	b.WriteString(footerStyle.Render("esc back • ↑/↓ or j/k move • g/G top/bottom • r reload • q quit"))
	b.WriteString("\n")
	return b.String()
}

// renderRow formats a symbol together with its variation against the cost
// basis, mirroring the calculation in the API's PrintSymbol.
func (m model) renderRow(symbol cache.Symbol, selected bool) string {
	asset, ok := m.assets[strings.ToUpper(symbol.Name)]
	if !ok || asset.Quantity == 0 {
		prefix := fmt.Sprintf(prefixColumns, symbol.Name, "-", "-", fmt.Sprintf("%.2f", symbol.Price))
		return m.styleLine(prefix, fmt.Sprintf("%*s", variationWidth, "-"), selected, true, false)
	}

	averageCost := asset.TotalCost / float64(asset.Quantity)
	variation := symbol.Price*float64(asset.Quantity) - asset.TotalCost
	pct := 0.0
	if averageCost != 0 {
		pct = 100 * symbol.Price / averageCost
	}
	prefix := fmt.Sprintf(prefixColumns, symbol.Name, fmt.Sprintf("%d", asset.Quantity), fmt.Sprintf("%.2f", averageCost), fmt.Sprintf("%.2f", symbol.Price))
	variationText := fmt.Sprintf("%*s", variationWidth, fmt.Sprintf("R$ %.2f (%.2f%%)", variation, pct))
	return m.styleLine(prefix, variationText, selected, variation >= 0, true)
}

func (m model) renderTotalRow() string {
	var (
		totalQuantity int
		totalCost     float64
		totalValue    float64
		matched       bool
	)
	for _, symbol := range m.symbols {
		asset, ok := m.assets[strings.ToUpper(symbol.Name)]
		if !ok || asset.Quantity == 0 {
			continue
		}
		matched = true
		totalQuantity += asset.Quantity
		totalCost += asset.TotalCost
		totalValue += symbol.Price * float64(asset.Quantity)
	}

	if !matched {
		prefix := totalStyle.Render(fmt.Sprintf(prefixColumns, "Total", "-", "-", "-"))
		return prefix + totalStyle.Render(fmt.Sprintf("%*s", variationWidth, "-"))
	}

	averageCost := totalCost / float64(totalQuantity)
	averagePrice := totalValue / float64(totalQuantity)
	variation := totalValue - totalCost
	pct := 0.0
	if totalCost != 0 {
		pct = 100 * totalValue / totalCost
	}

	prefix := totalStyle.Render(fmt.Sprintf(prefixColumns, "Total", fmt.Sprintf("%d", totalQuantity), fmt.Sprintf("%.2f", averageCost), fmt.Sprintf("%.2f", averagePrice)))
	variationText := fmt.Sprintf("%*s", variationWidth, fmt.Sprintf("R$ %.2f (%.2f%%)", variation, pct))
	style := positiveStyle
	if variation < 0 {
		style = negativeStyle
	}
	return prefix + totalStyle.Inherit(style).Render(variationText)
}

func (m model) styleLine(prefix, variation string, selected, positive, colored bool) string {
	if selected {
		prefix = selectedStyle.Render(prefix)
		switch {
		case !colored:
			return prefix + selectedStyle.Render(variation)
		case positive:
			return prefix + selectedPositiveStyle.Render(variation)
		default:
			return prefix + selectedNegativeStyle.Render(variation)
		}
	}
	if !colored {
		return prefix + variation
	}
	if positive {
		return prefix + positiveStyle.Render(variation)
	}
	return prefix + negativeStyle.Render(variation)
}
