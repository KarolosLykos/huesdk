package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// sidebarItem is one row in the sidebar: the Bridge entry, plus the
// resource categories category.go's tabKind also names, in the same
// order (toTabKind relies on that).
type sidebarItem int

const (
	sidebarBridge sidebarItem = iota
	sidebarRooms
	sidebarZones
	sidebarLights
	sidebarScenes
	sidebarDevices
	sidebarSensors
	sidebarAutomations
	sidebarEntertainment
	sidebarSecurity
	sidebarSystem
	sidebarCount
)

func (i sidebarItem) label() string {
	switch i {
	case sidebarBridge:
		return "Bridge"
	case sidebarRooms:
		return "Rooms"
	case sidebarZones:
		return "Zones"
	case sidebarLights:
		return "Lights"
	case sidebarScenes:
		return "Scenes"
	case sidebarDevices:
		return "Devices"
	case sidebarSensors:
		return "Sensors"
	case sidebarAutomations:
		return "Automations"
	case sidebarEntertainment:
		return "Entertainment"
	case sidebarSecurity:
		return "Security"
	case sidebarSystem:
		return "System"
	default:
		return ""
	}
}

// toTabKind maps a resource sidebarItem to category.go's tabKind. Only
// valid for the resource items -- never called for sidebarBridge,
// which has no table of its own (dashboard shows a bridge overview card
// in the main pane instead).
func (i sidebarItem) toTabKind() tabKind {
	return tabKind(i - sidebarRooms)
}

// sidebar is the dashboard's left pane: a flat list, not a tree (see the
// huetui Phase A plan for why). Moving its cursor live-updates what the
// main pane shows -- there's no separate "confirm" step.
type sidebar struct {
	cursor int
	width  int
}

func newSidebar() sidebar { return sidebar{} }

func (s *sidebar) Resize(width int) { s.width = width }

func (s *sidebar) handleKey(msg tea.KeyMsg) {
	switch msg.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < int(sidebarCount)-1 {
			s.cursor++
		}
	}
}

func (s *sidebar) Selected() sidebarItem { return sidebarItem(s.cursor) }

func (s *sidebar) View(focused bool) string {
	var b strings.Builder
	for i := sidebarItem(0); i < sidebarCount; i++ {
		prefix := "  "
		style := lipgloss.NewStyle()
		if int(i) == s.cursor {
			prefix = "▸ "
			style = style.Bold(true).Foreground(hueAmber)
			if focused {
				style = style.Foreground(huePink)
			}
		}
		b.WriteString(style.Render(prefix+i.icon()+" "+i.label()) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
