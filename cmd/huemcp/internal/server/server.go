// Package server is huemcp's MCP server: the tools, resources and prompts
// it offers, on top of huesdk.
package server

import (
	"errors"
	"fmt"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Options configure which tools the server offers.
type Options struct {
	// Version is reported to clients as the server version.
	Version string
	// AllowDelete registers delete_resource. Off by default, so a model
	// misreading a request can't delete a room or a scene.
	AllowDelete bool
	// ReadOnly registers only tools that don't change anything.
	ReadOnly bool
}

// Server holds the bridge connection and the rate limiters shared by all
// tools.
type Server struct {
	client  *huesdk.Client
	connErr error
	opts    Options

	lightLimit *limiter
	groupLimit *limiter
}

// New builds the MCP server. If client is nil, the server still starts and
// lists its tools, but every tool call returns connErr, so the MCP client
// shows a clear "run huemcp login" message rather than a dead server.
func New(client *huesdk.Client, connErr error, opts Options) *mcp.Server {
	s := &Server{
		client:     client,
		connErr:    connErr,
		opts:       opts,
		lightLimit: newLimiter(10),
		groupLimit: newLimiter(1),
	}
	srv := mcp.NewServer(&mcp.Implementation{
		Name:       "huemcp",
		Title:      "Philips Hue",
		Version:    opts.Version,
		WebsiteURL: "https://karoloslykos.github.io/huesdk/huemcp/",
	}, &mcp.ServerOptions{
		Instructions: instructions(opts),
	})
	s.addReadTools(srv)
	if !opts.ReadOnly {
		s.addWriteTools(srv)
	}
	s.addResources(srv)
	s.addPrompts(srv)
	return srv
}

func instructions(opts Options) string {
	var b strings.Builder
	b.WriteString(`This server controls a Philips Hue bridge: lights, rooms, zones, scenes, smart scenes, automations and sensors.

Start with get_home to see the rooms, zones and lights and their current state. Tools take names ("kitchen", "desk lamp") as well as IDs; if a name matches more than one thing, the error lists the options, so ask the user or use an ID.

Prefer the everyday tools (set_lights, recall_scene, save_scene, get_sensors, set_automation). Use get_resource and update_resource only for things they don't cover.`)
	if opts.ReadOnly {
		b.WriteString("\n\nThis server is read-only: it can show the bridge's state but not change it.")
	}
	if !opts.AllowDelete && !opts.ReadOnly {
		b.WriteString("\n\nDeleting is turned off. If the user wants to delete something, tell them to use the Hue app, or to restart huemcp with --allow-delete.")
	}
	b.WriteString("\n\nHomeKit and Matter resets, Matter fabric removal, Zigbee channel changes and Zigbee device search are never available here.")
	return b.String()
}

// bridge returns the client, or the reason there isn't one.
func (s *Server) bridge() (*huesdk.Client, error) {
	if s.client == nil {
		msg := "huemcp has no Hue bridge connection. Ask the user to run \"huemcp login\" in a terminal (or log in with huectl or huetui, which huemcp reuses), then restart the MCP server."
		if s.connErr != nil && !errors.Is(s.connErr, ErrNoConnection) {
			msg += " (" + s.connErr.Error() + ")"
		}
		return nil, errors.New(msg)
	}
	return s.client, nil
}

// ErrNoConnection is what to pass to New when no connection was found at
// all, as opposed to a config file that couldn't be read.
var ErrNoConnection = errors.New("no connection")

// sent splits the bridge's "has communication issues, command may not
// have effect" reply from real failures. The bridge sends it when it
// accepted a command but a light didn't confirm it (the Hue app calls the
// light unreachable). The command was still sent, so it's a warning.
func sent(err error) (warning string, failure error) {
	var apiErr *huesdk.APIError
	if errors.As(err, &apiErr) && strings.Contains(apiErr.Description, "has communication issues") {
		return "the bridge sent the command, but at least one light didn't confirm it; it may be unreachable (switched off at the wall, or out of range)", nil
	}
	return "", err
}

// text is a tool result with a human-readable summary; the SDK adds the
// structured output alongside it.
func text(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

func ptr[T any](v T) *T { return &v }
