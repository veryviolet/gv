package cmdutil

import (
	"bufio"
	"fmt"
	"strings"

	"gitverse.ru/veryviolet/gv/internal/iostreams"
)

// ConfirmExact asks the user to retype expected before a destructive command.
// --yes skips the prompt. A non-interactive run without --yes is refused.
func ConfirmExact(ios *iostreams.IOStreams, yes bool, what, expected string) error {
	if yes {
		return nil
	}
	if !ios.CanPrompt() {
		return FlagErrorf("--yes is required when not running interactively")
	}
	cs := ios.ColorScheme()
	fmt.Fprintf(ios.ErrOut, "%s This will permanently delete %s.\n", cs.WarningIcon(), cs.Bold(what))
	fmt.Fprintf(ios.ErrOut, "Type %s to confirm: ", cs.Bold(expected))
	scanner := bufio.NewScanner(ios.In)
	if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != expected {
		fmt.Fprintf(ios.ErrOut, "%s Nothing was deleted.\n", cs.FailureIcon())
		return ErrCancel
	}
	return nil
}
