package repo

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdMigrate returns `gv repo migrate`.
//
// GitVerse can import a repository from git, GitHub, Gitea or GitLab,
// including issues and pull requests. gh has no matching command.
func NewCmdMigrate(f *cmdutil.Factory) *cobra.Command {
	var (
		name, owner, description, sourceType, token, username, password string
		issues, pulls, releases, labels, milestones, closed, closedPRs  bool
		private                                                         bool
	)
	cmd := &cobra.Command{
		Use:     "migrate <source-url>",
		Short:   "Import a repository from another Git host",
		Example: `  $ gv repo migrate https://github.com/cli/cli.git --name cli --issues --pulls --source-type github --token "$GH_TOKEN"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return cmdutil.FlagErrorf("--name is required")
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.MigrateRepoRequest{SourceURL: args[0], Name: name}
			if owner != "" {
				in.Owner = api.Ptr(owner)
			}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			if sourceType != "" {
				in.SourceType = api.Ptr(sourceType)
			}
			if token != "" {
				in.SourceToken = api.Ptr(token)
			}
			if username != "" {
				in.SourceUsername = api.Ptr(username)
			}
			if password != "" {
				in.SourcePassword = api.Ptr(password)
			}
			if issues {
				in.Issues = api.Ptr(true)
			}
			if pulls {
				in.PullRequests = api.Ptr(true)
			}
			if releases {
				in.Releases = api.Ptr(true)
			}
			if labels {
				in.Labels = api.Ptr(true)
			}
			if milestones {
				in.Milestones = api.Ptr(true)
			}
			if closed {
				in.IncludeClosedIssues = api.Ptr(true)
			}
			if closedPRs {
				in.IncludeClosedPullRequests = api.Ptr(true)
			}
			if private {
				in.Private = api.Ptr(true)
			}
			m, err := api.MigrateRepository(cmd.Context(), client, in)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IOStreams.ErrOut, "%s Migration %s\n", f.IOStreams.ColorScheme().SuccessIcon(), m.Status)
			if m.Repository.FullName != "" {
				fmt.Fprintln(f.IOStreams.Out, m.Repository.FullName)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Name of the new repository")
	cmd.Flags().StringVar(&owner, "owner", "", "Owner of the new repository")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description")
	cmd.Flags().StringVar(&sourceType, "source-type", "", "Source kind: {git|github|gitea|gitlab}")
	cmd.Flags().StringVar(&token, "token", "", "Token for the source API")
	cmd.Flags().StringVar(&username, "username", "", "Username for the source")
	cmd.Flags().StringVar(&password, "password", "", "Password for the source")
	cmd.Flags().BoolVar(&issues, "issues", false, "Import issues")
	cmd.Flags().BoolVar(&pulls, "pulls", false, "Import pull requests")
	cmd.Flags().BoolVar(&releases, "releases", false, "Import releases")
	cmd.Flags().BoolVar(&labels, "labels", false, "Import labels")
	cmd.Flags().BoolVar(&milestones, "milestones", false, "Import milestones")
	cmd.Flags().BoolVar(&closed, "include-closed-issues", false, "Also import closed issues")
	cmd.Flags().BoolVar(&closedPRs, "include-closed-pulls", false, "Also import closed pull requests")
	cmd.Flags().BoolVar(&private, "private", false, "Make the new repository private")
	return cmd
}
