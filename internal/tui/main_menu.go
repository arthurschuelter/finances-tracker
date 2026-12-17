package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	mainMenuSubtitle = "Portfolio navigator"
)

func opens(target screen) func(Model) (Model, tea.Cmd) {
	return func(m Model) (Model, tea.Cmd) { return m.navigateTo(target) }
}

var mainMenuOptions = []menuOption{
	{stocksName, opens(screenStocks)},
	{"Quit", func(m Model) (Model, tea.Cmd) { return m, tea.Quit }},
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

func buildMainMenu(width, height int) list.Model {
	items := make([]list.Item, 0, len(mainMenuOptions))
	for _, option := range mainMenuOptions {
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

func headerMainMenu() string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(mainMenuSubtitle))
	h.WriteString("\n\n")
	return h.String()
}

func (m Model) viewMainMenu() string {
	var b strings.Builder

	b.WriteString(headerMainMenu())
	b.WriteString(m.mainMenu.View())
	b.WriteString("\n")
	b.WriteString(m.help.View(menuKeys))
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
