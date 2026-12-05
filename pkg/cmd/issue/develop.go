package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdDevelop returns `gv issue develop`.
//
// gh issue develop creates a branch. GitVerse's endpoint attaches branches
// and pull requests that already exist, so this command lists, attaches and
// detaches those links.
func NewCmdDevelop(f *cmdutil.Factory) *cobra.Command {
	var (
		list         bool
		branch       string
		pull         int
		removeBranch string
		removePull   int
	)
	cmd := &cobra.Command{
		Use:   "develop <number>",
		Short: "Manage branches and pull requests linked to an issue",
		Example: `  $ gv issue develop 12 --list
  $ gv issue develop 12 --branch feature
  $ gv issue develop 12 --pull 4
  $ gv issue develop 12 --remove-branch feature`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			issue, repo, err := resolveIssue(cmd.Context(), f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			number := int(issue.Number)
			switch {
			case branch != "":
				_, err = api.AddIssueDevelopment(ctx, client, repo, number, api.IssueDevelopmentRequest{
					Branches: []api.IssueDevelopmentBranchRequest{{Name: branch}},
				})
			case pull != 0:
				_, err = api.AddIssueDevelopment(ctx, client, repo, number, api.IssueDevelopmentRequest{
					Pulls: []api.IssueDevelopmentPullRequest{{Number: int64(pull)}},
				})
			case removeBranch != "":
				err = api.RemoveIssueDevelopment(ctx, client, repo, number, api.IssueDevelopmentRequest{
					Branches: []api.IssueDevelopmentBranchRequest{{Name: removeBranch}},
				})
			case removePull != 0:
				err = api.RemoveIssueDevelopment(ctx, client, repo, number, api.IssueDevelopmentRequest{
					Pulls: []api.IssueDevelopmentPullRequest{{Number: int64(removePull)}},
				})
			default:
				list = true
			}
			if err != nil {
				return err
			}
			if !list && branch == "" && pull == 0 && removeBranch == "" && removePull == 0 {
				return nil
			}
			if branch != "" || pull != 0 || removeBranch != "" || removePull != 0 {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Updated links for #%d\n", f.IOStreams.ColorScheme().SuccessIcon(), issue.Number)
				if !list {
					return nil
				}
			}
			dev, err := api.GetIssueDevelopment(ctx, client, repo, number)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if len(dev.Branches) == 0 && len(dev.Pulls) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintf(ios.ErrOut, "No branches or pull requests linked to #%d.\n", issue.Number)
				}
				return nil
			}
			for _, b := range dev.Branches {
				fmt.Fprintf(ios.Out, "branch\t%s\n", b.Name)
			}
			for _, p := range dev.Pulls {
				fmt.Fprintf(ios.Out, "pull\t#%d\t%s\n", p.Number, p.Title)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&list, "list", "l", false, "List linked branches and pull requests")
	cmd.Flags().StringVarP(&branch, "branch", "b", "", "Attach this branch")
	cmd.Flags().IntVar(&pull, "pull", 0, "Attach this pull request number")
	cmd.Flags().StringVar(&removeBranch, "remove-branch", "", "Detach this branch")
	cmd.Flags().IntVar(&removePull, "remove-pull", 0, "Detach this pull request number")
	return cmd
}
