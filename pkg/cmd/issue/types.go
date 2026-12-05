package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdTypes returns `gv issue types`.
//
// Issue types belong to an organization. GitHub issues have no such catalog.
func NewCmdTypes(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "types <org>",
		Short: "List an organization's issue types",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			items, err := api.ListIssueTypes(cmd.Context(), client, args[0])
			if err != nil {
				return err
			}
			if len(items) == 0 {
				if f.IOStreams.IsStdoutTTY() {
					fmt.Fprintln(f.IOStreams.ErrOut, "No issue types found.")
				}
				return nil
			}
			for _, it := range items {
				fmt.Fprintf(f.IOStreams.Out, "%s\t%s\n", it.Code, it.Name)
			}
			return nil
		},
	}
}

// attach is wired from issue.go.
func newAttach(f *cmdutil.Factory) *cobra.Command {
	var remove int64
	cmd := &cobra.Command{
		Use:   "attach <number> [<file>...]",
		Short: "Attach files to an issue",
		Example: `  $ gv issue attach 12 screenshot.png
  $ gv issue attach 12 --delete 34`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			issue, repo, err := resolveIssue(cmd.Context(), f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if remove > 0 {
				if err := api.DeleteIssueAttachment(cmd.Context(), client, repo, int(issue.Number), remove); err != nil {
					return err
				}
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Removed attachment %d\n", f.IOStreams.ColorScheme().SuccessIcon(), remove)
				return nil
			}
			if len(args) < 2 {
				return cmdutil.FlagErrorf("pass a file to upload, or --delete")
			}
			for _, path := range args[1:] {
				if _, err := api.UploadIssueAttachment(cmd.Context(), client, repo, int(issue.Number), path); err != nil {
					return fmt.Errorf("uploading %s: %w", path, err)
				}
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Uploaded %s\n", f.IOStreams.ColorScheme().SuccessIcon(), path)
			}
			return nil
		},
	}
	cmd.Flags().Int64Var(&remove, "delete", 0, "Delete the attachment with this id")
	return cmd
}
