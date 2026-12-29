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

const postsDraft7JSON = `{"id":7,"idea_id":42,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`

const postsSecondDraft9JSON = `{"id":9,"idea_id":58,"state":"draft","version":2,"status":"planned","draft":{"title":"Scheduled exports","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`

const postsLive8JSON = `{"id":8,"idea_id":57,"state":"published","version":4,"status":"in_progress","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`

const postsLive9JSON = `{"id":9,"idea_id":57,"state":"published","version":4,"status":"in_progress","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`

const postsCreated10JSON = `{"id":10,"idea_id":57,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`

const postsUpdated7JSON = `{"id":7,"idea_id":42,"state":"draft","version":3,"status":"planned","draft":{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`

const postsNull7JSON = `{"id":7,"idea_id":42,"state":"draft","version":4,"status":"planned","draft":{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null},"live":null,"votes":12}`

const postsNull8JSON = `{"id":8,"idea_id":42,"state":"draft","version":4,"status":"planned","draft":{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null},"live":null,"votes":12}`

const postsConflictJSON = `{"errors":[{"code":"not_valid","field":"post","value":null,"message":"Feedback changed or already exists"}]}`

const postsInvalidJSON = `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`

func newPostsClient(t *testing.T, token, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{gist.WithBaseURL(baseURL), gist.WithPause(func(time.Duration) {})}
	options = append(options, opts...)
	client, err := gist.NewClient(token, options...)
	if err != nil {
		t.Fatalf("NewClient(%q): %v", token, err)
	}
	return client
}

func assertPostsNullDraftBody(t *testing.T, request recordedRequest, wantJSON string) {
	t.Helper()
	contentAssertJSONBody(t, request, wantJSON)
	body := string(request.Body)
	if !strings.Contains(body, `"board_id":null`) || !strings.Contains(body, `"assignee_id":null`) {
		t.Fatalf("body=%s must preserve explicit null board_id and assignee_id", body)
	}
}

func TestRES409(t *testing.T) {
	base := "https://api.getgist.com"
	path := "/posts?idea_id=42&page=2&per_page=20&state=draft"
	page := map[string]any{
		"first": base + "/posts?idea_id=42&page=1&per_page=20&state=draft",
		"last":  base + path,
	}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"posts":[`+postsDraft7JSON+`],"total_count":1,"pages":{"first":"`+page["first"].(string)+`","last":"`+page["last"].(string)+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Posts.List(context.Background(), gist.PostListParams{
		State:   "draft",
		IdeaID:  42,
		Page:    2,
		PerPage: 20,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, got.Records(), `[`+postsDraft7JSON+`]`)
	assertEqual(t, got.Pages, page)
	if got.HasNextPage() {
		t.Fatal("page must not have a next page")
	}
	assertBoardsRoadmapPageHasNoTotalCountReader(t, got)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != path {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Accept") != "application/json" {
		t.Fatalf("Accept=%q", request.Header.Get("Accept"))
	}
	if !strings.HasPrefix(request.Header.Get("User-Agent"), "gist-api-go/"+gist.Version+" go/") {
		t.Fatalf("User-Agent=%q", request.Header.Get("User-Agent"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES410(t *testing.T) {
	firstPath := "/posts?idea_id=42&page=1&per_page=1&state=draft"
	nextPath := "/posts?idea_id=42&page=2&per_page=1&state=draft"
	readonlyPath := "/posts?state=draft"
	oauthPath := "/posts?idea_id=42"
	statePath := "/posts?state=open"
	filterPath := "/posts?q=export"
	ideaPath := "/posts?idea_id=03"
	pagePath := "/posts?page=02"
	retryPath := "/posts?page=1"
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"posts":[`+postsDraft7JSON+`],"total_count":2,"pages":{"first":"`+server.URL()+firstPath+`","next":"`+server.URL()+nextPath+`","last":"`+server.URL()+nextPath+`"}}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"posts":[`+postsSecondDraft9JSON+`],"total_count":2,"pages":{}}`)
		case 2, 3:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 4, 5, 6, 7:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 8:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 9:
			writeJSONBody(w, http.StatusOK, `{"posts":[`+postsDraft7JSON+`],"total_count":1,"pages":{}}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newPostsClient(t, "sk-gist-read-only", server.URL())
	oauth := newPostsClient(t, "oauth-no-publish", server.URL())
	pause := &pauseRecorder{}
	retrying := newPostsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	first, err := client.Posts.List(ctx, gist.PostListParams{
		State:   "draft",
		IdeaID:  42,
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+postsDraft7JSON+`]`)
	assertEqual(t, first.Pages, map[string]any{
		"first": server.URL() + firstPath,
		"next":  server.URL() + nextPath,
		"last":  server.URL() + nextPath,
	})
	if !first.HasNextPage() {
		t.Fatal("first page must have a next page")
	}
	assertBoardsRoadmapPageHasNoTotalCountReader(t, first)
	if server.Count() != 1 {
		t.Fatalf("prefetched next page: requests=%d, want 1", server.Count())
	}
	last, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if last == nil {
		t.Fatal("NextPage returned nil page")
	}
	assertRecordsJSON(t, last.Records(), `[`+postsSecondDraft9JSON+`]`)
	assertEqual(t, last.Pages, map[string]any{})
	if last.HasNextPage() {
		t.Fatal("last page must not have a next page")
	}
	if tail, err := last.NextPage(ctx); err != nil || tail != nil {
		t.Fatalf("last NextPage=%#v, %v; want nil, nil", tail, err)
	}

	_, err = readonly.Posts.List(ctx, gist.PostListParams{State: "draft"})
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("read-only List err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.List(ctx, gist.PostListParams{IdeaID: 42})
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("OAuth List err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	for _, params := range []gist.PostListParams{
		{State: "open"},
		{Extra: gist.Extra{"q": "export"}},
		{IdeaID: "03"},
		{Extra: gist.Extra{"page": "02"}},
	} {
		_, err := client.Posts.List(ctx, params)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
			t.Fatalf("List %#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", params, err)
		}
		assertDiagnosticSafe(t, err, "tok")
	}

	retried, err := retrying.Posts.List(ctx, gist.PostListParams{Page: 1})
	if err != nil {
		t.Fatalf("retrying List: %v", err)
	}
	assertRecordsJSON(t, retried.Records(), `[`+postsDraft7JSON+`]`)
	assertEqual(t, retried.Pages, map[string]any{})
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{firstPath, "Bearer tok"},
		{nextPath, "Bearer tok"},
		{readonlyPath, "Bearer sk-gist-read-only"},
		{oauthPath, "Bearer oauth-no-publish"},
		{statePath, "Bearer tok"},
		{filterPath, "Bearer tok"},
		{ideaPath, "Bearer tok"},
		{pagePath, "Bearer tok"},
		{retryPath, "Bearer tok"},
		{retryPath, "Bearer tok"},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want GET %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
	}
}

func TestRES411(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsDraft7JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Posts.Find(context.Background(), 7)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, postsDraft7JSON)
	if got["state"] != "draft" {
		t.Fatalf("state=%#v, want draft", got["state"])
	}
	if got["live"] != nil {
		t.Fatalf("live=%#v, want nil", got["live"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/posts/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES412(t *testing.T) {
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	missing := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Post"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	encodedPath := "/posts/p%2F1%20%2B%40%2Ev1"
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsLive8JSON+`}`)
		case 1, 2:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 3:
			writeJSONBody(w, http.StatusNotFound, missing)
		case 4:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 5:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 6:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsLive9JSON+`}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newPostsClient(t, "sk-gist-read-only", server.URL())
	oauth := newPostsClient(t, "oauth-no-publish", server.URL())
	pause := &pauseRecorder{}
	retrying := newPostsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.Find(ctx, invalidID)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	if client.Posts == nil || client.Posts != client.Posts {
		t.Fatal("client.Posts must be a non-nil stable instance")
	}
	liveResult, err := client.Posts.Find(ctx, 8)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, liveResult, postsLive8JSON)
	if liveResult["state"] != "published" {
		t.Fatalf("state=%#v, want published", liveResult["state"])
	}
	draft, _ := liveResult["draft"].(map[string]any)
	live, _ := liveResult["live"].(map[string]any)
	if draft == nil || live == nil || len(draft) != 4 || len(live) != 4 {
		t.Fatalf("draft=%#v live=%#v, want distinct draft and live objects", draft, live)
	}

	_, err = readonly.Posts.Find(ctx, 7)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("read-only Find err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Find(ctx, 7)
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("OAuth Find err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	_, err = client.Posts.Find(ctx, 99)
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Post" {
		t.Fatalf("missing Find err=%#v, want NotFoundError 404 not_found Couldn't find Post", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = client.Posts.Find(ctx, "p/1 +@.v1")
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("encoded Find err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	retried, err := retrying.Posts.Find(ctx, 9)
	if err != nil {
		t.Fatalf("retrying Find: %v", err)
	}
	assertMapJSON(t, retried, postsLive9JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	for _, formatted := range []string{
		client.String(), client.GoString(), client.Posts.String(), client.Posts.GoString(),
		readonly.String(), readonly.GoString(), readonly.Posts.String(), readonly.Posts.GoString(),
		oauth.String(), oauth.GoString(), oauth.Posts.String(), oauth.Posts.GoString(),
		retrying.String(), retrying.GoString(), retrying.Posts.String(), retrying.Posts.GoString(),
	} {
		for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-publish"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{"/posts/8", "Bearer tok"},
		{"/posts/7", "Bearer sk-gist-read-only"},
		{"/posts/7", "Bearer oauth-no-publish"},
		{"/posts/99", "Bearer tok"},
		{encodedPath, "Bearer tok"},
		{"/posts/9", "Bearer tok"},
		{"/posts/9", "Bearer tok"},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want GET %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
		for _, action := range []string{"/preview", "/publish", "/unpublish", "/status_preview", "/change_status"} {
			if strings.HasSuffix(request.Path, action) {
				t.Fatalf("request %d called publication action: %#v", i, request)
			}
		}
	}
}

func TestRES413(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsDraft7JSON+`}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Posts.Create(context.Background(), gist.PostParams{IdeaID: 42})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, postsDraft7JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/posts" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"idea_id":42}`)
}

func TestRES414(t *testing.T) {
	readonlyError := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 1, 2, 3:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 4:
			writeJSONBody(w, http.StatusForbidden, readonlyError)
		case 5:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 6:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 7:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsCreated10JSON+`}`)
		case 8:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 9:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"post":`+postsCreated10JSON+`}`)
			case <-r.Context().Done():
			}
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	readonly := newPostsClient(t, "sk-gist-read-only", server.URL())
	oauth := newPostsClient(t, "oauth-no-publish", server.URL())
	pause := &pauseRecorder{}
	retrying := newPostsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record), gist.WithReadTimeout(40*time.Millisecond))
	ctx := context.Background()

	attrs := gist.PostParams{IdeaID: 42}
	_, err := retrying.Posts.Create(ctx, attrs)
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("duplicate Create got %T: %v, want *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "not_valid" || apiErr.Message != "Feedback changed or already exists" {
		t.Fatalf("status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	assertEqual(t, apiErr.Errors, []map[string]any{{
		"code":    "not_valid",
		"field":   "post",
		"value":   nil,
		"message": "Feedback changed or already exists",
	}})
	assertDiagnosticSafe(t, err, "tok")
	assertEqual(t, attrs, gist.PostParams{IdeaID: 42})

	for _, params := range []gist.PostParams{
		{},
		{IdeaID: "03"},
		{IdeaID: 43, Extra: gist.Extra{"title": "New"}},
	} {
		_, err := retrying.Posts.Create(ctx, params)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
			t.Fatalf("Create %#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", params, err)
		}
	}

	_, err = readonly.Posts.Create(ctx, gist.PostParams{IdeaID: 44})
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("read-only Create err=%#v, want PermissionError 403 action_forbidden This API key is read only", err)
	}
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Create(ctx, gist.PostParams{IdeaID: 45})
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("OAuth Create err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	created, err := retrying.Posts.Create(ctx, gist.PostParams{IdeaID: 57})
	if err != nil {
		t.Fatalf("retrying Create: %v", err)
	}
	assertMapJSON(t, created, postsCreated10JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.Create(ctx, gist.PostParams{IdeaID: 58})
	serverError, ok := err.(*gist.ServerError)
	if !ok || serverError.Status != http.StatusServiceUnavailable || serverError.Message != "Unavailable" {
		t.Fatalf("503 Create err=%#v, want ServerError 503 Unavailable", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.Create(ctx, gist.PostParams{IdeaID: 59})
	connErr, ok := err.(*gist.ConnectionError)
	if !ok {
		t.Fatalf("timeout Create got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
	}
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}

	for _, formatted := range []string{
		retrying.String(), retrying.GoString(), retrying.Posts.String(), retrying.Posts.GoString(),
		readonly.String(), readonly.GoString(), readonly.Posts.String(), readonly.Posts.GoString(),
		oauth.String(), oauth.GoString(), oauth.Posts.String(), oauth.Posts.GoString(),
	} {
		for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-publish"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	wantRequests := []struct {
		body string
		auth string
	}{
		{`{"idea_id":42}`, "Bearer tok"},
		{`{}`, "Bearer tok"},
		{`{"idea_id":"03"}`, "Bearer tok"},
		{`{"idea_id":43,"title":"New"}`, "Bearer tok"},
		{`{"idea_id":44}`, "Bearer sk-gist-read-only"},
		{`{"idea_id":45}`, "Bearer oauth-no-publish"},
		{`{"idea_id":57}`, "Bearer tok"},
		{`{"idea_id":57}`, "Bearer tok"},
		{`{"idea_id":58}`, "Bearer tok"},
		{`{"idea_id":59}`, "Bearer tok"},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != "/posts" {
			t.Fatalf("request %d=%#v, want POST /posts", i, request)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		contentAssertJSONBody(t, request, expected.body)
	}
}

func TestRES415(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsUpdated7JSON+`}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Posts.Update(context.Background(), 7, gist.PostParams{
		Title:      "Export filtered reports",
		BodyHTML:   "<p>Download the selected rows.</p>",
		BoardID:    3,
		AssigneeID: 5,
		Version:    2,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, postsUpdated7JSON)
	if got["version"] != jsonNumber("3") {
		t.Fatalf("version=%#v, want 3", got["version"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/posts/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5,"version":2}`)
}

func TestRES416(t *testing.T) {
	readonlyError := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	missing := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Post"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	encodedPath := "/posts/p%2F1%20%2B%40%2Ev1"
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsNull7JSON+`}`)
		case 1, 2, 3, 4:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 5:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 6:
			writeJSONBody(w, http.StatusForbidden, readonlyError)
		case 7:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 8:
			writeJSONBody(w, http.StatusNotFound, missing)
		case 9:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 10:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsNull8JSON+`}`)
		case 11:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 12:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"post":`+postsNull8JSON+`}`)
			case <-r.Context().Done():
			}
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newPostsClient(t, "sk-gist-read-only", server.URL())
	oauth := newPostsClient(t, "oauth-no-publish", server.URL())
	pause := &pauseRecorder{}
	retrying := newPostsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record), gist.WithReadTimeout(40*time.Millisecond))
	ctx := context.Background()

	nulls := gist.Extra{"board_id": nil, "assignee_id": nil}
	attrs := gist.PostParams{
		Title:    "Export filtered reports",
		BodyHTML: "<p>Download the selected rows.</p>",
		Version:  3,
		Extra:    nulls,
	}
	fullNullBody := `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":3}`

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.Update(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	result, err := client.Posts.Update(ctx, 7, attrs)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, result, postsNull7JSON)
	if result["version"] != jsonNumber("4") {
		t.Fatalf("version=%#v, want 4", result["version"])
	}
	draft, _ := result["draft"].(map[string]any)
	if draft == nil || draft["board_id"] != nil || draft["assignee_id"] != nil {
		t.Fatalf("draft=%#v, want null board_id and assignee_id", draft)
	}
	assertEqual(t, attrs, gist.PostParams{
		Title:    "Export filtered reports",
		BodyHTML: "<p>Download the selected rows.</p>",
		Version:  3,
		Extra:    gist.Extra{"board_id": nil, "assignee_id": nil},
	})
	assertEqual(t, nulls, gist.Extra{"board_id": nil, "assignee_id": nil})

	_, err = client.Posts.Update(ctx, "p/1 +@.v1", attrs)
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("encoded Update err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = client.Posts.Update(ctx, 7, gist.PostParams{Title: "Only title"})
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("partial Update err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}

	badVersion := attrs
	badVersion.Version = "3"
	_, err = client.Posts.Update(ctx, 7, badVersion)
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("non-integer version err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}

	withExtra := attrs
	withExtra.Extra = gist.Extra{"board_id": nil, "assignee_id": nil, "extra": true}
	_, err = client.Posts.Update(ctx, 7, withExtra)
	unprocessable, ok = err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("extra key err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}

	stale := attrs
	stale.Version = 1
	_, err = retrying.Posts.Update(ctx, 7, stale)
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("stale Update got %T: %v, want *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "not_valid" || apiErr.Message != "Feedback changed or already exists" {
		t.Fatalf("status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	assertEqual(t, apiErr.Errors, []map[string]any{{
		"code":    "not_valid",
		"field":   "post",
		"value":   nil,
		"message": "Feedback changed or already exists",
	}})
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := attrs
	permissionAttrs.Version = 5
	_, err = readonly.Posts.Update(ctx, 7, permissionAttrs)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("read-only Update err=%#v, want PermissionError 403 action_forbidden This API key is read only", err)
	}
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Update(ctx, 7, permissionAttrs)
	permission, ok = err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("OAuth Update err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	_, err = client.Posts.Update(ctx, 99, stale)
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Post" {
		t.Fatalf("missing Update err=%#v, want NotFoundError 404 not_found Couldn't find Post", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	retried, err := retrying.Posts.Update(ctx, 8, attrs)
	if err != nil {
		t.Fatalf("retrying Update: %v", err)
	}
	assertMapJSON(t, retried, postsNull8JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.Update(ctx, 9, attrs)
	serverError, ok := err.(*gist.ServerError)
	if !ok || serverError.Status != http.StatusServiceUnavailable || serverError.Message != "Unavailable" {
		t.Fatalf("503 Update err=%#v, want ServerError 503 Unavailable", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.Update(ctx, 10, attrs)
	connErr, ok := err.(*gist.ConnectionError)
	if !ok {
		t.Fatalf("timeout Update got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
	}
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	assertEqual(t, nulls, gist.Extra{"board_id": nil, "assignee_id": nil})

	for _, formatted := range []string{
		retrying.String(), retrying.GoString(), retrying.Posts.String(), retrying.Posts.GoString(),
		readonly.String(), readonly.GoString(), readonly.Posts.String(), readonly.Posts.GoString(),
		oauth.String(), oauth.GoString(), oauth.Posts.String(), oauth.Posts.GoString(),
	} {
		for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-publish"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	wantRequests := []struct {
		uri  string
		auth string
		body string
		null bool
	}{
		{"/posts/7", "Bearer tok", fullNullBody, true},
		{encodedPath, "Bearer tok", fullNullBody, true},
		{"/posts/7", "Bearer tok", `{"title":"Only title"}`, false},
		{"/posts/7", "Bearer tok", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":"3"}`, true},
		{"/posts/7", "Bearer tok", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":3,"extra":true}`, true},
		{"/posts/7", "Bearer tok", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":1}`, true},
		{"/posts/7", "Bearer sk-gist-read-only", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":5}`, true},
		{"/posts/7", "Bearer oauth-no-publish", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":5}`, true},
		{"/posts/99", "Bearer tok", `{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null,"version":1}`, true},
		{"/posts/8", "Bearer tok", fullNullBody, true},
		{"/posts/8", "Bearer tok", fullNullBody, true},
		{"/posts/9", "Bearer tok", fullNullBody, true},
		{"/posts/10", "Bearer tok", fullNullBody, true},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodPatch || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want PATCH %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if expected.null {
			assertPostsNullDraftBody(t, request, expected.body)
		} else {
			contentAssertJSONBody(t, request, expected.body)
		}
	}
}

func TestPostsResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.Posts == nil {
		t.Fatal("client.Posts is nil")
	}
	if client.Posts != client.Posts {
		t.Fatal("client.Posts must be a stable instance")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.Posts == other.Posts {
		t.Fatal("clients must not share a Posts instance")
	}
	for _, formatted := range []string{
		client.String(), client.GoString(), client.Posts.String(), client.Posts.GoString(),
	} {
		if formatted == "" || strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential or is empty: %q", formatted)
		}
	}
}

func TestPostsPagingSafetyLoopProtectionAndCancellation(t *testing.T) {
	t.Run("list follows links on configured host and stops on repeated link", func(t *testing.T) {
		link := "https://evil.example/posts?state=draft&idea_id=42&page=2"
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusOK, `{"posts":[`+postsDraft7JSON+`],"total_count":2,"pages":{"next":"`+link+`"}}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"posts":[`+postsSecondDraft9JSON+`],"total_count":2,"pages":{"next":"`+link+`"}}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Posts.List(context.Background())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		pager := page.Pager()
		var ids []any
		for {
			record, err := pager.Next(context.Background())
			if err != nil {
				t.Fatalf("Next: %v", err)
			}
			if record == nil {
				break
			}
			ids = append(ids, record["id"])
		}
		assertEqual(t, ids, []any{jsonNumber("7"), jsonNumber("9")})
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		assertEqual(t, []string{requests[0].RequestURI, requests[1].RequestURI}, []string{"/posts", "/posts?state=draft&idea_id=42&page=2"})
		for i, request := range requests {
			if request.Host == "evil.example" || strings.Contains(request.Host, "evil.example") {
				t.Fatalf("request %d followed foreign host %q", i, request.Host)
			}
		}
	})

	t.Run("cancellation stops next page and writes without extra requests", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"posts":[`+postsDraft7JSON+`],"pages":{"next":"/posts?page=2"},"post":`+postsDraft7JSON+`}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Posts.List(context.Background())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := page.NextPage(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("NextPage err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.Find(canceled, 7); !errors.Is(err, context.Canceled) {
			t.Fatalf("Find err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.Create(canceled, gist.PostParams{IdeaID: 42}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Create err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.Update(canceled, 7, gist.PostParams{Title: "Lost"}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Update err=%T %v, want context.Canceled", err, err)
		}
		if server.Count() != 1 {
			t.Fatalf("requests=%d, want initial list only", server.Count())
		}
	})

	t.Run("HTTP 200 errors raise missing marker errors", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		calls := []struct {
			name string
			call func() (map[string]any, error)
		}{
			{"create", func() (map[string]any, error) { return client.Posts.Create(ctx, gist.PostParams{IdeaID: 42}) }},
			{"update", func() (map[string]any, error) { return client.Posts.Update(ctx, 7, gist.PostParams{Title: "x"}) }},
			{"find", func() (map[string]any, error) { return client.Posts.Find(ctx, 7) }},
		}
		for _, call := range calls {
			_, err := call.call()
			unprocessable, ok := err.(*gist.UnprocessableEntityError)
			if !ok || unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
				t.Fatalf("%s err=%#v, want UnprocessableEntityError status 200", call.name, err)
			}
		}
		_, err := client.Posts.List(ctx)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
			t.Fatalf("List err=%#v, want UnprocessableEntityError status 200", err)
		}
		if server.Count() != 4 {
			t.Fatalf("requests=%d, want 4", server.Count())
		}
	})
}

func TestPostsWriteSafetyRetries(t *testing.T) {
	t.Run("lost write responses make one attempt with retries", func(t *testing.T) {
		baseURL, accepts := startClosingServer(t)
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()
		calls := []struct {
			name string
			call func() (map[string]any, error)
		}{
			{"create", func() (map[string]any, error) { return client.Posts.Create(ctx, gist.PostParams{IdeaID: 42}) }},
			{"update", func() (map[string]any, error) {
				return client.Posts.Update(ctx, 7, gist.PostParams{Title: "Lost", Extra: gist.Extra{"board_id": nil, "assignee_id": nil}})
			}},
		}
		for index, call := range calls {
			_, err := call.call()
			var connErr *gist.ConnectionError
			if !errors.As(err, &connErr) {
				t.Fatalf("%s got %T: %v, want ConnectionError", call.name, err, err)
			}
			if accepts() != index+1 {
				t.Fatalf("%s connections=%d, want %d", call.name, accepts(), index+1)
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})

	t.Run("pre-connection failures retry writes", func(t *testing.T) {
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL("http://"+reserveClosedAddr(t)), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()
		calls := []struct {
			name string
			call func() (map[string]any, error)
		}{
			{"create", func() (map[string]any, error) { return client.Posts.Create(ctx, gist.PostParams{IdeaID: 42}) }},
			{"update", func() (map[string]any, error) { return client.Posts.Update(ctx, 7, gist.PostParams{Title: "Retry"}) }},
		}
		for index, call := range calls {
			_, err := call.call()
			var connErr *gist.ConnectionError
			if !errors.As(err, &connErr) {
				t.Fatalf("%s got %T: %v, want ConnectionError", call.name, err, err)
			}
			if len(pause.durations()) != (index+1)*2 {
				t.Fatalf("%s pauses=%v, want %d", call.name, pause.durations(), (index+1)*2)
			}
		}
	})
}
