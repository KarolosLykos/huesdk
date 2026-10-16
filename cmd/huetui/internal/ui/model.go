// Package ui implements huetui's Bubble Tea application: a small
// terminal UI that logs into a Hue bridge (reusing a saved connection
// when one exists) and then shows a tabbed dashboard (Rooms, Zones,
// Lights, Scenes) for browsing and controlling it.
package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

// state is which screen the Model is currently showing before the
// dashboard takes over; see stack for what's shown once stateApp starts.
type state int

const (
	stateLoadingConfig state = iota
	stateDiscovering
	stateManualAddr
	stateAwaitingLink
	stateFetchingSnapshot
	stateApp
	stateFatal
)

// defaultWidth and defaultHeight size the very first frame, before a
// real tea.WindowSizeMsg arrives, so the login screens never flash
// unstyled before the terminal reports its size.
const (
	defaultWidth  = 72
	defaultHeight = 24
)

// Model is the application's single Bubble Tea model. Only one state's
// fields are meaningful at a time; the rest sit idle between screens.
type Model struct {
	state state
	err   error

	spinner spinner.Model

	// Connection, built up across the login flow and then handed to the
	// dashboard.
	addr      string
	appKey    string
	client    *huesdk.Client
	fromSaved bool

	// stateManualAddr
	addrInput textinput.Model

	// stateApp: the navigation stack. stack[0] is always the tabsPage;
	// anything pushed on top is a detail view, a nested member list, or
	// the room-create flow. See nav.go for how pages push/pop themselves.
	stack []page

	width  int
	height int
}

// New builds the initial Model. It always starts by trying to load a
// saved connection (see internal/config); Init kicks that off.
func New() Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Bold(true).Foreground(hueAmber)

	ti := textinput.New()
	ti.Placeholder = "192.168.1.10"
	ti.Prompt = "bridge address> "
	ti.CharLimit = 64
	ti.PromptStyle = lipgloss.NewStyle().Foreground(hueAmber)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(huePink)

	return Model{
		state:     stateLoadingConfig,
		spinner:   sp,
		addrInput: ti,
		width:     defaultWidth,
		height:    defaultHeight,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, loadConfigCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// ctrl+c always quits immediately, regardless of state or whether a
	// text field is focused -- the one truly global keybinding.
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		for _, p := range m.stack {
			_, _ = p.Update(msg) // pages resize themselves on this message
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case configLoadedMsg:
		m.addr, m.appKey, m.fromSaved = msg.addr, msg.appKey, true
		m.client = huesdk.New(m.addr, huesdk.WithApplicationKey(m.appKey))
		m.state = stateFetchingSnapshot
		return m, fetchSnapshotCmd(m.client)

	case configMissingMsg:
		m.state = stateDiscovering
		return m, discoverCmd()

	case bridgeFoundMsg:
		m.addr = msg.addr
		m.state = stateAwaitingLink
		return m, registerCmd(m.addr)

	case bridgeNotFoundMsg:
		m.state = stateManualAddr
		m.addrInput.Focus()
		return m, textinput.Blink

	case registeredMsg:
		m.appKey = msg.appKey
		m.client = huesdk.New(m.addr, huesdk.WithApplicationKey(m.appKey))
		saveConfig(m.addr, m.appKey)
		m.state = stateFetchingSnapshot
		return m, fetchSnapshotCmd(m.client)

	case registerFailedMsg:
		m.err = msg.err
		m.state = stateFatal
		return m, nil

	case snapshotLoadedMsg:
		if m.state == stateFetchingSnapshot {
			m.stack = []page{newTabsPage(m.client, msg.snap, m.width, m.height)}
			m.state = stateApp
			return m, nil
		}
		// A refresh triggered from within the dashboard: let the top
		// page (always the tabsPage, since only it binds "r") handle it.

	case snapshotErrMsg:
		if m.state == stateFetchingSnapshot {
			m.err = msg.err
			m.state = stateFatal
			return m, nil
		}

	// pushMsg/popMsg are delivered back through this same Update, one
	// normal message-loop turn after a page's Update returns push(...)
	// or pop as its command -- exactly how tea.Quit's own message makes
	// it back to the runtime. Model intercepts them here rather than
	// calling a page's returned command itself, which would execute
	// (and, if also returned to the runtime, re-execute) any real work
	// -- a network request, a timer -- that command does.
	case pushMsg:
		m.stack = append(m.stack, msg.page)
		return m, nil

	case popMsg:
		if len(m.stack) > 1 {
			m.stack = m.stack[:len(m.stack)-1]
		}
		return m, nil

	case tea.KeyMsg:
		if m.state != stateApp {
			return m.handleLoginKey(msg)
		}
	}

	if m.state == stateApp && len(m.stack) > 0 {
		return m.updateTop(msg)
	}
	return m, nil
}

// updateTop forwards msg to the top of the navigation stack and passes
// its command straight back to the Bubble Tea runtime, unexecuted --
// see the pushMsg/popMsg case above for why.
func (m Model) updateTop(msg tea.Msg) (tea.Model, tea.Cmd) {
	top := m.stack[len(m.stack)-1]
	newTop, cmd := top.Update(msg)
	m.stack[len(m.stack)-1] = newTop
	return m, cmd
}

func (m Model) handleLoginKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.state == stateManualAddr {
		switch msg.String() {
		case "esc":
			return m, tea.Quit
		case "enter":
			addr := m.addrInput.Value()
			if addr == "" {
				return m, nil
			}
			m.state = stateAwaitingLink
			return m, registerCmd(addr)
		}
		var cmd tea.Cmd
		m.addrInput, cmd = m.addrInput.Update(msg)
		return m, cmd
	}

	if msg.String() == "q" {
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) View() string {
	switch m.state {
	case stateLoadingConfig:
		return frame(m.width, "", "  "+m.spinner.View()+" checking for a saved connection...")
	case stateDiscovering:
		return frame(m.width, "", "  "+m.spinner.View()+" looking for a Hue bridge (mDNS, then cloud discovery)...")
	case stateManualAddr:
		return frame(m.width, "", "no bridge found automatically.\n\n  "+m.addrInput.View()+"\n\n"+
			helpStyle.Render("enter to connect · esc to quit"))
	case stateAwaitingLink:
		return frame(m.width, m.addr, "  "+m.spinner.View()+" press the link button on your Hue Bridge now...")
	case stateFetchingSnapshot:
		return frame(m.width, m.addr, "  "+m.spinner.View()+" loading rooms, zones, lights, and scenes...")
	case stateApp:
		if len(m.stack) == 0 {
			return ""
		}
		top := m.stack[len(m.stack)-1]
		subtitle := m.addr
		if title := top.Title(); title != "" {
			subtitle = m.addr + "  ·  " + title
		}
		return frame(m.width, subtitle, top.View())
	case stateFatal:
		return frame(m.width, "", errorStyle.Render("error: "+m.err.Error())+"\n\n"+helpStyle.Render("q to quit"))
	}
	return ""
}

// Run starts the Bubble Tea program and blocks until it exits.
func Run() error {
	p := tea.NewProgram(New())
	_, err := p.Run()
	return err
}
