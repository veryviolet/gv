package release

import (
	"fmt"
	"os"
	"path"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
)

// NewCmdDownload returns `gv release download`, following `gh release download`.
func NewCmdDownload(f *cmdutil.Factory) *cobra.Command {
	var (
		dir     string
		pattern []string
		clobber bool
		output  string
	)
	cmd := &cobra.Command{
		Use:   "download [<tag>]",
		Short: "Download release assets",
		Long: `Download assets attached to a release.

Without a tag, the latest release is used. --pattern selects assets by glob,
matched against the file name. Repeat the flag to keep more than one pattern.`,
		Example: `  $ gv release download v0.3.2 --pattern '*.tar.gz'
  $ gv release download --dir dist`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tag := ""
			if len(args) > 0 {
				tag = args[0]
			}
			rel, repo, err := resolveRelease(cmd.Context(), f, tag)
			if err != nil {
				return err
			}
			client, err := f.HTTPClient()
			if err != nil {
				return err
			}
			assets, err := api.ListReleaseAssets(cmd.Context(), client, repo, rel.ID)
			if err != nil {
				return err
			}
			if len(pattern) > 0 {
				var kept []api.Attachment
				for _, a := range assets {
					for _, p := range pattern {
						ok, err := path.Match(p, a.Name)
						if err != nil {
							return cmdutil.FlagErrorf("invalid pattern %q", p)
						}
						if ok {
							kept = append(kept, a)
							break
						}
					}
				}
				assets = kept
			}
			if len(assets) == 0 {
				return fmt.Errorf("no assets matched")
			}
			if output != "" && len(assets) != 1 {
				return cmdutil.FlagErrorf("--output requires exactly one asset")
			}
			for _, a := range assets {
				name := a.Name
				dest, err := cmdutil.SafeDest(dir, name)
				if err != nil {
					return err
				}
				if output != "" {
					dest = output
				}
				if err := writeDownload(dest, clobber, func(w *os.File) error {
					return api.DownloadReleaseAsset(cmd.Context(), client, repo, rel.TagName, a.Name, w)
				}); err != nil {
					return fmt.Errorf("downloading %s: %w", a.Name, err)
				}
				fmt.Fprintf(f.IOStreams.ErrOut, "%s %s\n", f.IOStreams.ColorScheme().SuccessIcon(), dest)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "D", ".", "Directory to write files into")
	cmd.Flags().StringArrayVarP(&pattern, "pattern", "p", nil, "Download only assets matching this glob")
	cmd.Flags().BoolVar(&clobber, "clobber", false, "Overwrite existing files")
	cmd.Flags().StringVarP(&output, "output", "O", "", "Write the single selected asset to this file")
	return cmd
}

func writeDownload(dest string, clobber bool, copy func(*os.File) error) error {
	file, partial, err := cmdutil.CreatePartial(dest, clobber)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := copy(file); err != nil {
		file.Close()
		_ = os.Remove(partial)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(partial)
		return err
	}
	return cmdutil.FinishPartial(partial, dest, clobber)
}
