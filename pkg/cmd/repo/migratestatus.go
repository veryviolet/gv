package repo

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdMigrateStatus returns `gv repo migrate-status`.
func NewCmdMigrateStatus(f *cmdutil.Factory) *cobra.Command {
	var owner, name string
	cmd := &cobra.Command{
		Use:   "migrate-status",
		Short: "Show the status of a repository import",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if owner == "" || name == "" {
				return cmdutil.FlagErrorf("--owner and --name are required")
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			m, err := api.MigrationStatus(cmd.Context(), client, owner, name)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.Out, "status:\t%s\n", m.Status)
			return nil
		},
	}
	cmd.Flags().StringVar(&owner, "owner", "", "Owner of the imported repository")
	cmd.Flags().StringVar(&name, "name", "", "Name of the imported repository")
	return cmd
}
