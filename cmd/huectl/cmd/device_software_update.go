package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var deviceSoftwareUpdateCmd = &cobra.Command{
	Use:   "device-software-update",
	Short: "Read device firmware update status (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(deviceSoftwareUpdateCmd)

	deviceSoftwareUpdateCmd.AddCommand(resourceListCmd("list", "List device software update states", []string{"ID", "STATE"}, deviceSoftwareUpdateRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.DeviceSoftwareUpdate, error) {
			return c.GetDeviceSoftwareUpdates(ctx)
		}))

	deviceSoftwareUpdateCmd.AddCommand(resourceGetCmd("get", "Get a device software update state", deviceSoftwareUpdateText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.DeviceSoftwareUpdate, error) {
			return c.GetDeviceSoftwareUpdate(ctx, id)
		}))
}

func deviceSoftwareUpdateRow(d huesdk.DeviceSoftwareUpdate) []string {
	return []string{d.ID, d.State}
}

func deviceSoftwareUpdateText(d huesdk.DeviceSoftwareUpdate) string {
	s := fmt.Sprintf("ID:    %s\nState: %s", d.ID, d.State)
	if len(d.Problems) > 0 {
		s += "\nProblems: " + strings.Join(d.Problems, ", ")
	}
	return s
}
