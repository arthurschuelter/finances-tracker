package tui

func (m Model) View() string {
	if m.screen == screenMainMenu {
		return m.viewMainMenu()
	}
	return m.viewStocks()
}
