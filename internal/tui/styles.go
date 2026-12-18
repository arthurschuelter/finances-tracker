package tui

import "github.com/charmbracelet/lipgloss"

const (
	plutusColorName = "205"
	plutusColor     = lipgloss.Color(plutusColorName)
)

var (
	titleStyle            = lipgloss.NewStyle().Bold(true).Foreground(plutusColor)
	subtitleStyle         = lipgloss.NewStyle().Faint(true)
	menuItemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	menuSelectedStyle     = lipgloss.NewStyle().PaddingLeft(2).Bold(true).Foreground(plutusColor)
	headerStyle           = lipgloss.NewStyle().Bold(true).Foreground(plutusColor)
	footerStyle           = lipgloss.NewStyle().Faint(true)
	separatorStyle        = lipgloss.NewStyle().Faint(true)
	totalStyle            = lipgloss.NewStyle().Bold(true)
	errorStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	positiveStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	negativeStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	selectedStyle         = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)
	selectedPositiveStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("42"))
	selectedNegativeStyle = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true).Foreground(lipgloss.Color("196"))
)
