// Command connect-with-key demonstrates connecting to a bridge you've
// already registered with — no discovery, no link-button flow — using a
// previously-saved bridge address and application key. This is the
// pattern a real application uses on every run after the first: the
// link-button registration shown in the discovery example only needs to
// happen once per application, with its result (the application key)
// persisted somewhere durable (a config file, an OS credential store,
// a database row) rather than repeated on every launch.
//
// Usage:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go run ./examples/library/connect-with-key
//
// For the same pattern without writing any Go, see "huectl login
// --addr --key" in cmd/huectl.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/karoloslykos/huesdk"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := os.Getenv("HUE_BRIDGE_ADDR")
	appKey := os.Getenv("HUE_APP_KEY")
	if addr == "" || appKey == "" {
		return fmt.Errorf("set HUE_BRIDGE_ADDR and HUE_APP_KEY in the environment")
	}

	// No discovery and no Register call: the application key already
	// proves you're authorized, so the client is ready to use
	// immediately. huesdk.New never validates the address or key
	// itself — you only find out either is wrong from the first
	// request's error, as below.
	client := huesdk.New(addr, huesdk.WithApplicationKey(appKey))

	bridges, err := client.GetBridges(context.Background())
	if err != nil {
		return fmt.Errorf("get bridges: %w", err)
	}
	for _, b := range bridges {
		fmt.Printf("connected to bridge: id=%s bridge_id=%s\n", b.ID, b.BridgeID)
	}
	return nil
}
