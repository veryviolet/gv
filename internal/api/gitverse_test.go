package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepoGroupInvitationPaths(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		switch {
		case r.Method == http.MethodGet:
			fmt.Fprint(w, `[{"id":4,"invitee_login":"ada","access_mode":"write","group_name":"platform"}]`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()

	mine, err := ListMyRepoGroupInvitations(ctx, c, "acme", 10)
	if err != nil || len(mine) != 1 || mine[0].InviteeLogin != "ada" || gotPath != "/orgs/acme/repo-groups/invitations" {
		t.Fatalf("mine %v %+v %s", err, mine, gotPath)
	}
	if err := AcceptRepoGroupInvitation(ctx, c, "acme", 4); err != nil || gotMethod != http.MethodPatch || gotPath != "/orgs/acme/repo-groups/invitations/4" {
		t.Fatalf("accept %v %s %s", err, gotMethod, gotPath)
	}
	if err := DeclineRepoGroupInvitation(ctx, c, "acme", 4); err != nil || gotMethod != http.MethodDelete || gotPath != "/orgs/acme/repo-groups/invitations/4" {
		t.Fatalf("decline %v %s %s", err, gotMethod, gotPath)
	}
	sent, err := ListRepoGroupInvitations(ctx, c, "acme", 12, 10)
	if err != nil || len(sent) != 1 || gotPath != "/orgs/acme/repo-groups/12/invitations" {
		t.Fatalf("sent %v %+v %s", err, sent, gotPath)
	}
	if err := CancelRepoGroupInvitation(ctx, c, "acme", 12, 4); err != nil || gotPath != "/orgs/acme/repo-groups/12/invitations/4" {
		t.Fatalf("cancel %v %s", err, gotPath)
	}
	if strings.Contains(gotPath, " ") {
		t.Fatalf("path %s", gotPath)
	}
}
