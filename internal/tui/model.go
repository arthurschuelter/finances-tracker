package tui

import (
	"flag"
	"log"
	"strings"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	appName = "Plutus"
)

type Model struct {
	url      string
	assets   []Asset
	symbols  []cache.Symbol
	err      error
	loading  bool
	screen   screen
	mainMenu list.Model
	table    table.Model
	help     help.Model
	width    int
	height   int
}

type Asset struct {
	Symbol      string     `json:"symbol"`
	Label       string     `json:"label"`
	Quantity    int        `json:"quantity"`
	TotalCost   float64    `json:"totalCost"`
	AverageCost float64    `json:"averageCost"`
	Class       AssetClass `json:"class"`
}

func (a Asset) Name() string {
	if strings.TrimSpace(a.Symbol) == "" {
		return a.Label
	}
	return strings.ToUpper(strings.TrimSpace(a.Symbol))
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

func (o menuOption) FilterValue() string { return o.label }
func (o menuOption) Title() string       { return o.label }
func (o menuOption) Description() string { return "" }

func New(url string) Model {
	assetsPath := flag.String("assets", "assets.json", "path to the portfolio assets file")
	flag.Parse()

	assets, err := loadAssets(*assetsPath)
	if err != nil {
		log.Fatal(err)
	}

	m := Model{
		url:     url,
		assets:  assets,
		loading: true,
		screen:  screenMainMenu,
		help:    newHelp(),
		width:   80,
		height:  24,
	}
	m.mainMenu = buildMainMenu(m.width, max(1, m.height-5))
	m.table = buildStocksTable(m)
	m.layout()
	return m
}

func newHelp() help.Model {
	h := help.New()
	h.Styles.ShortKey = footerStyle
	h.Styles.ShortDesc = footerStyle
	h.Styles.ShortSeparator = footerStyle
	return h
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
			m.table.SetRows(m.stockTableRows())
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
	case tea.KeyMsg:
		if m.screen == screenMainMenu {
			return m.updateMainMenu(msg)
		}
		return m.updateStocks(msg)
	}
	return m, nil
}

func (m *Model) layout() {
	if m.width <= 0 {
		m.width = 80
	}
	if m.height <= 0 {
		m.height = 24
	}
	m.help.Width = m.width
	m.mainMenu.SetSize(m.width, max(1, m.height-5))
	m.table.SetWidth(tableWidth)
	m.table.SetHeight(max(2, m.height-7))
}
