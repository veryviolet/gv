package pr

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
	"gitverse.ru/veryviolet/gv/internal/text"
)

// NewCmdChecks returns `gv pr checks`.
//
// The runs API filters by branch, not by pull request, so the command lists
// runs on the head branch and keeps those whose commit is the head SHA.
func NewCmdChecks(f *cmdutil.Factory) *cobra.Command {
	var jsonOut cmdutil.JSONFlags
	cmd := &cobra.Command{
		Use:   "checks [<number>]",
		Short: "Show CI runs for a pull request",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			arg := ""
			if len(args) > 0 {
				arg = args[0]
			}
			pull, repo, err := resolvePR(cmd.Context(), f, arg)
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			branch := pull.Head.Ref
			branch = strings.TrimPrefix(branch, "refs/heads/")
			runs, err := api.ListWorkflowRuns(cmd.Context(), client, repo, api.RunListOptions{
				Branch: branch,
				Limit:  50,
			})
			if err != nil {
				return err
			}
			sha := pull.Head.SHA
			if sha != "" {
				matched := runs[:0]
				for i := range runs {
					if runs[i].CommitSHA == sha {
						matched = append(matched, runs[i])
					}
				}
				runs = matched
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, runs, jsonOut.JQ, jsonOut.Template)
			}
			return printChecks(f, runs)
		},
	}
	cmd.Flags().BoolVar(&jsonOut.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&jsonOut.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&jsonOut.Template, "template", "t", "", "Format the JSON output with a Go `template`")
	return cmd
}

func printChecks(f *cmdutil.Factory, runs []api.ActionRun) error {
	ios := f.IOStreams
	if len(runs) == 0 {
		if ios.IsStdoutTTY() {
			fmt.Fprintln(ios.ErrOut, "No checks reported.")
		}
		return nil
	}
	cs := ios.ColorScheme()
	tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
	tp.HeaderRow("status", "name", "event")
	for i := range runs {
		r := &runs[i]
		title := r.Title
		if title == "" {
			title = r.Name
		}
		tp.AddField(r.Status, tableprinter.WithTruncate(false))
		tp.AddField(text.FirstLine(title), tableprinter.WithColor(cs.Bold), tableprinter.WithTruncate(true))
		tp.AddField(r.Event, tableprinter.WithColor(cs.Gray), tableprinter.WithTruncate(false))
		tp.EndRow()
	}
	return tp.Render()
}
