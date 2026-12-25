// Package ui implements huetui's Bubble Tea application: a small
// terminal UI that logs into a Hue bridge (reusing a saved connection
// when one exists) and then shows a tabbed dashboard (Rooms, Zones,
// Lights, Scenes) for browsing and controlling it.
package ui

import (
	"os"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
	addr       string
	appKey     string
	client     *huesdk.Client
	fromSaved  bool
	logHistory int // from the config file; see config.LogHistoryOrDefault

	// stateManualAddr
	addrInput textinput.Model

	// stateApp: the sidebar+main+log dashboard. See dashboard.go.
	dash *dashboard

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
	styleInput(&ti)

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
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.dash != nil {
			m.dash.Resize(m.width, m.height)
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case configLoadedMsg:
		m.addr, m.appKey, m.fromSaved = msg.addr, msg.appKey, true
		m.logHistory = msg.logHistory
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
			m.dash = newDashboard(m.client, m.addr, msg.snap, m.width, m.height)
			m.dash.log.capacity = m.logHistory
			m.state = stateApp
			return m, m.dash.Init()
		}
		// A refresh (manual or polled) while already in the dashboard:
		// let dash handle it below.

	case snapshotErrMsg:
		if m.state == stateFetchingSnapshot {
			if m.fromSaved {
				// The saved connection's bridge address is stale (e.g. the
				// bridge got a new IP from DHCP) -- fall back to
				// rediscovery exactly as if no config had been saved at
				// all, instead of dead-ending in stateFatal. Only do this
				// once: fromSaved is cleared so a fresh registration that
				// also fails to fetch (a real error, not a stale cache)
				// still surfaces below rather than looping forever.
				m.fromSaved = false
				m.state = stateDiscovering
				return m, discoverCmd()
			}
			m.err = msg.err
			m.state = stateFatal
			return m, nil
		}

	case tea.PasteMsg:
		if m.state == stateManualAddr {
			var cmd tea.Cmd
			m.addrInput, cmd = m.addrInput.Update(msg)
			return m, cmd
		}

	case tea.KeyPressMsg:
		if m.state != stateApp {
			return m.handleLoginKey(msg)
		}
	}

	if m.state == stateApp && m.dash != nil {
		return m, m.dash.Update(msg)
	}
	return m, nil
}

func (m Model) handleLoginKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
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

func (m Model) View() tea.View { return tea.NewView(m.render()) }

func (m Model) render() string {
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
		if m.dash == nil {
			return ""
		}
		return m.dash.View()
	case stateFatal:
		return frame(m.width, "", errorStyle.Render("error: "+m.err.Error())+"\n\n"+helpStyle.Render("q to quit"))
	}
	return ""
}

// Run starts the Bubble Tea program and blocks until it exits.
func Run() error {
	hasDarkBackground = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	p := tea.NewProgram(New())
	_, err := p.Run()
	return err
}
