// Command huemcp is an MCP (Model Context Protocol) server for a Philips
// Hue bridge, built on github.com/karoloslykos/huesdk. MCP clients such as
// Claude Desktop and Claude Code start it and talk to it over stdio.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/karoloslykos/huesdk"
	"github.com/karoloslykos/huesdk/cmd/huemcp/internal/config"
	"github.com/karoloslykos/huesdk/cmd/huemcp/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const usage = `huemcp is an MCP server for a Philips Hue bridge.

Usage:
  huemcp [flags]          serve MCP over stdio (what an MCP client runs)
  huemcp login [--addr]   pair with a bridge (press its link button)
  huemcp status           show which bridge connection huemcp would use
  huemcp --version        print the version

Flags for serving:
  --allow-delete   offer a delete_resource tool (off by default)
  --read-only      offer only tools that don't change anything

huemcp reuses an existing pairing: HUE_BRIDGE_ADDR and HUE_APP_KEY, then
its own config, then huectl's, then huetui's. Run "huemcp login" only if
none of those exist.

Docs: https://karoloslykos.github.io/huesdk/huemcp/
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "huemcp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "login":
			return login(args[1:])
		case "status":
			return status()
		case "version", "--version", "-v":
			fmt.Println("huemcp", resolveVersion())
			return nil
		case "help", "--help", "-h":
			fmt.Print(usage)
			return nil
		}
	}
	return serve(args)
}

func serve(args []string) error {
	fs := flag.NewFlagSet("huemcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	allowDelete := fs.Bool("allow-delete", false, "")
	readOnly := fs.Bool("read-only", false, "")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n\n%s", err, usage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unknown argument %q\n\n%s", fs.Arg(0), usage)
	}

	// stdout carries the MCP protocol, so messages go to stderr, which MCP
	// clients show in their logs.
	var client *huesdk.Client
	conn, source, err := config.Find()
	switch {
	case err == nil:
		client = huesdk.New(conn.Addr, huesdk.WithApplicationKey(conn.AppKey))
		fmt.Fprintf(os.Stderr, "huemcp: using bridge %s from %s\n", conn.Addr, source)
	case errors.Is(err, config.ErrNotFound):
		fmt.Fprintln(os.Stderr, `huemcp: no bridge connection found; run "huemcp login" in a terminal`)
		err = server.ErrNoConnection
	default:
		fmt.Fprintln(os.Stderr, "huemcp:", err)
	}

	srv := server.New(client, err, server.Options{
		Version:     resolveVersion(),
		AllowDelete: *allowDelete,
		ReadOnly:    *readOnly,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func login(args []string) error {
	fs := flag.NewFlagSet("huemcp login", flag.ContinueOnError)
	addr := fs.String("addr", "", "bridge address; discovered on the network when not given")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *addr == "" {
		fmt.Println("Looking for a Hue bridge on your network...")
		found, err := discover()
		if err != nil {
			return err
		}
		*addr = found
	}
	fmt.Printf("Using the bridge at %s.\n", *addr)
	fmt.Println("Press the link button on top of the bridge now (you have 60 seconds)...")

	client := huesdk.New(*addr)
	result, err := client.Register(context.Background(), "huemcp", deviceName())
	if err != nil {
		return fmt.Errorf("pairing failed: %w", err)
	}
	path, err := config.Save(config.Connection{Addr: *addr, AppKey: result.Username})
	if err != nil {
		return err
	}
	fmt.Printf("Paired. Saved the connection to %s.\n", path)
	fmt.Println("Now add huemcp to your MCP client; see https://karoloslykos.github.io/huesdk/huemcp/")
	return nil
}

func discover() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if bridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second); err == nil && len(bridges) > 0 {
		return bridges[0].IP, nil
	}
	bridges, err := huesdk.DiscoverCloud(ctx)
	if err != nil {
		return "", fmt.Errorf("couldn't find a bridge (%w); pass its address with --addr", err)
	}
	if len(bridges) == 0 {
		return "", errors.New("couldn't find a bridge; pass its address with --addr")
	}
	return bridges[0].IP, nil
}

func status() error {
	conn, source, err := config.Find()
	if errors.Is(err, config.ErrNotFound) {
		fmt.Println(`No bridge connection found. Run "huemcp login".`)
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Printf("Bridge:  %s\nFrom:    %s\n", conn.Addr, source)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := huesdk.New(conn.Addr, huesdk.WithApplicationKey(conn.AppKey))
	lights, err := client.GetLights(ctx)
	if err != nil {
		fmt.Printf("Status:  can't reach it (%v)\n", err)
		return nil
	}
	fmt.Printf("Status:  connected, %d light%s\n", len(lights), map[bool]string{true: "", false: "s"}[len(lights) == 1])
	return nil
}

// deviceName is the hostname, cut to the Hue API's 19-character limit for
// the device part of an app registration.
func deviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "mcp"
	}
	if len(name) > 19 {
		name = name[:19]
	}
	return name
}
