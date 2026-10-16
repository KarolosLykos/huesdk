// Package ui implements huetui's Bubble Tea application: a small
// terminal UI that logs into a Hue bridge (reusing a saved connection
// when one exists) and then shows the bridge's lights and lets the user
// toggle them.
package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

	// stateDashboard
	lights   []huesdk.Light // in the same order as table rows
	table    lightsTable
	toggling map[string]bool // light ID -> toggle in flight
	message  string          // transient status line (e.g. a toggle error)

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
		table:     newLightsTable(),
		toggling:  map[string]bool{},
		width:     defaultWidth,
		height:    defaultHeight,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, loadConfigCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.table.Resize(m.width, m.height)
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
		m.table.SetLights(m.lights, m.toggling)
		m.table.Resize(m.width, m.height)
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
		} else {
			for i := range m.lights {
				if m.lights[i].ID == msg.id {
					m.lights[i].On.On = msg.on
				}
			}
		}
		m.table.SetLights(m.lights, m.toggling)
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
	case "r":
		m.message = ""
		m.state = stateFetchingLights
		return m, fetchLightsCmd(m.client)
	case "enter", " ":
		light, ok := m.table.SelectedLight(m.lights)
		if !ok || m.toggling[light.ID] {
			return m, nil
		}
		m.toggling[light.ID] = true
		m.message = ""
		m.table.SetLights(m.lights, m.toggling)
		return m, toggleLightCmd(m.client, light.ID, !light.On.On)
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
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
	case stateFetchingLights:
		return frame(m.width, m.addr, "  "+m.spinner.View()+" loading lights...")
	case stateDashboard:
		return m.viewDashboard()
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
