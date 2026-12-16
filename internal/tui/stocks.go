package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	prefixColumns  = "%-8s %6s %12s %12s "
	variationWidth = 26
	tableWidth     = 68
)

func headerStocks() string {
	var h strings.Builder
	h.WriteString(titleStyle.Render("Plutus"))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render("Listing all stocks"))
	h.WriteString("\n\n")
	return h.String()
}

func footerStocks() string {
	var f strings.Builder
	f.WriteString(footerStyle.Render("esc back • ↑/↓ or j/k move • g/G top/bottom • r reload • q quit"))
	f.WriteString("\n")
	return f.String()
}

func (m Model) viewStocks() string {
	var b strings.Builder
	b.WriteString(headerStocks())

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

	b.WriteString(footerStocks())
	return b.String()
}

func (m Model) updateStocks(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m.navigateTo(screenMainMenu)
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.symbols)-1 {
			m.cursor++
		}
	case "r":
		m.loading = true
		m.err = nil
		return m, fetchSymbols(m.url)
	}
	m.cursor = clamp(m.cursor, 0, len(m.symbols)-1)
	return m, nil
}

func (m Model) renderRow(symbol cache.Symbol, selected bool) string {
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

func (m Model) renderTotalRow() string {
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
