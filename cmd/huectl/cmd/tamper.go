package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var tamperCmd = &cobra.Command{
	Use:   "tamper",
	Short: "Read tamper-detection state (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(tamperCmd)

	tamperCmd.AddCommand(resourceListCmd("list", "List tamper sensors", []string{"ID", "LATEST STATE"}, tamperRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Tamper, error) { return c.GetTampers(ctx) }))

	tamperCmd.AddCommand(resourceGetCmd("get", "Get a tamper sensor", tamperText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Tamper, error) {
			return c.GetTamper(ctx, id)
		}))
}

func tamperRow(t huesdk.Tamper) []string {
	state := "-"
	if n := len(t.TamperReports); n > 0 {
		state = t.TamperReports[n-1].State
	}
	return []string{t.ID, state}
}

func tamperText(t huesdk.Tamper) string {
	s := fmt.Sprintf("ID: %s\nReports: %d", t.ID, len(t.TamperReports))
	for _, r := range t.TamperReports {
		s += fmt.Sprintf("\n  - %s: %s (source %s)", r.Changed, r.State, r.Source)
	}
	return s
}
