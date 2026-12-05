package pr

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdComment returns `gv pr comment`.
//
// GitVerse stores the conversation on the issue endpoint, the same way GitHub
// does, so this is `gh pr comment`: a comment on the pull request, not a
// review comment attached to a diff line.
func NewCmdComment(f *cmdutil.Factory) *cobra.Command {
	var body, bodyFile string
	cmd := &cobra.Command{
		Use:   "comment [<number>]",
		Short: "Add a comment to a pull request",
		Example: `  $ gv pr comment --body "LGTM"
  $ gv pr comment 12 --body-file notes.md`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if body != "" && bodyFile != "" {
				return cmdutil.FlagErrorf("specify only one of --body or --body-file")
			}
			text, err := cmdutil.ReadBody(f.IOStreams, body, bodyFile)
			if err != nil {
				return err
			}
			if text == "" {
				return cmdutil.FlagErrorf("the comment body is empty")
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
			comment, err := api.CreateIssueComment(cmd.Context(), client, repo, int(pull.Number), api.CreateIssueCommentRequest{Body: text})
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Added comment to #%d\n", f.IOStreams.ColorScheme().SuccessIcon(), pull.Number)
			if comment.HTMLURL != "" {
				fmt.Fprintln(f.IOStreams.Out, comment.HTMLURL)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&body, "body", "b", "", "Comment body")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the body from `file` (use \"-\" for stdin)")
	return cmd
}
