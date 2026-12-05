package issue

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdDelete returns `gv issue delete`.
//
// The API deletes by internal id through the bulk endpoint. The command
// resolves the number the user typed, then deletes that one id.
func NewCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <number>",
		Short: "Delete an issue",
		Long: `Delete an issue. This cannot be undone.

Interactively you are asked to retype the issue number. In scripts, pass --yes.`,
		Example: `  $ gv issue delete 12 --yes`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			issue, repo, err := resolveIssue(cmd.Context(), f, args[0])
			if err != nil {
				return err
			}
			ios := f.IOStreams
			cs := ios.ColorScheme()
			want := fmt.Sprintf("#%d", issue.Number)
			if !yes {
				if !ios.CanPrompt() {
					return cmdutil.FlagErrorf("--yes is required when not running interactively")
				}
				fmt.Fprintf(ios.ErrOut, "%s This will permanently delete %s.\n", cs.WarningIcon(), cs.Bold(want))
				fmt.Fprintf(ios.ErrOut, "Type %s to confirm: ", cs.Bold(want))
				scanner := bufio.NewScanner(ios.In)
				if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != want {
					fmt.Fprintf(ios.ErrOut, "%s Nothing was deleted.\n", cs.FailureIcon())
					return cmdutil.ErrCancel
				}
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DeleteIssue(cmd.Context(), client, repo, issue.ID); err != nil {
				return err
			}
			fmt.Fprintf(ios.ErrOut, "%s Deleted %s\n", cs.SuccessIcon(), cs.Bold(want))
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip the confirmation prompt")
	return cmd
}
