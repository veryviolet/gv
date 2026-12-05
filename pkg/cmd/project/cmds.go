package project

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/tableprinter"
)

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List projects in a repository",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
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
			items, err := api.ListProjects(cmd.Context(), client, repo, limit)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, items, jsonOut.JQ, jsonOut.Template)
			}
			return table(f, items, []string{"id", "title", "state"}, func(tp *tableprinter.TablePrinter, p *api.Project) {
				tp.AddField(fmt.Sprintf("%d", p.ID), tableprinter.WithTruncate(false))
				tp.AddField(p.Title, tableprinter.WithTruncate(true))
				tp.AddField(strings.ToLower(p.State), tableprinter.WithTruncate(false))
			})
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of projects to list")
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var jsonOut cmdutil.JSONFlags
	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			id, err := parseID(args[0])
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
			p, err := api.GetProject(cmd.Context(), client, repo, id)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, p, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			fmt.Fprintf(ios.Out, "title:\t%s\n", p.Title)
			fmt.Fprintf(ios.Out, "id:\t%d\n", p.ID)
			fmt.Fprintf(ios.Out, "state:\t%s\n", strings.ToLower(p.State))
			if p.Description != "" {
				fmt.Fprintf(ios.Out, "--\n%s\n", p.Description)
			}
			if len(p.Columns) > 0 {
				fmt.Fprintln(ios.Out, "columns:")
				for _, col := range p.Columns {
					fmt.Fprintf(ios.Out, "  %d\t%s\n", col.ID, col.Title)
				}
			}
			return nil
		},
	}
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var description string
	cmd := &cobra.Command{
		Use:     "create <title>",
		Short:   "Create a project",
		Example: `  $ gv project create "Roadmap" --description "This quarter"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			in := api.CreateProjectRequest{Title: args[0]}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			p, err := api.CreateProject(cmd.Context(), client, repo, in)
			if err != nil {
				return err
			}
			ok(f, "Created project #%d", p.ID)
			fmt.Fprintln(f.IOStreams.Out, p.ID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description")
	return cmd
}

func NewCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var title, description string
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" && description == "" {
				return cmdutil.FlagErrorf("specify --title or --description")
			}
			id, err := parseID(args[0])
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
			in := api.UpdateProjectRequest{}
			if title != "" {
				in.Title = api.Ptr(title)
			}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			if _, err := api.UpdateProject(cmd.Context(), client, repo, id, in); err != nil {
				return err
			}
			ok(f, "Updated project #%d", id)
			return nil
		},
	}
	cmd.Flags().StringVarP(&title, "title", "t", "", "New title")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New description")
	return cmd
}

func NewCmdClose(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "close <id>",
		Short: "Close a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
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
			if _, err := api.UpdateProject(cmd.Context(), client, repo, id, api.UpdateProjectRequest{State: api.Ptr("closed")}); err != nil {
				return err
			}
			ok(f, "Closed project #%d", id)
			return nil
		},
	}
}

func NewCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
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
			if err := cmdutil.ConfirmExact(f.IOStreams, yes, fmt.Sprintf("project %d", id), args[0]); err != nil {
				return err
			}
			if err := api.DeleteProject(cmd.Context(), client, repo, id); err != nil {
				return err
			}
			ok(f, "Deleted project #%d", id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Do not ask for confirmation")
	return cmd
}

func NewCmdItemList(f *cmdutil.Factory) *cobra.Command {
	var (
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:   "item-list <id>",
		Short: "List items in a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			id, err := parseID(args[0])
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
			items, err := api.ListProjectItems(cmd.Context(), client, repo, id, limit)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, items, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintln(ios.ErrOut, "No items found.")
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("item", "type", "title")
			for i := range items {
				it := &items[i]
				tp.AddField(fmt.Sprintf("%d", it.ID), tableprinter.WithTruncate(false))
				tp.AddField(it.ContentType, tableprinter.WithColor(cs.Gray), tableprinter.WithTruncate(false))
				title := it.Content.Title
				if it.Content.Number > 0 {
					title = fmt.Sprintf("#%d %s", it.Content.Number, title)
				}
				tp.AddField(title, tableprinter.WithTruncate(true))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of items to list")
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdItemAdd(f *cmdutil.Factory) *cobra.Command {
	var issueN, prN int
	cmd := &cobra.Command{
		Use:   "item-add <id>",
		Short: "Add an issue or pull request to a project",
		Example: `  $ gv project item-add 3 --issue 12
  $ gv project item-add 3 --pr 4`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (issueN == 0 && prN == 0) || (issueN != 0 && prN != 0) {
				return cmdutil.FlagErrorf("specify exactly one of --issue or --pr")
			}
			id, err := parseID(args[0])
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
			in := api.CreateProjectItemRequest{
				Owner: api.Ptr(repo.RepoOwner()),
				Repo:  api.Ptr(repo.RepoName()),
			}
			if issueN != 0 {
				in.Type = "Issue"
				in.Number = api.Ptr(int64(issueN))
			} else {
				in.Type = "PullRequest"
				in.Number = api.Ptr(int64(prN))
			}
			if err := api.AddProjectItem(cmd.Context(), client, repo, id, in); err != nil {
				return err
			}
			ok(f, "Added item to project #%d", id)
			return nil
		},
	}
	cmd.Flags().IntVar(&issueN, "issue", 0, "Issue number to add")
	cmd.Flags().IntVar(&prN, "pr", 0, "Pull request number to add")
	return cmd
}

func NewCmdItemDelete(f *cmdutil.Factory) *cobra.Command {
	var item int64
	cmd := &cobra.Command{
		Use:     "item-delete <id>",
		Short:   "Delete an item from a project",
		Example: `  $ gv project item-delete 3 --item 18`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if item <= 0 {
				return cmdutil.FlagErrorf("--item is required")
			}
			id, err := parseID(args[0])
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
			if err := api.DeleteProjectItem(cmd.Context(), client, repo, id, item); err != nil {
				return err
			}
			ok(f, "Deleted item %d from project #%d", item, id)
			return nil
		},
	}
	cmd.Flags().Int64Var(&item, "item", 0, "Item id to delete")
	return cmd
}

func table(f *cmdutil.Factory, items []api.Project, header []string, row func(*tableprinter.TablePrinter, *api.Project)) error {
	ios := f.IOStreams
	if len(items) == 0 {
		if ios.IsStdoutTTY() {
			fmt.Fprintln(ios.ErrOut, "No projects found.")
		}
		return nil
	}
	tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
	tp.HeaderRow(header...)
	for i := range items {
		row(tp, &items[i])
		tp.EndRow()
	}
	return tp.Render()
}

func addJSON(cmd *cobra.Command, f *cmdutil.JSONFlags) {
	cmd.Flags().BoolVar(&f.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&f.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&f.Template, "template", "t", "", "Format the JSON output with a Go `template`")
}
