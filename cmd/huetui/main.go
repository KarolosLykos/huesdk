// Command huetui is a terminal UI for browsing and controlling a Hue
// bridge.
package main

import (
	"fmt"
	"os"

	"github.com/karoloslykos/huesdk/cmd/huetui/internal/ui"
)

const usage = `huetui is a terminal UI for a Philips Hue bridge.

Usage:
  huetui              open the dashboard (pairs with a bridge on first run)
  huetui --version    print the version
  huetui --help       print this help
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Println("huetui", resolveVersion())
			return
		case "-h", "--help", "help":
			fmt.Print(usage)
			return
		default:
			fmt.Fprintf(os.Stderr, "huetui: unknown argument %q\n\n%s", os.Args[1], usage)
			os.Exit(2)
		}
	}
	if err := ui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "huetui:", err)
		os.Exit(1)
	}
}
