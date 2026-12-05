package group

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/iostreams"
)

func TestInvitationListRejectsBadGroupBeforeRequest(t *testing.T) {
	for _, group := range []string{"0", "-2"} {
		t.Run(group, func(t *testing.T) {
			var hits int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				t.Errorf("server got %s %s", r.Method, r.URL.Path)
			}))
			defer srv.Close()
			cmd := newInvitationList(factoryFor(t, srv))
			cmd.SetArgs([]string{"acme", "--group", group})
			cmd.SetOut(&strings.Builder{})
			cmd.SetErr(&strings.Builder{})
			if err := cmd.Execute(); err == nil {
				t.Fatal("expected a flag error")
			}
			if hits != 0 {
				t.Fatalf("server received %d requests", hits)
			}
		})
	}
}

func TestInvitationListPicksTheEndpointFromTheFlag(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Path
		w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	f := factoryFor(t, srv)

	cmd := newInvitationList(f)
	cmd.SetArgs([]string{"acme"})
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&strings.Builder{})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got != "/orgs/acme/repo-groups/invitations" {
		t.Fatalf("personal list path %s", got)
	}

	cmd = newInvitationList(f)
	cmd.SetArgs([]string{"acme", "--group", "12"})
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&strings.Builder{})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got != "/orgs/acme/repo-groups/12/invitations" {
		t.Fatalf("outgoing list path %s", got)
	}
}

func factoryFor(t *testing.T, srv *httptest.Server) *cmdutil.Factory {
	t.Helper()
	ios, _, _, _ := iostreams.Test()
	return &cmdutil.Factory{
		IOStreams:      ios,
		ExecutableName: "gv",
		HTTPClient: func() (*api.Client, error) {
			return api.NewClient(api.ClientOptions{BaseURL: srv.URL, Token: "t", UserAgent: "gv/test"})
		},
	}
}
