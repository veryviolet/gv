// Package browser opens URLs in the user's web browser.
package browser

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Browser opens URLs.
type Browser interface {
	Browse(url string) error
}

type systemBrowser struct {
	launcher string
}

// New returns a Browser honouring $GV_BROWSER, then $BROWSER, then the
// platform default. The launcher's own output is discarded: xdg-open and
// the browser print session noise that does not belong in the login.
func New(launcher string) Browser {
	if launcher == "" {
		launcher = os.Getenv("GV_BROWSER")
	}
	if launcher == "" {
		launcher = os.Getenv("BROWSER")
	}
	return &systemBrowser{launcher: launcher}
}

func (b *systemBrowser) Browse(url string) error {
	cmd, err := b.command(url)
	if err != nil {
		return err
	}
	// The browser writes driver noise (MESA, pci id) to the stderr it
	// inherits. Give it the null device and no controlling terminal.
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer null.Close()
	cmd.Stdin = null
	cmd.Stdout = null
	cmd.Stderr = null
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	// A launcher such as GV_BROWSER=firefox can stay open for the whole
	// session. Waiting for it would hold login until that window closes,
	// which is after the callback has already arrived. Return once the
	// process has either exited or stayed up long enough to be the browser.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("could not open browser: %w", err)
		}
		return nil
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

func (b *systemBrowser) command(url string) (*exec.Cmd, error) {
	if b.launcher != "" {
		fields := strings.Fields(b.launcher)
		exe, err := exec.LookPath(fields[0])
		if err != nil {
			return nil, err
		}
		return exec.Command(exe, append(fields[1:], url)...), nil
	}

	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name, args = "open", []string{url}
	case "windows":
		name, args = "cmd", []string{"/c", "start", strings.ReplaceAll(url, "&", "^&")}
	default:
		name, args = "xdg-open", []string{url}
	}
	exe, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("could not open browser: %w (set $GV_BROWSER)", err)
	}
	return exec.Command(exe, args...), nil
}

// Stub is a Browser that records the URLs it was asked to open.
type Stub struct {
	URLs []string
}

func (b *Stub) Browse(url string) error {
	b.URLs = append(b.URLs, url)
	return nil
}
