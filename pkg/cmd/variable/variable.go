// Package variable implements `gv variable`, following `gh variable` for
// repository and organization Actions variables.
package variable

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

// NewCmdVariable returns the `gv variable` command group.
func NewCmdVariable(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable <command>",
		Short: "Manage Actions variables",
		Long: `Manage Actions variables on a repository, or on an organization with --org.

The organization flag is on each subcommand, as it is on gh.`,
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(newList(f))
	cmd.AddCommand(newGet(f))
	cmd.AddCommand(newSet(f))
	cmd.AddCommand(newDelete(f))
	return cmd
}

func orgAndRepo(cmd *cobra.Command, f *cmdutil.Factory, org string) (gvrepo.Interface, *api.Client, error) {
	var repo gvrepo.Interface
	var err error
	if org == "" {
		repo, err = f.BaseRepo()
		if err != nil {
			return nil, nil, err
		}
	}
	client, err := f.HTTPClient()
	if err != nil {
		return nil, nil, err
	}
	return repo, client, nil
}

func newList(f *cmdutil.Factory) *cobra.Command {
	var (
		org   string
		limit int
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List variables",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := orgAndRepo(cmd, f, org)
			if err != nil {
				return err
			}
			items, err := api.ListVariables(cmd.Context(), client, repo, org, limit)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No variables found.")
				}
				return nil
			}
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("name", "value", "updated")
			for i := range items {
				v := &items[i]
				tp.AddField(v.Name, tableprinter.WithTruncate(false))
				tp.AddField(v.Value, tableprinter.WithTruncate(true))
				tp.AddField(v.UpdatedAt, tableprinter.WithTruncate(false))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "List variables of this organization")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of variables to list")
	return cmd
}

func newGet(f *cmdutil.Factory) *cobra.Command {
	var org string
	cmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Get a variable value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := orgAndRepo(cmd, f, org)
			if err != nil {
				return err
			}
			v, err := api.GetVariable(cmd.Context(), client, repo, org, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(f.IOStreams.Out, v.Value)
			return nil
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "Organization to read from")
	return cmd
}

func newSet(f *cmdutil.Factory) *cobra.Command {
	var org, body string
	cmd := &cobra.Command{
		Use:   "set <name>",
		Short: "Set a variable",
		Long: `Create or update a variable.

The value is --body, or standard input when --body is omitted. This matches
gh variable set.`,
		Example: `  $ gv variable set MYVARIABLE --body "$ENV_VALUE"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				data, err := io.ReadAll(f.IOStreams.In)
				if err != nil {
					return err
				}
				body = string(data)
			}
			repo, client, err := orgAndRepo(cmd, f, org)
			if err != nil {
				return err
			}
			if err := api.SetVariable(cmd.Context(), client, repo, org, args[0], body); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Set variable %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "Set an organization variable")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Value of the variable")
	return cmd
}

func newDelete(f *cmdutil.Factory) *cobra.Command {
	var org string
	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a variable",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := orgAndRepo(cmd, f, org)
			if err != nil {
				return err
			}
			if err := api.DeleteVariable(cmd.Context(), client, repo, org, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Deleted variable %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "Delete an organization variable")
	return cmd
}
