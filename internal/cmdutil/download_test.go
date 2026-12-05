package cmdutil

import (
	"path/filepath"
	"testing"
)

func TestSafeDestRejectsEscape(t *testing.T) {
	dir := t.TempDir()
	if _, err := SafeDest(dir, "../outside"); err == nil {
		t.Fatal("accepted a path that leaves the directory")
	}
	got, err := SafeDest(dir, "ok.zip")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "ok.zip" {
		t.Fatalf("dest %s", got)
	}
}
