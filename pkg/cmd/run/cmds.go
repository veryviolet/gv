package run

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		branch  string
		event   string
		status  string
		user    string
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List recent workflow runs",
		Example: `  $ gv run list --branch main --status failure`,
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
			runs, err := api.ListWorkflowRuns(cmd.Context(), client, repo, api.RunListOptions{
				Actor: user, Branch: branch, Event: event, Status: status, Limit: limit,
			})
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, runs, jsonOut.JQ, jsonOut.Template)
			}
			return printRuns(f, runs)
		},
	}
	cmd.Flags().StringVarP(&branch, "branch", "b", "", "Filter by branch")
	cmd.Flags().StringVarP(&event, "event", "e", "", "Filter by triggering event")
	cmd.Flags().StringVarP(&status, "status", "s", "", "Filter by status")
	cmd.Flags().StringVarP(&user, "user", "u", "", "Filter by user who triggered the run")
	cmd.Flags().IntVarP(&limit, "limit", "L", 20, "Maximum number of runs to list")
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var jsonOut cmdutil.JSONFlags
	cmd := &cobra.Command{
		Use:   "view <run-id>",
		Short: "View a workflow run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			run, repo, err := resolveRun(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			jobs, err := api.ListRunJobs(cmd.Context(), client, repo, run.ID)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, map[string]any{"run": run, "jobs": jobs}, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			title := run.Title
			if title == "" {
				title = run.Name
			}
			fmt.Fprintf(ios.Out, "title:\t%s\n", title)
			fmt.Fprintf(ios.Out, "id:\t%d\n", run.ID)
			fmt.Fprintf(ios.Out, "status:\t%s\n", run.Status)
			fmt.Fprintf(ios.Out, "event:\t%s\n", run.Event)
			fmt.Fprintf(ios.Out, "ref:\t%s\n", run.Ref)
			fmt.Fprintf(ios.Out, "sha:\t%s\n", run.CommitSHA)
			if len(jobs) > 0 {
				fmt.Fprintln(ios.Out, "jobs:")
				for _, job := range jobs {
					fmt.Fprintf(ios.Out, "  %s\t%s\n", job.Status, job.Name)
				}
			}
			return nil
		},
	}
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdCancel(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "cancel <run-id>",
		Short: "Cancel a workflow run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			run, repo, err := resolveRun(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.CancelWorkflowRun(cmd.Context(), client, repo, run.ID); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Cancelled run %d\n", f.IOStreams.ColorScheme().SuccessIcon(), run.ID)
			return nil
		},
	}
}

func NewCmdRerun(f *cmdutil.Factory) *cobra.Command {
	var job int64
	cmd := &cobra.Command{
		Use:   "rerun <run-id>",
		Short: "Rerun a workflow run",
		Example: `  $ gv run rerun 2342661
  $ gv run rerun 2342661 --job 4593881`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			run, repo, err := resolveRun(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if job > 0 {
				err = api.RerunWorkflowJob(cmd.Context(), client, repo, job)
			} else {
				err = api.RerunWorkflowRun(cmd.Context(), client, repo, run.ID)
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Rerun requested for run %d\n", f.IOStreams.ColorScheme().SuccessIcon(), run.ID)
			return nil
		},
	}
	cmd.Flags().Int64Var(&job, "job", 0, "Rerun only this job id")
	return cmd
}

func NewCmdWatch(f *cmdutil.Factory) *cobra.Command {
	var interval time.Duration
	cmd := &cobra.Command{
		Use:   "watch <run-id>",
		Short: "Watch a run until it finishes",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			run, repo, err := resolveRun(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			ios := f.IOStreams
			last := ""
			for {
				if last != run.Status {
					fmt.Fprintf(ios.ErrOut, "%s %s\n", run.Status, run.Title)
					last = run.Status
				}
				if terminal(run.Status) {
					if strings.EqualFold(run.Status, "success") || strings.EqualFold(run.Status, "completed") {
						return nil
					}
					return fmt.Errorf("run %d finished with status %s", run.ID, run.Status)
				}
				select {
				case <-cmd.Context().Done():
					return cmd.Context().Err()
				case <-time.After(interval):
				}
				run, err = api.GetWorkflowRun(cmd.Context(), client, repo, run.ID)
				if err != nil {
					return err
				}
			}
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", 3*time.Second, "How often to poll")
	return cmd
}

func NewCmdDownload(f *cmdutil.Factory) *cobra.Command {
	var (
		name    string
		dir     string
		clobber bool
	)
	cmd := &cobra.Command{
		Use:   "download [<run-id>]",
		Short: "Download artifacts from a workflow run",
		Long: `Download artifact archives.

Without a run id, artifacts from the whole repository are considered.
--name selects one artifact. Files are zip archives, written into --dir.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			artifacts, err := api.ListArtifacts(cmd.Context(), client, repo, 0)
			if err != nil {
				return err
			}
			var runID int64
			if len(args) == 1 {
				run, _, err := resolveRun(cmd, f, args[0])
				if err != nil {
					return err
				}
				runID = run.ID
			}
			n := 0
			for i := range artifacts {
				a := &artifacts[i]
				if name != "" && a.Name != name {
					continue
				}
				if runID != 0 && a.WorkflowRun.ID != runID {
					continue
				}
				dest, err := cmdutil.SafeDest(dir, a.Name+".zip")
				if err != nil {
					return err
				}
				file, partial, err := cmdutil.CreatePartial(dest, clobber)
				if err != nil {
					return err
				}
				err = api.DownloadArtifact(cmd.Context(), client, repo, a.ID, file)
				closeErr := file.Close()
				if err != nil {
					_ = os.Remove(partial)
					return fmt.Errorf("downloading %s: %w", a.Name, err)
				}
				if closeErr != nil {
					_ = os.Remove(partial)
					return closeErr
				}
				if err := cmdutil.FinishPartial(partial, dest, clobber); err != nil {
					_ = os.Remove(partial)
					return err
				}
				fmt.Fprintf(f.IOStreams.ErrOut, "%s %s\n", f.IOStreams.ColorScheme().SuccessIcon(), dest)
				n++
			}
			if n == 0 {
				return fmt.Errorf("no artifacts matched")
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&name, "name", "n", "", "Download only the artifact with this name")
	cmd.Flags().StringVarP(&dir, "dir", "D", ".", "Directory to write files into")
	cmd.Flags().BoolVar(&clobber, "clobber", false, "Overwrite existing files")
	return cmd
}

func addJSON(cmd *cobra.Command, flags *cmdutil.JSONFlags) {
	cmd.Flags().BoolVar(&flags.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&flags.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&flags.Template, "template", "t", "", "Format the JSON output with a Go `template`")
}
