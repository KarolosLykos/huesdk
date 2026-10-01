package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

// resourceNoun returns the name of cmd's parent resource command (e.g.
// "light" for "huectl light get"), used to build "huectl <noun> list"
// hints. It falls back to cmd's own name if cmd has no parent, which
// only happens when a command is executed directly in a unit test.
func resourceNoun(cmd *cobra.Command) string {
	if cmd.Parent() != nil {
		return cmd.Parent().Name()
	}
	return cmd.Name()
}

// wrapBridgeError adds a CLI-level hint to common huesdk errors,
// pointing at the huectl command that would help resolve them. resource
// is the resource noun command's name (e.g. "light", from
// cmd.Parent().Name()), used to suggest "huectl <resource> list".
// Errors it doesn't recognize are returned unchanged.
func wrapBridgeError(err error, resource string) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, huesdk.ErrNotFound) {
		return fmt.Errorf("%w (run %q to see available ones)", err, "huectl "+resource+" list")
	}

	var apiErr *huesdk.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401, 403:
			return fmt.Errorf(`%w (the application key may have been revoked; run "huectl login" to get a new one)`, err)
		}
	}

	if isConnectionError(err) {
		return fmt.Errorf(`%w (is the bridge powered on and reachable? run "huectl status" to check)`, err)
	}

	return err
}

// isConnectionError reports whether err looks like the bridge couldn't
// be reached at all, as opposed to it responding with an error — a
// timeout, DNS failure, or TCP connection refused/reset.
func isConnectionError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}
