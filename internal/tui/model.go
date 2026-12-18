package tui

import (
	"log"
	"strings"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	appName       = "Plutus"
	defaultAssets = "assets.json"
)

// appContext holds the state shared by every screen. Screens read from it;
// only the root Model writes to it.
type appContext struct {
	url     string
	tr      *i18n.Translator
	assets  []Asset
	symbols []cache.Symbol
	loading bool
	err     error
	width   int
	height  int
}

// screenModel is a self-contained Bubble Tea sub-model for a single screen.
// Each screen owns its state, its key bindings (help.KeyMap) and its
// rendering; the root Model routes messages and composes the footer.
type screenModel interface {
	help.KeyMap
	Init() tea.Cmd
	Update(tea.Msg) (screenModel, tea.Cmd)
	View() string
}

// Model is the root Bubble Tea model. It owns the shared state and delegates
// input and rendering to the active screen sub-model.
type Model struct {
	ctx     *appContext
	help    help.Model
	screen  screenID
	screens map[screenID]screenModel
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

func New(url, assetsPath string, tr *i18n.Translator) Model {
	if tr == nil {
		tr = i18n.New(i18n.DetectLocale())
	}
	if strings.TrimSpace(assetsPath) == "" {
		assetsPath = defaultAssets
	}

	assets, err := loadAssets(assetsPath)
	if err != nil {
		log.Fatal(err)
	}

	ctx := &appContext{
		url:     url,
		tr:      tr,
		assets:  assets,
		loading: true,
		width:   80,
		height:  24,
	}

	m := Model{
		ctx:    ctx,
		help:   newHelp(),
		screen: screenMainMenu,
		screens: map[screenID]screenModel{
			screenMainMenu:         newMainMenuScreen(ctx),
			screenStocks:           newStocksScreen(ctx),
			screenAllocation:       newAllocationScreen(ctx),
			screenAllocationDetail: newAllocationDetailScreen(ctx),
		},
	}
	m.help.Width = ctx.width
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
	cmds := make([]tea.Cmd, 0, len(m.screens)+1)
	cmds = append(cmds, fetchSymbols(m.ctx.url))
	for _, id := range screenOrder {
		cmds = append(cmds, m.screens[id].Init())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.ctx.width = msg.Width
		m.ctx.height = msg.Height
		m.help.Width = msg.Width
		return m, m.broadcast(msg)
	case symbolsMsg:
		m.ctx.loading = false
		m.ctx.err = msg.err
		if msg.err == nil {
			m.ctx.symbols = msg.symbols
		}
		return m, m.broadcast(msg)
	case navigateMsg:
		m.navigate(msg)
		return m, nil
	}
	return m, m.updateCurrent(msg)
}

// navigate switches to the target screen, handing the optional selection to
// screens that accept one.
func (m *Model) navigate(msg navigateMsg) {
	if target, ok := m.screens[msg.to].(groupSetter); ok {
		target.setGroup(msg.group)
	}
	m.screen = msg.to
}

// broadcast forwards a message to every screen, for changes in shared state.
func (m Model) broadcast(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.screens))
	for _, id := range screenOrder {
		var cmd tea.Cmd
		m.screens[id], cmd = m.screens[id].Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}

// updateCurrent forwards a message to the active screen only.
func (m Model) updateCurrent(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.screens[m.screen], cmd = m.screens[m.screen].Update(msg)
	return cmd
}

func (m Model) View() string {
	current := m.screens[m.screen]
	return current.View() + m.help.View(current) + "\n"
}
