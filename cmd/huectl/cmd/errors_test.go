package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

func TestWrapBridgeError_Nil(t *testing.T) {
	if err := wrapBridgeError(nil, "light"); err != nil {
		t.Errorf("wrapBridgeError(nil, ...) = %v, want nil", err)
	}
}

func TestWrapBridgeError_NotFound(t *testing.T) {
	err := fmt.Errorf("huesdk: light %q: %w", "abc", huesdk.ErrNotFound)

	got := wrapBridgeError(err, "light")
	if !errors.Is(got, huesdk.ErrNotFound) {
		t.Errorf("wrapBridgeError() = %v, want it to still wrap ErrNotFound", got)
	}
	if !strings.Contains(got.Error(), "huectl light list") {
		t.Errorf("wrapBridgeError() = %q, want it to mention \"huectl light list\"", got.Error())
	}
}

func TestWrapBridgeError_Unauthorized(t *testing.T) {
	err := fmt.Errorf("request: %w", &huesdk.APIError{StatusCode: 401})

	got := wrapBridgeError(err, "light")
	if !strings.Contains(got.Error(), "huectl login") {
		t.Errorf("wrapBridgeError() = %q, want it to mention \"huectl login\"", got.Error())
	}
}

func TestWrapBridgeError_OtherAPIError(t *testing.T) {
	err := fmt.Errorf("request: %w", &huesdk.APIError{StatusCode: 500})

	got := wrapBridgeError(err, "light")
	if got.Error() != err.Error() {
		t.Errorf("wrapBridgeError() = %q, want it unchanged for a 500: %q", got.Error(), err.Error())
	}
}

func TestWrapBridgeError_Connection(t *testing.T) {
	err := fmt.Errorf("request: %w", context.DeadlineExceeded)

	got := wrapBridgeError(err, "light")
	if !strings.Contains(got.Error(), "huectl status") {
		t.Errorf("wrapBridgeError() = %q, want it to mention \"huectl status\"", got.Error())
	}
}

func TestWrapBridgeError_Unrecognized(t *testing.T) {
	err := errors.New("something else entirely")

	got := wrapBridgeError(err, "light")
	if got != err {
		t.Errorf("wrapBridgeError() = %v, want the original error unchanged", got)
	}
}

func TestResourceNoun(t *testing.T) {
	parent := &cobra.Command{Use: "light"}
	child := &cobra.Command{Use: "get"}
	parent.AddCommand(child)

	if got := resourceNoun(child); got != "light" {
		t.Errorf("resourceNoun(child) = %q, want %q", got, "light")
	}

	orphan := &cobra.Command{Use: "standalone"}
	if got := resourceNoun(orphan); got != "standalone" {
		t.Errorf("resourceNoun(orphan) = %q, want %q", got, "standalone")
	}
}
