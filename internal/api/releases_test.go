package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitverse.ru/veryviolet/gv/internal/gvrepo"
)

func TestListReleasesTreatsEmptyRepoAsNoReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/acme/widgets":
			fmt.Fprint(w, `{"full_name":"acme/widgets"}`)
		case "/repos/acme/widgets/releases":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":{"code":"REPO_NOT_FOUND","message":"Repository not found"}}`)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	rels, err := ListReleases(context.Background(), newTestClient(t, srv), repo, 30)
	if err != nil || len(rels) != 0 {
		t.Fatalf("err %v rels %+v", err, rels)
	}
}

func TestListReleasesKeepsALaterPageError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/repos/acme/widgets":
			fmt.Fprint(w, `{"full_name":"acme/widgets"}`)
		case r.URL.Path == "/repos/acme/widgets/releases" && r.URL.Query().Get("page") != "2":
			items := make([]string, DefaultPerPage)
			for i := range items {
				items[i] = fmt.Sprintf(`{"id":%d,"tag_name":"v%d"}`, i+1, i+1)
			}
			fmt.Fprintf(w, "[%s]", join(items, ","))
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":{"code":"REPO_NOT_FOUND","message":"Repository not found"}}`)
		}
	}))
	defer srv.Close()
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	_, err := ListReleases(context.Background(), newTestClient(t, srv), repo, 0)
	if err == nil {
		t.Fatal("a 404 on a later page became an empty release list")
	}
}

func TestListReleasesIgnoresRepoNotFoundMentionedOnlyInTheMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/acme/widgets" {
			fmt.Fprint(w, `{"full_name":"acme/widgets"}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":"OTHER","message":"see REPO_NOT_FOUND in the text"}}`)
	}))
	defer srv.Close()
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	_, err := ListReleases(context.Background(), newTestClient(t, srv), repo, 30)
	if err == nil {
		t.Fatal("a different 404 code was treated as an empty release list")
	}
}

func TestListReleasesKeepsNotFoundWhenTheRepoIsMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":"REPO_NOT_FOUND","message":"Repository not found"}}`)
	}))
	defer srv.Close()
	repo := gvrepo.NewWithHost("acme", "missing", "gitverse.ru")
	_, err := ListReleases(context.Background(), newTestClient(t, srv), repo, 30)
	if err == nil {
		t.Fatal("missing repository was reported as an empty release list")
	}
}
