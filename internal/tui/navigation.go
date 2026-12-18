package tui

import (
	_ "github.com/charmbracelet/bubbletea"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMainMenu screen = iota
	screenStocks
	screenAllocation
	screenAllocationDetail
)

func (m Model) navigateTo(next screen) (Model, tea.Cmd) {
	m.screen = next
	if next == screenMainMenu {
		return m, nil
	}
	if next == screenStocks {
		return m, nil
	}
	if next == screenAllocation {
		return m, nil
	}
	if next == screenAllocationDetail {
		return m, nil
	}
	return m, nil
}
