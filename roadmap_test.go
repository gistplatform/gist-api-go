package gist_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

const roadmapPost7JSON = `{"id":7,"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":3,"status":"planned","votes":12,"published_at":"2026-12-20T10:00:00.000Z"}`

const roadmapPost8JSON = `{"id":8,"title":"Scheduled exports","body_html":"<p>Download the selected rows.</p>","board_id":3,"status":"in_progress","votes":12,"published_at":"2026-12-20T10:00:00.000Z"}`

const roadmapPost9JSON = `{"id":9,"title":"Post 9","body_html":"<p>Download the selected rows.</p>","board_id":3,"status":"planned","votes":12,"published_at":"2026-12-20T10:00:00.000Z"}`

func TestRES405(t *testing.T) {
	base := "https://api.getgist.com"
	page := map[string]any{
		"first": base + "/roadmap?board_id=3&page=1&per_page=20&status=planned",
		"last":  base + "/roadmap?board_id=3&page=2&per_page=20&status=planned",
	}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost7JSON+`],"total_count":1,"pages":{"first":"`+page["first"].(string)+`","last":"`+page["last"].(string)+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Roadmap.List(context.Background(), gist.RoadmapListParams{
		BoardID: 3,
		Status:  "planned",
		Page:    2,
		PerPage: 20,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, got.Records(), `[`+roadmapPost7JSON+`]`)
	assertEqual(t, got.Pages, page)
	if got.HasNextPage() {
		t.Fatal("page must not have a next page")
	}
	assertBoardsRoadmapPageHasNoTotalCountReader(t, got)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/roadmap?board_id=3&page=2&per_page=20&status=planned" {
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

func TestRES406(t *testing.T) {
	firstPath := "/roadmap?board_id=3&page=1&per_page=1&status=planned"
	nextPath := "/roadmap?board_id=3&page=2&per_page=1&status=planned"
	malformedBoardPath := "/roadmap?board_id=03"
	invalidStatusPath := "/roadmap?status=blocked"
	unknownFilterPath := "/roadmap?q=export"
	readonlyPath := "/roadmap?board_id=3"
	retryPath := "/roadmap?page=1"
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost7JSON+`],"total_count":2,"pages":{"first":"`+server.URL()+firstPath+`","next":"`+server.URL()+nextPath+`","last":"`+server.URL()+nextPath+`"}}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost8JSON+`],"total_count":2,"pages":{}}`)
		case 2, 3, 4:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 5:
			writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost7JSON+`],"total_count":1,"pages":{}}`)
		case 6:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 7:
			writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost7JSON+`],"total_count":1,"pages":{}}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newBoardsRoadmapClient(t, "sk-gist-read-only", server.URL())
	pause := &pauseRecorder{}
	retrying := newBoardsRoadmapClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	first, err := client.Roadmap.List(ctx, gist.RoadmapListParams{
		BoardID: 3,
		Status:  "planned",
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+roadmapPost7JSON+`]`)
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
	assertRecordsJSON(t, last.Records(), `[`+roadmapPost8JSON+`]`)
	assertEqual(t, last.Pages, map[string]any{})
	if last.HasNextPage() {
		t.Fatal("last page must not have a next page")
	}
	if tail, err := last.NextPage(ctx); err != nil || tail != nil {
		t.Fatalf("last NextPage=%#v, %v; want nil, nil", tail, err)
	}

	for _, params := range []gist.RoadmapListParams{
		{BoardID: "03"},
		{Status: "blocked"},
		{Extra: gist.Extra{"q": "export"}},
	} {
		_, err := client.Roadmap.List(ctx, params)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
			t.Fatalf("list %#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", params, err)
		}
	}

	readonlyPage, err := readonly.Roadmap.List(ctx, gist.RoadmapListParams{BoardID: 3})
	if err != nil {
		t.Fatalf("read-only List: %v", err)
	}
	assertRecordsJSON(t, readonlyPage.Records(), `[`+roadmapPost7JSON+`]`)
	assertEqual(t, readonlyPage.Pages, map[string]any{})
	if readonlyPage.HasNextPage() {
		t.Fatal("read-only page must not have a next page")
	}

	retried, err := retrying.Roadmap.List(ctx, gist.RoadmapListParams{Page: 1})
	if err != nil {
		t.Fatalf("retrying List: %v", err)
	}
	assertRecordsJSON(t, retried.Records(), `[`+roadmapPost7JSON+`]`)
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
		{malformedBoardPath, "Bearer tok"},
		{invalidStatusPath, "Bearer tok"},
		{unknownFilterPath, "Bearer tok"},
		{readonlyPath, "Bearer sk-gist-read-only"},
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

func TestRES407(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"post":`+roadmapPost7JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Roadmap.Find(context.Background(), 7)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, roadmapPost7JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/roadmap/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES408(t *testing.T) {
	missing := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Public_roadmap"}]}`
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	encodedPath := "/roadmap/bad%2Eid"
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusNotFound, missing)
		case 1:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 2:
			writeJSONBody(w, http.StatusOK, `{"post":`+roadmapPost7JSON+`}`)
		case 3:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 4:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 5:
			writeJSONBody(w, http.StatusOK, `{"post":`+roadmapPost9JSON+`}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newBoardsRoadmapClient(t, "sk-gist-read-only", server.URL())
	oauth := newBoardsRoadmapClient(t, "oauth-no-ideas", server.URL())
	pause := &pauseRecorder{}
	retrying := newBoardsRoadmapClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "post_id is required"
		if invalidID == "." || invalidID == ".." {
			message = "post_id is invalid"
		}
		_, err := client.Roadmap.Find(ctx, invalidID)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	_, err := client.Roadmap.Find(ctx, 8)
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Public_roadmap" {
		t.Fatalf("unpublished Find err=%#v, want NotFoundError 404 not_found Couldn't find Public_roadmap", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = client.Roadmap.Find(ctx, "bad.id")
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("encoded Find err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	found, err := readonly.Roadmap.Find(ctx, 7)
	if err != nil {
		t.Fatalf("read-only Find: %v", err)
	}
	assertMapJSON(t, found, roadmapPost7JSON)

	_, err = oauth.Roadmap.Find(ctx, 7)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("oauth Find err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-ideas")

	retried, err := retrying.Roadmap.Find(ctx, 9)
	if err != nil {
		t.Fatalf("retrying Find: %v", err)
	}
	assertMapJSON(t, retried, roadmapPost9JSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	for _, formatted := range []string{
		client.String(), client.GoString(), client.Roadmap.String(), client.Roadmap.GoString(),
		readonly.String(), readonly.GoString(), readonly.Roadmap.String(), readonly.Roadmap.GoString(),
		oauth.String(), oauth.GoString(), oauth.Roadmap.String(), oauth.Roadmap.GoString(),
		retrying.String(), retrying.GoString(), retrying.Roadmap.String(), retrying.Roadmap.GoString(),
	} {
		for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-ideas"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{"/roadmap/8", "Bearer tok"},
		{encodedPath, "Bearer tok"},
		{"/roadmap/7", "Bearer sk-gist-read-only"},
		{"/roadmap/7", "Bearer oauth-no-ideas"},
		{"/roadmap/9", "Bearer tok"},
		{"/roadmap/9", "Bearer tok"},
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
		if strings.Contains(request.RequestURI, "?") || strings.HasPrefix(request.Path, "/posts") || strings.HasPrefix(request.Path, "/ideas") {
			t.Fatalf("request %d unexpected query or draft lookup: %#v", i, request)
		}
	}
}
