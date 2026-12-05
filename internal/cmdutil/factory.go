package cmdutil

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"gitverse.ru/veryviolet/gv/internal/api"
	gvauth "gitverse.ru/veryviolet/gv/internal/auth"
	"gitverse.ru/veryviolet/gv/internal/browser"
	"gitverse.ru/veryviolet/gv/internal/build"
	"gitverse.ru/veryviolet/gv/internal/config"
	"gitverse.ru/veryviolet/gv/internal/git"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
	"gitverse.ru/veryviolet/gv/internal/iostreams"
)

// Factory carries the dependencies every command needs. Fields are functions
// so that nothing — config, network, git — is touched until a command actually
// asks for it, and so tests can substitute stubs.
type Factory struct {
	IOStreams *iostreams.IOStreams
	Browser   browser.Browser
	GitClient *git.Client

	Config     func() (*config.Config, error)
	HTTPClient func() (*api.Client, error)
	BaseRepo   func() (gvrepo.Interface, error)
	Remotes    func() (git.RemoteSet, error)

	// Host is the GitVerse instance commands operate against.
	Host func() string

	// ExecutableName is the name gv was invoked as, for help text.
	ExecutableName string
}

// NewFactory wires the real implementations together.
func NewFactory() *Factory {
	io := iostreams.System()
	gitClient := &git.Client{Stderr: io.ErrOut}

	f := &Factory{
		IOStreams:      io,
		GitClient:      gitClient,
		Browser:        browser.New(""),
		ExecutableName: "gv",
	}

	var (
		cfgOnce sync.Once
		cfg     *config.Config
		cfgErr  error
	)
	f.Config = func() (*config.Config, error) {
		cfgOnce.Do(func() { cfg, cfgErr = config.Load() })
		return cfg, cfgErr
	}

	f.Host = func() string { return config.Host("") }

	f.HTTPClient = func() (*api.Client, error) {
		cfg, err := f.Config()
		if err != nil {
			return nil, err
		}
		host := f.Host()
		token, err := refreshedToken(cfg, host)
		if err != nil {
			return nil, err
		}
		return api.NewClientForHost(host, token, "gv/"+build.Version)
	}

	f.Remotes = func() (git.RemoteSet, error) {
		return gitClient.Remotes(context.Background())
	}

	f.BaseRepo = func() (gvrepo.Interface, error) {
		remotes, err := f.Remotes()
		if err != nil {
			return nil, ErrNoRepo
		}
		return baseRepoFromRemotes(remotes, f.Host())
	}

	return f
}

// AddRepoFlag registers -R/--repo on a command group and points the factory
// at that repository before any subcommand runs.
func AddRepoFlag(cmd *cobra.Command, f *Factory) {
	cmd.PersistentFlags().StringP("repo", "R", "", "Select a repository using the `OWNER/REPO` format")
	cmd.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		// A child PersistentPreRunE replaces the root one, so --hostname
		// would otherwise be ignored on every command that takes -R.
		if err := RunRootPreRun(c, args); err != nil {
			return err
		}
		if nwo, _ := c.Flags().GetString("repo"); nwo != "" {
			return f.OverrideBaseRepo(nwo)
		}
		return nil
	}
}

// RunRootPreRun runs the root command's PersistentPreRunE. Cobra skips it
// when a child command installs its own.
func RunRootPreRun(c *cobra.Command, args []string) error {
	root := c.Root()
	if root == nil || root == c || root.PersistentPreRunE == nil {
		return nil
	}
	return root.PersistentPreRunE(c, args)
}

// OverrideHost pins the GitVerse instance, as --hostname does.
func (f *Factory) OverrideHost(host string) {
	if host == "" {
		return
	}
	f.Host = func() string { return config.Host(host) }
}

// OverrideBaseRepo pins the repository, as --repo OWNER/REPO does.
func (f *Factory) OverrideBaseRepo(nwo string) error {
	repo, err := gvrepo.FromFullNameWithHost(nwo, f.Host())
	if err != nil {
		return FlagErrorf("argument error: %v", err)
	}
	f.BaseRepo = func() (gvrepo.Interface, error) { return repo, nil }
	return nil
}

// baseRepoFromRemotes picks the repository a bare command should act on: the
// first remote pointing at the current host, in upstream/gitverse/origin order.
func baseRepoFromRemotes(remotes git.RemoteSet, host string) (gvrepo.Interface, error) {
	var offHost []string
	for _, r := range remotes {
		u := r.FetchURL
		if u == nil {
			u = r.PushURL
		}
		if u == nil {
			continue
		}
		if !strings.EqualFold(u.Hostname(), host) {
			offHost = append(offHost, fmt.Sprintf("%s (%s)", r.Name, u.Hostname()))
			continue
		}
		repo, err := gvrepo.FromURL(u)
		if err != nil {
			continue
		}
		return repo, nil
	}
	if len(offHost) > 0 {
		return nil, fmt.Errorf("none of the git remotes point to %s: %s", host, strings.Join(offHost, ", "))
	}
	return nil, ErrNoRepo
}

// refreshedToken returns the credential to send, renewing an OAuth access
// token that is expired or about to expire. Personal access tokens and
// environment tokens are returned unchanged.
// ActiveToken returns the credential to send, renewing an OAuth access token
// that is expired or about to expire. Personal access tokens and environment
// tokens are returned unchanged.
func ActiveToken(cfg *config.Config, host string) (string, error) {
	return refreshedToken(cfg, host)
}

func refreshedToken(cfg *config.Config, host string) (string, error) {
	if v := os.Getenv("GV_TOKEN"); v != "" {
		return v, nil
	}
	if v := os.Getenv("GITVERSE_TOKEN"); v != "" {
		return v, nil
	}
	if _, _, expiry, _, ok := cfg.OAuthSession(host); !ok || !needsRefresh(expiry) {
		token, _ := cfg.Token(host)
		return token, nil
	}
	var token string
	err := cfg.Lock(func() error {
		if err := cfg.Reload(); err != nil {
			return err
		}
		token, _ = cfg.Token(host)
		access, refresh, expiry, clientID, ok := cfg.OAuthSession(host)
		if !ok || !needsRefresh(expiry) {
			if ok && access != "" {
				token = access
			}
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		tok, err := gvauth.Refresh(ctx, host, clientID, os.Getenv("GV_OAUTH_CLIENT_SECRET"), refresh)
		if err != nil {
			return fmt.Errorf("the GitVerse login expired and could not be refreshed: %w", err)
		}
		cfg.SetOAuthSession(host, cfg.User(host), tok.AccessToken, tok.RefreshToken, tok.Expiry(time.Now()).UTC().Format(time.RFC3339), clientID)
		if err := cfg.Write(); err != nil {
			return err
		}
		token = tok.AccessToken
		return nil
	})
	return token, err
}

func needsRefresh(expiry string) bool {
	if expiry == "" {
		return false
	}
	ts, err := time.Parse(time.RFC3339, expiry)
	if err != nil {
		return true
	}
	return time.Until(ts) < time.Minute
}
