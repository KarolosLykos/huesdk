package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
)

// withInteractive temporarily overrides isInteractive for a test,
// restoring it afterward.
func withInteractive(t *testing.T, interactive bool) {
	t.Helper()
	prev := isInteractive
	isInteractive = func() bool { return interactive }
	t.Cleanup(func() { isInteractive = prev })
}

func TestResourceDeleteCmd_NonInteractiveWithoutYesRefuses(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withInteractive(t, false)

	called := false
	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{}, nil
		},
	)

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"xyz"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("Execute() error = nil, want a refusal error")
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Errorf("error = %q, want it to mention --yes", err.Error())
	}
	if called {
		t.Error("delete callback ran despite refused confirmation")
	}
}

func TestResourceDeleteCmd_InteractiveConfirmed(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withInteractive(t, true)

	called := false
	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{RID: "xyz", RType: "item"}, nil
		},
	)

	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader("y\n"))
	cmd.SetArgs([]string{"xyz"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, output = %q", err, out.String())
	}
	if !called {
		t.Error("delete callback did not run despite confirming \"y\"")
	}
	if !strings.Contains(out.String(), "Delete item xyz?") {
		t.Errorf("output = %q, want it to contain the confirmation prompt", out.String())
	}
}

func TestResourceDeleteCmd_InteractiveDeclined(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withInteractive(t, true)

	called := false
	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{}, nil
		},
	)

	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader("n\n"))
	cmd.SetArgs([]string{"xyz"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, output = %q", err, out.String())
	}
	if called {
		t.Error("delete callback ran despite answering \"n\"")
	}
	if !strings.Contains(out.String(), "aborted") {
		t.Errorf("output = %q, want it to mention \"aborted\"", out.String())
	}
}

func TestResourceDeleteCmd_InteractiveEmptyAnswerDeclines(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withInteractive(t, true)

	called := false
	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{}, nil
		},
	)

	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader("\n")) // just pressing Enter
	cmd.SetArgs([]string{"xyz"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, output = %q", err, out.String())
	}
	if called {
		t.Error("delete callback ran despite an empty (default-no) answer")
	}
}

func TestResourceDeleteCmd_YesFlagSkipsPromptEvenNonInteractive(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withInteractive(t, false)

	called := false
	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{RID: "xyz", RType: "item"}, nil
		},
	)

	out := execCmd(t, cmd, "xyz", "--yes")
	if !called {
		t.Error("delete callback did not run despite --yes")
	}
	if strings.Contains(out, "Delete item xyz?") {
		t.Errorf("output = %q, want no confirmation prompt with --yes", out)
	}
}
