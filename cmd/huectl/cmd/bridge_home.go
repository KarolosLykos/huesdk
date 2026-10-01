package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var bridgeHomeCmd = &cobra.Command{
	Use:   "bridge-home",
	Short: "Read the top-level home group (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(bridgeHomeCmd)

	bridgeHomeCmd.AddCommand(resourceListCmd("list", "List bridge homes", []string{"ID", "CHILDREN"}, bridgeHomeRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.BridgeHome, error) { return c.GetBridgeHomes(ctx) }))

	bridgeHomeCmd.AddCommand(resourceGetCmd("get", "Get a bridge home", bridgeHomeText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.BridgeHome, error) {
			return c.GetBridgeHome(ctx, id)
		}))
}

func bridgeHomeRow(b huesdk.BridgeHome) []string {
	return []string{b.ID, fmt.Sprintf("%d", len(b.Children))}
}

func bridgeHomeText(b huesdk.BridgeHome) string {
	s := fmt.Sprintf("ID:       %s\nChildren: %d", b.ID, len(b.Children))
	for _, child := range b.Children {
		s += fmt.Sprintf("\n  - %s (%s)", child.RID, child.RType)
	}
	return s
}
