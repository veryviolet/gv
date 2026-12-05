package pr

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdReview returns `gv pr review`, with the same flags as `gh pr review`.
func NewCmdReview(f *cmdutil.Factory) *cobra.Command {
	var (
		approve  bool
		comment  bool
		request  bool
		body     string
		bodyFile string
	)
	cmd := &cobra.Command{
		Use:   "review [<number>]",
		Short: "Add a review to a pull request",
		Long: `Add a review to a pull request.

Exactly one of --approve, --comment or --request-changes is required.
Without a number, the pull request for the current branch is reviewed.`,
		Example: `  $ gv pr review --approve
  $ gv pr review 123 --request-changes --body "needs a test"`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := 0
			if approve {
				n++
			}
			if comment {
				n++
			}
			if request {
				n++
			}
			if n != 1 {
				return cmdutil.FlagErrorf("specify exactly one of --approve, --comment or --request-changes")
			}
			if body != "" && bodyFile != "" {
				return cmdutil.FlagErrorf("specify only one of --body or --body-file")
			}
			text, err := cmdutil.ReadBody(f.IOStreams, body, bodyFile)
			if err != nil {
				return err
			}
			if (comment || request) && text == "" {
				return cmdutil.FlagErrorf("a body is required with --comment and --request-changes")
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
			event := "COMMENT"
			switch {
			case approve:
				event = "APPROVED"
			case request:
				event = "REQUEST_CHANGES"
			}
			in := api.CreatePullReviewOptionsRequest{Event: api.ReviewStateTypeRequest(api.Ptr(event))}
			if text != "" {
				in.Body = api.Ptr(text)
			}
			review, err := api.CreatePullReview(cmd.Context(), client, repo, int(pull.Number), in)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Reviewed #%d\n", f.IOStreams.ColorScheme().SuccessIcon(), pull.Number)
			if review.HTMLURL != "" {
				fmt.Fprintln(f.IOStreams.Out, review.HTMLURL)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&approve, "approve", "a", false, "Approve the pull request")
	cmd.Flags().BoolVarP(&comment, "comment", "c", false, "Comment on the pull request")
	cmd.Flags().BoolVarP(&request, "request-changes", "r", false, "Request changes on the pull request")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Body of the review")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the body from `file` (use \"-\" for stdin)")
	return cmd
}
