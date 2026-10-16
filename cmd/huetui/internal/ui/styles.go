package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#f5a623")).
			Padding(0, 1)

	subtleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#e05561")).Bold(true)

	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	onDotStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#f5a623")).Bold(true)
	offDotStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	selectedRowStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#f5a623")).Bold(true)
	rowStyle         = lipgloss.NewStyle()

	barFilledStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#f5a623"))
	barEmptyStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
)
