// Package label implements `gv label`, following `gh label`.
package label

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdLabel returns the `gv label` command group.
func NewCmdLabel(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label <command>",
		Short: "Work with labels",
		Long: `List, create and edit labels in a repository.

The GitVerse API has no endpoint for deleting a label, so there is no
"label delete" command.`,
	}
	cmdutil.AddRepoFlag(cmd, f)
	cmd.AddCommand(NewCmdList(f))
	cmd.AddCommand(NewCmdCreate(f))
	cmd.AddCommand(NewCmdEdit(f))
	return cmd
}

// labelColors is the palette used when --color is omitted, the same idea as
// gh picking a color rather than refusing the command.
var labelColors = []string{
	"B60205", "D93F0B", "FBCA04", "0E8A16",
	"006B75", "1D76DB", "5319E7", "E99695",
}

func defaultColor(name string) string {
	n := 0
	for _, r := range name {
		n += int(r)
	}
	return labelColors[n%len(labelColors)]
}

func normalizeColor(color string) (string, error) {
	color = strings.TrimPrefix(strings.TrimSpace(color), "#")
	if color == "" {
		return "", nil
	}
	if len(color) != 3 && len(color) != 6 {
		return "", cmdutil.FlagErrorf("color must be a 3 or 6 digit hex value, got %q", color)
	}
	for _, r := range color {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return "", cmdutil.FlagErrorf("color must be a hex value, got %q", color)
		}
	}
	return color, nil
}

func printCreated(f *cmdutil.Factory, name string) {
	fmt.Fprintf(f.IOStreams.ErrOut, "%s Label %s\n", f.IOStreams.ColorScheme().SuccessIcon(), f.IOStreams.ColorScheme().Bold(name))
}
