package gist

import "context"

// IdeaIssueSearchParams are the attributes for IdeaIssues.Search. Provider is
// the connected external provider ID (app-N) and Query is the search text.
// Extra is merged first and typed fields override it. The SDK does not add
// confirm or request_id fields.
type IdeaIssueSearchParams struct {
	Provider string
	Query    string
	Extra    Extra
}

// IdeaIssueParams are the flat attributes for IdeaIssues.Create,
// IdeaIssues.Update, IdeaIssues.StatusEvent and IdeaIssues.Unlink. Extra is
// merged first, typed fields override it, and nested values pass through
// literally. Confirm and Sync are pointers so explicit false is sent and
// preserved; the SDK never adds or infers confirmation, sync changes,
// request_id, provider, revisions, delivery IDs or timestamps, and does not
// validate their values locally. Fields carries scalar string or number values
// keyed by Jira field ID; a non-nil empty map sends {}. DeliveryID, Timestamp
// (Unix seconds), ExternalID and StateType are sent as supplied for
// IdeaIssues.StatusEvent; use Extra for an explicit zero timestamp or other
// non-typed values.
type IdeaIssueParams struct {
	Provider               string
	ProjectsDeveloperAppID any
	Identifier             string
	Title                  string
	RequestID              string
	Confirm                *bool
	Sync                   *bool
	Destination            string
	GitHubRevision         string
	Repository             string
	RepositoryID           string
	Visibility             string
	JiraRevision           string
	Fields                 map[string]any
	ProviderRevision       string
	DeliveryID             string
	Timestamp              int64
	ExternalID             string
	StateType              string
	Extra                  Extra
}

func ideaIssueSearchBody(params IdeaIssueSearchParams) map[string]any {
	typed := make(map[string]any)
	if params.Provider != "" {
		typed["provider"] = params.Provider
	}
	if params.Query != "" {
		typed["query"] = params.Query
	}
	return mergeExtra(params.Extra, typed, nil)
}

func ideaIssueBody(params IdeaIssueParams) map[string]any {
	typed := make(map[string]any)
	if params.Provider != "" {
		typed["provider"] = params.Provider
	}
	contentSetAny(typed, "projects_developer_app_id", params.ProjectsDeveloperAppID)
	if params.Identifier != "" {
		typed["identifier"] = params.Identifier
	}
	if params.Title != "" {
		typed["title"] = params.Title
	}
	if params.RequestID != "" {
		typed["request_id"] = params.RequestID
	}
	contentSetBool(typed, "confirm", params.Confirm)
	contentSetBool(typed, "sync", params.Sync)
	if params.Destination != "" {
		typed["destination"] = params.Destination
	}
	if params.GitHubRevision != "" {
		typed["github_revision"] = params.GitHubRevision
	}
	if params.Repository != "" {
		typed["repository"] = params.Repository
	}
	if params.RepositoryID != "" {
		typed["repository_id"] = params.RepositoryID
	}
	if params.Visibility != "" {
		typed["visibility"] = params.Visibility
	}
	if params.JiraRevision != "" {
		typed["jira_revision"] = params.JiraRevision
	}
	contentSetMap(typed, "fields", params.Fields)
	if params.ProviderRevision != "" {
		typed["provider_revision"] = params.ProviderRevision
	}
	if params.DeliveryID != "" {
		typed["delivery_id"] = params.DeliveryID
	}
	if params.Timestamp != 0 {
		typed["timestamp"] = params.Timestamp
	}
	if params.ExternalID != "" {
		typed["external_id"] = params.ExternalID
	}
	if params.StateType != "" {
		typed["state_type"] = params.StateType
	}
	return mergeExtra(params.Extra, typed, nil)
}

func ideaIssuesPath(ideaID any) (string, error) {
	base, err := requirePath("/ideas", pathID{name: "idea_id", value: ideaID})
	if err != nil {
		return "", err
	}
	return base + "/issues", nil
}

func ideaIssuePath(ideaID, issueID any) (string, error) {
	base, err := ideaIssuesPath(ideaID)
	if err != nil {
		return "", err
	}
	id, err := validateID(issueID, "issue_id")
	if err != nil {
		return "", err
	}
	return base + "/" + encodePathSegment(id), nil
}

// List calls GET /ideas/:idea_id/issues and returns the complete response body
// unchanged, validated by the issues marker. The response is not a Page and
// does not unwrap: issues, providers, github_destination, jira_destination and
// unknown keys are preserved.
func (i *IdeaIssues) List(ctx context.Context, ideaID any) (map[string]any, error) {
	path, err := ideaIssuesPath(ideaID)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return i.transport.objectRequest(ctx, spec, "issues", false)
}

// Search calls POST /ideas/:idea_id/issues/search with provider and query and
// returns the complete response body unchanged, validated by the issues marker.
// It is one POST with no paging or link following; read-only keys are allowed.
func (i *IdeaIssues) Search(ctx context.Context, ideaID any, params IdeaIssueSearchParams) (map[string]any, error) {
	path, err := ideaIssuesPath(ideaID)
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "POST", path+"/search", ideaIssueSearchBody(params), "issues", false)
}

// Create calls POST /ideas/:idea_id/issues to link an existing issue or create
// a new one and returns the complete updated list response unchanged, validated
// by the issues marker. Callers supply request_id and confirm explicitly; the
// SDK never infers confirmation, generates a request ID or replays writes after
// uncertain delivery.
func (i *IdeaIssues) Create(ctx context.Context, ideaID any, params IdeaIssueParams) (map[string]any, error) {
	path, err := ideaIssuesPath(ideaID)
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "POST", path, ideaIssueBody(params), "issues", false)
}

// Update calls PATCH /ideas/:idea_id/issues/:issue_id and returns the complete
// updated issues response unchanged, validated by the issues marker. The body
// carries the caller's Sync boolean and Confirm value, preserving explicit
// false; the SDK never toggles sync, adds confirmation or applies server
// validation locally. Requires OAuth publish_feedback or a full workspace API
// key, and is never retried after an uncertain delivery, read timeout or 5xx.
func (i *IdeaIssues) Update(ctx context.Context, ideaID, issueID any, params IdeaIssueParams) (map[string]any, error) {
	path, err := ideaIssuePath(ideaID, issueID)
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "PATCH", path, ideaIssueBody(params), "issues", false)
}

// Refresh calls POST /ideas/:idea_id/issues/:issue_id/refresh with no
// attributes and no body and returns the complete updated issues response
// unchanged, validated by the issues marker. Requires OAuth write_ideas (plus
// publish_feedback when the link controls sync) or a full workspace API key;
// the POST is never retried after an uncertain delivery, read timeout or 5xx.
func (i *IdeaIssues) Refresh(ctx context.Context, ideaID, issueID any) (map[string]any, error) {
	path, err := ideaIssuePath(ideaID, issueID)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "POST", path: path + "/refresh"}
	return i.transport.objectRequest(ctx, spec, "issues", false)
}

// StatusEvent calls POST /ideas/:idea_id/issues/:issue_id/status with the
// caller-owned DeliveryID, Timestamp, ExternalID and StateType and returns the
// complete accepted response unchanged, validated by the accepted marker.
// Requires OAuth write_ideas on a token from the linked provider application's
// Gist OAuth grant (plus publish_feedback for a controlling link); workspace
// keys and other OAuth applications receive 403 from the server. The SDK never
// generates a delivery ID or timestamp and never retries an uncertain delivery.
func (i *IdeaIssues) StatusEvent(ctx context.Context, ideaID, issueID any, params IdeaIssueParams) (map[string]any, error) {
	path, err := ideaIssuePath(ideaID, issueID)
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "POST", path+"/status", ideaIssueBody(params), "accepted", false)
}

// Unlink calls DELETE /ideas/:idea_id/issues/:issue_id with the caller's
// Confirm attribute in the JSON body, never the query string, and returns the
// complete updated issues response unchanged, validated by the issues marker.
// Requires OAuth write_ideas (plus publish_feedback when the link controls
// sync) or a full workspace API key. The SDK never infers confirmation and
// never retries an uncertain delivery.
func (i *IdeaIssues) Unlink(ctx context.Context, ideaID, issueID any, params IdeaIssueParams) (map[string]any, error) {
	path, err := ideaIssuePath(ideaID, issueID)
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "DELETE", path, ideaIssueBody(params), "issues", false)
}
