// Package secret implements `gv secret` for Actions secrets.
//
// GitVerse stores the value as a query parameter on PUT. It does not use the
// libsodium sealed box GitHub requires, so `gv secret set` sends the plain
// value the API documents.
package secret

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

// NewCmdSecret returns the `gv secret` command group.
func NewCmdSecret(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret <command>",
		Short: "Manage Actions secrets",
		Long: `Manage Actions secrets on a repository, or on an organization with --org.

The API returns names only. Values cannot be read back.`,
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(newList(f))
	cmd.AddCommand(newSet(f))
	cmd.AddCommand(newDelete(f))
	return cmd
}

func orgAndRepo(f *cmdutil.Factory, org string) (gvrepo.Interface, *api.Client, error) {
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
		Short:   "List secrets",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := orgAndRepo(f, org)
			if err != nil {
				return err
			}
			items, err := api.ListSecrets(cmd.Context(), client, repo, org, limit)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No secrets found.")
				}
				return nil
			}
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("name", "updated")
			for i := range items {
				s := &items[i]
				tp.AddField(s.Name, tableprinter.WithTruncate(false))
				tp.AddField(s.CreatedAt, tableprinter.WithTruncate(false))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "List secrets of this organization")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of secrets to list")
	return cmd
}

func newSet(f *cmdutil.Factory) *cobra.Command {
	var org, body string
	cmd := &cobra.Command{
		Use:   "set <name>",
		Short: "Set a secret",
		Long: `Create or update a secret.

The value is --body, or standard input when --body is omitted. The API takes
the value as a query parameter.`,
		Example: `  $ gv secret set TOKEN --body "$TOKEN"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				data, err := io.ReadAll(f.IOStreams.In)
				if err != nil {
					return err
				}
				body = string(data)
			}
			if body == "" {
				return cmdutil.FlagErrorf("the secret value is empty")
			}
			repo, client, err := orgAndRepo(f, org)
			if err != nil {
				return err
			}
			if err := api.SetSecret(cmd.Context(), client, repo, org, args[0], body); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Set secret %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "Set an organization secret")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Value of the secret")
	return cmd
}

func newDelete(f *cmdutil.Factory) *cobra.Command {
	var org string
	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a secret",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := orgAndRepo(f, org)
			if err != nil {
				return err
			}
			if err := api.DeleteSecret(cmd.Context(), client, repo, org, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Deleted secret %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&org, "org", "o", "", "Delete an organization secret")
	return cmd
}
