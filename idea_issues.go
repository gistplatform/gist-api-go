package gist

import "context"

// IdeaIssueSearchParams are the attributes for IdeaIssues.Search. Provider is
// the connected external provider ID (app-N) and Query is the search text.
// Extra is merged first and typed fields override it; nil Extra values are
// omitted. The SDK does not add confirm or request_id fields.
type IdeaIssueSearchParams struct {
	Provider string
	Query    string
	Extra    Extra
}

// IdeaIssueParams are the flat attributes for IdeaIssues.Create. Extra is
// merged first, typed fields override it, and nested values pass through
// literally. Confirm is a pointer so explicit false is sent and preserved;
// the SDK never adds or infers confirmation, request_id, provider or
// revisions. Fields carries scalar string or number values keyed by Jira
// field ID; a non-nil empty map sends {}.
type IdeaIssueParams struct {
	Provider               string
	ProjectsDeveloperAppID any
	Identifier             string
	Title                  string
	RequestID              string
	Confirm                *bool
	Destination            string
	GitHubRevision         string
	Repository             string
	RepositoryID           string
	Visibility             string
	JiraRevision           string
	Fields                 map[string]any
	ProviderRevision       string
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
	return mergeExtra(params.Extra, typed, nil)
}

func ideaIssuesPath(ideaID any) (string, error) {
	base, err := requirePath("/ideas", pathID{name: "idea_id", value: ideaID})
	if err != nil {
		return "", err
	}
	return base + "/issues", nil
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
