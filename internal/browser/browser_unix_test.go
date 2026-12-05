//go:build unix

package browser

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBrowseReturnsWhileLauncherStillRuns(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	script := filepath.Join(dir, "browser")
	body := fmt.Sprintf("#!/bin/sh\necho $$ > %q\nsleep 30\n", pidFile)
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	b := New(script)
	started := time.Now()
	if err := b.Browse("https://gitverse.ru/signin/oauth/authorize"); err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 2*time.Second {
		t.Fatalf("Browse waited %s for a launcher that stays open", time.Since(started))
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	var pid int
	if _, err := fmt.Sscan(string(raw), &pid); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGTERM) })
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("launcher pid %d is not running: %v", pid, err)
	}
}

func TestBrowseReportsLauncherThatExitsImmediately(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "browser")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := New(script)
	if err := b.Browse("https://gitverse.ru/signin/oauth/authorize"); err == nil {
		t.Fatal("expected the launcher failure")
	}
}
