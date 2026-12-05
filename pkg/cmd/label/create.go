package label

import (
	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdCreate returns `gv label create`.
func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		color       string
		description string
		force       bool
		exclusive   bool
	)
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a label",
		Long: `Create a label.

The color is a 6 digit hex value. When it is omitted, one is chosen from a
fixed palette so the command matches gh, which does not require a color.
--force updates the color and description when the label already exists.`,
		Example: `  $ gv label create bug --description "Something isn't working" --color E99695
  $ gv label create bug --force --color B60205`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			color, err := normalizeColor(color)
			if err != nil {
				return err
			}
			if color == "" {
				color = defaultColor(name)
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if force {
				in := api.EditLabelOptionRequest{Color: api.Ptr(color)}
				if description != "" {
					in.Description = api.Ptr(description)
				}
				if exclusive {
					in.Exclusive = api.Ptr(true)
				}
				if _, err := api.UpdateLabel(cmd.Context(), client, repo, name, in); err != nil {
					if !api.IsNotFound(err) {
						return err
					}
				} else {
					printCreated(f, name)
					return nil
				}
			}
			in := api.CreateLabelOptionRequest{Name: name, Color: color}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			if exclusive {
				in.Exclusive = api.Ptr(true)
			}
			if _, err := api.CreateLabel(cmd.Context(), client, repo, in); err != nil {
				return err
			}
			printCreated(f, name)
			return nil
		},
	}
	cmd.Flags().StringVarP(&color, "color", "c", "", "Color of the label, as hex")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description of the label")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Update the label if it already exists")
	cmd.Flags().BoolVar(&exclusive, "exclusive", false, "Exclusive label; the name must be scope/value")
	return cmd
}
