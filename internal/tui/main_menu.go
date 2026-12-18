package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func opens(target screen) func(Model) (Model, tea.Cmd) {
	return func(m Model) (Model, tea.Cmd) { return m.navigateTo(target) }
}

func mainMenuOptions(tr *i18n.Translator) []menuOption {
	return []menuOption{
		{tr.T(i18n.StocksName), opens(screenStocks)},
		{tr.T(i18n.AllocationName), opens(screenAllocation)},
		{tr.T(i18n.MainMenuQuit), func(m Model) (Model, tea.Cmd) { return m, tea.Quit }},
	}
}

type menuDelegate struct{}

func (menuDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	option, ok := item.(menuOption)
	if !ok {
		return
	}
	if index == m.Index() {
		_, _ = fmt.Fprint(w, menuSelectedStyle.Render("> "+option.label))
		return
	}
	_, _ = fmt.Fprint(w, menuItemStyle.Render(option.label))
}

func (menuDelegate) Height() int                             { return 1 }
func (menuDelegate) Spacing() int                            { return 0 }
func (menuDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func buildMainMenu(tr *i18n.Translator, width, height int) list.Model {
	options := mainMenuOptions(tr)
	items := make([]list.Item, 0, len(options))
	for _, option := range options {
		items = append(items, option)
	}

	menu := list.New(items, menuDelegate{}, width, height)
	menu.SetShowTitle(false)
	menu.SetShowFilter(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.DisableQuitKeybindings()
	return menu
}

func headerMainMenu(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.MainMenuSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}

func (m Model) viewMainMenu() string {
	var b strings.Builder

	b.WriteString(headerMainMenu(m.tr))
	b.WriteString(m.mainMenu.View())
	b.WriteString("\n")
	b.WriteString(m.help.View(m.menuKeys))
	b.WriteString("\n")

	return b.String()
}

func (m Model) updateMainMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "enter", " ":
		if item, ok := m.mainMenu.SelectedItem().(menuOption); ok {
			return item.activate(m)
		}
	}

	var cmd tea.Cmd
	m.mainMenu, cmd = m.mainMenu.Update(msg)
	return m, cmd
}
