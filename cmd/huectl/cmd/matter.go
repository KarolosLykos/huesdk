package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var matterCmd = &cobra.Command{
	Use:   "matter",
	Short: "Manage Matter commissioning",
}

func init() {
	rootCmd.AddCommand(matterCmd)

	matterCmd.AddCommand(resourceListCmd("list", "List matter resources", []string{"ID", "MAX FABRICS", "HAS QR"}, matterRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Matter, error) { return c.GetMatters(ctx) }))

	matterCmd.AddCommand(resourceGetCmd("get", "Get the matter resource", matterText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Matter, error) {
			return c.GetMatter(ctx, id)
		}))

	matterCmd.AddCommand(resourceActionCmd("reset", "Reset Matter commissioning, removing all paired fabrics", "reset", "matter",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.ResetMatter(ctx, id)
		}))
}

func matterRow(m huesdk.Matter) []string {
	return []string{m.ID, fmt.Sprintf("%d", m.MaxFabrics), fmt.Sprintf("%t", m.HasQRCode)}
}

func matterText(m huesdk.Matter) string {
	return fmt.Sprintf("ID:          %s\nMax fabrics: %d\nHas QR code: %t\nSoftware:    %s",
		m.ID, m.MaxFabrics, m.HasQRCode, m.SoftwareVersionString)
}
