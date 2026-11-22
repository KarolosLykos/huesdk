package ui

import (
	"context"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
	"github.com/karoloslykos/huesdk/cmd/huetui/internal/config"
)

// -- messages --

type configLoadedMsg struct {
	addr, appKey string
	logHistory   int
}

type configMissingMsg struct{}

type bridgeFoundMsg struct{ addr string }

type bridgeNotFoundMsg struct{ err error }

type registeredMsg struct{ appKey string }

type registerFailedMsg struct{ err error }

// -- commands --

// loadConfigCmd tries to load a previously saved connection.
func loadConfigCmd() tea.Cmd {
	return func() tea.Msg {
		cfg, err := config.Load()
		if err != nil {
			return configMissingMsg{}
		}
		return configLoadedMsg{addr: cfg.Addr, appKey: cfg.AppKey, logHistory: cfg.LogHistoryOrDefault()}
	}
}

// discoverCmd tries mDNS discovery, then falls back to cloud discovery,
// mirroring huectl's login flow.
func discoverCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if bridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second); err == nil && len(bridges) > 0 {
			return bridgeFoundMsg{addr: bridges[0].IP}
		}

		bridges, err := huesdk.DiscoverCloud(ctx)
		if err != nil || len(bridges) == 0 {
			return bridgeNotFoundMsg{err: err}
		}
		return bridgeFoundMsg{addr: bridges[0].IP}
	}
}

// registerCmd walks the link-button registration flow against addr. It
// blocks (via huesdk.Register's internal polling) until the user presses
// the link button, the request fails for another reason, or it times
// out.
func registerCmd(addr string) tea.Cmd {
	return func() tea.Msg {
		result, err := huesdk.Register(context.Background(), addr, "huetui", deviceName())
		if err != nil {
			return registerFailedMsg{err: err}
		}
		return registeredMsg{appKey: result.Username}
	}
}

// saveConfig persists the connection for next launch, keeping any
// other settings already in the file (e.g. log_history) rather than
// overwriting them. Failure is non-fatal -- it just means the next
// launch re-runs discovery/login.
func saveConfig(addr, appKey string) {
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}
	cfg.Addr, cfg.AppKey = addr, appKey
	_ = config.Save(cfg)
}

// deviceName returns the local hostname, truncated to the Hue API's
// 19-character devicetype device-name limit, falling back to a fixed
// name if the hostname can't be read.
func deviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "tui"
	}
	if len(name) > 19 {
		name = name[:19]
	}
	return name
}
