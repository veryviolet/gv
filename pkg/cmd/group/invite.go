package group

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

func newInvitation(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "invitation <command>",
		Aliases: []string{"invitations"},
		Short:   "Manage repository group invitations",
		Long: `Manage repository group invitations.

list without --group shows invitations addressed to you. list --group shows
invitations that group has sent. accept and decline act on an invitation
addressed to you. cancel withdraws one the group has sent.`,
	}
	cmd.AddCommand(newInvitationList(f), newInvitationAccept(f), newInvitationDecline(f), newInvitationCancel(f))
	return cmd
}

func newInvitationList(f *cmdutil.Factory) *cobra.Command {
	var groupID int64
	cmd := &cobra.Command{
		Use:     "list <org>",
		Aliases: []string{"ls"},
		Short:   "List repository group invitations",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// An explicit --group selects outgoing invitations. Zero and
			// negative values are not "no flag": that would list the
			// caller's own invitations instead.
			if cmd.Flags().Changed("group") && groupID <= 0 {
				return cmdutil.FlagErrorf("--group must be a positive group id")
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			var items []api.RepoGroupInvitation
			if cmd.Flags().Changed("group") {
				items, err = api.ListRepoGroupInvitations(cmd.Context(), client, args[0], groupID, 0)
			} else {
				items, err = api.ListMyRepoGroupInvitations(cmd.Context(), client, args[0], 0)
			}
			if err != nil {
				return err
			}
			for _, item := range items {
				fmt.Fprintf(f.IOStreams.Out, "%d\t%s\t%s\t%s\n", item.ID, item.InviteeLogin, item.AccessMode, item.GroupName)
			}
			return nil
		},
	}
	cmd.Flags().Int64Var(&groupID, "group", 0, "List invitations sent by this group id")
	return cmd
}

func newInvitationAccept(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "accept <org> <invitation-id>",
		Short: "Accept a repository group invitation",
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
			if err := api.AcceptRepoGroupInvitation(cmd.Context(), client, args[0], id); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Accepted invitation %d\n", f.IOStreams.ColorScheme().SuccessIcon(), id)
			return nil
		},
	}
}

func newInvitationDecline(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "decline <org> <invitation-id>",
		Short: "Decline a repository group invitation",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[1])
			if err != nil {
				return err
			}
			if err := cmdutil.ConfirmExact(f.IOStreams, yes, fmt.Sprintf("invitation %d", id), args[1]); err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DeclineRepoGroupInvitation(cmd.Context(), client, args[0], id); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Declined invitation %d\n", f.IOStreams.ColorScheme().SuccessIcon(), id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Do not ask for confirmation")
	return cmd
}

func newInvitationCancel(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "cancel <org> <group-id> <invitation-id>",
		Short: "Cancel an invitation a group has sent",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			groupID, err := parseID(args[1])
			if err != nil {
				return err
			}
			id, err := parseID(args[2])
			if err != nil {
				return err
			}
			if err := cmdutil.ConfirmExact(f.IOStreams, yes, fmt.Sprintf("invitation %d", id), args[2]); err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.CancelRepoGroupInvitation(cmd.Context(), client, args[0], groupID, id); err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Cancelled invitation %d\n", f.IOStreams.ColorScheme().SuccessIcon(), id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Do not ask for confirmation")
	return cmd
}
