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

const postsPublished7JSON = `{"id":7,"idea_id":42,"state":"published","version":3,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"votes":12}`

const postsUnpublished8JSON = `{"id":8,"idea_id":57,"state":"unpublished","version":5,"status":"in_progress","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`

const postsChanged8JSON = `{"id":8,"idea_id":57,"state":"published","version":5,"status":"planned","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`

const postsPreviewJSON = `{"post":` + postsDraft7JSON + `,"status":"planned","idea_status":"open","audience":{"news_center_id":null,"ideas_on":true,"roadmap_on":true,"show_considering":false,"site_live":false},"names":[],"image_alts":[],"links":[],"images":0,"review":"post-review-token-7"}`

const postsStatusPreviewJSON = `{"topic_id":57,"idea":"planned","next_idea":"planned","post":"in_progress","next_post":"planned","state":"published","live_title":"Scheduled exports","can_update_both":true,"notification":"followers","review":"status-review-token-8","stops_release":false,"shared_release":false}`

const postsConflictJSON = `{"errors":[{"code":"not_valid","field":"post","value":null,"message":"Feedback changed or already exists"}]}`

const postsInvalidJSON = `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`

const postsReadonlyJSON = `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`

const postsForbiddenJSON = `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`

const postsMissingJSON = `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Post"}]}`

const postsUnavailableJSON = `{"status":"error","errors":"Unavailable"}`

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

	if client.Posts == nil {
		t.Fatal("client.Posts is nil")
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

func TestPostsUpdateSendsEmptyBodyHTMLViaExtra(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsUpdated7JSON+`}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"body_html": ""}
	attrs := gist.PostParams{
		Title:      "Export filtered reports",
		BoardID:    3,
		AssigneeID: 5,
		Version:    2,
		Extra:      extra,
	}
	got, err := client.Posts.Update(context.Background(), 7, attrs)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, postsUpdated7JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/posts/7" {
		t.Fatalf("request=%#v, want PATCH /posts/7", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"title":"Export filtered reports","body_html":"","board_id":3,"assignee_id":5,"version":2}`)
	assertEqual(t, extra, gist.Extra{"body_html": ""})
	assertEqual(t, attrs, gist.PostParams{
		Title:      "Export filtered reports",
		BoardID:    3,
		AssigneeID: 5,
		Version:    2,
		Extra:      gist.Extra{"body_html": ""},
	})
}

type postsWantRequest struct {
	uri  string
	auth string
	body string
}

func assertPostsRequests(t *testing.T, server *captureServer, want []postsWantRequest) {
	t.Helper()
	requests := server.Requests()
	if len(requests) != len(want) {
		t.Fatalf("requests=%d, want %d", len(requests), len(want))
	}
	for i, expected := range want {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want POST %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Accept") != "application/json" {
			t.Fatalf("request %d Accept=%q", i, request.Header.Get("Accept"))
		}
		contentAssertJSONBody(t, request, expected.body)
	}
}

func assertPostsNoTokenFormatting(t *testing.T, clients ...*gist.Client) {
	t.Helper()
	for _, client := range clients {
		for _, formatted := range []string{
			client.String(), client.GoString(), client.Posts.String(), client.Posts.GoString(),
		} {
			for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-publish"} {
				if strings.Contains(formatted, secret) {
					t.Fatalf("formatted value %q leaked %q", formatted, secret)
				}
			}
		}
	}
}

func requirePostsUnprocessable(t *testing.T, err error) {
	t.Helper()
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}
}

func requirePostsConflict(t *testing.T, err error) {
	t.Helper()
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("got %T: %v, want plain *gist.APIError", err, err)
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
}

func requirePostsNotFound(t *testing.T, err error) {
	t.Helper()
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Post" {
		t.Fatalf("err=%#v, want NotFoundError 404 not_found Couldn't find Post", err)
	}
}

func requirePostsPermission(t *testing.T, err error, message string) {
	t.Helper()
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != message {
		t.Fatalf("err=%#v, want PermissionError 403 action_forbidden %q", err, message)
	}
}

func requirePostsServerError(t *testing.T, err error) {
	t.Helper()
	serverError, ok := err.(*gist.ServerError)
	if !ok || serverError.Status != http.StatusServiceUnavailable || serverError.Message != "Unavailable" {
		t.Fatalf("err=%#v, want ServerError 503 Unavailable", err)
	}
}

func requirePostsTimeoutConnection(t *testing.T, err error) {
	t.Helper()
	connErr, ok := err.(*gist.ConnectionError)
	if !ok {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
	}
}

func TestRES417(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"preview":`+postsPreviewJSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.PostPreviewParams{Version: 2, Status: "planned"}
	result, err := client.Posts.Preview(context.Background(), 7, attrs)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	assertMapJSON(t, result, postsPreviewJSON)
	if result["review"] != "post-review-token-7" || result["status"] != "planned" || result["idea_status"] != "open" {
		t.Fatalf("preview=%#v", result)
	}
	assertMapJSON(t, result["post"], postsDraft7JSON)
	assertEqual(t, attrs, gist.PostPreviewParams{Version: 2, Status: "planned"})
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/7/preview", "Bearer tok", `{"version":2,"status":"planned"}`},
	})
	assertPostsNoTokenFormatting(t, client)
}

func TestRES418(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0, 1, 2, 3, 4:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 5:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 6:
			writeJSONBody(w, http.StatusNotFound, postsMissingJSON)
		case 7:
			writeJSONBody(w, http.StatusForbidden, postsReadonlyJSON)
		case 8:
			writeJSONBody(w, http.StatusForbidden, postsForbiddenJSON)
		case 9:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 10:
			writeJSONBody(w, http.StatusOK, `{"preview":`+postsPreviewJSON+`}`)
		case 11:
			writeJSONBody(w, http.StatusServiceUnavailable, postsUnavailableJSON)
		case 12:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"preview":`+postsPreviewJSON+`}`)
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
	attrs := gist.PostPreviewParams{Version: 2, Status: "planned"}

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.Preview(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Posts.Preview(ctx, "p/1 +@.v1", attrs)
	requirePostsUnprocessable(t, err)
	assertDiagnosticSafe(t, err, "tok")

	invalidParams := []gist.PostPreviewParams{
		{Status: "planned"},
		{Version: "2", Status: "planned"},
		{Version: 2, Status: "planned", Extra: gist.Extra{"review": "post-review-token-7"}},
		{Version: 2, Status: "blocked"},
	}
	for _, params := range invalidParams {
		_, err := client.Posts.Preview(ctx, 7, params)
		requirePostsUnprocessable(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}

	_, err = retrying.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 1, Status: "planned"})
	requirePostsConflict(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want no retry on conflict", pause.durations())
	}

	_, err = client.Posts.Preview(ctx, 99, attrs)
	requirePostsNotFound(t, err)
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := gist.PostPreviewParams{Version: 5, Status: "planned"}
	_, err = readonly.Posts.Preview(ctx, 7, permissionAttrs)
	requirePostsPermission(t, err, "This API key is read only")
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Preview(ctx, 7, permissionAttrs)
	requirePostsPermission(t, err, "Feedback access denied")
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	preview, err := retrying.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 6, Status: "planned"})
	if err != nil {
		t.Fatalf("retrying Preview: %v", err)
	}
	assertMapJSON(t, preview, postsPreviewJSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 7, Status: "planned"})
	requirePostsServerError(t, err)
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 8, Status: "planned"})
	requirePostsTimeoutConnection(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	assertEqual(t, attrs, gist.PostPreviewParams{Version: 2, Status: "planned"})
	assertPostsNoTokenFormatting(t, client, readonly, oauth, retrying)

	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/p%2F1%20%2B%40%2Ev1/preview", "Bearer tok", `{"version":2,"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":"2","status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":2,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":2,"status":"blocked"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":1,"status":"planned"}`},
		{"/posts/99/preview", "Bearer tok", `{"version":2,"status":"planned"}`},
		{"/posts/7/preview", "Bearer sk-gist-read-only", `{"version":5,"status":"planned"}`},
		{"/posts/7/preview", "Bearer oauth-no-publish", `{"version":5,"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":6,"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":6,"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":7,"status":"planned"}`},
		{"/posts/7/preview", "Bearer tok", `{"version":8,"status":"planned"}`},
	})
}

func TestRES419(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsPublished7JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"}
	result, err := client.Posts.Publish(context.Background(), 7, attrs)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	assertMapJSON(t, result, postsPublished7JSON)
	if result["state"] != "published" || result["version"] != jsonNumber("3") || result["status"] != "planned" {
		t.Fatalf("published=%#v", result)
	}
	draftSnapshot := `{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5}`
	assertMapJSON(t, result["live"], draftSnapshot)
	assertMapJSON(t, result["draft"], draftSnapshot)
	assertEqual(t, attrs, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"})
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"planned","review":"post-review-token-7"}`},
	})
	assertPostsNoTokenFormatting(t, client)
}

func TestRES420(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0, 1, 2, 3, 4, 5:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 6, 7, 8:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 9:
			writeJSONBody(w, http.StatusNotFound, postsMissingJSON)
		case 10:
			writeJSONBody(w, http.StatusForbidden, postsReadonlyJSON)
		case 11:
			writeJSONBody(w, http.StatusForbidden, postsForbiddenJSON)
		case 12:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 13:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsPublished7JSON+`}`)
		case 14:
			writeJSONBody(w, http.StatusServiceUnavailable, postsUnavailableJSON)
		case 15:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"post":`+postsPublished7JSON+`}`)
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
	attrs := gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"}

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.Publish(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Posts.Publish(ctx, "p/1 +@.v1", attrs)
	requirePostsUnprocessable(t, err)
	assertDiagnosticSafe(t, err, "tok")

	invalidParams := []gist.PostPublishParams{
		{Version: 2, Status: "planned"},
		{Version: 2, Status: "planned", Review: "   "},
		{Version: 2, Status: "planned", Review: "post-review-token-7", Extra: gist.Extra{"extra": true}},
		{Version: "2", Status: "planned", Review: "post-review-token-7"},
		{Version: 2, Status: "blocked", Review: "post-review-token-7"},
	}
	for _, params := range invalidParams {
		_, err := client.Posts.Publish(ctx, 7, params)
		requirePostsUnprocessable(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}

	conflictParams := []gist.PostPublishParams{
		{Version: 2, Status: "planned", Review: "stale-review"},
		{Version: 1, Status: "planned", Review: "post-review-token-7"},
		{Version: 2, Status: "in_progress", Review: "post-review-token-7"},
	}
	for _, params := range conflictParams {
		_, err := retrying.Posts.Publish(ctx, 7, params)
		requirePostsConflict(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want no retry on conflict", pause.durations())
	}

	_, err = client.Posts.Publish(ctx, 99, attrs)
	requirePostsNotFound(t, err)
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := gist.PostPublishParams{Version: 5, Status: "planned", Review: "post-review-token-7"}
	_, err = readonly.Posts.Publish(ctx, 7, permissionAttrs)
	requirePostsPermission(t, err, "This API key is read only")
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Publish(ctx, 7, permissionAttrs)
	requirePostsPermission(t, err, "Feedback access denied")
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	published, err := retrying.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 6, Status: "planned", Review: "post-review-token-7"})
	if err != nil {
		t.Fatalf("retrying Publish: %v", err)
	}
	assertMapJSON(t, published, postsPublished7JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 7, Status: "planned", Review: "post-review-token-7"})
	requirePostsServerError(t, err)
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 8, Status: "planned", Review: "post-review-token-7"})
	requirePostsTimeoutConnection(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	assertEqual(t, attrs, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"})
	assertPostsNoTokenFormatting(t, client, readonly, oauth, retrying)

	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/p%2F1%20%2B%40%2Ev1/publish", "Bearer tok", `{"version":2,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"planned"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"planned","review":"   "}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"planned","review":"post-review-token-7","extra":true}`},
		{"/posts/7/publish", "Bearer tok", `{"version":"2","status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"blocked","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"planned","review":"stale-review"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":1,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":2,"status":"in_progress","review":"post-review-token-7"}`},
		{"/posts/99/publish", "Bearer tok", `{"version":2,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer sk-gist-read-only", `{"version":5,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer oauth-no-publish", `{"version":5,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":6,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":6,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":7,"status":"planned","review":"post-review-token-7"}`},
		{"/posts/7/publish", "Bearer tok", `{"version":8,"status":"planned","review":"post-review-token-7"}`},
	})
}

func TestRES421(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsUnpublished8JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.PostUnpublishParams{Version: 4}
	result, err := client.Posts.Unpublish(context.Background(), 8, attrs)
	if err != nil {
		t.Fatalf("Unpublish: %v", err)
	}
	assertMapJSON(t, result, postsUnpublished8JSON)
	if result["state"] != "unpublished" || result["version"] != jsonNumber("5") || result["status"] != "in_progress" {
		t.Fatalf("unpublished=%#v", result)
	}
	payload := `{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null}`
	assertMapJSON(t, result["draft"], payload)
	assertMapJSON(t, result["live"], payload)
	assertEqual(t, attrs, gist.PostUnpublishParams{Version: 4})
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/8/unpublish", "Bearer tok", `{"version":4}`},
	})
	assertPostsNoTokenFormatting(t, client)
}

func TestRES422(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0, 1, 2, 3, 4:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 5, 6:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 7:
			writeJSONBody(w, http.StatusNotFound, postsMissingJSON)
		case 8:
			writeJSONBody(w, http.StatusForbidden, postsReadonlyJSON)
		case 9:
			writeJSONBody(w, http.StatusForbidden, postsForbiddenJSON)
		case 10:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 11:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsUnpublished8JSON+`}`)
		case 12:
			writeJSONBody(w, http.StatusServiceUnavailable, postsUnavailableJSON)
		case 13:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"post":`+postsUnpublished8JSON+`}`)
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
	attrs := gist.PostUnpublishParams{Version: 4}

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.Unpublish(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Posts.Unpublish(ctx, "p/1 +@.v1", attrs)
	requirePostsUnprocessable(t, err)
	assertDiagnosticSafe(t, err, "tok")

	invalidParams := []gist.PostUnpublishParams{
		{},
		{Version: "4"},
		{Version: 4, Extra: gist.Extra{"status": "planned"}},
		{Version: 4, Extra: gist.Extra{"review": "post-review-token-7"}},
	}
	for _, params := range invalidParams {
		_, err := client.Posts.Unpublish(ctx, 8, params)
		requirePostsUnprocessable(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}

	_, err = retrying.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 3})
	requirePostsConflict(t, err)
	assertDiagnosticSafe(t, err, "tok")
	_, err = retrying.Posts.Unpublish(ctx, 7, gist.PostUnpublishParams{Version: 2})
	requirePostsConflict(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want no retry on conflict", pause.durations())
	}

	_, err = client.Posts.Unpublish(ctx, 99, attrs)
	requirePostsNotFound(t, err)
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := gist.PostUnpublishParams{Version: 5}
	_, err = readonly.Posts.Unpublish(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "This API key is read only")
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.Unpublish(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "Feedback access denied")
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	unpublished, err := retrying.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 6})
	if err != nil {
		t.Fatalf("retrying Unpublish: %v", err)
	}
	assertMapJSON(t, unpublished, postsUnpublished8JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 7})
	requirePostsServerError(t, err)
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 8})
	requirePostsTimeoutConnection(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	assertEqual(t, attrs, gist.PostUnpublishParams{Version: 4})
	assertPostsNoTokenFormatting(t, client, readonly, oauth, retrying)

	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/p%2F1%20%2B%40%2Ev1/unpublish", "Bearer tok", `{"version":4}`},
		{"/posts/8/unpublish", "Bearer tok", `{}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":"4"}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":4,"status":"planned"}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":4,"review":"post-review-token-7"}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":3}`},
		{"/posts/7/unpublish", "Bearer tok", `{"version":2}`},
		{"/posts/99/unpublish", "Bearer tok", `{"version":4}`},
		{"/posts/8/unpublish", "Bearer sk-gist-read-only", `{"version":5}`},
		{"/posts/8/unpublish", "Bearer oauth-no-publish", `{"version":5}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":6}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":6}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":7}`},
		{"/posts/8/unpublish", "Bearer tok", `{"version":8}`},
	})
}

func TestRES423(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"preview":`+postsStatusPreviewJSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)}
	result, err := client.Posts.StatusPreview(context.Background(), 8, attrs)
	if err != nil {
		t.Fatalf("StatusPreview: %v", err)
	}
	assertMapJSON(t, result, postsStatusPreviewJSON)
	if result["topic_id"] != jsonNumber("57") || result["post"] != "in_progress" || result["next_post"] != "planned" ||
		result["state"] != "published" || result["can_update_both"] != true || result["review"] != "status-review-token-8" {
		t.Fatalf("status preview=%#v", result)
	}
	if attrs.Version != 4 || attrs.Status != "planned" || attrs.UpdateBoth == nil || *attrs.UpdateBoth || attrs.Review != "" || attrs.Extra != nil {
		t.Fatalf("attrs changed: %#v", attrs)
	}
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/8/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":false}`},
	})
	request := server.Requests()[0]
	body, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok {
		t.Fatalf("body=%s is not an object", request.Body)
	}
	updateBoth, exists := body["update_both"]
	if !exists || updateBoth != false || len(body) != 3 {
		t.Fatalf("body=%s must preserve explicit update_both false and send only version, status, update_both", request.Body)
	}
	assertPostsNoTokenFormatting(t, client)
}

func TestRES424(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0, 1, 2, 3, 4, 5:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 6, 7, 8:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 9:
			writeJSONBody(w, http.StatusNotFound, postsMissingJSON)
		case 10:
			writeJSONBody(w, http.StatusForbidden, postsReadonlyJSON)
		case 11:
			writeJSONBody(w, http.StatusForbidden, postsForbiddenJSON)
		case 12:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 13:
			writeJSONBody(w, http.StatusOK, `{"preview":`+postsStatusPreviewJSON+`}`)
		case 14:
			writeJSONBody(w, http.StatusServiceUnavailable, postsUnavailableJSON)
		case 15:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"preview":`+postsStatusPreviewJSON+`}`)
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
	attrs := gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)}

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.StatusPreview(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Posts.StatusPreview(ctx, "p/1 +@.v1", attrs)
	requirePostsUnprocessable(t, err)
	assertDiagnosticSafe(t, err, "tok")

	invalidParams := []gist.PostStatusParams{
		{Status: "planned", UpdateBoth: contentBool(false)},
		{Version: 0, Status: "planned", UpdateBoth: contentBool(false)},
		{Version: 4, Status: "planned", Extra: gist.Extra{"update_both": "no"}},
		{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Extra: gist.Extra{"review": "status-review-token-8"}},
		{Version: 4, Status: "blocked", UpdateBoth: contentBool(false)},
	}
	for _, params := range invalidParams {
		_, err := client.Posts.StatusPreview(ctx, 8, params)
		requirePostsUnprocessable(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}

	conflictParams := []gist.PostStatusParams{
		{Version: 3, Status: "planned", UpdateBoth: contentBool(false)},
		{Version: 4, Status: "planned", UpdateBoth: contentBool(true)},
	}
	for _, params := range conflictParams {
		_, err := retrying.Posts.StatusPreview(ctx, 8, params)
		requirePostsConflict(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}
	_, err = retrying.Posts.StatusPreview(ctx, 7, gist.PostStatusParams{Version: 2, Status: "planned", UpdateBoth: contentBool(false)})
	requirePostsConflict(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want no retry on conflict", pause.durations())
	}

	_, err = client.Posts.StatusPreview(ctx, 99, attrs)
	requirePostsNotFound(t, err)
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := gist.PostStatusParams{Version: 5, Status: "planned", UpdateBoth: contentBool(false)}
	_, err = readonly.Posts.StatusPreview(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "This API key is read only")
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.StatusPreview(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "Feedback access denied")
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	preview, err := retrying.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 6, Status: "planned", UpdateBoth: contentBool(false)})
	if err != nil {
		t.Fatalf("retrying StatusPreview: %v", err)
	}
	assertMapJSON(t, preview, postsStatusPreviewJSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 7, Status: "planned", UpdateBoth: contentBool(false)})
	requirePostsServerError(t, err)
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 8, Status: "planned", UpdateBoth: contentBool(false)})
	requirePostsTimeoutConnection(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	if attrs.Version != 4 || attrs.Status != "planned" || attrs.UpdateBoth == nil || *attrs.UpdateBoth || attrs.Review != "" || attrs.Extra != nil {
		t.Fatalf("attrs changed: %#v", attrs)
	}
	assertPostsNoTokenFormatting(t, client, readonly, oauth, retrying)

	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/p%2F1%20%2B%40%2Ev1/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":0,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":"no"}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":4,"status":"blocked","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":3,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":true}`},
		{"/posts/7/status_preview", "Bearer tok", `{"version":2,"status":"planned","update_both":false}`},
		{"/posts/99/status_preview", "Bearer tok", `{"version":4,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer sk-gist-read-only", `{"version":5,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer oauth-no-publish", `{"version":5,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":6,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":6,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":7,"status":"planned","update_both":false}`},
		{"/posts/8/status_preview", "Bearer tok", `{"version":8,"status":"planned","update_both":false}`},
	})
}

func TestRES425(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+postsChanged8JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.PostStatusParams{
		Version:    4,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	}
	result, err := client.Posts.ChangeStatus(context.Background(), 8, attrs)
	if err != nil {
		t.Fatalf("ChangeStatus: %v", err)
	}
	assertMapJSON(t, result, postsChanged8JSON)
	if result["state"] != "published" || result["version"] != jsonNumber("5") || result["status"] != "planned" {
		t.Fatalf("changed=%#v", result)
	}
	payload := `{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null}`
	assertMapJSON(t, result["draft"], payload)
	assertMapJSON(t, result["live"], payload)
	if attrs.Version != 4 || attrs.Status != "planned" || attrs.UpdateBoth == nil || *attrs.UpdateBoth || attrs.Review != "status-review-token-8" || attrs.Extra != nil {
		t.Fatalf("attrs changed: %#v", attrs)
	}
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
	})
	request := server.Requests()[0]
	body, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok {
		t.Fatalf("body=%s is not an object", request.Body)
	}
	updateBoth, exists := body["update_both"]
	if !exists || updateBoth != false || len(body) != 4 {
		t.Fatalf("body=%s must preserve explicit update_both false with version, status and caller review", request.Body)
	}
	assertPostsNoTokenFormatting(t, client)
}

func TestRES426(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0, 1, 2, 3, 4, 5:
			writeJSONBody(w, http.StatusUnprocessableEntity, postsInvalidJSON)
		case 6, 7, 8, 9:
			writeJSONBody(w, http.StatusConflict, postsConflictJSON)
		case 10:
			writeJSONBody(w, http.StatusNotFound, postsMissingJSON)
		case 11:
			writeJSONBody(w, http.StatusForbidden, postsReadonlyJSON)
		case 12:
			writeJSONBody(w, http.StatusForbidden, postsForbiddenJSON)
		case 13:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 14:
			writeJSONBody(w, http.StatusOK, `{"post":`+postsChanged8JSON+`}`)
		case 15:
			writeJSONBody(w, http.StatusServiceUnavailable, postsUnavailableJSON)
		case 16:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"post":`+postsChanged8JSON+`}`)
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
	attrs := gist.PostStatusParams{
		Version:    4,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	}

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Posts.ChangeStatus(ctx, invalidID, attrs)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Posts.ChangeStatus(ctx, "p/1 +@.v1", attrs)
	requirePostsUnprocessable(t, err)
	assertDiagnosticSafe(t, err, "tok")

	invalidParams := []gist.PostStatusParams{
		{Status: "planned"},
		{Version: 4, Status: "planned", Review: "   "},
		{Version: "4", Status: "planned", Review: "status-review-token-8"},
		{Version: 4, Status: "planned", Review: "status-review-token-8", Extra: gist.Extra{"extra": true}},
		{Version: 4, Status: "blocked", Review: "status-review-token-8"},
	}
	for _, params := range invalidParams {
		_, err := client.Posts.ChangeStatus(ctx, 8, params)
		requirePostsUnprocessable(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}

	conflictParams := []gist.PostStatusParams{
		{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Review: "stale-status-review"},
		{Version: 3, Status: "planned", UpdateBoth: contentBool(false), Review: "status-review-token-8"},
		{Version: 4, Status: "in_progress", UpdateBoth: contentBool(false), Review: "status-review-token-8"},
	}
	for _, params := range conflictParams {
		_, err := retrying.Posts.ChangeStatus(ctx, 8, params)
		requirePostsConflict(t, err)
		assertDiagnosticSafe(t, err, "tok")
	}
	_, err = retrying.Posts.ChangeStatus(ctx, 7, gist.PostStatusParams{
		Version:    2,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-7",
	})
	requirePostsConflict(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want no retry on conflict", pause.durations())
	}

	_, err = client.Posts.ChangeStatus(ctx, 99, attrs)
	requirePostsNotFound(t, err)
	assertDiagnosticSafe(t, err, "tok")

	permissionAttrs := gist.PostStatusParams{
		Version:    5,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	}
	_, err = readonly.Posts.ChangeStatus(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "This API key is read only")
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.Posts.ChangeStatus(ctx, 8, permissionAttrs)
	requirePostsPermission(t, err, "Feedback access denied")
	assertDiagnosticSafe(t, err, "oauth-no-publish")

	changed, err := retrying.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{
		Version:    6,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	})
	if err != nil {
		t.Fatalf("retrying ChangeStatus: %v", err)
	}
	assertMapJSON(t, changed, postsChanged8JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{
		Version:    7,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	})
	requirePostsServerError(t, err)
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{
		Version:    8,
		Status:     "planned",
		UpdateBoth: contentBool(false),
		Review:     "status-review-token-8",
	})
	requirePostsTimeoutConnection(t, err)
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}
	if attrs.Version != 4 || attrs.Status != "planned" || attrs.UpdateBoth == nil || *attrs.UpdateBoth || attrs.Review != "status-review-token-8" || attrs.Extra != nil {
		t.Fatalf("attrs changed: %#v", attrs)
	}
	assertPostsNoTokenFormatting(t, client, readonly, oauth, retrying)

	changeBody := `{"version":4,"status":"planned","update_both":false,"review":"status-review-token-8"}`
	assertPostsRequests(t, server, []postsWantRequest{
		{"/posts/p%2F1%20%2B%40%2Ev1/change_status", "Bearer tok", changeBody},
		{"/posts/8/change_status", "Bearer tok", `{"status":"planned"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"planned","review":"   "}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":"4","status":"planned","review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"planned","review":"status-review-token-8","extra":true}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"blocked","review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"planned","update_both":false,"review":"stale-status-review"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":3,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":4,"status":"in_progress","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/7/change_status", "Bearer tok", `{"version":2,"status":"planned","update_both":false,"review":"status-review-token-7"}`},
		{"/posts/99/change_status", "Bearer tok", changeBody},
		{"/posts/8/change_status", "Bearer sk-gist-read-only", `{"version":5,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer oauth-no-publish", `{"version":5,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":6,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":6,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":7,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
		{"/posts/8/change_status", "Bearer tok", `{"version":8,"status":"planned","update_both":false,"review":"status-review-token-8"}`},
	})
}

func TestPostsResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.Posts == nil {
		t.Fatal("client.Posts is nil")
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
		if _, err := client.Posts.Preview(canceled, 7, gist.PostPreviewParams{Version: 2, Status: "planned"}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Preview err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.Publish(canceled, 7, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Publish err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.Unpublish(canceled, 8, gist.PostUnpublishParams{Version: 4}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Unpublish err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.StatusPreview(canceled, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)}); !errors.Is(err, context.Canceled) {
			t.Fatalf("StatusPreview err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Posts.ChangeStatus(canceled, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Review: "status-review-token-8"}); !errors.Is(err, context.Canceled) {
			t.Fatalf("ChangeStatus err=%T %v, want context.Canceled", err, err)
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
			{"preview", func() (map[string]any, error) {
				return client.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 2, Status: "planned"})
			}},
			{"publish", func() (map[string]any, error) {
				return client.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"})
			}},
			{"unpublish", func() (map[string]any, error) {
				return client.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 4})
			}},
			{"status_preview", func() (map[string]any, error) {
				return client.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)})
			}},
			{"change_status", func() (map[string]any, error) {
				return client.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Review: "status-review-token-8"})
			}},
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
		if server.Count() != 9 {
			t.Fatalf("requests=%d, want 9", server.Count())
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
			{"preview", func() (map[string]any, error) {
				return client.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 2, Status: "planned"})
			}},
			{"publish", func() (map[string]any, error) {
				return client.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"})
			}},
			{"unpublish", func() (map[string]any, error) {
				return client.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 4})
			}},
			{"status_preview", func() (map[string]any, error) {
				return client.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)})
			}},
			{"change_status", func() (map[string]any, error) {
				return client.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Review: "status-review-token-8"})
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
			{"preview", func() (map[string]any, error) {
				return client.Posts.Preview(ctx, 7, gist.PostPreviewParams{Version: 2, Status: "planned"})
			}},
			{"publish", func() (map[string]any, error) {
				return client.Posts.Publish(ctx, 7, gist.PostPublishParams{Version: 2, Status: "planned", Review: "post-review-token-7"})
			}},
			{"unpublish", func() (map[string]any, error) {
				return client.Posts.Unpublish(ctx, 8, gist.PostUnpublishParams{Version: 4})
			}},
			{"status_preview", func() (map[string]any, error) {
				return client.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false)})
			}},
			{"change_status", func() (map[string]any, error) {
				return client.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{Version: 4, Status: "planned", UpdateBoth: contentBool(false), Review: "status-review-token-8"})
			}},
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
