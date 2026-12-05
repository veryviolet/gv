// Package workflow implements `gv workflow`, following `gh workflow`.
package workflow

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

// NewCmdWorkflow returns the `gv workflow` command group.
func NewCmdWorkflow(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow <command>",
		Short: "View and run workflows",
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(NewCmdList(f))
	cmd.AddCommand(NewCmdView(f))
	cmd.AddCommand(NewCmdRun(f))
	return cmd
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List workflows",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			items, err := api.ListWorkflows(cmd.Context(), client, repo, limit)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, items, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No workflows found.")
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("name", "state", "path")
			for i := range items {
				w := &items[i]
				name := w.Name
				if name == "" {
					name = w.Workflow
				}
				tp.AddField(name, tableprinter.WithColor(cs.Bold), tableprinter.WithTruncate(true))
				tp.AddField(w.State, tableprinter.WithTruncate(false))
				tp.AddField(w.Path, tableprinter.WithTruncate(true))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of workflows to list")
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var jsonOut cmdutil.JSONFlags
	cmd := &cobra.Command{
		Use:   "view <workflow>",
		Short: "View a workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			item, err := api.GetWorkflow(cmd.Context(), client, repo, args[0])
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, item, jsonOut.JQ, jsonOut.Template)
			}
			fmt.Fprintf(f.IOStreams.Out, "name:\t%s\nstate:\t%s\npath:\t%s\nurl:\t%s\n", item.Name, item.State, item.Path, item.HTMLURL)
			return nil
		},
	}
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdRun(f *cmdutil.Factory) *cobra.Command {
	var (
		ref    string
		tag    bool
		fields []string
	)
	cmd := &cobra.Command{
		Use:   "run <workflow>",
		Short: "Run a workflow via workflow_dispatch",
		Long: `Trigger a workflow that declares a workflow_dispatch event.

Inputs are -f key=value pairs. --ref selects the branch; --tag selects a tag
instead. The API has those as two different query parameters.`,
		Example: `  $ gv workflow run ci.yaml --ref main -f name=scully`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			inputs := map[string]string{}
			for _, field := range fields {
				key, val, ok := stringsCut(field)
				if !ok {
					return cmdutil.FlagErrorf("invalid field %q, want key=value", field)
				}
				inputs[key] = val
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DispatchWorkflow(cmd.Context(), client, repo, args[0], ref, tag, inputs); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Dispatched %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&ref, "ref", "r", "", "Branch to run, or a tag when --tag is set")
	cmd.Flags().BoolVar(&tag, "tag", false, "Treat --ref as a tag")
	cmd.Flags().StringArrayVarP(&fields, "raw-field", "f", nil, "Add an input as `key=value`")
	return cmd
}

func stringsCut(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[:i], s[i+1:], true
		}
	}
	return "", "", false
}

func addJSON(cmd *cobra.Command, flags *cmdutil.JSONFlags) {
	cmd.Flags().BoolVar(&flags.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&flags.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&flags.Template, "template", "t", "", "Format the JSON output with a Go `template`")
}
