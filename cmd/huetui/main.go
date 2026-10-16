// Command huetui is a terminal UI for browsing and controlling a Hue
// bridge's lights.
package main

import (
	"fmt"
	"os"

	"github.com/karoloslykos/huesdk/cmd/huetui/internal/ui"
)

func main() {
	if err := ui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "huetui:", err)
		os.Exit(1)
	}
}
