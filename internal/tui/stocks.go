package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	nameWidth      = 24
	prefixColumns  = "%-24s %-5s %6s %12s %12s "
	variationWidth = 26
	tableWidth     = 90
	stocksSubtitle = "Listing all stocks"
	stocksHelp     = "esc back • ↑/↓ or j/k move • r reload • q quit"
	stocksName     = "Stocks"
)

type stockRow struct {
	name     string
	asset    Asset
	hasAsset bool
	price    float64
	hasPrice bool
}

func (m Model) rows() []stockRow {
	quotes := make(map[string]cache.Symbol, len(m.symbols))
	for _, symbol := range m.symbols {
		quotes[strings.ToUpper(symbol.Name)] = symbol
	}

	cdbAsset := Asset{Class: ClassFix, Label: translateClass(ClassFix), Quantity: 1, TotalCost: 0, AverageCost: 0}
	// treasureAsset := Asset{Class: ClassTreasure, Label: translateClass(ClassTreasure), Quantity: 1, TotalCost: 0, AverageCost: 0}

	rows := make([]stockRow, 0, len(m.assets)+len(m.symbols))
	for _, asset := range m.assets {
		if asset.Class == ClassFix {
			cdbAsset.TotalCost += asset.TotalCost
			cdbAsset.AverageCost += asset.AverageCost * float64(asset.Quantity)
			continue
		}

		rows = append(rows, AssetToRow(asset, quotes))
	}

	rows = append(rows, AssetToRow(cdbAsset, quotes))
	return rows
}

func AssetToRow(asset Asset, quotes map[string]cache.Symbol) stockRow {
	stockRow := stockRow{
		name:     truncate(asset.Label, nameWidth),
		asset:    asset,
		hasAsset: true,
		price:    0,
		hasPrice: false,
	}

	symbol := strings.ToUpper(strings.TrimSpace(asset.Symbol))
	if symbol != "" {
		if quote, ok := quotes[symbol]; ok {
			stockRow.price = quote.Price
			stockRow.hasPrice = true
		}
	}
	if !stockRow.hasPrice && asset.AverageCost != 0 {
		stockRow.price = asset.AverageCost
		stockRow.hasPrice = true
	}

	return stockRow
}

func headerStocks() string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(stocksSubtitle))
	h.WriteString("\n\n")
	return h.String()
}

func footerStocks() string {
	var f strings.Builder
	f.WriteString(footerStyle.Render(stocksHelp))
	f.WriteString("\n")
	return f.String()
}

func (m Model) viewStocks() string {
	var b strings.Builder
	b.WriteString(headerStocks())

	rows := m.rows()
	if m.loading {
		b.WriteString("Loading symbols...\n")
	} else if m.err != nil {
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	} else if len(rows) == 0 {
		b.WriteString("No assets to display.\n")
	} else {
		b.WriteString(headerStyle.Render(fmt.Sprintf("%s%*s", fmt.Sprintf(prefixColumns, "Asset", "Class", "Qty", "Avg Price", "Price"), variationWidth, "Variation (R$ / %)")))
		b.WriteString("\n")

		visible := m.visibleRows(len(rows))
		start := 0
		if m.cursor >= visible {
			start = m.cursor - visible + 1
		}
		end := min(len(rows), start+visible)
		for i := start; i < end; i++ {
			b.WriteString(m.renderRow(rows[i], i == m.cursor))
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
	rowCount := len(m.rows())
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
		if m.cursor < rowCount-1 {
			m.cursor++
		}
	case "r":
		m.loading = true
		m.err = nil
		return m, fetchSymbols(m.url)
	}
	m.cursor = clamp(m.cursor, 0, rowCount-1)
	return m, nil
}

func (m Model) renderRow(row stockRow, selected bool) string {
	if !row.hasAsset || row.asset.Quantity == 0 {
		price := "-"
		if row.hasPrice {
			price = fmt.Sprintf("%.2f", row.price)
		}
		prefix := fmt.Sprintf(prefixColumns, row.name, "-", "-", "-", price)
		return m.styleLine(prefix, fmt.Sprintf("%*s", variationWidth, "-"), selected, true, false)
	}

	asset := row.asset
	averageCost := asset.TotalCost / float64(asset.Quantity)
	price := "-"
	variationText := fmt.Sprintf("%*s", variationWidth, "-")
	positive := true
	colored := false
	if row.hasPrice {
		price = fmt.Sprintf("%.2f", row.price)
		variation := row.price*float64(asset.Quantity) - asset.TotalCost
		pct := 0.0
		if averageCost != 0 {
			pct = 100 * row.price / averageCost
		}
		variationText = fmt.Sprintf("%*s", variationWidth, fmt.Sprintf("R$ %.2f (%.2f%%)", variation, pct))
		positive = variation >= 0
		colored = true
	}

	class := translateClass(asset.Class)
	prefix := fmt.Sprintf(prefixColumns, row.name, class, fmt.Sprintf("%d", asset.Quantity), fmt.Sprintf("%.2f", averageCost), price)
	return m.styleLine(prefix, variationText, selected, positive, colored)
}

func (m Model) renderTotalRow() string {
	var (
		totalCost  float64
		totalValue float64
		matched    bool
	)
	for _, row := range m.rows() {
		if !row.hasAsset || row.asset.Quantity == 0 {
			continue
		}
		matched = true
		totalCost += row.asset.TotalCost
		if row.hasPrice {
			totalValue += row.price * float64(row.asset.Quantity)
		} else {
			totalValue += row.asset.TotalCost
		}
	}

	if !matched {
		prefix := totalStyle.Render(fmt.Sprintf(prefixColumns, "Total", "-", "-", "-", "-"))
		return prefix + totalStyle.Render(fmt.Sprintf("%*s", variationWidth, "-"))
	}

	totalPrice := totalValue
	variation := totalValue - totalCost
	pct := 0.0
	if totalCost != 0 {
		pct = 100 * totalValue / totalCost
	}

	prefix := totalStyle.Render(fmt.Sprintf(prefixColumns, "Total", "-", "-", "-", fmt.Sprintf("%.2f", totalPrice)))
	variationText := fmt.Sprintf("%*s", variationWidth, fmt.Sprintf("R$ %.2f (%.2f%%)", variation, pct))
	style := positiveStyle
	if variation < 0 {
		style = negativeStyle
	}
	return prefix + totalStyle.Inherit(style).Render(variationText)
}
