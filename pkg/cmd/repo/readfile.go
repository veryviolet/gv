package repo

import (
	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdReadFile returns `gv repo read-file`, following `gh repo read-file`.
func NewCmdReadFile(f *cmdutil.Factory) *cobra.Command {
	var ref, kind string
	cmd := &cobra.Command{
		Use:   "read-file <path>",
		Short: "Read a file from a repository",
		Long: `Print a file from the repository.

By default the file is read from the repository's default branch. --ref names
a branch, tag or commit; --ref-type says which of those it is.`,
		Example: `  $ gv repo read-file README.md
  $ gv repo read-file README.md --ref v0.3.2 --ref-type tag`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := cmdutil.RepoFromArg(f, "")
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if ref == "" {
				remote, err := api.GetRepository(cmd.Context(), client, repo)
				if err != nil {
					return err
				}
				ref = remote.DefaultBranch
				kind = "branch"
				if ref == "" {
					return cmdutil.FlagErrorf("the repository has no default branch; pass --ref")
				}
			}
			return api.WriteRawFile(cmd.Context(), client, repo, kind, ref, args[0], f.IOStreams.Out)
		},
	}
	cmd.Flags().StringVar(&ref, "ref", "", "Branch, tag or commit to read from")
	cmd.Flags().StringVar(&kind, "ref-type", "branch", "What --ref is: {branch|tag|commit}")
	return cmd
}
