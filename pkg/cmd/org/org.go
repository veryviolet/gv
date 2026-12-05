// Package org implements `gv org`, following `gh org`.
package org

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

// NewCmdOrg returns the `gv org` command group.
func NewCmdOrg(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "org <command>",
		Aliases: []string{"orgs"},
		Short:   "Work with organizations",
	}
	cmd.AddCommand(NewCmdList(f))
	return cmd
}

// NewCmdList returns `gv org list`.
func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List organizations for the authenticated user",
		Example: `  $ gv org list`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			orgs, err := api.ListMyOrgs(cmd.Context(), client, limit)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, orgs, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			if len(orgs) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No organizations found.")
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("login", "name")
			for i := range orgs {
				o := &orgs[i]
				tp.AddField(o.Login, tableprinter.WithColor(cs.Bold), tableprinter.WithTruncate(false))
				tp.AddField(o.FullName, tableprinter.WithTruncate(true))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of organizations to list")
	cmd.Flags().BoolVar(&jsonOut.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&jsonOut.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&jsonOut.Template, "template", "t", "", "Format the JSON output with a Go `template`")
	return cmd
}
