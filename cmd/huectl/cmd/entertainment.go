package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var entertainmentCmd = &cobra.Command{
	Use:   "entertainment",
	Short: "Read device entertainment-streaming capabilities (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(entertainmentCmd)

	entertainmentCmd.AddCommand(resourceListCmd("list", "List entertainment services", []string{"ID", "OWNER", "RENDERER"}, entertainmentRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Entertainment, error) {
			return c.GetEntertainments(ctx)
		}))

	entertainmentCmd.AddCommand(resourceGetCmd("get", "Get an entertainment service", entertainmentText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Entertainment, error) {
			return c.GetEntertainment(ctx, id)
		}))
}

func entertainmentRow(e huesdk.Entertainment) []string {
	return []string{e.ID, e.Owner.RID, fmt.Sprintf("%t", e.Renderer)}
}

func entertainmentText(e huesdk.Entertainment) string {
	s := fmt.Sprintf("ID:       %s\nOwner:    %s (%s)\nRenderer: %t\nProxy:    %t\nEqualizer: %t",
		e.ID, e.Owner.RID, e.Owner.RType, e.Renderer, e.Proxy, e.Equalizer)
	if e.MaxStreams != nil {
		s += fmt.Sprintf("\nMax streams: %d", *e.MaxStreams)
	}
	return s
}
