package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// isInteractive reports whether stdin is an actual terminal. It's a
// var, not a plain function, so tests can override it; production code
// should never need to change it.
//
// This must be a real TTY check (term.IsTerminal, an ioctl under the
// hood), not the common os.ModeCharDevice heuristic: /dev/null is
// itself a character device, so that heuristic reports "interactive"
// for exactly the kind of redirected-empty-stdin a non-interactive
// script would have -- confirmed to misfire in this codebase's own test
// environment, which is what caught it.
var isInteractive = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// confirmDelete prompts "Delete <resourceName> <id>? [y/N] " on cmd's
// in/out streams and reads a one-line answer. In a non-interactive
// session (stdin isn't a terminal) it refuses with an error instead of
// prompting -- there's no one there to answer, and silently proceeding
// with a destructive action would be worse than refusing. Pass --yes to
// skip the prompt entirely for scripting.
func confirmDelete(cmd *cobra.Command, resourceName, id string) (bool, error) {
	if !isInteractive() {
		return false, fmt.Errorf("refusing to delete %s %s without confirmation in a non-interactive session (pass --yes to skip the prompt)", resourceName, id)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Delete %s %s? [y/N] ", resourceName, id)
	line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
