package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	nameWidth      = 24
	classWidth     = 5
	qtyWidth       = 6
	avgPriceWidth  = 12
	priceWidth     = 12
	variationWidth = 26
	tableWidth     = nameWidth + classWidth + qtyWidth + avgPriceWidth + priceWidth + variationWidth + 2*6
)

func stockColumns(tr *i18n.Translator) []table.Column {
	return []table.Column{
		{Title: tr.T(i18n.StocksColumnAsset), Width: nameWidth},
		{Title: tr.T(i18n.StocksColumnClass), Width: classWidth},
		{Title: tr.T(i18n.StocksColumnQty), Width: qtyWidth},
		{Title: tr.T(i18n.StocksColumnAvgPrice), Width: avgPriceWidth},
		{Title: tr.T(i18n.StocksColumnPrice), Width: priceWidth},
		{Title: tr.T(i18n.StocksColumnVariation), Width: variationWidth},
	}
}

var stockColumnWidths = []int{nameWidth, classWidth, qtyWidth, avgPriceWidth, priceWidth, variationWidth}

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

	cdbAsset := Asset{Class: ClassFix, Label: m.tr.T(i18n.StocksFixedIncome), Quantity: 1, TotalCost: 0, AverageCost: 0}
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
		name:     truncate(asset.Name(), nameWidth),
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

func buildStocksTable(m Model) table.Model {
	styles := table.DefaultStyles()
	styles.Header = headerStyle.Padding(0, 1)
	styles.Cell = lipgloss.NewStyle().Padding(0, 1)
	styles.Selected = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)

	return table.New(
		table.WithColumns(stockColumns(m.tr)),
		table.WithRows(m.stockTableRows()),
		table.WithFocused(true),
		table.WithWidth(tableWidth),
		table.WithHeight(10),
		table.WithStyles(styles),
	)
}

func (m Model) stockTableRows() []table.Row {
	rows := m.rows()
	result := make([]table.Row, 0, len(rows))
	for _, row := range rows {
		result = append(result, formatStockRow(row, m.tr))
	}
	return result
}

func formatStockRow(row stockRow, tr *i18n.Translator) table.Row {
	if !row.hasAsset || row.asset.Quantity == 0 {
		price := "-"
		if row.hasPrice {
			price = tr.FormatNumber(row.price)
		}
		return table.Row{row.name, "-", "-", "-", price, "-"}
	}

	asset := row.asset
	averageCost := asset.TotalCost / float64(asset.Quantity)
	price := "-"
	variationText := "-"
	if row.hasPrice {
		price = tr.FormatNumber(row.price)
		variation := row.price*float64(asset.Quantity) - asset.TotalCost
		pct := 0.0
		if averageCost != 0 {
			pct = 100 * row.price / averageCost
		}
		variationText = fmt.Sprintf("R$ %s (%s%%)", tr.FormatNumber(variation), tr.FormatNumber(pct))
	}

	class := translateClass(asset.Class)
	return table.Row{
		row.name,
		class,
		fmt.Sprintf("%d", asset.Quantity),
		tr.FormatNumber(averageCost),
		price,
		variationText,
	}
}

func headerStocks(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.StocksSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}

func (m Model) viewStocks() string {
	var b strings.Builder
	b.WriteString(headerStocks(m.tr))

	rows := m.rows()
	if m.loading {
		b.WriteString(m.tr.T(i18n.StocksLoading))
		b.WriteString("\n")
	} else if m.err != nil {
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	} else if len(rows) == 0 {
		b.WriteString(m.tr.T(i18n.StocksEmpty))
		b.WriteString("\n")
	} else {
		b.WriteString(m.renderTable(rows))
		b.WriteString("\n")
		b.WriteString(separatorStyle.Render(strings.Repeat("─", tableWidth)))
		b.WriteString("\n")
		b.WriteString(m.renderTotalRow())
		b.WriteString("\n")
	}

	b.WriteString(m.help.View(m.stocksKeys))
	b.WriteString("\n")
	return b.String()
}

func (m Model) renderTable(rows []stockRow) string {
	columns := stockColumns(m.tr)
	header := make([]string, len(columns))
	for i, col := range columns {
		inner := lipgloss.NewStyle().Width(col.Width).MaxWidth(col.Width).Inline(true).Render(col.Title)
		header[i] = headerStyle.Padding(0, 1).Render(inner)
	}

	cursor := m.table.Cursor()
	visible := m.table.Height()
	if visible < 1 {
		visible = len(rows)
	}
	start := 0
	if cursor >= visible {
		start = cursor - visible + 1
	}
	end := min(len(rows), start+visible)

	lines := make([]string, 0, 1+end-start)
	lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, header...))
	for i := start; i < end; i++ {
		lines = append(lines, m.renderTableRow(rows[i], i == cursor))
	}
	return lipgloss.NewStyle().Height(visible + 1).Render(strings.Join(lines, "\n"))
}

func (m Model) renderTableRow(row stockRow, selected bool) string {
	values := formatStockRow(row, m.tr)
	colored := row.hasAsset && row.asset.Quantity > 0 && row.hasPrice
	positive := true
	if colored && row.hasPrice {
		variation := row.price*float64(row.asset.Quantity) - row.asset.TotalCost
		positive = variation >= 0
	}

	cells := make([]string, len(values))
	for i, value := range values {
		inner := lipgloss.NewStyle().Width(stockColumnWidths[i]).MaxWidth(stockColumnWidths[i]).Inline(true).Render(value)
		style := lipgloss.NewStyle()
		isVariation := i == len(values)-1
		switch {
		case selected && isVariation && colored && positive:
			style = selectedPositiveStyle
		case selected && isVariation && colored:
			style = selectedNegativeStyle
		case selected:
			style = selectedStyle
		case isVariation && colored && positive:
			style = positiveStyle
		case isVariation && colored:
			style = negativeStyle
		}
		cells[i] = style.Padding(0, 1).Render(inner)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (m Model) updateStocks(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m.navigateTo(screenMainMenu)
	case "r":
		m.loading = true
		m.err = nil
		return m, fetchSymbols(m.url)
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) renderTotalRow() string {
	tr := m.tr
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

	values := []string{tr.T(i18n.StocksTotal), "-", "-", "-", "-", "-"}
	variationStyle := totalStyle
	if matched {
		totalPrice := totalValue
		variation := totalValue - totalCost
		pct := 0.0
		if totalCost != 0 {
			pct = 100 * totalValue / totalCost
		}
		values[4] = tr.FormatNumber(totalPrice)
		values[5] = fmt.Sprintf("R$ %s (%s%%)", tr.FormatNumber(variation), tr.FormatNumber(pct))
		variationStyle = totalStyle.Inherit(positiveStyle)
		if variation < 0 {
			variationStyle = totalStyle.Inherit(negativeStyle)
		}
	}

	cells := make([]string, len(values))
	for i, value := range values {
		inner := lipgloss.NewStyle().Width(stockColumnWidths[i]).MaxWidth(stockColumnWidths[i]).Inline(true).Render(value)
		style := totalStyle
		if i == len(values)-1 {
			style = variationStyle
		}
		cells[i] = style.Padding(0, 1).Render(inner)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}
