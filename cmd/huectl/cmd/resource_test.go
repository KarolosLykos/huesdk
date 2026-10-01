package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// execCmd runs c with args, capturing combined stdout/stderr. The
// resource command factories never touch the network themselves (the
// list/get/create/update/delete callbacks passed in by each test are
// fakes), so these tests only need a bridge address/key resolvable via
// HUE_BRIDGE_ADDR/HUE_APP_KEY for resolveConnection to succeed.
func execCmd(t *testing.T, c *cobra.Command, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	c.SetOut(&buf)
	c.SetErr(&buf)
	c.SetArgs(args)
	if err := c.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, output = %q", err, buf.String())
	}
	return buf.String()
}

// withOutputFormat temporarily overrides the package-level --output
// value for a test, restoring it afterward.
func withOutputFormat(t *testing.T, format string) {
	t.Helper()
	prev := flagOutput
	flagOutput = format
	t.Cleanup(func() { flagOutput = prev })
}

type fakeItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestResourceListCmd_Text(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	cmd := resourceListCmd("list", "List items", []string{"ID", "NAME"},
		func(i fakeItem) []string { return []string{i.ID, i.Name} },
		func(context.Context, *huesdk.Client) ([]fakeItem, error) {
			return []fakeItem{{ID: "1", Name: "One"}, {ID: "2", Name: "Two"}}, nil
		},
	)

	out := execCmd(t, cmd)
	if !strings.Contains(out, "One") || !strings.Contains(out, "Two") {
		t.Errorf("output = %q, want both item names", out)
	}
}

func TestResourceListCmd_JSON(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withOutputFormat(t, "json")

	cmd := resourceListCmd("list", "List items", []string{"ID", "NAME"},
		func(i fakeItem) []string { return []string{i.ID, i.Name} },
		func(context.Context, *huesdk.Client) ([]fakeItem, error) {
			return []fakeItem{{ID: "1", Name: "One"}}, nil
		},
	)

	out := execCmd(t, cmd)
	var got []fakeItem
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %q", err, out)
	}
	if len(got) != 1 || got[0].ID != "1" {
		t.Errorf("got = %+v, want one item with ID 1", got)
	}
}

func TestResourceListCmd_NotConnected(t *testing.T) {
	cmd := resourceListCmd("list", "List items", []string{"ID"},
		func(fakeItem) []string { return nil },
		func(context.Context, *huesdk.Client) ([]fakeItem, error) {
			t.Fatal("list callback should not run when not connected")
			return nil, nil
		},
	)

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() error = nil, want an error when no bridge is configured")
	}
}

func TestResourceGetCmd(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	var gotID string
	cmd := resourceGetCmd("get", "Get an item",
		func(i fakeItem) string { return "name: " + i.Name },
		func(_ context.Context, _ *huesdk.Client, id string) (*fakeItem, error) {
			gotID = id
			return &fakeItem{ID: id, Name: "Found"}, nil
		},
	)

	out := execCmd(t, cmd, "abc")
	if gotID != "abc" {
		t.Errorf("get callback id = %q, want %q", gotID, "abc")
	}
	if !strings.Contains(out, "Found") {
		t.Errorf("output = %q, want it to contain the item's name", out)
	}
}

func TestResourceDeleteCmd(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	cmd := resourceDeleteCmd("delete", "Delete an item", "item",
		func(_ context.Context, _ *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return huesdk.ResourceRef{RID: id, RType: "item"}, nil
		},
	)

	out := execCmd(t, cmd, "xyz")
	if !strings.Contains(out, "xyz") {
		t.Errorf("output = %q, want it to mention the deleted id", out)
	}
}

type fakeCreate struct {
	Name string `json:"name"`
}

func TestResourceCreateCmd_DataFlag(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	var gotBody fakeCreate
	cmd := resourceCreateCmd(CreateConfig[fakeCreate]{
		Use: "create", Short: "Create an item", ResourceName: "item",
		Create: func(_ context.Context, _ *huesdk.Client, body fakeCreate) (huesdk.ResourceRef, error) {
			gotBody = body
			return huesdk.ResourceRef{RID: "new-id", RType: "item"}, nil
		},
	})

	out := execCmd(t, cmd, "--data", `{"name":"From Data"}`)
	if gotBody.Name != "From Data" {
		t.Errorf("gotBody.Name = %q, want %q", gotBody.Name, "From Data")
	}
	if !strings.Contains(out, "new-id") {
		t.Errorf("output = %q, want it to mention the created id", out)
	}
}

func TestResourceCreateCmd_ExtraFlags(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	var gotBody fakeCreate
	cmd := resourceCreateCmd(CreateConfig[fakeCreate]{
		Use: "create", Short: "Create an item", ResourceName: "item",
		Create: func(_ context.Context, _ *huesdk.Client, body fakeCreate) (huesdk.ResourceRef, error) {
			gotBody = body
			return huesdk.ResourceRef{RID: "new-id", RType: "item"}, nil
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("name", "", "item name")
		},
		ApplyFlags: func(cmd *cobra.Command, body *fakeCreate) {
			if name, _ := cmd.Flags().GetString("name"); name != "" {
				body.Name = name
			}
		},
	})

	execCmd(t, cmd, "--name", "From Flag")
	if gotBody.Name != "From Flag" {
		t.Errorf("gotBody.Name = %q, want %q", gotBody.Name, "From Flag")
	}
}

func TestResourceCreateCmd_DataAndFileMutuallyExclusive(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	cmd := resourceCreateCmd(CreateConfig[fakeCreate]{
		Use: "create", Short: "Create an item", ResourceName: "item",
		Create: func(context.Context, *huesdk.Client, fakeCreate) (huesdk.ResourceRef, error) {
			t.Fatal("create callback should not run")
			return huesdk.ResourceRef{}, nil
		},
	})

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--data", "{}", "--file", "x.json"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() error = nil, want an error for mutually exclusive --data/--file")
	}
}

type fakeUpdate struct {
	Name *string `json:"name,omitempty"`
}

func TestResourceUpdateCmd_NoBodyAllowed(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")

	called := false
	cmd := resourceUpdateCmd(UpdateConfig[fakeUpdate]{
		Use: "update", Short: "Update an item", ResourceName: "item",
		Update: func(_ context.Context, _ *huesdk.Client, id string, _ fakeUpdate) (huesdk.ResourceRef, error) {
			called = true
			return huesdk.ResourceRef{RID: id, RType: "item"}, nil
		},
	})

	execCmd(t, cmd, "abc")
	if !called {
		t.Error("update callback was not called")
	}
}

func TestResourceUpdateCmd_JSON(t *testing.T) {
	t.Setenv("HUE_BRIDGE_ADDR", "192.0.2.1")
	t.Setenv("HUE_APP_KEY", "key")
	withOutputFormat(t, "json")

	cmd := resourceUpdateCmd(UpdateConfig[fakeUpdate]{
		Use: "update", Short: "Update an item", ResourceName: "item",
		Update: func(_ context.Context, _ *huesdk.Client, id string, _ fakeUpdate) (huesdk.ResourceRef, error) {
			return huesdk.ResourceRef{RID: id, RType: "item"}, nil
		},
	})

	out := execCmd(t, cmd, "abc")
	var ref huesdk.ResourceRef
	if err := json.Unmarshal([]byte(out), &ref); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %q", err, out)
	}
	if ref.RID != "abc" {
		t.Errorf("ref.RID = %q, want %q", ref.RID, "abc")
	}
}
