package gist_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const ideaIssuesLinearJSON = `{"id":7,"provider":"linear","identifier":"ENG-7","title":"Export reports","url":"https://linear.app/acme/issue/ENG-7","state":"In Progress","state_type":"started","sync":false,"updated_at":"2026-12-01T09:00:00.000Z"}`

const ideaIssuesExternalJSON = `{"id":8,"provider":"app-27","external_id":"ext-7","identifier":"ENG-7","title":"Export reports","url":"https://issues.example/E-7","state":"In Progress","state_type":"started","sync":false,"updated_at":"2026-12-01T09:00:00.000Z"}`

const ideaIssuesGitHubJSON = `{"id":9,"provider":"github","identifier":"acme/widgets#8","title":"Export reports","url":"https://github.com/acme/widgets/issues/8","state":"In Progress","state_type":"started","sync":false,"updated_at":"2026-12-01T09:00:00.000Z"}`

const ideaIssuesJiraJSON = `{"id":10,"provider":"jira","identifier":"ENG-7","title":"Export reports","url":"https://acme.atlassian.net/browse/ENG-7","state":"In Progress","state_type":"started","sync":false,"updated_at":"2026-12-01T09:00:00.000Z"}`

const ideaIssuesProviderSummaryJSON = `{"provider":"app-27","name":"Acme Issues","revision":"r1","states":["open","started"],"enabled":true,"mapping":{}}`

const ideaIssuesGitHubDestinationJSON = `{"repository":"acme/widgets","repository_id":"33","visibility":"private"}`

const ideaIssuesJiraDestinationJSON = `{"site_id":"site-1","project_id":"100","project_name":"ENG","issue_type_id":"10001","issue_type_name":"Task","create_enabled":true,"required_fields":[],"revision":"jira-r1"}`

const ideaIssuesUpdatedListJSON = `{"issues":[` + ideaIssuesLinearJSON + `,` + ideaIssuesExternalJSON + `,` + ideaIssuesGitHubJSON + `,` + ideaIssuesJiraJSON + `],"providers":[` + ideaIssuesProviderSummaryJSON + `],"github_destination":` + ideaIssuesGitHubDestinationJSON + `,"jira_destination":` + ideaIssuesJiraDestinationJSON + `,"extra":"kept"}`

func ideaIssuesReadOnlyClient(t *testing.T, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{gist.WithBaseURL(baseURL)}
	options = append(options, opts...)
	client, err := gist.NewClient("sk-gist-read-only", options...)
	if err != nil {
		t.Fatalf("NewClient read-only: %v", err)
	}
	return client
}

func TestRES375(t *testing.T) {
	body := `{"issues":[` + ideaIssuesLinearJSON + `]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.IdeaIssues.List(context.Background(), 42)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertMapJSON(t, result, body)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ideas/42/issues" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES376(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, ideaIssuesUpdatedListJSON)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.IdeaIssues.List(context.Background(), 42)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertMapJSON(t, result, ideaIssuesUpdatedListJSON)
	for _, absent := range []string{"pages", "next_page"} {
		if _, exists := result[absent]; exists {
			t.Fatalf("result unexpectedly contains %q: %#v", absent, result)
		}
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ideas/42/issues" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES377(t *testing.T) {
	payload := `{"provider":"app-27","query":"Export report"}`
	body := `{"issues":[{"external_id":"ext-7","identifier":"ENG-7","title":"Export report","url":"https://issues.example/E-7","state":"Open","state_type":"open"}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.IdeaIssues.Search(context.Background(), 42, gist.IdeaIssueSearchParams{
		Provider: "app-27",
		Query:    "Export report",
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertMapJSON(t, result, body)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/issues/search" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, payload)
	decoded, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok || len(decoded) != 2 {
		t.Fatalf("body=%s, want only provider and query", request.Body)
	}
}

func TestRES378(t *testing.T) {
	secondIssue := `{"id":12,"provider":"app-27","external_id":"ext-12","identifier":"ENG-12","title":"Export reports","url":"https://issues.example/E-12","state":"In Progress","state_type":"started","sync":false,"updated_at":"2026-12-01T09:00:00.000Z"}`
	body := `{"issues":[` + ideaIssuesExternalJSON + `,` + secondIssue + `],"providers":[` + ideaIssuesProviderSummaryJSON + `],"extra":"kept"}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client := ideaIssuesReadOnlyClient(t, server.URL())
	attrs := gist.IdeaIssueSearchParams{Provider: "app-27", Query: "Export"}
	result, err := client.IdeaIssues.Search(context.Background(), 42, attrs)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertMapJSON(t, result, body)
	issues, ok := result["issues"].([]any)
	if !ok || len(issues) != 2 {
		t.Fatalf("issues=%#v, want two rows", result["issues"])
	}
	first, _ := issues[0].(map[string]any)
	second, _ := issues[1].(map[string]any)
	if first["external_id"] != "ext-7" || second["external_id"] != "ext-12" {
		t.Fatalf("issues=%#v", issues)
	}
	assertEqual(t, attrs, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "Export"})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/issues/search" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"provider":"app-27","query":"Export"}`)
	decoded, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok {
		t.Fatalf("body=%s, want JSON object", request.Body)
	}
	for _, forbidden := range []string{"confirm", "request_id"} {
		if _, exists := decoded[forbidden]; exists {
			t.Fatalf("body=%s unexpectedly contains %s", request.Body, forbidden)
		}
	}
}

func TestRES379(t *testing.T) {
	body := `{"issues":[` + ideaIssuesLinearJSON + `],"jira_destination":{"revision":"jira-r1","required_fields":[]}}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.IdeaIssues.Create(context.Background(), 42, gist.IdeaIssueParams{Identifier: "ENG-7"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, result, body)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/issues" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"identifier":"ENG-7"}`)
	decoded, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok {
		t.Fatalf("body=%s, want JSON object", request.Body)
	}
	for _, forbidden := range []string{"provider", "title", "request_id", "confirm"} {
		if _, exists := decoded[forbidden]; exists {
			t.Fatalf("body=%s unexpectedly contains %s", request.Body, forbidden)
		}
	}
}

func requireIdeaIssueConflict(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected conflict error, got nil")
	}
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("got %T: %v, want *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "not_valid" || apiErr.Message != "Check the linked issues and request ID" {
		t.Fatalf("status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	assertEqual(t, apiErr.Errors, []map[string]any{{
		"code":    "not_valid",
		"field":   "issue",
		"value":   nil,
		"message": "Check the linked issues and request ID",
	}})
}

func TestRES380(t *testing.T) {
	conflict := `{"errors":[{"code":"not_valid","field":"issue","value":null,"message":"Check the linked issues and request ID"}]}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index < 7 {
			writeJSONBody(w, http.StatusOK, ideaIssuesUpdatedListJSON)
			return
		}
		writeJSONBody(w, http.StatusConflict, conflict)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	linearAttrs := gist.IdeaIssueParams{
		Title:                  "Export reports",
		RequestID:              "create-1",
		Confirm:                contentBool(true),
		Destination:            "linear-destination-v1",
		ProjectsDeveloperAppID: 9,
	}
	linearResult, err := client.IdeaIssues.Create(ctx, 42, linearAttrs)
	if err != nil {
		t.Fatalf("Create linear: %v", err)
	}
	assertMapJSON(t, linearResult, ideaIssuesUpdatedListJSON)
	assertEqual(t, linearAttrs, gist.IdeaIssueParams{
		Title:                  "Export reports",
		RequestID:              "create-1",
		Confirm:                contentBool(true),
		Destination:            "linear-destination-v1",
		ProjectsDeveloperAppID: 9,
	})

	githubLink, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:       "github",
		Identifier:     "#8",
		GitHubRevision: "gh-r1",
	})
	if err != nil {
		t.Fatalf("Create GitHub link: %v", err)
	}
	assertMapJSON(t, githubLink, ideaIssuesUpdatedListJSON)
	destination, ok := githubLink["github_destination"].(map[string]any)
	if !ok {
		t.Fatalf("github_destination=%#v, want object", githubLink["github_destination"])
	}
	repository, okRepository := destination["repository"].(string)
	repositoryID, okRepositoryID := destination["repository_id"].(string)
	visibility, okVisibility := destination["visibility"].(string)
	if !okRepository || !okRepositoryID || !okVisibility {
		t.Fatalf("github_destination=%#v, want strings", destination)
	}

	githubCreate, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:     "github",
		Title:        "Export reports",
		RequestID:    "gh-1",
		Confirm:      contentBool(true),
		Repository:   repository,
		RepositoryID: repositoryID,
		Visibility:   visibility,
	})
	if err != nil {
		t.Fatalf("Create GitHub issue: %v", err)
	}
	assertMapJSON(t, githubCreate, ideaIssuesUpdatedListJSON)

	jiraLink, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:     "jira",
		Identifier:   "ENG-7",
		JiraRevision: "jira-r1",
		Confirm:      contentBool(true),
	})
	if err != nil {
		t.Fatalf("Create Jira link: %v", err)
	}
	assertMapJSON(t, jiraLink, ideaIssuesUpdatedListJSON)

	jiraFields := map[string]any{"priority": "3", "customfield_1": 2.5}
	jiraCreate, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:     "jira",
		Title:        "Export reports",
		RequestID:    "jira-1",
		Confirm:      contentBool(true),
		JiraRevision: "jira-r1",
		Fields:       jiraFields,
	})
	if err != nil {
		t.Fatalf("Create Jira issue: %v", err)
	}
	assertMapJSON(t, jiraCreate, ideaIssuesUpdatedListJSON)
	assertEqual(t, jiraFields, map[string]any{"priority": "3", "customfield_1": 2.5})

	externalLink, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:         "app-27",
		ProviderRevision: "r1",
		Identifier:       "stable-id",
		Confirm:          contentBool(true),
	})
	if err != nil {
		t.Fatalf("Create external link: %v", err)
	}
	assertMapJSON(t, externalLink, ideaIssuesUpdatedListJSON)

	externalCreate, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider:         "app-27",
		ProviderRevision: "r1",
		Title:            "Export reports",
		RequestID:        "app-1",
		Confirm:          contentBool(true),
	})
	if err != nil {
		t.Fatalf("Create external issue: %v", err)
	}
	assertMapJSON(t, externalCreate, ideaIssuesUpdatedListJSON)

	pause := &pauseRecorder{}
	retrying := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	staleAttrs := gist.IdeaIssueParams{
		Provider:     "jira",
		Title:        "Export reports",
		RequestID:    "jira-2",
		Confirm:      contentBool(true),
		JiraRevision: "jira-stale",
		Fields:       map[string]any{},
	}
	_, err = retrying.IdeaIssues.Create(ctx, 42, staleAttrs)
	requireIdeaIssueConflict(t, err)

	reusedAttrs := gist.IdeaIssueParams{
		Provider:         "app-27",
		ProviderRevision: "r1",
		Title:            "Different title",
		RequestID:        "app-1",
		Confirm:          contentBool(true),
	}
	_, err = retrying.IdeaIssues.Create(ctx, 42, reusedAttrs)
	requireIdeaIssueConflict(t, err)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}

	requests := server.Requests()
	wantBodies := []string{
		`{"title":"Export reports","request_id":"create-1","confirm":true,"destination":"linear-destination-v1","projects_developer_app_id":9}`,
		`{"provider":"github","identifier":"#8","github_revision":"gh-r1"}`,
		`{"provider":"github","title":"Export reports","request_id":"gh-1","confirm":true,"repository":"acme/widgets","repository_id":"33","visibility":"private"}`,
		`{"provider":"jira","identifier":"ENG-7","jira_revision":"jira-r1","confirm":true}`,
		`{"provider":"jira","title":"Export reports","request_id":"jira-1","confirm":true,"jira_revision":"jira-r1","fields":{"priority":"3","customfield_1":2.5}}`,
		`{"provider":"app-27","provider_revision":"r1","identifier":"stable-id","confirm":true}`,
		`{"provider":"app-27","provider_revision":"r1","title":"Export reports","request_id":"app-1","confirm":true}`,
		`{"provider":"jira","title":"Export reports","request_id":"jira-2","confirm":true,"jira_revision":"jira-stale","fields":{}}`,
		`{"provider":"app-27","provider_revision":"r1","title":"Different title","request_id":"app-1","confirm":true}`,
	}
	if len(requests) != len(wantBodies) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantBodies))
	}
	for i, body := range wantBodies {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/issues" {
			t.Fatalf("request %d=%#v, want POST /ideas/42/issues", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, body)
	}
}

func TestIdeaIssuesResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.IdeaIssues == nil {
		t.Fatal("client.IdeaIssues is nil")
	}
	if client.IdeaIssues != client.IdeaIssues {
		t.Fatal("client.IdeaIssues must be the same instance")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.IdeaIssues == other.IdeaIssues {
		t.Fatal("clients must not share an IdeaIssues instance")
	}
	for _, formatted := range []string{
		client.String(),
		client.GoString(),
		client.IdeaIssues.String(),
		client.IdeaIssues.GoString(),
	} {
		if formatted == "" || formatted == "secret-token" || strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential or is empty: %q", formatted)
		}
	}
}

func TestIdeaIssuesInvalidIDsDoNotDispatch(t *testing.T) {
	client := mustNewClient(t, contentNoRequestServer(t).URL())
	ctx := context.Background()
	for _, invalid := range []any{nil, "", " ", ".", ".."} {
		message := "idea_id is required"
		if invalid == "." || invalid == ".." {
			message = "idea_id is invalid"
		}
		_, err := client.IdeaIssues.List(ctx, invalid)
		requireArgError(t, err, message)
		_, err = client.IdeaIssues.Search(ctx, invalid, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "Export"})
		requireArgError(t, err, message)
		_, err = client.IdeaIssues.Create(ctx, invalid, gist.IdeaIssueParams{Identifier: "ENG-7"})
		requireArgError(t, err, message)
	}
}

func TestIdeaIssuesPercentEncodesIdeaID(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"issues":[]}`)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.IdeaIssues.List(context.Background(), "a/b")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertMapJSON(t, result, `{"issues":[]}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ideas/a%2Fb/issues" {
		t.Fatalf("request=%#v", request)
	}
}

func TestIdeaIssuesScopesValidationAndHiddenWorkspace(t *testing.T) {
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	readOnly := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	notFound := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find IdeaIssue"}]}`
	auth := `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`
	unavailable := `{"errors":[{"code":"service_unavailable","message":"The issue provider is temporarily unavailable"}]}`
	responses := []struct {
		status int
		body   string
	}{
		{http.StatusForbidden, readOnly},
		{http.StatusForbidden, forbidden},
		{http.StatusForbidden, forbidden},
		{http.StatusNotFound, notFound},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusUnauthorized, auth},
		{http.StatusServiceUnavailable, unavailable},
		{http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`},
		{http.StatusOK, `{"issues":[],"errors":["partial note"],"extra":"kept"}`},
	}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index >= len(responses) {
			t.Errorf("unexpected extra request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		writeJSONBody(w, responses[index].status, responses[index].body)
	})
	client, err := gist.NewClient("api-key", gist.WithBaseURL(server.URL()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	readonly := ideaIssuesReadOnlyClient(t, server.URL())
	ctx := context.Background()

	confirmFalse := gist.IdeaIssueParams{
		Provider:     "jira",
		Identifier:   "ENG-7",
		JiraRevision: "jira-r1",
		Confirm:      contentBool(false),
	}
	nestedFields := map[string]any{"team": []any{1}}
	nested := gist.IdeaIssueParams{
		Provider:     "jira",
		Title:        "Export",
		RequestID:    "jira-1",
		Confirm:      contentBool(true),
		JiraRevision: "jira-r1",
		Fields:       nestedFields,
	}

	_, err = readonly.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-7"})
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("read-only create err=%#v, want PermissionError read only", err)
	}

	_, err = client.IdeaIssues.Create(ctx, 43, gist.IdeaIssueParams{Identifier: "ENG-7"})
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("create denied err=%#v, want PermissionError Feedback access denied", err)
	}

	_, err = client.IdeaIssues.Search(ctx, 44, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "Export"})
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("search denied err=%#v, want PermissionError Feedback access denied", err)
	}

	_, err = client.IdeaIssues.List(ctx, 45)
	missing, ok := err.(*gist.NotFoundError)
	if !ok || missing.Status != http.StatusNotFound || missing.Code != "not_found" || missing.Message != "Couldn't find IdeaIssue" {
		t.Fatalf("hidden list err=%#v, want NotFoundError Couldn't find IdeaIssue", err)
	}

	_, err = client.IdeaIssues.Search(ctx, 46, gist.IdeaIssueSearchParams{Provider: "linear", Query: "Export"})
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("invalid search err=%#v, want UnprocessableEntityError invalid_record", err)
	}

	_, err = client.IdeaIssues.Create(ctx, 47, confirmFalse)
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("confirm false create err=%#v, want UnprocessableEntityError invalid_record", err)
	}
	assertEqual(t, confirmFalse, gist.IdeaIssueParams{
		Provider:     "jira",
		Identifier:   "ENG-7",
		JiraRevision: "jira-r1",
		Confirm:      contentBool(false),
	})

	_, err = client.IdeaIssues.Create(ctx, 48, nested)
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("nested create err=%#v, want UnprocessableEntityError Invalid Feedback parameters", err)
	}
	assertEqual(t, nestedFields, map[string]any{"team": []any{1}})

	_, err = client.IdeaIssues.List(ctx, 49)
	authErr, ok := err.(*gist.AuthenticationError)
	if !ok || authErr.Status != http.StatusUnauthorized || authErr.Code != "authentication_failed" || authErr.Message != "Access token is missing in the request" {
		t.Fatalf("unauthorized list err=%#v, want AuthenticationError", err)
	}

	_, err = client.IdeaIssues.Create(ctx, 50, gist.IdeaIssueParams{Identifier: "ENG-7"})
	serverErr, ok := err.(*gist.ServerError)
	if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Code != "service_unavailable" || serverErr.Message != "The issue provider is temporarily unavailable" {
		t.Fatalf("provider create err=%#v, want ServerError 503 service_unavailable", err)
	}

	_, err = client.IdeaIssues.List(ctx, 51)
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
		t.Fatalf("200 errors list err=%#v, want UnprocessableEntityError 200", err)
	}

	preserved, err := client.IdeaIssues.List(ctx, 52)
	if err != nil {
		t.Fatalf("preserved list: %v", err)
	}
	assertMapJSON(t, preserved, `{"issues":[],"errors":["partial note"],"extra":"kept"}`)

	requests := server.Requests()
	want := []struct {
		method string
		uri    string
		auth   string
		body   string
	}{
		{http.MethodPost, "/ideas/42/issues", "Bearer sk-gist-read-only", `{"identifier":"ENG-7"}`},
		{http.MethodPost, "/ideas/43/issues", "Bearer api-key", `{"identifier":"ENG-7"}`},
		{http.MethodPost, "/ideas/44/issues/search", "Bearer api-key", `{"provider":"app-27","query":"Export"}`},
		{http.MethodGet, "/ideas/45/issues", "Bearer api-key", ""},
		{http.MethodPost, "/ideas/46/issues/search", "Bearer api-key", `{"provider":"linear","query":"Export"}`},
		{http.MethodPost, "/ideas/47/issues", "Bearer api-key", `{"provider":"jira","identifier":"ENG-7","jira_revision":"jira-r1","confirm":false}`},
		{http.MethodPost, "/ideas/48/issues", "Bearer api-key", `{"provider":"jira","title":"Export","request_id":"jira-1","confirm":true,"jira_revision":"jira-r1","fields":{"team":[1]}}`},
		{http.MethodGet, "/ideas/49/issues", "Bearer api-key", ""},
		{http.MethodPost, "/ideas/50/issues", "Bearer api-key", `{"identifier":"ENG-7"}`},
		{http.MethodGet, "/ideas/51/issues", "Bearer api-key", ""},
		{http.MethodGet, "/ideas/52/issues", "Bearer api-key", ""},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests=%d, want %d", len(requests), len(want))
	}
	for i, expected := range want {
		request := requests[i]
		if request.Method != expected.method || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want %s %s", i, request, expected.method, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if expected.body == "" {
			if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
				t.Fatalf("request %d sent content type or body: %#v", i, request)
			}
			continue
		}
		contentAssertJSONBody(t, request, expected.body)
	}
}

func TestIdeaIssuesRetriesAndWriteSafety(t *testing.T) {
	t.Run("GET list retries 503 and create retries 429 without replaying other POSTs", func(t *testing.T) {
		responses := []struct {
			status int
			body   string
		}{
			{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
			{http.StatusOK, `{"issues":[]}`},
			{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
			{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
			{http.StatusTooManyRequests, `{"message":"Too many requests"}`},
			{http.StatusOK, `{"issues":[` + ideaIssuesLinearJSON + `]}`},
		}
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index >= len(responses) {
				t.Errorf("unexpected extra request %d", index)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			writeJSONBody(w, responses[index].status, responses[index].body)
		})
		pause := &pauseRecorder{}
		client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		ctx := context.Background()

		listed, err := client.IdeaIssues.List(ctx, 42)
		if err != nil {
			t.Fatalf("List retry: %v", err)
		}
		assertMapJSON(t, listed, `{"issues":[]}`)

		_, err = client.IdeaIssues.Search(ctx, 42, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "lost"})
		serverErr, ok := err.(*gist.ServerError)
		if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
			t.Fatalf("search 503 err=%#v, want ServerError 503 Unavailable", err)
		}

		_, err = client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-7"})
		serverErr, ok = err.(*gist.ServerError)
		if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
			t.Fatalf("create 503 err=%#v, want ServerError 503 Unavailable", err)
		}

		retried, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-9"})
		if err != nil {
			t.Fatalf("Create 429 retry: %v", err)
		}
		assertMapJSON(t, retried, `{"issues":[`+ideaIssuesLinearJSON+`]}`)

		requests := server.Requests()
		want := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodGet, "/ideas/42/issues", ""},
			{http.MethodGet, "/ideas/42/issues", ""},
			{http.MethodPost, "/ideas/42/issues/search", `{"provider":"app-27","query":"lost"}`},
			{http.MethodPost, "/ideas/42/issues", `{"identifier":"ENG-7"}`},
			{http.MethodPost, "/ideas/42/issues", `{"identifier":"ENG-9"}`},
			{http.MethodPost, "/ideas/42/issues", `{"identifier":"ENG-9"}`},
		}
		if len(requests) != len(want) {
			t.Fatalf("requests=%d, want %d", len(requests), len(want))
		}
		for i, expected := range want {
			request := requests[i]
			if request.Method != expected.method || request.RequestURI != expected.uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, expected.method, expected.uri)
			}
			if request.Header.Get("Authorization") != "Bearer tok" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
			if expected.body == "" {
				if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
					t.Fatalf("request %d sent content type or body: %#v", i, request)
				}
				continue
			}
			contentAssertJSONBody(t, request, expected.body)
		}
		if len(pause.durations()) != 2 {
			t.Fatalf("pauses=%v, want 2", pause.durations())
		}
	})

	t.Run("POST search and create never replay read timeouts", func(t *testing.T) {
		for _, name := range []string{"search", "create"} {
			t.Run(name, func(t *testing.T) {
				slow, count := startSlowServer(t, true, `{"issues":[]}`)
				pause := &pauseRecorder{}
				client := mustNewClient(t, slow.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
				ctx := context.Background()
				var err error
				if name == "search" {
					_, err = client.IdeaIssues.Search(ctx, 42, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "lost"})
				} else {
					_, err = client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-8"})
				}
				connErr, ok := err.(*gist.ConnectionError)
				if !ok {
					t.Fatalf("got %T: %v, want ConnectionError", err, err)
				}
				if !isTimeoutChain(connErr.Cause) {
					t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
				}
				if count.Load() != 1 {
					t.Fatalf("requests=%d, want 1", count.Load())
				}
				if len(pause.durations()) != 0 {
					t.Fatalf("pauses=%v, want none", pause.durations())
				}
			})
		}
	})

	t.Run("POST search and create never replay lost responses", func(t *testing.T) {
		for _, name := range []string{"search", "create"} {
			t.Run(name, func(t *testing.T) {
				baseURL, accepts := startClosingServer(t)
				pause := &pauseRecorder{}
				client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
				if err != nil {
					t.Fatalf("NewClient: %v", err)
				}
				ctx := context.Background()
				if name == "search" {
					_, err = client.IdeaIssues.Search(ctx, 42, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "lost"})
				} else {
					_, err = client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-8"})
				}
				var connErr *gist.ConnectionError
				if !errors.As(err, &connErr) {
					t.Fatalf("got %T: %v, want ConnectionError", err, err)
				}
				if accepts() != 1 {
					t.Fatalf("connections=%d, want 1", accepts())
				}
				if len(pause.durations()) != 0 {
					t.Fatalf("pauses=%v, want none", pause.durations())
				}
			})
		}
	})
}
