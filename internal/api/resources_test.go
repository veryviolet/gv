package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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
