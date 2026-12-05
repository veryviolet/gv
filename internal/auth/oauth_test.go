package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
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

func TestWaitCallbackChecksState(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := WaitCallback(ctx, "expected")
		errCh <- err
	}()
	// Give the listener a moment to bind.
	deadline := time.Now().Add(2 * time.Second)
	var resp *http.Response
	var err error
	for time.Now().Before(deadline) {
		resp, err = http.Get(CallbackURL + "?code=abc&state=wrong")
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Skipf("callback port is busy or did not bind: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}
	if err := <-errCh; err == nil || !strings.Contains(err.Error(), "state") {
		t.Fatalf("wait error = %v", err)
	}
}
