package repo

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdGroup returns `gv repo group`.
func NewCmdGroup(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "Show or set the repository group",
	}
	cmd.AddCommand(newGroupGet(f), newGroupSet(f))
	return cmd
}

func newGroupGet(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Show which group this repository belongs to",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			got, err := api.GetRepoGroupAssignment(cmd.Context(), client, repo)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.Out, "%s\t%d\n", got.Group.Path, got.Group.ID)
			return nil
		},
	}
}

func newGroupSet(f *cmdutil.Factory) *cobra.Command {
	var root bool
	cmd := &cobra.Command{
		Use:   "set [<group-id>]",
		Short: "Move this repository into a group",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if root == (len(args) == 1) {
				return cmdutil.FlagErrorf("pass a group id or --root")
			}
			var id *int64
			if len(args) == 1 {
				n, err := strconv.ParseInt(args[0], 10, 64)
				if err != nil || n <= 0 {
					return cmdutil.FlagErrorf("invalid group id %q", args[0])
				}
				id = &n
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			got, err := api.SetRepoGroupAssignment(cmd.Context(), client, repo, id)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Group is %s\n", f.IOStreams.ColorScheme().SuccessIcon(), got.Group.Path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&root, "root", false, "Move the repository to the organization root")
	return cmd
}
