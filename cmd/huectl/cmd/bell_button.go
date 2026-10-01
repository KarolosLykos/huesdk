package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var bellButtonCmd = &cobra.Command{
	Use:   "bell-button",
	Short: "Read doorbell button state (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(bellButtonCmd)

	bellButtonCmd.AddCommand(resourceListCmd("list", "List bell buttons", []string{"ID", "LAST EVENT"}, bellButtonRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.BellButton, error) { return c.GetBellButtons(ctx) }))

	bellButtonCmd.AddCommand(resourceGetCmd("get", "Get a bell button", bellButtonText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.BellButton, error) {
			return c.GetBellButton(ctx, id)
		}))
}

func bellButtonRow(b huesdk.BellButton) []string {
	event := "-"
	if b.Button != nil {
		event = b.Button.LastEvent
	}
	return []string{b.ID, event}
}

func bellButtonText(b huesdk.BellButton) string {
	s := fmt.Sprintf("ID:         %s\nControl ID: %d", b.ID, b.Metadata.ControlID)
	if b.Button != nil {
		s += fmt.Sprintf("\nLast event: %s", b.Button.LastEvent)
	}
	return s
}
