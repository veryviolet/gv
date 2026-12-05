package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"gitverse.ru/veryviolet/gv/internal/gvrepo"
)

func TestNewResourcesTalkToThe13Paths(t *testing.T) {
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	var gotMethod, gotPath, gotQuery, gotBody string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		switch r.URL.Path {
		case "/repos/acme/widgets/labels":
			w.Write([]byte(`[{"name":"bug","color":"B60205"}]`))
		case "/repos/acme/widgets/actions/runs":
			w.Write([]byte(`{"total_count":1,"workflow_runs":[{"id":7,"status":"success","commit_sha":"abc"}]}`))
		case "/repos/acme/widgets/actions/secrets/TOKEN":
			w.WriteHeader(http.StatusCreated)
		case "/repos/acme/widgets/pulls/4/reviews":
			w.Write([]byte(`{"id":9,"state":"APPROVED"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()

	labels, err := ListLabels(ctx, c, repo, 10)
	if err != nil || len(labels) != 1 || labels[0].Name != "bug" {
		t.Fatalf("labels: %v %+v path %s", err, labels, gotPath)
	}

	runs, err := ListWorkflowRuns(ctx, c, repo, RunListOptions{Branch: "main", Limit: 5})
	if err != nil || len(runs) != 1 || runs[0].ID != 7 || runs[0].CommitSHA != "abc" {
		t.Fatalf("runs: %v %+v query %s", err, runs, gotQuery)
	}
	if !strings.Contains(gotQuery, "branch=main") || !strings.Contains(gotQuery, "page=1") {
		t.Fatalf("run query = %q", gotQuery)
	}

	if err := SetSecret(ctx, c, repo, "", "TOKEN", "s3cret"); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPut || gotPath != "/repos/acme/widgets/actions/secrets/TOKEN" || !strings.Contains(gotQuery, "value=s3cret") {
		t.Fatalf("secret %s %s ? %s", gotMethod, gotPath, gotQuery)
	}

	review, err := CreatePullReview(ctx, c, repo, 4, CreatePullReviewOptionsRequest{
		Event: ReviewStateTypeRequest(Ptr("APPROVED")),
		Body:  Ptr("ship it"),
	})
	if err != nil || review.State != "APPROVED" {
		t.Fatalf("review: %v %+v body %s", err, review, gotBody)
	}
	if !strings.Contains(gotBody, `"event":"APPROVED"`) || !strings.Contains(gotBody, `"body":"ship it"`) {
		t.Fatalf("review body %s", gotBody)
	}
}

func TestEachPageReadsPastAShortPageWhenTotalSaysSo(t *testing.T) {
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		switch r.URL.Query().Get("page") {
		case "2":
			fmt.Fprint(w, `{"total_count":2,"workflow_runs":[{"id":2}]}`)
		default:
			fmt.Fprint(w, `{"total_count":2,"workflow_runs":[{"id":1}]}`)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	// Point the client at the test server by using a path the test server serves.
	var out []ActionRun
	err := eachPage(context.Background(), c, "/repos/acme/widgets/actions/runs", nil, 0, func(body []byte) (int, error) {
		var page RunsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.WorkflowRuns...)
		return len(page.WorkflowRuns), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if pages < 2 || len(out) < 2 {
		t.Fatalf("pages %d items %d", pages, len(out))
	}
	_ = repo
}

func TestEachPageReadsTheItemPastOneThousandPages(t *testing.T) {
	const total = 50001
	const per = 50
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		start := (page - 1) * per
		n := per
		if start >= total {
			n = 0
		} else if start+n > total {
			n = total - start
		}
		var b strings.Builder
		fmt.Fprintf(&b, `{"total_count":%d,"workflow_runs":[`, total)
		for i := 0; i < n; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"id":%d}`, start+i+1)
		}
		b.WriteString(`]}`)
		_, _ = w.Write([]byte(b.String()))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	var out []ActionRun
	err := eachPage(context.Background(), c, "/repos/acme/widgets/actions/runs", nil, 0, func(body []byte) (int, error) {
		var page RunsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.WorkflowRuns...)
		return len(page.WorkflowRuns), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if pages != 1001 || len(out) != total {
		t.Fatalf("pages %d items %d", pages, len(out))
	}
}

func TestEachPageErrorsWhenAnEmptyPageLeavesTheTotalUnread(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"total_count":2,"workflow_runs":[]}`)
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	err := eachPage(context.Background(), c, "/repos/acme/widgets/actions/runs", nil, 0, func(body []byte) (int, error) {
		var page RunsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		return len(page.WorkflowRuns), nil
	})
	if err == nil {
		t.Fatal("empty page with an unmet total_count returned success")
	}
}

func TestProjectColumnPaths(t *testing.T) {
	repo := gvrepo.NewWithHost("acme", "widgets", "gitverse.ru")
	var gotMethod, gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		switch r.Method {
		case http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":8,"title":"Doing"}`)
		case http.MethodPatch:
			fmt.Fprint(w, `{"id":8,"title":"Done"}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()
	col, err := CreateProjectColumn(ctx, c, repo, 3, CreateProjectColumnRequest{Title: "Doing"})
	if err != nil || col.ID != 8 || gotMethod != http.MethodPost || gotPath != "/repos/acme/widgets/projects/3/columns" {
		t.Fatalf("create %v %+v %s %s", err, col, gotMethod, gotPath)
	}
	col, err = UpdateProjectColumn(ctx, c, repo, 3, 8, UpdateProjectColumnRequest{Title: Ptr("Done")})
	if err != nil || col.Title != "Done" || gotPath != "/repos/acme/widgets/projects/3/columns/8" {
		t.Fatalf("update %v %+v %s", err, col, gotPath)
	}
	move := true
	if err := DeleteProjectColumn(ctx, c, repo, 3, 8, &move, 9); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodDelete || !strings.Contains(gotQuery, "task_action=true") || !strings.Contains(gotQuery, "move_status_id=9") {
		t.Fatalf("delete %s ? %s", gotMethod, gotQuery)
	}
}

func TestOrgSecretPathDoesNotNeedRepo(t *testing.T) {
	if got := secretPath(nil, "acme", "TOKEN"); got != "/orgs/acme/actions/secrets/TOKEN" {
		t.Fatalf("secret path %s", got)
	}
	if got := variablePath(nil, "acme", "NAME"); got != "/orgs/acme/actions/variables/NAME" {
		t.Fatalf("variable path %s", got)
	}
}
