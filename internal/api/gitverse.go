package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"gitverse.ru/veryviolet/gv/internal/gvrepo"
)

// GitVerse-only resources. The request bodies for repository groups are
// documented in the specification as prose rather than JSON Schema, so the
// structs below follow that prose: the field names are the ones the operation
// descriptions list.

// RepoGroupWrite is the body of create and update.
type RepoGroupWrite struct {
	Name        string `json:"name,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
	ParentID    *int64 `json:"parent_id,omitempty"`
	Private     *bool  `json:"private,omitempty"`
}

// RepoGroupGrantWrite is "{subject_type: user|team, subject_id, access_mode}".
type RepoGroupGrantWrite struct {
	SubjectType string `json:"subject_type"`
	SubjectID   int64  `json:"subject_id"`
	AccessMode  string `json:"access_mode"`
}

// RepoGroupAssignmentWrite is "{group_id: number|null}". A nil id moves the
// repository to the organization root.
type RepoGroupAssignmentWrite struct {
	GroupID *int64 `json:"group_id"`
}

func orgPath(org, format string, args ...any) string {
	base := "/orgs/" + url.PathEscape(org)
	if format == "" {
		return base
	}
	return base + "/" + fmt.Sprintf(format, args...)
}

// ListRepoGroupTree returns one level of an organization's repository groups.
// parentID 0 is the top level.
func ListRepoGroupTree(ctx context.Context, c *Client, org string, parentID int64) (*RepoGroupTree, error) {
	q := url.Values{}
	if parentID > 0 {
		q.Set("parent_id", fmt.Sprintf("%d", parentID))
	}
	var tree RepoGroupTree
	path := withQuery(orgPath(org, "repo-groups/tree"), q)
	if err := c.REST(ctx, http.MethodGet, path, nil, &tree); err != nil {
		return nil, err
	}
	return &tree, nil
}

// GetRepoGroup fetches a group by id.
func GetRepoGroup(ctx context.Context, c *Client, org string, id int64) (*RepoGroup, error) {
	var g RepoGroup
	if err := c.REST(ctx, http.MethodGet, orgPath(org, "repo-groups/%d", id), nil, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// GetRepoGroupByPath fetches a group by its slash-separated path.
func GetRepoGroupByPath(ctx context.Context, c *Client, org, path string) (*RepoGroup, error) {
	var g RepoGroup
	p := withQuery(orgPath(org, "repo-groups/by-path"), url.Values{"path": {path}})
	if err := c.REST(ctx, http.MethodGet, p, nil, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// CreateRepoGroup creates a group. name, display name and private are required
// by the description of the operation.
func CreateRepoGroup(ctx context.Context, c *Client, org string, in RepoGroupWrite) (*RepoGroup, error) {
	var g RepoGroup
	if err := c.RESTWithBody(ctx, http.MethodPost, orgPath(org, "repo-groups"), in, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// UpdateRepoGroup edits a group.
func UpdateRepoGroup(ctx context.Context, c *Client, org string, id int64, in RepoGroupWrite) (*RepoGroup, error) {
	var g RepoGroup
	if err := c.RESTWithBody(ctx, http.MethodPatch, orgPath(org, "repo-groups/%d", id), in, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// DeleteRepoGroup deletes a group.
func DeleteRepoGroup(ctx context.Context, c *Client, org string, id int64) error {
	return c.REST(ctx, http.MethodDelete, orgPath(org, "repo-groups/%d", id), nil, nil)
}

// ListRepoGroupGrants lists who can access a group.
func ListRepoGroupGrants(ctx context.Context, c *Client, org string, id int64) ([]RepoGroupSubjectAccess, error) {
	return ListAll[RepoGroupSubjectAccess](ctx, c, orgPath(org, "repo-groups/%d/grants", id), 0)
}

// CreateRepoGroupGrant grants a user or a team access. A user who is not yet
// a member comes back as an invitation with HTTP 202; the body is then not a
// grant, and this returns a nil grant and a non-nil invitation.
func CreateRepoGroupGrant(ctx context.Context, c *Client, org string, id int64, in RepoGroupGrantWrite) (*RepoGroupGrant, *RepoGroupInvitation, error) {
	data, err := json.Marshal(in)
	if err != nil {
		return nil, nil, err
	}
	req, err := c.NewRequest(ctx, http.MethodPost, orgPath(org, "repo-groups/%d/grants", id), bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	resp, err := c.Do(req)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, nil, err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode == http.StatusAccepted {
		var inv RepoGroupInvitation
		if err := json.Unmarshal(body, &inv); err != nil {
			return nil, nil, err
		}
		return nil, &inv, nil
	}
	var grant RepoGroupGrant
	if len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, &grant); err != nil {
			return nil, nil, err
		}
	}
	return &grant, nil, nil
}

// DeleteRepoGroupGrant removes a grant.
func DeleteRepoGroupGrant(ctx context.Context, c *Client, org string, groupID, grantID int64) error {
	return c.REST(ctx, http.MethodDelete, orgPath(org, "repo-groups/%d/grants/%d", groupID, grantID), nil, nil)
}

// GetRepoGroupAssignment reports which group a repository belongs to.
func GetRepoGroupAssignment(ctx context.Context, c *Client, repo gvrepo.Interface) (*RepoGroupAssignment, error) {
	var a RepoGroupAssignment
	if err := c.REST(ctx, http.MethodGet, repoPath(repo, "repo-group"), nil, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// SetRepoGroupAssignment moves a repository into a group. A nil group id
// moves it to the organization root.
func SetRepoGroupAssignment(ctx context.Context, c *Client, repo gvrepo.Interface, groupID *int64) (*RepoGroupAssignment, error) {
	var a RepoGroupAssignment
	in := RepoGroupAssignmentWrite{GroupID: groupID}
	if err := c.RESTWithBody(ctx, http.MethodPut, repoPath(repo, "repo-group"), in, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// ListMyRepoGroupInvitations lists invitations addressed to the current user.
// Membership in the organization is not required.
func ListMyRepoGroupInvitations(ctx context.Context, c *Client, org string, limit int) ([]RepoGroupInvitation, error) {
	return ListAll[RepoGroupInvitation](ctx, c, orgPath(org, "repo-groups/invitations"), limit)
}

// AcceptRepoGroupInvitation accepts an invitation addressed to the current user.
func AcceptRepoGroupInvitation(ctx context.Context, c *Client, org string, id int64) error {
	return c.REST(ctx, http.MethodPatch, orgPath(org, "repo-groups/invitations/%d", id), nil, nil)
}

// DeclineRepoGroupInvitation declines an invitation addressed to the current user.
func DeclineRepoGroupInvitation(ctx context.Context, c *Client, org string, id int64) error {
	return c.REST(ctx, http.MethodDelete, orgPath(org, "repo-groups/invitations/%d", id), nil, nil)
}

// ListRepoGroupInvitations lists invitations a group has sent.
func ListRepoGroupInvitations(ctx context.Context, c *Client, org string, groupID int64, limit int) ([]RepoGroupInvitation, error) {
	return ListAll[RepoGroupInvitation](ctx, c, orgPath(org, "repo-groups/%d/invitations", groupID), limit)
}

// CancelRepoGroupInvitation cancels an invitation the group has sent.
func CancelRepoGroupInvitation(ctx context.Context, c *Client, org string, groupID, invitationID int64) error {
	return c.REST(ctx, http.MethodDelete, orgPath(org, "repo-groups/%d/invitations/%d", groupID, invitationID), nil, nil)
}

// ListIssueTypes lists the issue types of an organization.
func ListIssueTypes(ctx context.Context, c *Client, org string) ([]IssueType, error) {
	var list IssueTypeList
	if err := c.REST(ctx, http.MethodGet, orgPath(org, "issue-types"), nil, &list); err != nil {
		return nil, err
	}
	return list.Data, nil
}

// UploadIssueAttachment attaches a file to an issue. The field name is the
// same "attachment" the release upload uses.
func UploadIssueAttachment(ctx context.Context, c *Client, repo gvrepo.Interface, number int, path string) ([]IssueAttachment, error) {
	return uploadAttachment(ctx, c, repoPath(repo, "issues/%d/attachments", number), path)
}

// DeleteIssueAttachment removes an attachment from an issue.
func DeleteIssueAttachment(ctx context.Context, c *Client, repo gvrepo.Interface, number int, id int64) error {
	return c.REST(ctx, http.MethodDelete, repoPath(repo, "issues/%d/attachments/%d", number, id), nil, nil)
}

func uploadAttachment(ctx context.Context, c *Client, endpoint, path string) ([]IssueAttachment, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("attachment", filepath.Base(path))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	req, err := c.NewUploadRequest(ctx, http.MethodPost, endpoint, w.FormDataContentType(), &buf)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var out []IssueAttachment
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decoding the attachment response: %w", err)
	}
	return out, nil
}

// MigrateRepository starts an import from another Git host.
func MigrateRepository(ctx context.Context, c *Client, in MigrateRepoRequest) (*RepositoryMigration, error) {
	var m RepositoryMigration
	if err := c.RESTWithBody(ctx, http.MethodPost, "/repos/migrate", in, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// MigrationStatus reports how an import is going. owner and name are the
// repository being created.
func MigrationStatus(ctx context.Context, c *Client, owner, name string) (*RepositoryMigration, error) {
	var m RepositoryMigration
	path := fmt.Sprintf("/repos/%s/%s/migration/status", url.PathEscape(owner), url.PathEscape(name))
	if err := c.REST(ctx, http.MethodGet, path, nil, &m); err != nil {
		return nil, err
	}
	return &m, nil
}
