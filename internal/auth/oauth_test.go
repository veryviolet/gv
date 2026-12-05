package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAuthorizeURLCarriesPKCE(t *testing.T) {
	u := AuthorizeURL("gitverse.ru", "client", CallbackURL, DefaultScopes, "state", "challenge")
	for _, part := range []string{
		"https://gitverse.ru/signin/oauth/authorize?",
		"client_id=client",
		"response_type=code",
		"code_challenge=challenge",
		"code_challenge_method=S256",
		"state=state",
		"redirect_uri=",
	} {
		if !strings.Contains(u, part) {
			t.Errorf("URL %s missing %s", u, part)
		}
	}
}

func TestPKCEChallengeMatchesVerifier(t *testing.T) {
	p, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(p.Verifier))
	want := base64.RawURLEncoding.EncodeToString(sum[:])
	if p.Challenge != want {
		t.Fatalf("challenge %s, want %s", p.Challenge, want)
	}
}

func TestExchangeAndRefreshDoNotFollowRedirects(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var hits int
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				w.WriteHeader(http.StatusOK)
			}))
			defer other.Close()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", other.URL)
				w.WriteHeader(status)
			}))
			defer srv.Close()
			orig := tokenURL
			tokenURL = func(string) string { return srv.URL + "/login/oauth/access_token" }
			t.Cleanup(func() { tokenURL = orig })

			ctx := context.Background()
			if _, err := ExchangeCode(ctx, "gitverse.ru", "client", "", CallbackURL, "code", "verifier"); err == nil {
				t.Fatal("ExchangeCode followed or accepted the redirect")
			}
			if _, err := Refresh(ctx, "gitverse.ru", "client", "", "refresh-token"); err == nil {
				t.Fatal("Refresh followed or accepted the redirect")
			}
			if hits != 0 {
				t.Fatalf("redirect target was contacted %d times", hits)
			}
		})
	}
}

func TestBuiltInClientOmitsSecretOnExchangeAndRefresh(t *testing.T) {
	const secret = "other-app-secret"
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(raw))
		fmt.Fprint(w, `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`)
	}))
	defer srv.Close()
	orig := tokenURL
	tokenURL = func(string) string { return srv.URL + "/login/oauth/access_token" }
	t.Cleanup(func() { tokenURL = orig })

	ctx := context.Background()
	if _, err := ExchangeCode(ctx, "gitverse.ru", DefaultClientID, secret, CallbackURL, "code", "verifier"); err != nil {
		t.Fatal(err)
	}
	if _, err := Refresh(ctx, "gitverse.ru", DefaultClientID, secret, "refresh-token"); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("requests %d", len(bodies))
	}
	for _, body := range bodies {
		if strings.Contains(body, secret) || strings.Contains(body, "client_secret") {
			t.Fatalf("built-in client sent a secret: %s", body)
		}
	}

	bodies = nil
	if _, err := ExchangeCode(ctx, "gitverse.ru", "confidential-app", secret, CallbackURL, "code", "verifier"); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || !strings.Contains(bodies[0], "client_secret="+url.QueryEscape(secret)) {
		t.Fatalf("confidential client dropped its secret: %v", bodies)
	}
}

func TestListenCallbackIgnoresForeignState(t *testing.T) {
	callbackHold = 200 * time.Millisecond
	t.Cleanup(func() { callbackHold = 2 * time.Second })
	cb, err := ListenCallback("expected")
	if err != nil {
		t.Skipf("callback port is busy: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	gotCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		code, err := cb.Wait(ctx)
		if err != nil {
			errCh <- err
			return
		}
		gotCh <- code
	}()

	resp, err := http.Get(CallbackURL + "?code=nope&state=wrong")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("foreign state status %d", resp.StatusCode)
	}

	resp, err = http.Get(CallbackURL + "?code=good&state=expected")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)
	if !strings.Contains(page, "<h1>Вход выполнен</h1>") || !strings.Contains(page, "Это окно можно закрыть") {
		t.Fatalf("success page:\n%s", page)
	}
	select {
	case code := <-gotCh:
		if code != "good" {
			t.Fatalf("code %q", code)
		}
	case err := <-errCh:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal("timed out waiting for the matching callback")
	}
}

func TestSuccessPageStaysReachableAfterTheCodeArrives(t *testing.T) {
	callbackHold = time.Second
	t.Cleanup(func() { callbackHold = 2 * time.Second })
	cb, err := ListenCallback("expected")
	if err != nil {
		t.Skipf("callback port is busy: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		_, _ = cb.Wait(ctx)
		close(done)
	}()

	first, err := http.Get(CallbackURL + "?code=good&state=expected")
	if err != nil {
		t.Fatal(err)
	}
	first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first status %d", first.StatusCode)
	}

	second, err := http.Get(CallbackURL + "?code=again&state=expected")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(second.Body)
	second.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if second.StatusCode != http.StatusOK || !strings.Contains(string(body), "<h1>Вход выполнен</h1>") {
		t.Fatalf("page was gone after the code arrived: %d\n%s", second.StatusCode, body)
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("callback server did not finish")
	}
}
