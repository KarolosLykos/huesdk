package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/karoloslykos/huesdk"
	"github.com/karoloslykos/huesdk/cmd/huectl/internal/config"
)

// connection is a resolved bridge address, application key, and
// (optionally) client key, ready to build a huesdk.Client from.
type connection struct {
	Addr      string
	AppKey    string
	ClientKey string
}

// resolveConnection resolves the bridge connection every command but
// "login" needs, in precedence order: the --addr/--key flag values
// (highest), then the HUE_BRIDGE_ADDR/HUE_APP_KEY environment
// variables, then the config file "huectl login" saves (lowest). The
// config file is only consulted for whichever of addr/key the flags and
// environment didn't already supply, so e.g. --addr alone can target a
// one-off bridge while still reusing the saved application key.
func resolveConnection(flagAddr, flagKey string) (*connection, error) {
	conn := &connection{Addr: flagAddr, AppKey: flagKey}
	if conn.Addr == "" {
		conn.Addr = os.Getenv("HUE_BRIDGE_ADDR")
	}
	if conn.AppKey == "" {
		conn.AppKey = os.Getenv("HUE_APP_KEY")
	}

	if conn.Addr == "" || conn.AppKey == "" {
		cfg, err := config.Load()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf(`not connected to a bridge: run "huectl login" first, or set --addr/--key or HUE_BRIDGE_ADDR/HUE_APP_KEY`)
			}
			return nil, fmt.Errorf("load saved connection: %w", err)
		}
		if conn.Addr == "" {
			conn.Addr = cfg.Addr
		}
		if conn.AppKey == "" {
			conn.AppKey = cfg.AppKey
		}
		conn.ClientKey = cfg.ClientKey
	}

	return conn, nil
}

// Client builds a huesdk.Client for this connection. With --verbose
// set, every request it makes is dumped to stderr; see verbose.go.
func (c *connection) Client() *huesdk.Client {
	if flagVerbose {
		return huesdk.New(c.Addr, huesdk.WithApplicationKey(c.AppKey), huesdk.WithHTTPClient(verboseHTTPClient()))
	}
	return huesdk.New(c.Addr, huesdk.WithApplicationKey(c.AppKey))
}
