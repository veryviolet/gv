package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"gitverse.ru/veryviolet/gv/internal/gvrepo"
)

// These wrappers cover the parts of API 1.13 that map onto gh commands:
// labels, reviews, milestones, projects, Actions, organisations and the
// issue links GitVerse added after 1.8. Endpoints that return a bare JSON
// array go through ListAll; wrapped list objects are paged here because
// ListAll only understands arrays.

// eachPage walks a wrapped list. page reports how many items the body held.
// extra query values are sent on every page. limit 0 means no cap.
func eachPage(ctx context.Context, c *Client, path string, extra url.Values, limit int, page func(body []byte) (int, error)) error {
	perPage := 50
	if limit > 0 && limit < perPage {
		perPage = limit
	}
	got := 0
	prev := ""
	const maxPages = 1000
	for n := 1; ; n++ {
		q := url.Values{}
		for k, vs := range extra {
			for _, v := range vs {
				if v != "" {
					q.Add(k, v)
				}
			}
		}
		q.Set("page", strconv.Itoa(n))
		// Milestones page with "limit"; every other wrapped list uses "per_page".
		// Sending the wrong name makes GitVerse answer 400.
		if _, ok := extra["limit"]; ok {
			q.Set("limit", strconv.Itoa(perPage))
		} else {
			q.Set("per_page", strconv.Itoa(perPage))
		}

		req, err := c.NewRequest(ctx, http.MethodGet, withQuery(path, q), nil)
		if err != nil {
			return err
		}
		resp, err := c.Do(req)
		if err != nil {
			if resp != nil {
				resp.Body.Close()
			}
			return err
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return err
		}
		count, err := page(body)
		if err != nil {
			return err
		}
		got += count
		sum := string(body)
		if n > 1 && sum == prev {
			return fmt.Errorf("page %d repeated the previous page", n)
		}
		prev = sum
		var meta struct {
			TotalCount int64 `json:"total_count"`
		}
		_ = json.Unmarshal(body, &meta)
		if limit > 0 && got >= limit {
			return nil
		}
		if meta.TotalCount > 0 && int64(got) >= meta.TotalCount {
			return nil
		}
		// An empty page that has not reached total_count is a stall, not
		// the end of the list. Stopping here would hide the unread tail.
		if count == 0 {
			if meta.TotalCount > int64(got) {
				return fmt.Errorf("page %d was empty with %d of %d items", n, got, meta.TotalCount)
			}
			return nil
		}
		if meta.TotalCount == 0 && count < perPage {
			return nil
		}
		// Cap only a walk that states no total. A fixed page cap would
		// drop the last records when total_count needs more than that.
		if meta.TotalCount == 0 && n >= maxPages {
			return fmt.Errorf("stopped after %d pages with %d items", n, got)
		}
		if meta.TotalCount > 0 && int64(n) > meta.TotalCount {
			return fmt.Errorf("page %d passed total_count %d with %d items", n, meta.TotalCount, got)
		}
	}
}

func decodeJSON(body []byte, out any) error {
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return json.Unmarshal(body, out)
}

// ---------------------------------------------------------------- labels

// ListLabels lists the labels of a repository.
func ListLabels(ctx context.Context, c *Client, repo gvrepo.Interface, limit int) ([]Label, error) {
	return ListAll[Label](ctx, c, withQuery(repoPath(repo, "labels"), url.Values{"limit": {"100"}}), limit)
}

// GetLabel fetches one label by name.
func GetLabel(ctx context.Context, c *Client, repo gvrepo.Interface, name string) (*Label, error) {
	var label Label
	path := repoPath(repo, "labels/%s", url.PathEscape(name))
	if err := c.REST(ctx, http.MethodGet, path, nil, &label); err != nil {
		return nil, err
	}
	return &label, nil
}

// CreateLabel creates a label. Color is required by the API.
func CreateLabel(ctx context.Context, c *Client, repo gvrepo.Interface, in CreateLabelOptionRequest) (*Label, error) {
	var label Label
	if err := c.RESTWithBody(ctx, http.MethodPost, repoPath(repo, "labels"), in, &label); err != nil {
		return nil, err
	}
	return &label, nil
}

// UpdateLabel edits a label. The name in the path is the current name.
func UpdateLabel(ctx context.Context, c *Client, repo gvrepo.Interface, name string, in EditLabelOptionRequest) (*Label, error) {
	var label Label
	path := repoPath(repo, "labels/%s", url.PathEscape(name))
	if err := c.RESTWithBody(ctx, http.MethodPatch, path, in, &label); err != nil {
		return nil, err
	}
	return &label, nil
}

// ---------------------------------------------------------------- reviews

// ListPullReviews lists reviews on a pull request.
func ListPullReviews(ctx context.Context, c *Client, repo gvrepo.Interface, number, limit int) ([]PullReview, error) {
	return ListAll[PullReview](ctx, c, repoPath(repo, "pulls/%d/reviews", number), limit)
}

// CreatePullReview opens a review. Event is one of APPROVED, COMMENT,
// REQUEST_CHANGES. An empty event leaves the review pending, which is how
// the API spells a review that has not been submitted.
func CreatePullReview(ctx context.Context, c *Client, repo gvrepo.Interface, number int, in CreatePullReviewOptionsRequest) (*PullReview, error) {
	var review PullReview
	path := repoPath(repo, "pulls/%d/reviews", number)
	if err := c.RESTWithBody(ctx, http.MethodPost, path, in, &review); err != nil {
		return nil, err
	}
	return &review, nil
}

// ---------------------------------------------------------------- milestones

// ListMilestones lists milestones. state is open, closed or all.
func ListMilestones(ctx context.Context, c *Client, repo gvrepo.Interface, state string, limit int) ([]Milestone, error) {
	var out []Milestone
	err := eachPage(ctx, c, repoPath(repo, "milestones"), url.Values{"state": {state}, "limit": {"1"}}, limit, func(body []byte) (int, error) {
		var page MilestoneList
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Data...)
		return len(page.Data), nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// CreateMilestone opens a milestone.
func CreateMilestone(ctx context.Context, c *Client, repo gvrepo.Interface, in CreateMilestoneOptionRequest) (*Milestone, error) {
	var m Milestone
	if err := c.RESTWithBody(ctx, http.MethodPost, repoPath(repo, "milestones"), in, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// milestonePatch is the body of PATCH /milestones/{id}. The published schema
// request.UpdateMilestoneOption declares no properties; the fields below are
// the ones create accepts, plus state, which is how a milestone is closed.
type milestonePatch struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	DueOn       *string `json:"due_on,omitempty"`
	State       *string `json:"state,omitempty"`
}

// UpdateMilestone edits a milestone.
func UpdateMilestone(ctx context.Context, c *Client, repo gvrepo.Interface, id int64, title, description, dueOn, state string) (*Milestone, error) {
	in := milestonePatch{}
	if title != "" {
		in.Title = Ptr(title)
	}
	if description != "" {
		in.Description = Ptr(description)
	}
	if dueOn != "" {
		in.DueOn = Ptr(dueOn)
	}
	if state != "" {
		in.State = Ptr(state)
	}
	var m Milestone
	path := repoPath(repo, "milestones/%d", id)
	if err := c.RESTWithBody(ctx, http.MethodPatch, path, in, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// DeleteMilestone deletes a milestone.
func DeleteMilestone(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) error {
	return c.REST(ctx, http.MethodDelete, repoPath(repo, "milestones/%d", id), nil, nil)
}

// MilestoneByName finds a milestone by its title, looking through open and
// closed ones. Issue create takes a numeric id; commands accept the title.
func MilestoneByName(ctx context.Context, c *Client, repo gvrepo.Interface, name string) (*Milestone, error) {
	all, err := ListMilestones(ctx, c, repo, "all", 0)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if strings.EqualFold(all[i].Title, name) {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("no milestone named %q", name)
}

// ---------------------------------------------------------------- projects

// ListProjects lists repository projects.
func ListProjects(ctx context.Context, c *Client, repo gvrepo.Interface, limit int) ([]Project, error) {
	return ListAll[Project](ctx, c, withQuery(repoPath(repo, "projects"), url.Values{"limit": {"100"}}), limit)
}

// GetProject fetches a project by id.
func GetProject(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) (*Project, error) {
	var p Project
	if err := c.REST(ctx, http.MethodGet, repoPath(repo, "projects/%d", id), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProject creates a project.
func CreateProject(ctx context.Context, c *Client, repo gvrepo.Interface, in CreateProjectRequest) (*Project, error) {
	var p Project
	if err := c.RESTWithBody(ctx, http.MethodPost, repoPath(repo, "projects"), in, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdateProject edits a project. state "closed" closes it.
func UpdateProject(ctx context.Context, c *Client, repo gvrepo.Interface, id int64, in UpdateProjectRequest) (*Project, error) {
	var p Project
	path := repoPath(repo, "projects/%d", id)
	if err := c.RESTWithBody(ctx, http.MethodPatch, path, in, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// DeleteProject deletes a project.
func DeleteProject(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) error {
	return c.REST(ctx, http.MethodDelete, repoPath(repo, "projects/%d", id), nil, nil)
}

// ListProjectItems lists items of a project. The path parameter is the same
// id GetProject uses; the specification names it project_number.
func ListProjectItems(ctx context.Context, c *Client, repo gvrepo.Interface, projectID int64, limit int) ([]ProjectItem, error) {
	return ListAll[ProjectItem](ctx, c, repoPath(repo, "projects/%d/items", projectID), limit)
}

// AddProjectItem adds an issue or pull request. itemType is "Issue" or
// "PullRequest", matching the example in the specification.
func AddProjectItem(ctx context.Context, c *Client, repo gvrepo.Interface, projectID int64, in CreateProjectItemRequest) error {
	return c.RESTWithBody(ctx, http.MethodPost, repoPath(repo, "projects/%d/items", projectID), in, nil)
}

// DeleteProjectItem removes an item from a project.
func DeleteProjectItem(ctx context.Context, c *Client, repo gvrepo.Interface, projectID, itemID int64) error {
	return c.REST(ctx, http.MethodDelete, repoPath(repo, "projects/%d/items/%d", projectID, itemID), nil, nil)
}

// CreateProjectColumn adds a column to a project.
func CreateProjectColumn(ctx context.Context, c *Client, repo gvrepo.Interface, projectID int64, in CreateProjectColumnRequest) (*ProjectColumn, error) {
	var col ProjectColumn
	path := repoPath(repo, "projects/%d/columns", projectID)
	if err := c.RESTWithBody(ctx, http.MethodPost, path, in, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// UpdateProjectColumn edits a column.
func UpdateProjectColumn(ctx context.Context, c *Client, repo gvrepo.Interface, projectID, columnID int64, in UpdateProjectColumnRequest) (*ProjectColumn, error) {
	var col ProjectColumn
	path := repoPath(repo, "projects/%d/columns/%d", projectID, columnID)
	if err := c.RESTWithBody(ctx, http.MethodPatch, path, in, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// DeleteProjectColumn deletes a column. taskAction nil omits the query.
// true moves tasks to moveStatusID; false removes them from the project.
func DeleteProjectColumn(ctx context.Context, c *Client, repo gvrepo.Interface, projectID, columnID int64, taskAction *bool, moveStatusID int64) error {
	q := url.Values{}
	if taskAction != nil {
		q.Set("task_action", strconv.FormatBool(*taskAction))
	}
	if moveStatusID > 0 {
		q.Set("move_status_id", strconv.FormatInt(moveStatusID, 10))
	}
	path := withQuery(repoPath(repo, "projects/%d/columns/%d", projectID, columnID), q)
	return c.REST(ctx, http.MethodDelete, path, nil, nil)
}

// ---------------------------------------------------------------- actions

// RunListOptions filters GET /repos/{owner}/{repo}/actions/runs.
type RunListOptions struct {
	Actor  string
	Branch string
	Event  string
	Status string
	Limit  int
}

// ListWorkflowRuns lists workflow runs.
func ListWorkflowRuns(ctx context.Context, c *Client, repo gvrepo.Interface, opts RunListOptions) ([]ActionRun, error) {
	q := url.Values{}
	set := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	set("actor", opts.Actor)
	set("branch", opts.Branch)
	set("event", opts.Event)
	set("status", opts.Status)
	var out []ActionRun
	err := eachPage(ctx, c, repoPath(repo, "actions/runs"), q, opts.Limit, func(body []byte) (int, error) {
		var page RunsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.WorkflowRuns...)
		return len(page.WorkflowRuns), nil
	})
	if err != nil {
		return nil, err
	}
	if opts.Limit > 0 && len(out) > opts.Limit {
		out = out[:opts.Limit]
	}
	return out, nil
}

// GetWorkflowRun fetches one run.
func GetWorkflowRun(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) (*ActionRun, error) {
	var run ActionRun
	if err := c.REST(ctx, http.MethodGet, repoPath(repo, "actions/runs/%d", id), nil, &run); err != nil {
		return nil, err
	}
	return &run, nil
}

// ListRunJobs lists the jobs of a run.
func ListRunJobs(ctx context.Context, c *Client, repo gvrepo.Interface, runID int64) ([]ActionRunJob, error) {
	var out []ActionRunJob
	err := eachPage(ctx, c, repoPath(repo, "actions/runs/%d/jobs", runID), nil, 0, func(body []byte) (int, error) {
		var page JobsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Jobs...)
		return len(page.Jobs), nil
	})
	return out, err
}

// CancelWorkflowRun cancels a run.
func CancelWorkflowRun(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) error {
	return c.REST(ctx, http.MethodPost, repoPath(repo, "actions/runs/%d/cancel", id), nil, nil)
}

// RerunWorkflowRun reruns a whole run.
func RerunWorkflowRun(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) error {
	return c.REST(ctx, http.MethodPost, repoPath(repo, "actions/runs/%d/rerun", id), nil, nil)
}

// RerunWorkflowJob reruns one job.
func RerunWorkflowJob(ctx context.Context, c *Client, repo gvrepo.Interface, jobID int64) error {
	return c.REST(ctx, http.MethodPost, repoPath(repo, "actions/jobs/%d/rerun", jobID), nil, nil)
}

// ListWorkflows lists Actions workflows.
func ListWorkflows(ctx context.Context, c *Client, repo gvrepo.Interface, limit int) ([]WorkflowItem, error) {
	var out []WorkflowItem
	err := eachPage(ctx, c, repoPath(repo, "actions/workflows"), nil, limit, func(body []byte) (int, error) {
		var page WorkflowsResponse
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Workflows...)
		return len(page.Workflows), nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetWorkflow fetches a workflow by file name or id.
func GetWorkflow(ctx context.Context, c *Client, repo gvrepo.Interface, workflow string) (*WorkflowItem, error) {
	var item WorkflowItem
	path := repoPath(repo, "actions/workflows/%s", url.PathEscape(workflow))
	if err := c.REST(ctx, http.MethodGet, path, nil, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// DispatchWorkflow triggers workflow_dispatch. ref is a branch unless tag is set.
func DispatchWorkflow(ctx context.Context, c *Client, repo gvrepo.Interface, workflow, ref string, tag bool, inputs map[string]string) error {
	q := url.Values{}
	if ref != "" {
		if tag {
			q.Set("tag", ref)
		} else {
			q.Set("branch", ref)
		}
	}
	path := withQuery(repoPath(repo, "actions/workflows/%s/dispatches", url.PathEscape(workflow)), q)
	// The specification requires an inputs object. An omitted body is not one.
	if inputs == nil {
		inputs = map[string]string{}
	}
	return c.RESTWithBody(ctx, http.MethodPost, path, inputs, nil)
}

// ListVariables lists Actions variables for a repository, or for an
// organisation when org is not empty.
func ListVariables(ctx context.Context, c *Client, repo gvrepo.Interface, org string, limit int) ([]Variable, error) {
	var out []Variable
	err := eachPage(ctx, c, variablePath(repo, org, ""), nil, limit, func(body []byte) (int, error) {
		var page VariableList
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Variables...)
		return len(page.Variables), nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetVariable fetches one variable.
func GetVariable(ctx context.Context, c *Client, repo gvrepo.Interface, org, name string) (*Variable, error) {
	var v Variable
	path := variablePath(repo, org, name)
	if err := c.REST(ctx, http.MethodGet, path, nil, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// SetVariable creates or replaces a variable. The API creates with POST and
// updates with PATCH; a 409 on create is treated as "already exists" and
// retried as an update, which is what `gh variable set` does.
func SetVariable(ctx context.Context, c *Client, repo gvrepo.Interface, org, name, value string) error {
	in := CreateVariableRequest{Name: name, Value: value}
	err := c.RESTWithBody(ctx, http.MethodPost, variablePath(repo, org, ""), in, nil)
	if err == nil {
		return nil
	}
	var httpErr *HTTPError
	if !asHTTP(err, &httpErr) || httpErr.StatusCode != http.StatusConflict {
		return err
	}
	return c.RESTWithBody(ctx, http.MethodPatch, variablePath(repo, org, name), in, nil)
}

// DeleteVariable deletes a variable.
func DeleteVariable(ctx context.Context, c *Client, repo gvrepo.Interface, org, name string) error {
	return c.REST(ctx, http.MethodDelete, variablePath(repo, org, name), nil, nil)
}

func variablePath(repo gvrepo.Interface, org, name string) string {
	base := "/orgs/" + url.PathEscape(org) + "/actions/variables"
	if org == "" {
		base = repoPath(repo, "actions/variables")
	}
	if name == "" {
		return base
	}
	return base + "/" + url.PathEscape(name)
}

// ListSecrets lists Actions secrets. Values are not part of the response.
func ListSecrets(ctx context.Context, c *Client, repo gvrepo.Interface, org string, limit int) ([]Secret, error) {
	var out []Secret
	err := eachPage(ctx, c, secretPath(repo, org, ""), nil, limit, func(body []byte) (int, error) {
		var page SecretList
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Secrets...)
		return len(page.Secrets), nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SetSecret creates or replaces a secret. GitVerse takes the value as a query
// parameter, not as a libsodium box the way GitHub does.
func SetSecret(ctx context.Context, c *Client, repo gvrepo.Interface, org, name, value string) error {
	path := withQuery(secretPath(repo, org, name), url.Values{"value": {value}})
	return c.REST(ctx, http.MethodPut, path, nil, nil)
}

// DeleteSecret deletes a secret.
func DeleteSecret(ctx context.Context, c *Client, repo gvrepo.Interface, org, name string) error {
	return c.REST(ctx, http.MethodDelete, secretPath(repo, org, name), nil, nil)
}

func secretPath(repo gvrepo.Interface, org, name string) string {
	base := "/orgs/" + url.PathEscape(org) + "/actions/secrets"
	if org == "" {
		base = repoPath(repo, "actions/secrets")
	}
	if name == "" {
		return base
	}
	return base + "/" + url.PathEscape(name)
}

// ListArtifacts lists workflow artifacts in a repository.
func ListArtifacts(ctx context.Context, c *Client, repo gvrepo.Interface, limit int) ([]ActionArtifact, error) {
	var out []ActionArtifact
	err := eachPage(ctx, c, repoPath(repo, "actions/artifacts"), nil, limit, func(body []byte) (int, error) {
		var page ActionArtifactList
		if err := decodeJSON(body, &page); err != nil {
			return 0, err
		}
		out = append(out, page.Artifacts...)
		return len(page.Artifacts), nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// DownloadArtifact writes the zip of an artifact to dst.
func DownloadArtifact(ctx context.Context, c *Client, repo gvrepo.Interface, id int64, dst io.Writer) error {
	return c.WriteBody(ctx, http.MethodGet, repoPath(repo, "actions/artifacts/%d/zip/raw", id), dst)
}

// ---------------------------------------------------------------- orgs, files, issues

// ListMyOrgs lists organisations the authenticated user belongs to.
func ListMyOrgs(ctx context.Context, c *Client, limit int) ([]Organization, error) {
	return ListAll[Organization](ctx, c, "/user/orgs", limit)
}

// DownloadReleaseAsset writes one release asset to dst.
func DownloadReleaseAsset(ctx context.Context, c *Client, repo gvrepo.Interface, tag, name string, dst io.Writer) error {
	var path string
	if tag == "" || tag == "latest" {
		path = repoPath(repo, "releases/latest/download/%s", url.PathEscape(name))
	} else {
		path = repoPath(repo, "releases/download/%s/%s", url.PathEscape(tag), url.PathEscape(name))
	}
	return c.WriteBody(ctx, http.MethodGet, path, dst)
}

// WriteRawFile copies a file from a branch, tag or commit to dst.
// kind is "branch", "tag" or "commit".
func WriteRawFile(ctx context.Context, c *Client, repo gvrepo.Interface, kind, ref, file string, dst io.Writer) error {
	switch kind {
	case "branch", "tag", "commit":
	default:
		return fmt.Errorf("unknown file ref kind %q", kind)
	}
	path := repoPath(repo, "raw/%s/%s/%s", url.PathEscape(kind), url.PathEscape(ref), escapePath(file))
	return c.WriteBody(ctx, http.MethodGet, path, dst)
}

// GetIssueDevelopment lists branches and pull requests linked to an issue.
func GetIssueDevelopment(ctx context.Context, c *Client, repo gvrepo.Interface, number int) (*IssueDevelopment, error) {
	var dev IssueDevelopment
	path := repoPath(repo, "issues/%d/development", number)
	if err := c.REST(ctx, http.MethodGet, path, nil, &dev); err != nil {
		return nil, err
	}
	return &dev, nil
}

// AddIssueDevelopment attaches branches and pull requests to an issue.
func AddIssueDevelopment(ctx context.Context, c *Client, repo gvrepo.Interface, number int, in IssueDevelopmentRequest) (*IssueDevelopment, error) {
	var dev IssueDevelopment
	path := repoPath(repo, "issues/%d/development", number)
	if err := c.RESTWithBody(ctx, http.MethodPost, path, in, &dev); err != nil {
		return nil, err
	}
	return &dev, nil
}

// RemoveIssueDevelopment detaches branches and pull requests from an issue.
func RemoveIssueDevelopment(ctx context.Context, c *Client, repo gvrepo.Interface, number int, in IssueDevelopmentRequest) error {
	path := repoPath(repo, "issues/%d/development", number)
	return c.RESTWithBody(ctx, http.MethodDelete, path, in, nil)
}

// DeleteIssue deletes one issue. The API only offers bulk delete, and it
// keys off the internal id rather than the issue number, so the caller passes
// the id from GetIssue.
func DeleteIssue(ctx context.Context, c *Client, repo gvrepo.Interface, id int64) error {
	in := IssueBulkDeleteRequest{Data: []int64{id}}
	var result IssueBulkResult
	if err := c.RESTWithBody(ctx, http.MethodDelete, repoPath(repo, "issues/bulk/delete"), in, &result); err != nil {
		return err
	}
	if len(result.Data) > 0 {
		fail := result.Data[0]
		msg := fail.Issue.Title
		if len(fail.Errors) > 0 && fail.Errors[0].Message != "" {
			msg = fail.Errors[0].Message
		}
		return fmt.Errorf("could not delete issue #%d: %s", fail.Issue.Number, msg)
	}
	return nil
}

// ListSubIssues lists sub-issues of an issue.
func ListSubIssues(ctx context.Context, c *Client, repo gvrepo.Interface, number int) ([]Issue, error) {
	var out []Issue
	path := repoPath(repo, "issues/%d/sub_issues", number)
	if err := c.REST(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddSubIssue links child as a sub-issue of parent.
func AddSubIssue(ctx context.Context, c *Client, repo gvrepo.Interface, parent, child int) error {
	in := CreateIssueSubIssueLinkRequest{SubIssueNumber: int64(child)}
	return c.RESTWithBody(ctx, http.MethodPost, repoPath(repo, "issues/%d/sub_issues", parent), in, nil)
}

// RemoveSubIssue unlinks a sub-issue.
func RemoveSubIssue(ctx context.Context, c *Client, repo gvrepo.Interface, parent, child int) error {
	in := DeleteIssueSubIssueLinkRequest{SubIssueNumber: int64(child)}
	return c.RESTWithBody(ctx, http.MethodDelete, repoPath(repo, "issues/%d/sub_issues", parent), in, nil)
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func asHTTP(err error, dest **HTTPError) bool {
	if err == nil {
		return false
	}
	e, ok := err.(*HTTPError)
	if ok {
		*dest = e
	}
	return ok
}
