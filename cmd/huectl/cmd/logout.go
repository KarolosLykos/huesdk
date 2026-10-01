package cmd

import (
	"fmt"

	"github.com/karoloslykos/huesdk/cmd/huectl/internal/config"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove the saved bridge connection",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if err := config.Clear(); err != nil {
			return fmt.Errorf("clear saved connection: %w", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), "logged out")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
