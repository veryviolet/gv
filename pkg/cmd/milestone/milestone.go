// Package milestone implements `gv milestone`.
//
// gh has no milestone command; issues take --milestone by title. GitVerse
// exposes the full resource, so the same title-based commands live here and
// `gv issue create --milestone` resolves the title through them.
package milestone

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
)

// NewCmdMilestone returns the `gv milestone` command group.
func NewCmdMilestone(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "milestone <command>",
		Aliases: []string{"milestones"},
		Short:   "Work with milestones",
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(NewCmdList(f))
	cmd.AddCommand(NewCmdView(f))
	cmd.AddCommand(NewCmdCreate(f))
	cmd.AddCommand(NewCmdEdit(f))
	cmd.AddCommand(NewCmdClose(f))
	cmd.AddCommand(NewCmdDelete(f))
	return cmd
}

func resolve(cmd *cobra.Command, f *cmdutil.Factory, arg string) (*api.Milestone, gvrepo.Interface, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, nil, err
	}
	client, err := f.HTTPClient()
	if err != nil {
		return nil, nil, err
	}
	m, err := api.MilestoneByName(cmd.Context(), client, repo, arg)
	if err != nil {
		return nil, nil, err
	}
	return m, repo, nil
}

func done(f *cmdutil.Factory, verb, title string) {
	fmt.Fprintf(f.IOStreams.ErrOut, "%s %s milestone %s\n",
		f.IOStreams.ColorScheme().SuccessIcon(), verb, f.IOStreams.ColorScheme().Bold(title))
}
