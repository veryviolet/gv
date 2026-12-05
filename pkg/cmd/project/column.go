package project

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

func NewCmdColumn(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "column <command>",
		Short: "Manage columns of a repository project",
	}
	cmd.AddCommand(NewCmdColumnCreate(f), NewCmdColumnEdit(f), NewCmdColumnDelete(f))
	return cmd
}

func NewCmdColumnCreate(f *cmdutil.Factory) *cobra.Command {
	var color string
	cmd := &cobra.Command{
		Use:     "create <project-id> <title>",
		Short:   "Add a column to a project",
		Example: `  $ gv project column create 12 Doing --color "#1D76DB"`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := parseID(args[0])
			if err != nil {
				return err
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.CreateProjectColumnRequest{Title: args[1]}
			if color != "" {
				in.Color = api.Ptr(color)
			}
			col, err := api.CreateProjectColumn(cmd.Context(), client, repo, projectID, in)
			if err != nil {
				return err
			}
			ok(f, "Created column #%d", col.ID)
			fmt.Fprintln(f.IOStreams.Out, col.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&color, "color", "", "Column color")
	return cmd
}

func NewCmdColumnEdit(f *cmdutil.Factory) *cobra.Command {
	var title, color string
	var sorting int64
	var makeDefault bool
	cmd := &cobra.Command{
		Use:   "edit <project-id> <column-id>",
		Short: "Edit a project column",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" && color == "" && !cmd.Flags().Changed("sorting") && !makeDefault {
				return cmdutil.FlagErrorf("specify --title, --color, --sorting or --default")
			}
			projectID, err := parseID(args[0])
			if err != nil {
				return err
			}
			columnID, err := parseID(args[1])
			if err != nil {
				return err
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.UpdateProjectColumnRequest{}
			if title != "" {
				in.Title = api.Ptr(title)
			}
			if color != "" {
				in.Color = api.Ptr(color)
			}
			if cmd.Flags().Changed("sorting") {
				in.Sorting = api.Ptr(sorting)
			}
			if makeDefault {
				in.Default = api.Ptr(true)
			}
			col, err := api.UpdateProjectColumn(cmd.Context(), client, repo, projectID, columnID, in)
			if err != nil {
				return err
			}
			ok(f, "Updated column #%d", col.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "New title")
	cmd.Flags().StringVar(&color, "color", "", "New color")
	cmd.Flags().Int64Var(&sorting, "sorting", 0, "Sort position")
	cmd.Flags().BoolVar(&makeDefault, "default", false, "Make this the default column")
	return cmd
}

func NewCmdColumnDelete(f *cmdutil.Factory) *cobra.Command {
	var yes, removeTasks bool
	var moveTo int64
	cmd := &cobra.Command{
		Use:   "delete <project-id> <column-id>",
		Short: "Delete a project column",
		Long: `Delete a project column.

--move-to moves the column's tasks into another column. --remove-tasks
removes them from the project. The API names these task_action and
move_status_id.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Changed distinguishes an explicit 0 or a negative id from an
			// omitted flag. Treating those as "do not move" would delete the
			// column and leave its tasks behind. Reject that before the
			// confirmation prompt and before any request.
			if cmd.Flags().Changed("move-to") && moveTo <= 0 {
				return cmdutil.FlagErrorf("--move-to must be a positive column id")
			}
			if removeTasks && cmd.Flags().Changed("move-to") {
				return cmdutil.FlagErrorf("pass either --move-to or --remove-tasks")
			}
			projectID, err := parseID(args[0])
			if err != nil {
				return err
			}
			columnID, err := parseID(args[1])
			if err != nil {
				return err
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := cmdutil.ConfirmExact(f.IOStreams, yes, fmt.Sprintf("column %d", columnID), args[1]); err != nil {
				return err
			}
			var taskAction *bool
			switch {
			case moveTo > 0:
				taskAction = api.Ptr(true)
			case removeTasks:
				taskAction = api.Ptr(false)
			}
			if err := api.DeleteProjectColumn(cmd.Context(), client, repo, projectID, columnID, taskAction, moveTo); err != nil {
				return err
			}
			ok(f, "Deleted column #%d", columnID)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Do not ask for confirmation")
	cmd.Flags().Int64Var(&moveTo, "move-to", 0, "Move tasks into this column id")
	cmd.Flags().BoolVar(&removeTasks, "remove-tasks", false, "Remove the column's tasks from the project")
	return cmd
}
