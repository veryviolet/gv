// Package project implements `gv project` for repository projects.
//
// GitVerse projects are closer to a board with items than to GitHub Projects
// v2, so the command set is the overlapping part of `gh project`: list, view,
// create, edit, close, delete, and adding or removing issues and pull requests.
package project

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdProject returns the `gv project` command group.
func NewCmdProject(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "project <command>",
		Aliases: []string{"projects"},
		Short:   "Work with repository projects",
		Long: `Work with GitVerse repository projects.

A project is addressed by the id the API returns. That id is what gh would
call the project number.`,
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(NewCmdList(f))
	cmd.AddCommand(NewCmdView(f))
	cmd.AddCommand(NewCmdCreate(f))
	cmd.AddCommand(NewCmdEdit(f))
	cmd.AddCommand(NewCmdClose(f))
	cmd.AddCommand(NewCmdDelete(f))
	cmd.AddCommand(NewCmdItemList(f))
	cmd.AddCommand(NewCmdItemAdd(f))
	cmd.AddCommand(NewCmdItemDelete(f))
	cmd.AddCommand(NewCmdColumn(f))
	return cmd
}

func parseID(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, cmdutil.FlagErrorf("invalid project id %q", s)
	}
	return n, nil
}

func ok(f *cmdutil.Factory, format string, args ...any) {
	fmt.Fprintf(f.IOStreams.ErrOut, "%s %s\n", f.IOStreams.ColorScheme().SuccessIcon(), fmt.Sprintf(format, args...))
}
