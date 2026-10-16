// Package ui implements huetui's Bubble Tea application: a small
// terminal UI that logs into a Hue bridge (reusing a saved connection
// when one exists) and then shows the bridge's lights and lets the user
// toggle them.
package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// state is which screen the Model is currently showing.
type state int

const (
	stateLoadingConfig state = iota
	stateDiscovering
	stateManualAddr
	stateAwaitingLink
	stateFetchingLights
	stateDashboard
	stateFatal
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

	// stateDashboard
	lights   []huesdk.Light
	cursor   int
	toggling map[string]bool // light ID -> toggle in flight
	message  string          // transient status line (e.g. "refreshed")

	width  int
	height int
}

// New builds the initial Model. It always starts by trying to load a
// saved connection (see internal/config); Init kicks that off.
func New() Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = onDotStyle

	ti := textinput.New()
	ti.Placeholder = "192.168.1.10"
	ti.Prompt = "bridge address> "
	ti.CharLimit = 64

	return Model{
		state:     stateLoadingConfig,
		spinner:   sp,
		addrInput: ti,
		toggling:  map[string]bool{},
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, loadConfigCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case configLoadedMsg:
		m.addr, m.appKey, m.fromSaved = msg.addr, msg.appKey, true
		m.client = huesdk.New(m.addr, huesdk.WithApplicationKey(m.appKey))
		m.state = stateFetchingLights
		return m, fetchLightsCmd(m.client)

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
		m.state = stateFetchingLights
		return m, fetchLightsCmd(m.client)

	case registerFailedMsg:
		m.err = msg.err
		m.state = stateFatal
		return m, nil

	case lightsLoadedMsg:
		m.lights = msg.lights
		if m.cursor >= len(m.lights) {
			m.cursor = 0
		}
		m.state = stateDashboard
		return m, nil

	case lightsErrMsg:
		m.err = msg.err
		m.state = stateFatal
		return m, nil

	case lightToggledMsg:
		delete(m.toggling, msg.id)
		if msg.err != nil {
			m.message = errorStyle.Render("toggle failed: " + msg.err.Error())
			return m, nil
		}
		for i := range m.lights {
			if m.lights[i].ID == msg.id {
				m.lights[i].On.On = msg.on
			}
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.state == stateManualAddr {
		switch msg.String() {
		case "ctrl+c", "esc":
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

	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	}

	if m.state != stateDashboard {
		return m, nil
	}

	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.lights)-1 {
			m.cursor++
		}
	case "r":
		m.message = ""
		m.state = stateFetchingLights
		return m, fetchLightsCmd(m.client)
	case "enter", " ":
		if len(m.lights) == 0 {
			return m, nil
		}
		light := m.lights[m.cursor]
		if m.toggling[light.ID] {
			return m, nil
		}
		m.toggling[light.ID] = true
		m.message = ""
		return m, toggleLightCmd(m.client, light.ID, !light.On.On)
	}
	return m, nil
}

func (m Model) View() string {
	switch m.state {
	case stateLoadingConfig:
		return "\n  " + m.spinner.View() + " checking for a saved connection...\n"
	case stateDiscovering:
		return "\n  " + m.spinner.View() + " looking for a Hue bridge (mDNS, then cloud discovery)...\n"
	case stateManualAddr:
		return "\n" + titleStyle.Render("huetui") + "\n\n" +
			"  no bridge found automatically.\n" +
			"  " + m.addrInput.View() + "\n\n" +
			helpStyle.Render("  enter to connect · esc to quit") + "\n"
	case stateAwaitingLink:
		return "\n  " + m.spinner.View() + " press the link button on your Hue Bridge now (" + m.addr + ")...\n"
	case stateFetchingLights:
		return "\n  " + m.spinner.View() + " loading lights...\n"
	case stateDashboard:
		return m.viewDashboard()
	case stateFatal:
		return "\n" + errorStyle.Render("  error: "+m.err.Error()) + "\n\n" + helpStyle.Render("  q to quit") + "\n"
	}
	return ""
}

// Run starts the Bubble Tea program and blocks until it exits.
func Run() error {
	p := tea.NewProgram(New())
	_, err := p.Run()
	return err
}
