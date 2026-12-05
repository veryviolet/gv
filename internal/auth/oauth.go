// Package auth implements GitVerse's browser login.
//
// GitVerse signs users in with GigaID and does not offer an OAuth device
// flow. The flow it does offer a desktop program is Authorization Code with
// PKCE: open the browser, catch the redirect on 127.0.0.1, exchange the code.
// The page the browser opens is GitVerse's own sign-in, which is GigaID.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CallbackURL is the redirect the OAuth application must register, exactly.
// GitVerse rejects wildcards, so the port is fixed.
const CallbackURL = "http://127.0.0.1:53682/callback"

// successPage is what the browser shows after a matching redirect. It has to
// stand on its own: the tab is no longer a GitVerse page.
const successPage = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>gv — вход выполнен</title>
<style>
  :root { color-scheme: light dark; }
  body {
    margin: 0; min-height: 100vh; display: grid; place-items: center;
    font-family: system-ui, sans-serif; background: #f3f5f7; color: #1c2430;
  }
  main { text-align: center; max-width: 26rem; padding: 2rem; }
  .mark {
    width: 4rem; height: 4rem; margin: 0 auto 1.25rem; border-radius: 999px;
    display: grid; place-items: center; background: #e5f6ec; color: #0d7a3f;
  }
  h1 { font-size: 1.5rem; font-weight: 650; margin: 0 0 .6rem; }
  p { margin: 0; line-height: 1.5; color: #526070; }
  .name { margin-top: 2rem; font-size: .75rem; letter-spacing: .12em; text-transform: uppercase; color: #8b97a6; }
  @media (prefers-color-scheme: dark) {
    body { background: #12161c; color: #e7edf4; }
    .mark { background: #163224; color: #8fd4ae; }
    p { color: #a8b3c2; }
  }
</style>
</head>
<body>
<main>
  <div class="mark" aria-hidden="true">
    <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
  </div>
  <h1>Вход выполнен</h1>
  <p>Вернитесь в терминал. Это окно можно закрыть.</p>
  <p class="name">gv</p>
</main>
</body>
</html>
`

// DefaultScopes is the set a full CLI needs. write includes the matching read.
const DefaultScopes = "write:user write:repository write:organization write:package"

// Token is what the token endpoint returns.
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

// Expiry returns when the access token should be considered stale.
func (t Token) Expiry(now time.Time) time.Time {
	seconds := t.ExpiresIn
	if seconds <= 0 {
		seconds = 3600
	}
	return now.Add(time.Duration(seconds) * time.Second)
}

// PKCE is a code verifier and its S256 challenge.
type PKCE struct {
	Verifier  string
	Challenge string
}

// NewPKCE builds a verifier of 32 random bytes, as RFC 7636 allows.
func NewPKCE() (PKCE, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return PKCE{}, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	return PKCE{Verifier: verifier, Challenge: base64.RawURLEncoding.EncodeToString(sum[:])}, nil
}

// RandomState is the CSRF value sent as the OAuth state parameter.
func RandomState() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// AuthorizeURL is the GitVerse page that signs the user in with GigaID.
func AuthorizeURL(host, clientID, redirect, scope, state, challenge string) string {
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirect)
	q.Set("response_type", "code")
	q.Set("scope", scope)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	return "https://" + host + "/signin/oauth/authorize?" + q.Encode()
}

// ExchangeCode trades an authorization code for tokens. Public clients omit
// the secret; GitVerse requires PKCE instead.
func ExchangeCode(ctx context.Context, host, clientID, clientSecret, redirect, code, verifier string) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirect)
	form.Set("client_id", clientID)
	form.Set("code_verifier", verifier)
	if secret := secretFor(clientID, clientSecret); secret != "" {
		form.Set("client_secret", secret)
	}
	return postToken(ctx, host, form)
}

// Refresh exchanges a refresh token. GitVerse rotates it: the returned
// refresh token replaces the one that was sent.
func Refresh(ctx context.Context, host, clientID, clientSecret, refresh string) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)
	form.Set("client_id", clientID)
	if secret := secretFor(clientID, clientSecret); secret != "" {
		form.Set("client_secret", secret)
	}
	return postToken(ctx, host, form)
}

// secretFor drops a secret when the client is the built-in public gv
// application. GV_OAUTH_CLIENT_SECRET or --client-secret may belong to a
// different, confidential application and must not be sent with this id.
func secretFor(clientID, clientSecret string) string {
	if clientID == DefaultClientID {
		return ""
	}
	return clientSecret
}

// tokenHTTP does not follow redirects. A 307 would otherwise resend the
// authorization code or refresh token to another origin.
var tokenHTTP = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// tokenURL is the token endpoint. Tests point it at httptest; production
// always uses https on the GitVerse host.
var tokenURL = func(host string) string {
	return "https://" + host + "/login/oauth/access_token"
}

func postToken(ctx context.Context, host string, form url.Values) (Token, error) {
	endpoint := tokenURL(host)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := tokenHTTP.Do(req)
	if err != nil {
		return Token{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Token{}, err
	}
	var tok Token
	if err := json.Unmarshal(body, &tok); err != nil {
		return Token{}, fmt.Errorf("reading the token response: %w", err)
	}
	if tok.Error != "" {
		return Token{}, fmt.Errorf("token endpoint rejected the request: %s", tok.Error)
	}
	if resp.StatusCode >= 300 || tok.AccessToken == "" {
		return Token{}, fmt.Errorf("token endpoint returned HTTP %d", resp.StatusCode)
	}
	return tok, nil
}

// callbackHold is how long the success page stays up after the code arrives.
// Closing the socket immediately makes the browser show "connection refused"
// even though the code was already received.
var callbackHold = 2 * time.Second

// Callback is a loopback server that is already listening.
type Callback struct {
	done chan callbackResult
	srv  *http.Server
	ln   net.Listener
	once sync.Once
}

type callbackResult struct {
	code string
	err  error
}

// ListenCallback binds CallbackURL and returns before any browser is opened.
// A request whose state does not match is rejected and ignored, so a stray
// hit cannot abort the login that is still waiting.
func ListenCallback(wantState string) (*Callback, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:53682")
	if err != nil {
		return nil, fmt.Errorf("cannot listen on %s: %w", CallbackURL, err)
	}
	cb := &Callback{done: make(chan callbackResult, 1), ln: ln}
	cb.srv = &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if q.Get("state") != wantState {
			http.Error(w, "state did not match", http.StatusBadRequest)
			return
		}
		if msg := q.Get("error"); msg != "" {
			desc := q.Get("error_description")
			if desc != "" {
				msg = msg + ": " + desc
			}
			http.Error(w, msg, http.StatusBadRequest)
			cb.deliver(callbackResult{err: fmt.Errorf("%s", msg)})
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			cb.deliver(callbackResult{err: fmt.Errorf("the callback did not include a code")})
			return
		}
		body := []byte(successPage)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		cb.deliver(callbackResult{code: code})
	})}
	go cb.srv.Serve(ln)
	return cb, nil
}

// deliver records the first matching result. Later hits still get the page.
func (c *Callback) deliver(r callbackResult) {
	c.once.Do(func() { c.done <- r })
}

// Wait blocks until a matching callback arrives or ctx ends. After a success
// it keeps the page available briefly so the browser can render it.
func (c *Callback) Wait(ctx context.Context) (string, error) {
	defer c.shutdown()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-c.done:
		if r.err != nil {
			return "", r.err
		}
		timer := time.NewTimer(callbackHold)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
		return r.code, nil
	}
}

func (c *Callback) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = c.srv.Shutdown(ctx)
}
