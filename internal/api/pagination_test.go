package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestParseLinkHeader(t *testing.T) {
	header := `<https://api.gitverse.ru/user/repos?page=2>; rel="next", <https://api.gitverse.ru/user/repos?page=9>; rel="last"`
	links := ParseLinkHeader(header)
	if got := links["next"]; got != "https://api.gitverse.ru/user/repos?page=2" {
		t.Errorf("next = %q", got)
	}
	if got := links["last"]; got != "https://api.gitverse.ru/user/repos?page=9" {
		t.Errorf("last = %q", got)
	}
	if len(ParseLinkHeader("")) != 0 {
		t.Error("empty header should yield no links")
	}
}

// TestListAllFollowsLinkHeader covers the case where the server advertises the
// next page explicitly.
func TestListAllFollowsLinkHeader(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "", "1":
			w.Header().Set("Link", fmt.Sprintf(`<%s/user/repos?page=2>; rel="next"`, srv.URL))
			fmt.Fprint(w, `[{"name":"one"},{"name":"two"}]`)
		default:
			fmt.Fprint(w, `[{"name":"three"}]`)
		}
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/user/repos", 0)
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(repos) != 3 {
		t.Fatalf("got %d repositories, want 3", len(repos))
	}
	if repos[2].Name != "three" {
		t.Errorf("last repository = %q, want three", repos[2].Name)
	}
}

// TestListAllIncrementsPageWithoutLinkHeader covers the GitVerse behaviour
// documented in the specification: page/per_page query parameters only.
func TestListAllIncrementsPageWithoutLinkHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page == 0 {
			page = 1
		}
		switch {
		case page < 3:
			// A full page keeps pagination going.
			items := make([]string, DefaultPerPage)
			for i := range items {
				items[i] = fmt.Sprintf(`{"name":"repo-%d-%d"}`, page, i)
			}
			fmt.Fprintf(w, "[%s]", join(items, ","))
		default:
			fmt.Fprint(w, `[{"name":"last"}]`)
		}
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/user/repos", 0)
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	want := DefaultPerPage*2 + 1
	if len(repos) != want {
		t.Fatalf("got %d repositories, want %d", len(repos), want)
	}
	if repos[len(repos)-1].Name != "last" {
		t.Errorf("last repository = %q, want last", repos[len(repos)-1].Name)
	}
}

func TestListAllSkipsOffHostLinkAndReadsTheNextPage(t *testing.T) {
	var pages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		if page == "" {
			page = "1"
		}
		pages = append(pages, page)
		if page == "1" {
			w.Header().Set("Link", `<https://gitverse.ru/public/api/orgs/acme/repos?page=2>; rel="next"`)
			items := make([]string, DefaultPerPage)
			for i := range items {
				items[i] = fmt.Sprintf(`{"name":"repo-%d"}`, i)
			}
			fmt.Fprintf(w, "[%s]", join(items, ","))
			return
		}
		fmt.Fprint(w, `[{"name":"tail"}]`)
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/orgs/acme/repos", DefaultPerPage+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != DefaultPerPage+1 || repos[len(repos)-1].Name != "tail" {
		t.Fatalf("got %d repos, last %q", len(repos), repos[len(repos)-1].Name)
	}
	if len(pages) != 2 || pages[1] != "2" {
		t.Fatalf("pages %v", pages)
	}
}

func TestListAllFollowsOffHostLinkWhenTheFirstPageIsShort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"name":"tail"}]`)
			return
		}
		w.Header().Set("Link", `<https://gitverse.ru/public/api/orgs/acme/repos?page=2>; rel="next"`)
		fmt.Fprint(w, `[{"name":"only"}]`)
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/orgs/acme/repos", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 || repos[1].Name != "tail" {
		t.Fatalf("got %+v", repos)
	}
}

func TestListAllFollowsRelativeNextLink(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("cursor") == "abc" {
			got = r.URL.RawQuery
			fmt.Fprint(w, `[{"name":"tail"}]`)
			return
		}
		w.Header().Set("Link", `<?cursor=abc>; rel="next"`)
		fmt.Fprint(w, `[{"name":"only"}]`)
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/orgs/acme/repos", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 || got == "" || strings.Contains(got, "page=") {
		t.Fatalf("repos %d query %q", len(repos), got)
	}
}

func TestListAllResolvesRelativeNextAgainstTheRedirectedURL(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/orgs/acme/repos" && r.URL.RawQuery == "":
			http.Redirect(w, r, srv.URL+"/orgs/acme/repos/final", http.StatusTemporaryRedirect)
		case r.URL.Path == "/orgs/acme/repos/final" && r.URL.Query().Get("cursor") == "":
			w.Header().Set("Link", `<?cursor=abc>; rel="next"`)
			fmt.Fprint(w, `[{"name":"only"}]`)
		case r.URL.Path == "/orgs/acme/repos/final" && r.URL.Query().Get("cursor") == "abc":
			fmt.Fprint(w, `[{"name":"tail"}]`)
		default:
			t.Errorf("unexpected %s?%s", r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/orgs/acme/repos", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 || repos[1].Name != "tail" {
		t.Fatalf("got %d, last %q", len(repos), repos[len(repos)-1].Name)
	}
}

func TestListAllRespectsLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"name":"a"},{"name":"b"},{"name":"c"}]`)
	}))
	defer srv.Close()

	repos, err := ListAll[Repository](context.Background(), newTestClient(t, srv), "/user/repos", 2)
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(repos) != 2 {
		t.Errorf("got %d repositories, want 2", len(repos))
	}
}

func TestPaginateStopsOnShortPage(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, `[{"name":"only"}]`)
	}))
	defer srv.Close()

	err := newTestClient(t, srv).Paginate(context.Background(), http.MethodGet, "/user/repos", 0,
		func(body []byte, resp *http.Response) (bool, error) { return true, nil })
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if requests != 1 {
		t.Errorf("made %d requests, want 1", requests)
	}
}

func join(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
