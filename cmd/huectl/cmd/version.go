package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is set at build time via:
//
//	go build -ldflags "-X github.com/karoloslykos/huesdk/cmd/huectl/cmd.version=v0.1.0"
//
// It defaults to "dev" for go run and unversioned builds.
var version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the huectl version",
	RunE: func(cmd *cobra.Command, _ []string) error {
		fmt.Fprintln(cmd.OutOrStdout(), version)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
