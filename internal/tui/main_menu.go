package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	mainMenuSubtitle = "Portfolio navigator"
	mainMenuHelp     = "↑/↓ or j/k select • enter open • q quit"
)

func opens(target screen) func(Model) (Model, tea.Cmd) {
	return func(m Model) (Model, tea.Cmd) { return m.navigateTo(target) }
}

var mainMenuOptions = []menuOption{
	{stocksName, opens(screenStocks)},
	{"Quit", func(m Model) (Model, tea.Cmd) { return m, tea.Quit }},
}

func headerMainMenu() string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(mainMenuSubtitle))
	h.WriteString("\n\n")
	return h.String()
}

func footerMainMenu() string {
	var f strings.Builder
	f.WriteString("\n")
	f.WriteString(footerStyle.Render(mainMenuHelp))
	f.WriteString("\n")
	return f.String()
}

func (m Model) viewMainMenu() string {
	var b strings.Builder

	b.WriteString(headerMainMenu())
	for i, item := range mainMenuOptions {
		if i == m.menuCursor {
			b.WriteString(menuSelectedStyle.Render("> " + item.label))
		} else {
			b.WriteString(menuItemStyle.Render(item.label))
		}
		b.WriteString("\n")
	}

	b.WriteString(footerMainMenu())
	return b.String()
}

func (m Model) updateMainMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.menuCursor = clamp(m.menuCursor-1, 0, len(mainMenuOptions)-1)
	case "down", "j":
		m.menuCursor = clamp(m.menuCursor+1, 0, len(mainMenuOptions)-1)
	case "enter", " ":
		return mainMenuOptions[m.menuCursor].activate(m)
	}
	return m, nil
}
