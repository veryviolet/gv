package cmdutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SafeDest joins dir and a server-supplied file name and refuses any name
// that would leave dir. The name must be a single path segment.
func SafeDest(dir, name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("refusing file name %q", name)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(abs, name)
	rel, err := filepath.Rel(abs, dest)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing file name %q", name)
	}
	return dest, nil
}

// CreatePartial opens dest+".partial" for a download. dest itself is not
// created or truncated until FinishPartial. clobber false refuses when dest
// already exists.
func CreatePartial(dest string, clobber bool) (*os.File, string, error) {
	if !clobber {
		if _, err := os.Stat(dest); err == nil {
			return nil, "", fmt.Errorf("%s already exists", dest)
		} else if !os.IsNotExist(err) {
			return nil, "", err
		}
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".gv-download-*")
	if err != nil {
		return nil, "", err
	}
	return f, f.Name(), nil
}

// FinishPartial moves a completed download onto dest. Without clobber, an
// existing dest is left in place and the temporary file is removed.
func FinishPartial(partial, dest string, clobber bool) error {
	if clobber {
		if err := os.Rename(partial, dest); err != nil {
			os.Remove(partial)
			return err
		}
		return nil
	}
	if err := os.Link(partial, dest); err != nil {
		os.Remove(partial)
		if os.IsExist(err) {
			return fmt.Errorf("%s already exists", dest)
		}
		return err
	}
	return os.Remove(partial)
}
