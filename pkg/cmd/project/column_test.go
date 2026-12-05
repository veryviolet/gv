package project

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitverse.ru/veryviolet/gv/internal/api"
	"gitverse.ru/veryviolet/gv/internal/cmdutil"
	"gitverse.ru/veryviolet/gv/internal/gvrepo"
	"gitverse.ru/veryviolet/gv/internal/iostreams"
)

func TestColumnDeleteRejectsBadMoveToBeforeRequest(t *testing.T) {
	for _, moveTo := range []string{"0", "-1"} {
		t.Run(moveTo, func(t *testing.T) {
			var hits int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				t.Errorf("server got %s %s", r.Method, r.URL.RequestURI())
			}))
			defer srv.Close()
			cmd := NewCmdColumnDelete(factoryFor(t, srv))
			cmd.SetArgs([]string{"3", "8", "--yes", "--move-to", moveTo})
			cmd.SetOut(ioDiscard(t))
			cmd.SetErr(ioDiscard(t))
			err := cmd.Execute()
			if err == nil {
				t.Fatal("expected a flag error")
			}
			if hits != 0 {
				t.Fatalf("server received %d requests", hits)
			}
		})
	}
}

func factoryFor(t *testing.T, srv *httptest.Server) *cmdutil.Factory {
	t.Helper()
	ios, _, _, _ := iostreams.Test()
	return &cmdutil.Factory{
		IOStreams:      ios,
		ExecutableName: "gv",
		Host:           func() string { return "gitverse.ru" },
		BaseRepo: func() (gvrepo.Interface, error) {
			return gvrepo.NewWithHost("acme", "widgets", "gitverse.ru"), nil
		},
		HTTPClient: func() (*api.Client, error) {
			return api.NewClient(api.ClientOptions{BaseURL: srv.URL, Token: "t", UserAgent: "gv/test"})
		},
	}
}

func ioDiscard(t *testing.T) *strings.Builder {
	t.Helper()
	return &strings.Builder{}
}
