package label

import (
	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdEdit returns `gv label edit`.
func NewCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var (
		color       string
		description string
		name        string
		exclusive   bool
	)
	cmd := &cobra.Command{
		Use:   "edit <name>",
		Short: "Edit a label",
		Example: `  $ gv label edit bug --color B60205
  $ gv label edit bug --name defect`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			color, err := normalizeColor(color)
			if err != nil {
				return err
			}
			if color == "" && description == "" && name == "" && !cmd.Flags().Changed("exclusive") {
				return cmdutil.FlagErrorf("specify at least one of --color, --description, --name or --exclusive")
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.EditLabelOptionRequest{}
			if color != "" {
				in.Color = api.Ptr(color)
			}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			if name != "" {
				in.Name = api.Ptr(name)
			}
			if cmd.Flags().Changed("exclusive") {
				in.Exclusive = api.Ptr(exclusive)
			}
			if _, err := api.UpdateLabel(cmd.Context(), client, repo, args[0], in); err != nil {
				return err
			}
			shown := args[0]
			if name != "" {
				shown = name
			}
			printCreated(f, shown)
			return nil
		},
	}
	cmd.Flags().StringVarP(&color, "color", "c", "", "New color, as hex")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New description")
	cmd.Flags().StringVarP(&name, "name", "n", "", "New name")
	cmd.Flags().BoolVar(&exclusive, "exclusive", false, "Whether the label is exclusive (scope/value)")
	return cmd
}
