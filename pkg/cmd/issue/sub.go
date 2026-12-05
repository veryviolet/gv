package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
	"gitverse.ru/veryviolet/gv/internal/text"
)

// NewCmdSub returns `gv issue sub`.
//
// Sub-issues have no gh counterpart. The API added them, and the command is
// the smallest list/add/remove surface that matches the other issue commands.
func NewCmdSub(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sub <command>",
		Short: "Work with sub-issues",
	}
	cmd.AddCommand(newSubList(f), newSubAdd(f), newSubRemove(f))
	return cmd
}

func newSubList(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "list <number>",
		Short: "List sub-issues",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			issue, repo, err := resolveIssue(cmd.Context(), f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			items, err := api.ListSubIssues(cmd.Context(), client, repo, int(issue.Number))
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintf(ios.ErrOut, "No sub-issues for #%d.\n", issue.Number)
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("id", "title", "state")
			for i := range items {
				it := &items[i]
				tp.AddField(fmt.Sprintf("#%d", it.Number), tableprinter.WithColor(cs.Gray), tableprinter.WithTruncate(false))
				tp.AddField(text.FirstLine(it.Title), tableprinter.WithTruncate(true))
				tp.AddField(it.State, tableprinter.WithTruncate(false))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
}

func newSubAdd(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "add <parent> <child>",
		Short: "Link a sub-issue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return subLink(cmd, f, args, false)
		},
	}
}

func newSubRemove(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <parent> <child>",
		Short: "Unlink a sub-issue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return subLink(cmd, f, args, true)
		},
	}
}

func subLink(cmd *cobra.Command, f *cmdutil.Factory, args []string, remove bool) error {
	parent, err := api.ParseNumber(args[0])
	if err != nil {
		return cmdutil.FlagErrorf("%v", err)
	}
	child, err := api.ParseNumber(args[1])
	if err != nil {
		return cmdutil.FlagErrorf("%v", err)
	}
	repo, err := f.BaseRepo()
	if err != nil {
		return err
	}
	client, err := f.HTTPClient()
	if err != nil {
		return err
	}
	if remove {
		err = api.RemoveSubIssue(cmd.Context(), client, repo, parent, child)
	} else {
		err = api.AddSubIssue(cmd.Context(), client, repo, parent, child)
	}
	if err != nil {
		return err
	}
	verb := "Linked"
	if remove {
		verb = "Unlinked"
	}
	fmt.Fprintf(f.IOStreams.ErrOut, "%s %s #%d under #%d\n", f.IOStreams.ColorScheme().SuccessIcon(), verb, child, parent)
	return nil
}
