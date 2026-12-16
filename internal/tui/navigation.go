package tui

import (
	_ "github.com/charmbracelet/bubbletea"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMainMenu screen = iota
	screenStocks
)

func (m Model) navigateTo(next screen) (Model, tea.Cmd) {
	m.screen = next
	if next == screenMainMenu {
		return m, nil
	}
	if next == screenStocks {
		return m, nil
	}
	return m, nil
}
