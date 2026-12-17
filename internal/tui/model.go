package tui

import (
	"flag"
	"log"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	appName = "Plutus"
)

type Model struct {
	url        string
	assets     []Asset
	symbols    []cache.Symbol
	err        error
	loading    bool
	screen     screen
	menuCursor int
	cursor     int
	height     int
}

type Asset struct {
	Symbol      string     `json:"symbol"`
	Label       string     `json:"label"`
	Quantity    int        `json:"quantity"`
	TotalCost   float64    `json:"totalCost"`
	AverageCost float64    `json:"averageCost"`
	Class       AssetClass `json:"class"`
}

type Symbol struct {
	Name  string  `json:"Name"`
	Price float64 `json:"Price"`
}

type symbolsResponse struct {
	Symbols []cache.Symbol `json:"symbols"`
}

type symbolsMsg struct {
	symbols []cache.Symbol
	err     error
}

type menuOption struct {
	label    string
	activate func(Model) (Model, tea.Cmd)
}

func New(url string) Model {
	assetsPath := flag.String("assets", "assets.json", "path to the portfolio assets file")
	flag.Parse()

	assets, err := loadAssets(*assetsPath)
	if err != nil {
		log.Fatal(err)
	}

	return Model{
		url:     url,
		assets:  assets,
		loading: true,
		screen:  screenMainMenu,
	}
}

func (m Model) Init() tea.Cmd {
	return fetchSymbols(m.url)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		if m.screen == screenMainMenu {
			return m.updateMainMenu(msg)
		}
		return m.updateStocks(msg)
	}
	return m, nil
}

func (m Model) visibleRows(total int) int {
	// Reserve space for the title, table header, separator, total row, and footer.
	visible := m.height - 6
	if visible < 1 {
		return total
	}
	return visible
}
