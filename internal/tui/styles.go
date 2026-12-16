package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle            = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	menuItemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	menuSelectedStyle     = lipgloss.NewStyle().PaddingLeft(2).Bold(true).Foreground(lipgloss.Color("205"))
	subtitleStyle         = lipgloss.NewStyle().Faint(true)
	headerStyle           = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	selectedStyle         = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)
	selectedPositiveStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("42"))
	selectedNegativeStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("196"))
	footerStyle           = lipgloss.NewStyle().Faint(true)
	separatorStyle        = lipgloss.NewStyle().Faint(true)
	totalStyle            = lipgloss.NewStyle().Bold(true)
	errorStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	positiveStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	negativeStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

func (m Model) styleLine(prefix, variation string, selected, positive, colored bool) string {
	if selected {
		prefix = selectedStyle.Render(prefix)
		switch {
		case !colored:
			return prefix + selectedStyle.Render(variation)
		case positive:
			return prefix + selectedPositiveStyle.Render(variation)
		default:
			return prefix + selectedNegativeStyle.Render(variation)
		}
	}
	if !colored {
		return prefix + variation
	}
	if positive {
		return prefix + positiveStyle.Render(variation)
	}
	return prefix + negativeStyle.Render(variation)
}
