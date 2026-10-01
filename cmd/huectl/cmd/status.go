package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the currently connected bridge",
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, _ []string) error {
	conn, err := resolveConnection(flagAddr, flagKey)
	if err != nil {
		return err
	}

	bridges, err := conn.Client().GetBridges(context.Background())
	if err != nil {
		return fmt.Errorf("connected to %s, but request failed: %w", conn.Addr, wrapBridgeError(err, "bridge"))
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "bridge address: %s\n", conn.Addr)
	for _, b := range bridges {
		fmt.Fprintf(out, "bridge id: %s\n", b.BridgeID)
	}
	if conn.ClientKey == "" {
		fmt.Fprintln(out, "client key: not saved (entertainment streaming needs \"huectl login\" without --key)")
	}
	return nil
}
