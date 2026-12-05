package label

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

// NewCmdList returns `gv label list`.
func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		limit    int
		archived bool
		jsonOut  cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List labels in a repository",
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
			labels, err := api.ListLabels(cmd.Context(), client, repo, limit)
			if err != nil {
				return err
			}
			if !archived {
				kept := make([]api.Label, 0, len(labels))
				for _, l := range labels {
					if !l.IsArchived {
						kept = append(kept, l)
					}
				}
				labels = kept
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, labels, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			if len(labels) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No labels found.")
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("name", "color", "description")
			for i := range labels {
				l := &labels[i]
				tp.AddField(l.Name, tableprinter.WithColor(cs.Bold), tableprinter.WithTruncate(true))
				tp.AddField(strings.TrimPrefix(l.Color, "#"), tableprinter.WithTruncate(false))
				tp.AddField(l.Description, tableprinter.WithTruncate(true))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of labels to list")
	cmd.Flags().BoolVar(&archived, "archived", false, "Include archived labels")
	addJSON(cmd, &jsonOut)
	return cmd
}

func addJSON(cmd *cobra.Command, f *cmdutil.JSONFlags) {
	cmd.Flags().BoolVar(&f.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&f.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&f.Template, "template", "t", "", "Format the JSON output with a Go `template`")
}
