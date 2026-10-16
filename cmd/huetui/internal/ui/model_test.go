package ui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestModelFallsBackToDiscoveryOnStaleSavedConnection guards a real bug:
// a saved connection's bridge address can go stale (e.g. the bridge gets
// a new IP via DHCP), and before this fix a failed fetch against it sent
// the whole app straight to stateFatal -- a dead end requiring the user
// to go find and delete the config file by hand -- instead of falling
// back to the same discovery flow used when there's no saved config at
// all.
func TestModelFallsBackToDiscoveryOnStaleSavedConnection(t *testing.T) {
	m := New()

	model, _ := m.Update(configLoadedMsg{addr: "192.168.1.7", appKey: "stale-key"})
	m = model.(Model)
	if m.state != stateFetchingSnapshot || !m.fromSaved {
		t.Fatalf("expected stateFetchingSnapshot with fromSaved=true, got state=%v fromSaved=%v", m.state, m.fromSaved)
	}

	model, cmd := m.Update(snapshotErrMsg{err: errors.New("dial tcp: connection refused")})
	m = model.(Model)
	if m.state != stateDiscovering {
		t.Fatalf("expected a stale saved connection to fall back to stateDiscovering, got %v", m.state)
	}
	if m.fromSaved {
		t.Fatal("fromSaved should be cleared once the fallback has happened, so a second failure goes fatal")
	}
	if cmd == nil {
		t.Fatal("expected a non-nil discovery command")
	}
}

// TestModelGoesFatalWhenFreshConnectionFailsToFetch confirms the
// fallback above only fires once: a connection that was NOT loaded from
// a saved config (freshly registered, or already retried once) failing
// to fetch its snapshot is a real error, not a stale cache, and must
// still surface to the user rather than looping back into discovery
// forever.
func TestModelGoesFatalWhenFreshConnectionFailsToFetch(t *testing.T) {
	m := New()
	m.state = stateFetchingSnapshot
	m.fromSaved = false

	model, cmd := m.Update(snapshotErrMsg{err: errors.New("dial tcp: connection refused")})
	m = model.(Model)
	if m.state != stateFatal {
		t.Fatalf("expected stateFatal, got %v", m.state)
	}
	if cmd != nil {
		t.Fatal("expected no follow-up command once fatal")
	}
}

var _ tea.Model = Model{}
