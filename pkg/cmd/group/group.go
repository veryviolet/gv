// Package group implements `gv group`, GitVerse repository groups.
//
// Groups are folders of repositories inside an organization. GitHub has no
// equivalent, so the command follows the API rather than gh: a tree, a group
// addressed by id or path, and grants of read, write or admin.
package group

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdGroup returns the `gv group` command group.
func NewCmdGroup(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "group <command>",
		Aliases: []string{"groups"},
		Short:   "Work with repository groups",
		Long: `Work with GitVerse repository groups.

A group belongs to an organization and can contain repositories and nested
groups. The first argument of every command is the organization login.

The published specification describes these endpoints. On 2026-12-05 the live
API answered VALIDATION_ERROR to every call, so a failure here is the
platform, not a missing flag.`,
	}
	cmd.AddCommand(newTree(f), newView(f), newCreate(f), newEdit(f), newDelete(f), newGrant(f))
	return cmd
}

func newTree(f *cmdutil.Factory) *cobra.Command {
	var parent int64
	cmd := &cobra.Command{
		Use:     "tree <org>",
		Aliases: []string{"list", "ls"},
		Short:   "List one level of repository groups",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			tree, err := api.ListRepoGroupTree(cmd.Context(), client, args[0], parent)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if len(tree.Groups) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No groups at this level.")
				}
				return nil
			}
			for _, g := range tree.Groups {
				fmt.Fprintf(ios.Out, "%d\t%s\t%s\n", g.ID, g.Path, g.DisplayName)
			}
			return nil
		},
	}
	cmd.Flags().Int64Var(&parent, "parent", 0, "List the children of this group id")
	return cmd
}

func newView(f *cmdutil.Factory) *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "view <org> [<id>]",
		Short: "Show a repository group",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			var g *api.RepoGroup
			switch {
			case path != "":
				g, err = api.GetRepoGroupByPath(cmd.Context(), client, args[0], path)
			case len(args) == 2:
				var id int64
				id, err = parseID(args[1])
				if err != nil {
					return err
				}
				g, err = api.GetRepoGroup(cmd.Context(), client, args[0], id)
			default:
				return cmdutil.FlagErrorf("pass a group id or --path")
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.Out, "id:\t%d\nname:\t%s\npath:\t%s\ndisplay:\t%s\nprivate:\t%t\n",
				g.ID, g.Name, g.Path, g.DisplayName, g.Private)
			if g.Description != "" {
				fmt.Fprintf(f.IOStreams.Out, "description:\t%s\n", g.Description)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "Group path, for example platform/api")
	return cmd
}

func newCreate(f *cmdutil.Factory) *cobra.Command {
	var display, description string
	var parent int64
	var private bool
	cmd := &cobra.Command{
		Use:   "create <org> <name>",
		Short: "Create a repository group",
		Example: `  $ gv group create acme platform --display-name "Platform"
  $ gv group create acme api --parent 12 --private`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if display == "" {
				display = args[1]
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.RepoGroupWrite{Name: args[1], DisplayName: display, Description: description, Private: api.Ptr(private)}
			if parent > 0 {
				in.ParentID = api.Ptr(parent)
			}
			g, err := api.CreateRepoGroup(cmd.Context(), client, args[0], in)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Created group %d\n", f.IOStreams.ColorScheme().SuccessIcon(), g.ID)
			fmt.Fprintln(f.IOStreams.Out, g.Path)
			return nil
		},
	}
	cmd.Flags().StringVar(&display, "display-name", "", "Name shown in the interface")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description")
	cmd.Flags().Int64Var(&parent, "parent", 0, "Parent group id")
	cmd.Flags().BoolVar(&private, "private", false, "Make the group private")
	return cmd
}

func newEdit(f *cmdutil.Factory) *cobra.Command {
	var name, display, description string
	var parent int64
	var private bool
	var privateSet bool
	cmd := &cobra.Command{
		Use:   "edit <org> <id>",
		Short: "Edit a repository group",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[1])
			if err != nil {
				return err
			}
			if name == "" && display == "" && description == "" && parent == 0 && !privateSet {
				return cmdutil.FlagErrorf("specify a field to change")
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.RepoGroupWrite{Name: name, DisplayName: display, Description: description}
			if parent > 0 {
				in.ParentID = api.Ptr(parent)
			}
			if privateSet {
				in.Private = api.Ptr(private)
			}
			g, err := api.UpdateRepoGroup(cmd.Context(), client, args[0], id, in)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Updated group %s\n", f.IOStreams.ColorScheme().SuccessIcon(), g.Path)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New address name")
	cmd.Flags().StringVar(&display, "display-name", "", "New display name")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New description")
	cmd.Flags().Int64Var(&parent, "parent", 0, "New parent group id")
	cmd.Flags().BoolVar(&private, "private", false, "Visibility; pass --private=false to make it public")
	cmd.Flags().Lookup("private").NoOptDefVal = "true"
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		privateSet = cmd.Flags().Changed("private")
		return nil
	}
	return cmd
}

func newDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <org> <id>",
		Short: "Delete a repository group",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("--yes is required when not running interactively")
			}
			id, err := parseID(args[1])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DeleteRepoGroup(cmd.Context(), client, args[0], id); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Deleted group %d\n", f.IOStreams.ColorScheme().SuccessIcon(), id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Do not ask for confirmation")
	return cmd
}

func newGrant(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grant <command>",
		Short: "Manage who can access a repository group",
	}
	cmd.AddCommand(newGrantList(f), newGrantAdd(f), newGrantDelete(f))
	return cmd
}

func newGrantList(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "list <org> <group-id>",
		Short: "List grants on a group",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[1])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			items, err := api.ListRepoGroupGrants(cmd.Context(), client, args[0], id)
			if err != nil {
				return err
			}
			for _, item := range items {
				fmt.Fprintf(f.IOStreams.Out, "%s\t%s\t%s\n", item.Subject.Type, item.Subject.Name, item.GroupAccessMode)
			}
			return nil
		},
	}
}

func newGrantAdd(f *cmdutil.Factory) *cobra.Command {
	var subjectType, access string
	var subjectID int64
	cmd := &cobra.Command{
		Use:     "add <org> <group-id>",
		Short:   "Grant a user or a team access to a group",
		Example: `  $ gv group grant add acme 12 --subject-type user --subject-id 34 --access write`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if subjectID <= 0 || (subjectType != "user" && subjectType != "team") {
				return cmdutil.FlagErrorf("--subject-type must be user or team, and --subject-id is required")
			}
			switch access {
			case "read", "write", "admin":
			default:
				return cmdutil.FlagErrorf("--access must be read, write or admin")
			}
			id, err := parseID(args[1])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			grant, inv, err := api.CreateRepoGroupGrant(cmd.Context(), client, args[0], id, api.RepoGroupGrantWrite{
				SubjectType: subjectType, SubjectID: subjectID, AccessMode: access,
			})
			if err != nil {
				return err
			}
			if inv != nil {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Invited %s\n", f.IOStreams.ColorScheme().SuccessIcon(), inv.InviteeLogin)
				return nil
			}
			mode := access
			if grant != nil && grant.AccessMode != "" {
				mode = grant.AccessMode
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Granted %s\n", f.IOStreams.ColorScheme().SuccessIcon(), mode)
			return nil
		},
	}
	cmd.Flags().StringVar(&subjectType, "subject-type", "user", "user or team")
	cmd.Flags().Int64Var(&subjectID, "subject-id", 0, "Numeric id of the user or team")
	cmd.Flags().StringVar(&access, "access", "read", "Access mode: {read|write|admin}")
	return cmd
}

func newGrantDelete(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <org> <group-id> <grant-id>",
		Short: "Remove a grant",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			groupID, err := parseID(args[1])
			if err != nil {
				return err
			}
			grantID, err := parseID(args[2])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DeleteRepoGroupGrant(cmd.Context(), client, args[0], groupID, grantID); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Removed grant %d\n", f.IOStreams.ColorScheme().SuccessIcon(), grantID)
			return nil
		},
	}
}

func parseID(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, cmdutil.FlagErrorf("invalid id %q", s)
	}
	return n, nil
}
