// resource.go provides generic Cobra command factories shared by every
// resource's command file (light.go, room.go, ...). The library's ~45
// resource types follow a uniform List/Get/Create/Update/Delete shape,
// so these factories exist to avoid hand-writing near-identical command
// wiring 45 times over; each resource file still owns its own table
// columns, JSON body types, and any convenience flags, since those
// genuinely differ per resource.
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// decodeBody fills body from --data (a literal JSON string) or --file
// (a path to a JSON file), which are mutually exclusive. Neither being
// set leaves body unchanged.
func decodeBody(body any, data, file string) error {
	switch {
	case data != "" && file != "":
		return fmt.Errorf("--data and --file are mutually exclusive")
	case data != "":
		return json.Unmarshal([]byte(data), body)
	case file != "":
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}
		return json.Unmarshal(raw, body)
	default:
		return nil
	}
}

// resourceListCmd builds a "list" subcommand for resource type T. toRow
// renders one item as a table row for the default text output; it's
// ignored for --output json, which marshals the raw items instead.
func resourceListCmd[T any](use, short string, header []string, toRow func(T) []string, list func(context.Context, *huesdk.Client) ([]T, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			format, err := resolveOutput()
			if err != nil {
				return err
			}
			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			items, err := list(cmd.Context(), conn.Client())
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), items)
			}
			rows := make([][]string, len(items))
			for i, item := range items {
				rows[i] = toRow(item)
			}
			return writeTable(cmd.OutOrStdout(), header, rows)
		},
	}
}

// resourceGetCmd builds a "get <id>" subcommand for resource type T.
// toText renders the item as human-readable lines for the default text
// output.
func resourceGetCmd[T any](use, short string, toText func(T) string, get func(context.Context, *huesdk.Client, string) (*T, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := resolveOutput()
			if err != nil {
				return err
			}
			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			item, err := get(cmd.Context(), conn.Client(), args[0])
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), item)
			}
			fmt.Fprintln(cmd.OutOrStdout(), toText(*item))
			return nil
		},
	}
}

// CreateConfig configures a "create" subcommand built by
// resourceCreateCmd. C is the resource's *Create request body type
// (e.g. huesdk.RoomCreate).
type CreateConfig[C any] struct {
	Use          string
	Short        string
	ResourceName string
	Create       func(context.Context, *huesdk.Client, C) (huesdk.ResourceRef, error)
	// ExtraFlags, if set, registers additional convenience flags on the
	// command.
	ExtraFlags func(fs *pflag.FlagSet)
	// ApplyFlags, if set, runs after --data/--file is decoded into
	// body, letting any ExtraFlags override or supplement it.
	ApplyFlags func(cmd *cobra.Command, body *C)
	// Example, if set, is shown verbatim under "Examples:" in --help.
	// Indent each line by two spaces, Cobra's own convention.
	Example string
}

// resourceCreateCmd builds a "create" subcommand for resource type C,
// whose body comes from --data/--file (required unless ExtraFlags fully
// populate it) plus any resource-specific convenience flags.
func resourceCreateCmd[C any](cfg CreateConfig[C]) *cobra.Command {
	var data, file string
	var dryRun bool
	cmd := &cobra.Command{
		Use:     cfg.Use,
		Short:   cfg.Short,
		Example: cfg.Example,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var body C
			if err := decodeBody(&body, data, file); err != nil {
				return err
			}
			if cfg.ApplyFlags != nil {
				cfg.ApplyFlags(cmd, &body)
			}

			if dryRun {
				return writeJSON(cmd.OutOrStdout(), body)
			}

			format, err := resolveOutput()
			if err != nil {
				return err
			}

			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			ref, err := cfg.Create(cmd.Context(), conn.Client(), body)
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), ref)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s %s\n", cfg.ResourceName, ref.RID)
			return nil
		},
	}
	cmd.Flags().StringVar(&data, "data", "", "JSON body for the new resource")
	cmd.Flags().StringVar(&file, "file", "", "path to a JSON file for the new resource body")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the request body that would be sent, without sending it or needing a bridge connection")
	if cfg.ExtraFlags != nil {
		cfg.ExtraFlags(cmd.Flags())
	}
	return cmd
}

// UpdateConfig configures an "update" subcommand built by
// resourceUpdateCmd. U is the resource's *Update request body type
// (e.g. huesdk.LightUpdate).
type UpdateConfig[U any] struct {
	Use          string
	Short        string
	ResourceName string
	Update       func(context.Context, *huesdk.Client, string, U) (huesdk.ResourceRef, error)
	// ExtraFlags, if set, registers additional convenience flags on the
	// command (e.g. --on/--off for a light).
	ExtraFlags func(fs *pflag.FlagSet)
	// ApplyFlags, if set, runs after --data/--file is decoded into
	// body, letting any ExtraFlags override or supplement it.
	ApplyFlags func(cmd *cobra.Command, body *U)
	// Example, if set, is shown verbatim under "Examples:" in --help.
	// Indent each line by two spaces, Cobra's own convention.
	Example string
}

// resourceUpdateCmd builds an "update <id>" subcommand for resource
// type U. Unlike create, an empty body (no --data/--file and no
// ExtraFlags set) is allowed through to the bridge rather than rejected
// here, since a resource-specific Update type may have every field be
// genuinely optional.
func resourceUpdateCmd[U any](cfg UpdateConfig[U]) *cobra.Command {
	var data, file string
	var dryRun bool
	cmd := &cobra.Command{
		Use:     cfg.Use + " <id>",
		Short:   cfg.Short,
		Example: cfg.Example,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var body U
			if err := decodeBody(&body, data, file); err != nil {
				return err
			}
			if cfg.ApplyFlags != nil {
				cfg.ApplyFlags(cmd, &body)
			}

			if dryRun {
				return writeJSON(cmd.OutOrStdout(), body)
			}

			format, err := resolveOutput()
			if err != nil {
				return err
			}

			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			ref, err := cfg.Update(cmd.Context(), conn.Client(), args[0], body)
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), ref)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "updated %s %s\n", cfg.ResourceName, ref.RID)
			return nil
		},
	}
	cmd.Flags().StringVar(&data, "data", "", "JSON body with fields to update")
	cmd.Flags().StringVar(&file, "file", "", "path to a JSON file with fields to update")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the request body that would be sent, without sending it or needing a bridge connection")
	if cfg.ExtraFlags != nil {
		cfg.ExtraFlags(cmd.Flags())
	}
	return cmd
}

// resourceDeleteCmd builds a "delete <id>" subcommand. It prompts for
// confirmation before deleting unless --yes is given; see confirmDelete
// for the non-interactive-session behavior.
func resourceDeleteCmd(use, short, resourceName string, del func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error)) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				ok, err := confirmDelete(cmd, resourceName, args[0])
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.OutOrStdout(), "aborted")
					return nil
				}
			}

			format, err := resolveOutput()
			if err != nil {
				return err
			}
			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			ref, err := del(cmd.Context(), conn.Client(), args[0])
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), ref)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "deleted %s %s\n", resourceName, ref.RID)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

// resourceActionCmd builds a "<use> <id>" subcommand for a mutation that
// takes no body beyond the resource ID (e.g. ResetHomekit, ResetMatter).
// verb prefixes the printed confirmation ("<verb> <resourceName> <id>").
func resourceActionCmd(use, short, verb, resourceName string, action func(context.Context, *huesdk.Client, string) (huesdk.ResourceRef, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := resolveOutput()
			if err != nil {
				return err
			}
			conn, err := resolveConnection(flagAddr, flagKey)
			if err != nil {
				return err
			}
			ref, err := action(cmd.Context(), conn.Client(), args[0])
			if err != nil {
				return wrapBridgeError(err, resourceNoun(cmd))
			}
			if format == "json" {
				return writeJSON(cmd.OutOrStdout(), ref)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s %s\n", verb, resourceName, ref.RID)
			return nil
		},
	}
}
