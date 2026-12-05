// Command docs generates the man page and shell completions that the
// distribution packages install.
//
//	go run ./internal/gen/docs -out share
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra/doc"

	"gitverse.ru/veryviolet/gv/internal/build"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/pkg/cmd/root"
)

func main() {
	outDir := flag.String("out", "share", "directory to write the generated files into")
	siteDir := flag.String("site", "", "generate the static documentation site into this directory instead")
	markdownDir := flag.String("markdown", "", "write docs/commands.md and docs/commands.ru.md into this directory")
	// `go run` builds without the linker flags that stamp the version, so the
	// Makefile passes it explicitly.
	version := flag.String("version", build.Version, "version to document")
	flag.Parse()

	f := cmdutil.NewFactory()
	rootCmd := root.NewCmdRoot(f)
	rootCmd.DisableAutoGenTag = true

	if *markdownDir != "" {
		if err := writeReference(rootCmd, *markdownDir); err != nil {
			fail(err)
		}
		fmt.Fprintf(os.Stderr, "wrote the command reference to %s\n", *markdownDir)
		return
	}

	if *siteDir != "" {
		if err := generateSite(rootCmd, *siteDir, *version); err != nil {
			fail(err)
		}
		fmt.Fprintf(os.Stderr, "wrote the documentation site to %s\n", *siteDir)
		return
	}

	manDir := filepath.Join(*outDir, "man", "man1")
	if err := os.MkdirAll(manDir, 0o755); err != nil {
		fail(err)
	}
	header := &doc.GenManHeader{
		Title:   "GV",
		Section: "1",
		Source:  "gv " + *version,
		Manual:  "gv manual",
	}
	if err := doc.GenManTree(rootCmd, header, manDir); err != nil {
		fail(err)
	}

	complDir := filepath.Join(*outDir, "completions")
	if err := os.MkdirAll(complDir, 0o755); err != nil {
		fail(err)
	}
	completions := map[string]func(string) error{
		"gv.bash": rootCmd.GenBashCompletionFile,
		"gv.zsh":  rootCmd.GenZshCompletionFile,
		"gv.fish": func(path string) error { return rootCmd.GenFishCompletionFile(path, true) },
	}
	for name, gen := range completions {
		if err := gen(filepath.Join(complDir, name)); err != nil {
			fail(err)
		}
	}

	entries, _ := os.ReadDir(manDir)
	fmt.Fprintf(os.Stderr, "wrote %d man pages and %d completion scripts to %s\n",
		len(entries), len(completions), *outDir)
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "docs: %v\n", err)
	os.Exit(1)
}
