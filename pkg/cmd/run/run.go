// Package run implements `gv run`, following `gh run` for the Actions
// operations GitVerse exposes: list, view, cancel, rerun, watch and download.
package run

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
	"gitverse.ru/veryviolet/gv/internal/iostreams"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
	"gitverse.ru/veryviolet/gv/internal/text"
)

// NewCmdRun returns the `gv run` command group.
func NewCmdRun(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <command>",
		Short: "View and manage workflow runs",
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(NewCmdList(f))
	cmd.AddCommand(NewCmdView(f))
	cmd.AddCommand(NewCmdCancel(f))
	cmd.AddCommand(NewCmdRerun(f))
	cmd.AddCommand(NewCmdWatch(f))
	cmd.AddCommand(NewCmdDownload(f))
	return cmd
}

func resolveRun(cmd *cobra.Command, f *cmdutil.Factory, arg string) (*api.ActionRun, gvrepo.Interface, error) {
	id, err := api.ParseReleaseID(arg)
	if err != nil {
		return nil, nil, cmdutil.FlagErrorf("invalid run id %q", arg)
	}
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, nil, err
	}
	client, err := f.HTTPClient()
	if err != nil {
		return nil, nil, err
	}
	run, err := api.GetWorkflowRun(cmd.Context(), client, repo, id)
	if err != nil {
		return nil, nil, err
	}
	return run, repo, nil
}

func printRuns(f *cmdutil.Factory, runs []api.ActionRun) error {
	ios := f.IOStreams
	if len(runs) == 0 {
		if ios.IsStdoutTTY() {
			fmt.Fprintln(ios.ErrOut, "No runs found.")
		}
		return nil
	}
	now := time.Now()
	cs := ios.ColorScheme()
	tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
	tp.HeaderRow("id", "status", "name", "branch", "event", "started")
	for i := range runs {
		r := &runs[i]
		tp.AddField(fmt.Sprintf("%d", r.ID), tableprinter.WithColor(cs.Gray), tableprinter.WithTruncate(false))
		tp.AddField(r.Status, tableprinter.WithColor(statusColor(cs, r.Status)), tableprinter.WithTruncate(false))
		title := r.Title
		if title == "" {
			title = r.Name
		}
		tp.AddField(text.FirstLine(title), tableprinter.WithTruncate(true))
		ref := strings.TrimPrefix(r.Ref, "refs/heads/")
		ref = strings.TrimPrefix(ref, "refs/tags/")
		tp.AddField(ref, tableprinter.WithColor(cs.Cyan), tableprinter.WithTruncate(true))
		tp.AddField(r.Event, tableprinter.WithTruncate(false))
		tp.AddField(text.TimeAgo(now, r.Started), tableprinter.WithColor(cs.Gray), tableprinter.WithTruncate(false))
		tp.EndRow()
	}
	return tp.Render()
}

func statusColor(cs *iostreams.ColorScheme, status string) func(string) string {
	switch strings.ToLower(status) {
	case "success", "completed":
		return cs.Green
	case "failure", "cancelled", "timed_out", "startup_failure":
		return cs.Red
	case "waiting", "pending", "queued", "in_progress", "requested":
		return cs.Yellow
	default:
		return cs.Gray
	}
}

func terminal(status string) bool {
	switch strings.ToLower(status) {
	case "success", "failure", "cancelled", "skipped", "timed_out", "startup_failure", "completed", "neutral":
		return true
	default:
		return false
	}
}
