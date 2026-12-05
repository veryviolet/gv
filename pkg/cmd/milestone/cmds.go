package milestone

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
		state   string
		limit   int
		jsonOut cmdutil.JSONFlags
	)
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List milestones",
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
			items, err := api.ListMilestones(cmd.Context(), client, repo, state, limit)
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, items, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			if len(items) == 0 {
				if ios.IsStdoutTTY() {
					fmt.Fprintf(ios.ErrOut, "No %s milestones found.\n", state)
				}
				return nil
			}
			cs := ios.ColorScheme()
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.HeaderRow("title", "state", "open", "closed", "due")
			for i := range items {
				m := &items[i]
				tp.AddField(m.Title, tableprinter.WithColor(cs.Bold), tableprinter.WithTruncate(true))
				tp.AddField(strings.ToLower(m.State), tableprinter.WithTruncate(false))
				tp.AddField(fmt.Sprintf("%d", m.OpenIssues), tableprinter.WithTruncate(false))
				tp.AddField(fmt.Sprintf("%d", m.ClosedIssues), tableprinter.WithTruncate(false))
				tp.AddField(m.DueOn, tableprinter.WithTruncate(false))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().StringVarP(&state, "state", "s", "open", "Filter by state: {open|closed|all}")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of milestones to list")
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	var jsonOut cmdutil.JSONFlags
	cmd := &cobra.Command{
		Use:   "view <title>",
		Short: "Show a milestone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := jsonOut.Validate(); err != nil {
				return err
			}
			m, _, err := resolve(cmd, f, args[0])
			if err != nil {
				return err
			}
			if jsonOut.Enabled() {
				return cmdutil.PrintJSON(f.IOStreams, m, jsonOut.JQ, jsonOut.Template)
			}
			ios := f.IOStreams
			fmt.Fprintf(ios.Out, "title:\t%s\n", m.Title)
			fmt.Fprintf(ios.Out, "state:\t%s\n", strings.ToLower(m.State))
			fmt.Fprintf(ios.Out, "open:\t%d\n", m.OpenIssues)
			fmt.Fprintf(ios.Out, "closed:\t%d\n", m.ClosedIssues)
			if m.DueOn != "" {
				fmt.Fprintf(ios.Out, "due:\t%s\n", m.DueOn)
			}
			if body := strings.TrimSpace(m.Description); body != "" {
				fmt.Fprintf(ios.Out, "--\n%s\n", body)
			}
			return nil
		},
	}
	addJSON(cmd, &jsonOut)
	return cmd
}

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var description, due string
	cmd := &cobra.Command{
		Use:     "create <title>",
		Short:   "Create a milestone",
		Example: `  $ gv milestone create "v0.4" --description "Next release" --due 2026-12-31`,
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
			in := api.CreateMilestoneOptionRequest{Title: args[0]}
			if description != "" {
				in.Description = api.Ptr(description)
			}
			if due != "" {
				in.DueOn = api.Ptr(due)
			}
			m, err := api.CreateMilestone(cmd.Context(), client, repo, in)
			if err != nil {
				return err
			}
			done(f, "Created", m.Title)
			return nil
		},
	}
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description")
	cmd.Flags().StringVar(&due, "due", "", "Due date, as understood by the API")
	return cmd
}

func NewCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var title, description, due string
	cmd := &cobra.Command{
		Use:   "edit <title>",
		Short: "Edit a milestone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" && description == "" && due == "" {
				return cmdutil.FlagErrorf("specify at least one of --title, --description or --due")
			}
			m, repo, err := resolve(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			updated, err := api.UpdateMilestone(cmd.Context(), client, repo, m.ID, title, description, due, "")
			if err != nil {
				return err
			}
			done(f, "Updated", updated.Title)
			return nil
		},
	}
	cmd.Flags().StringVarP(&title, "title", "t", "", "New title")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New description")
	cmd.Flags().StringVar(&due, "due", "", "New due date")
	return cmd
}

func NewCmdClose(f *cmdutil.Factory) *cobra.Command {
	return stateCmd(f, "close", "closed")
}

func NewCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <title>",
		Short: "Delete a milestone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("--yes is required when not running interactively")
			}
			m, repo, err := resolve(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			if err := api.DeleteMilestone(cmd.Context(), client, repo, m.ID); err != nil {
				return err
			}
			done(f, "Deleted", m.Title)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip the confirmation requirement in scripts")
	return cmd
}

func stateCmd(f *cmdutil.Factory, use, state string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <title>",
		Short: strings.ToUpper(use[:1]) + use[1:] + " a milestone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, repo, err := resolve(cmd, f, args[0])
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			updated, err := api.UpdateMilestone(cmd.Context(), client, repo, m.ID, "", "", "", state)
			if err != nil {
				return err
			}
			done(f, strings.ToUpper(use[:1])+use[1:]+"d", updated.Title)
			return nil
		},
	}
}

func addJSON(cmd *cobra.Command, f *cmdutil.JSONFlags) {
	cmd.Flags().BoolVar(&f.JSON, "json", false, "Output JSON")
	cmd.Flags().StringVarP(&f.JQ, "jq", "q", "", "Filter the JSON output with a jq `expression`")
	cmd.Flags().StringVarP(&f.Template, "template", "t", "", "Format the JSON output with a Go `template`")
}
