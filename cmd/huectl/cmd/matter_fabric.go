package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var matterFabricCmd = &cobra.Command{
	Use:   "matter-fabric",
	Short: "Manage paired Matter ecosystems",
}

func init() {
	rootCmd.AddCommand(matterFabricCmd)

	matterFabricCmd.AddCommand(resourceListCmd("list", "List matter fabrics", []string{"ID", "STATUS", "LABEL"}, matterFabricRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.MatterFabric, error) {
			return c.GetMatterFabrics(ctx)
		}))

	matterFabricCmd.AddCommand(resourceGetCmd("get", "Get a matter fabric", matterFabricText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.MatterFabric, error) {
			return c.GetMatterFabric(ctx, id)
		}))

	matterFabricCmd.AddCommand(resourceDeleteCmd("delete", "Unpair a Matter ecosystem", "matter fabric",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteMatterFabric(ctx, id)
		}))
}

func matterFabricRow(m huesdk.MatterFabric) []string {
	label := "-"
	if m.FabricData != nil {
		label = m.FabricData.Label
	}
	return []string{m.ID, m.Status, label}
}

func matterFabricText(m huesdk.MatterFabric) string {
	s := fmt.Sprintf("ID:     %s\nStatus: %s", m.ID, m.Status)
	if m.FabricData != nil {
		s += fmt.Sprintf("\nLabel:  %s\nVendor: %d", m.FabricData.Label, m.FabricData.VendorID)
	}
	return s
}
