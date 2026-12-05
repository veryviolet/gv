package auth

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"gitverse.ru/veryviolet/gv/internal/api"
	gvauth "gitverse.ru/veryviolet/gv/internal/auth"
	"gitverse.ru/veryviolet/gv/internal/build"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/config"
)

// tokenSettingsPath is where GitVerse issues personal access tokens.
const tokenSettingsPath = "/settings/tokens"

type loginOptions struct {
	factory *cmdutil.Factory

	hostname     string
	withToken    bool
	gitProtocol  string
	skipVerify   bool
	clientID     string
	clientSecret string
	scopes       string
}

// NewCmdLogin returns `gv auth login`.
func NewCmdLogin(f *cmdutil.Factory) *cobra.Command {
	opts := loginOptions{factory: f}

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with a GitVerse host",
		Long: `Log in through the browser, or store a personal access token.

The browser flow is Authorization Code with PKCE. GitVerse signs the user in
with GigaID on that page; device flow is not offered. gv has a built-in
public client id. The application redirect is exactly:

  ` + gvauth.CallbackURL + `

A public client has no secret. --client-id and GV_OAUTH_CLIENT_ID override
the built-in id. --client-secret is only for a confidential application.

The access token lasts one hour. gv refreshes it with the refresh token,
which lasts 30 days and is rotated on every refresh. Log in again only after
30 days without any gv command.

--with-token reads a personal access token from standard input. That is the
path for CI. Create one at https://gitverse.ru/settings/tokens.`,
		Example: `  # open the browser and sign in with GigaID
  $ gv auth login

  # read a personal access token from a file
  $ gv auth login --with-token < token.txt`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.gitProtocol != "" && opts.gitProtocol != "https" && opts.gitProtocol != "ssh" {
				return cmdutil.FlagErrorf("--git-protocol must be either https or ssh")
			}
			return loginRun(cmd.Context(), &opts)
		},
	}

	cmd.Flags().StringVarP(&opts.hostname, "hostname", "h", "", "The GitVerse host to authenticate with")
	cmd.Flags().BoolVar(&opts.withToken, "with-token", false, "Read the token from standard input")
	cmd.Flags().StringVarP(&opts.gitProtocol, "git-protocol", "p", "", "The protocol to use for git operations: {https|ssh}")
	cmd.Flags().BoolVar(&opts.skipVerify, "skip-verify", false, "Store the token without checking it against the API")
	cmd.Flags().StringVar(&opts.clientID, "client-id", "", "OAuth client id of a public GitVerse application")
	cmd.Flags().StringVar(&opts.clientSecret, "client-secret", "", "OAuth client secret, only for a confidential application")
	cmd.Flags().StringVar(&opts.scopes, "scopes", gvauth.DefaultScopes, "Scopes to request, separated by spaces")

	return cmd
}

func loginRun(ctx context.Context, opts *loginOptions) error {
	f := opts.factory
	ios := f.IOStreams
	cs := ios.ColorScheme()

	host := f.Host()
	if opts.hostname != "" {
		host = config.Host(opts.hostname)
	}

	cfg, err := f.Config()
	if err != nil {
		return err
	}

	if token, source := cfg.Token(host); token != "" && source != config.SourceFile {
		return fmt.Errorf("the %s environment variable is set; unset it to log in with a stored token", source)
	}

	var (
		token   string
		refresh string
		expiry  string
		client  string
	)
	if opts.withToken || !ios.CanPrompt() {
		token, err = readToken(opts, host)
		if err != nil {
			return err
		}
	} else {
		token, refresh, expiry, client, err = browserLogin(ctx, opts, cfg, host)
		if err != nil {
			return err
		}
	}
	if token == "" {
		return cmdutil.FlagErrorf("no token provided")
	}

	login := ""
	if !opts.skipVerify {
		user, err := verifyToken(ctx, host, token)
		if err != nil {
			return fmt.Errorf("the token was rejected by %s: %w", host, err)
		}
		login = user.DisplayName()
	}

	if err := cfg.Lock(func() error {
		if err := cfg.Reload(); err != nil {
			return err
		}
		if refresh != "" {
			cfg.SetOAuthSession(host, login, token, refresh, expiry, client)
		} else {
			cfg.SetToken(host, login, token)
		}
		if opts.gitProtocol != "" {
			cfg.SetGitProtocol(host, opts.gitProtocol)
		}
		return cfg.Write()
	}); err != nil {
		return fmt.Errorf("failed to save the token: %w", err)
	}

	if login != "" {
		fmt.Fprintf(ios.ErrOut, "%s Logged in to %s as %s\n", cs.SuccessIcon(), host, cs.Bold(login))
	} else {
		fmt.Fprintf(ios.ErrOut, "%s Token stored for %s (not verified)\n", cs.SuccessIcon(), host)
	}
	fmt.Fprintf(ios.ErrOut, "  Configure git to use it with %s\n", cs.Bold("gv auth setup-git"))
	return nil
}

// browserLogin opens GitVerse in the browser and waits for the redirect.
func browserLogin(ctx context.Context, opts *loginOptions, cfg *config.Config, host string) (access, refresh, expiry, clientID string, err error) {
	ios := opts.factory.IOStreams
	cs := ios.ColorScheme()

	clientID = opts.clientID
	if clientID == "" {
		clientID = os.Getenv("GV_OAUTH_CLIENT_ID")
	}
	if clientID == "" {
		_, _, _, stored, ok := cfg.OAuthSession(host)
		if ok {
			clientID = stored
		}
	}
	if clientID == "" {
		clientID = gvauth.DefaultClientID
	}
	if clientID == "" {
		return "", "", "", "", fmt.Errorf("no OAuth client id. Register a public application with redirect %s and pass --client-id, or set GV_OAUTH_CLIENT_ID", gvauth.CallbackURL)
	}

	pkce, err := gvauth.NewPKCE()
	if err != nil {
		return "", "", "", "", err
	}
	state, err := gvauth.RandomState()
	if err != nil {
		return "", "", "", "", err
	}
	authURL := gvauth.AuthorizeURL(host, clientID, gvauth.CallbackURL, opts.scopes, state, pkce.Challenge)

	cb, err := gvauth.ListenCallback(state)
	if err != nil {
		return "", "", "", "", err
	}
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	fmt.Fprintf(ios.ErrOut, "%s Sign in with GigaID in the browser.\n", cs.Bold("!"))
	fmt.Fprintf(ios.ErrOut, "\n  %s\n\n", cs.Cyan(authURL))
	if err := opts.factory.Browser.Browse(authURL); err != nil {
		fmt.Fprintf(ios.ErrOut, "Could not open a browser (%v). Open the address above.\n", err)
	}

	code, err := cb.Wait(waitCtx)
	if err != nil {
		if waitCtx.Err() != nil {
			return "", "", "", "", fmt.Errorf("timed out waiting for the browser login")
		}
		return "", "", "", "", err
	}
	tok, err := gvauth.ExchangeCode(ctx, host, clientID, opts.clientSecret, gvauth.CallbackURL, code, pkce.Verifier)
	if err != nil {
		return "", "", "", "", err
	}
	return tok.AccessToken, tok.RefreshToken, tok.Expiry(time.Now()).UTC().Format(time.RFC3339), clientID, nil
}

// readToken obtains the token from stdin or an interactive prompt.
func readToken(opts *loginOptions, host string) (string, error) {
	ios := opts.factory.IOStreams

	if opts.withToken || !ios.CanPrompt() {
		data, err := readAll(ios.In)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(data), nil
	}

	fmt.Fprintf(ios.ErrOut, "Create a token at https://%s%s\n", host, tokenSettingsPath)
	fmt.Fprint(ios.ErrOut, "Paste your authentication token: ")

	// Reading without echo needs the real terminal file descriptor; fall back
	// to a plain read when stdin is not one.
	if f, ok := ios.In.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		data, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(ios.ErrOut)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(data)), nil
	}

	data, err := readAll(ios.In)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(data), nil
}

func readAll(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// verifyToken checks a candidate credential without disturbing stored config.
func verifyToken(ctx context.Context, host, token string) (*api.User, error) {
	client, err := api.NewClientForHost(host, token, "gv/"+build.Version)
	if err != nil {
		return nil, err
	}
	return api.CurrentUser(ctx, client)
}
