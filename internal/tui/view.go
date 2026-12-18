package tui

func (m Model) View() string {
	switch m.screen {
	case screenMainMenu:
		return m.viewMainMenu()
	case screenAllocation:
		return m.viewAllocation()
	case screenAllocationDetail:
		return m.viewAllocationDetail()
	default:
		return m.viewStocks()
	}
}
