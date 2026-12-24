// Command huectl is a command-line client for the Philips Hue API v2
// (CLIP v2), built on github.com/karoloslykos/huesdk.
package main

import (
	"fmt"
	"os"

	"github.com/karoloslykos/huesdk/cmd/huectl/cmd"
)

func main() {
	cmd.SetVersion(resolveVersion())
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
