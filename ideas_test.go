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

const ideasIdea42JSON = `{"id":42,"title":"Export reports as CSV","description":"Download the filtered report.","status":"open","created_at":"2026-12-01T09:00:00.000Z","updated_at":"2026-12-01T09:00:00.000Z"}`

const ideasPreviewJSON = `{"topic_id":42,"idea":"open","next_idea":"in_progress","post":"planned","next_post":"planned","state":"published","live_title":"Export reports as CSV","can_update_both":true,"notification":"none","review":"review-token-42","stops_release":false,"shared_release":false}`

func TestRES363(t *testing.T) {
	url := "https://api.getgist.com/ideas?page=2&per_page=20&q=export+report&status=open"
	pages := `{"first":"` + url + `","last":"` + url + `"}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ideas":[`+ideasIdea42JSON+`],"total_count":1,"pages":`+pages+`}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Ideas.List(context.Background(), gist.IdeaListParams{
		Q:       "export report",
		Status:  "open",
		Page:    2,
		PerPage: 20,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ideasIdea42JSON+`]`)
	assertEqual(t, page.Pages, map[string]any{"first": url, "last": url})
	if page.HasNextPage() {
		t.Fatal("page must not have a next page")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ideas?page=2&per_page=20&q=export+report&status=open" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES364(t *testing.T) {
	firstPath := "/ideas?page=1&per_page=1&q=export+report&status=open"
	nextPath := "/ideas?page=2&per_page=1&q=export+report&status=open"
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			next := server.URL() + nextPath
			writeJSONBody(w, http.StatusOK, `{"ideas":[`+ideasIdea42JSON+`],"total_count":1,"pages":{"first":"`+server.URL()+firstPath+`","next":"`+next+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ideas":[],"total_count":1,"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	first, err := client.Ideas.List(ctx, gist.IdeaListParams{Q: "export report", Status: "open", Page: 1, PerPage: 1})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+ideasIdea42JSON+`]`)
	if first.Pages["next"] != server.URL()+nextPath || !first.HasNextPage() {
		t.Fatalf("pages=%#v, want next %q", first.Pages, server.URL()+nextPath)
	}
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
	assertRecordsJSON(t, last.Records(), `[]`)
	assertEqual(t, last.Pages, map[string]any{})
	if last.HasNextPage() {
		t.Fatal("last page must not have a next page")
	}
	tail, err := last.NextPage(ctx)
	if err != nil || tail != nil {
		t.Fatalf("last NextPage=%#v, %v; want nil, nil", tail, err)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != firstPath {
		t.Fatalf("first request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != nextPath {
		t.Fatalf("next request=%#v", requests[1])
	}
}

func TestRES365(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"idea":`+ideasIdea42JSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	found, err := client.Ideas.Find(context.Background(), 42)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, found, ideasIdea42JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ideas/42" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES366(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ideas/42":
			writeJSONBody(w, http.StatusOK, `{"idea":`+ideasIdea42JSON+`}`)
		case "/ideas/7":
			writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"7","message":"Couldn't find Idea"}]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	found, err := client.Ideas.Find(ctx, 42)
	if err != nil {
		t.Fatalf("Find(42): %v", err)
	}
	assertMapJSON(t, found, ideasIdea42JSON)

	_, err = client.Ideas.Find(ctx, 7)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("Find(7) got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Idea" {
		t.Fatalf("status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	for i, want := range []string{"/ideas/42", "/ideas/7"} {
		if requests[i].Method != http.MethodGet || requests[i].RequestURI != want {
			t.Fatalf("request %d=%#v, want GET %s", i, requests[i], want)
		}
		if strings.HasPrefix(requests[i].RequestURI, "/posts") {
			t.Fatalf("request %d used post path %s", i, requests[i].RequestURI)
		}
	}
}

func TestRES367(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"idea":`+ideasIdea42JSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	created, err := client.Ideas.Create(context.Background(), gist.IdeaParams{
		Title:       "Export reports as CSV",
		Description: contentString("Download the filtered report."),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, created, ideasIdea42JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"title":"Export reports as CSV","description":"Download the filtered report."}`)
}

func TestRES368(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Idea"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ideas.Create(context.Background(), gist.IdeaParams{Title: "Roadmap"})
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Idea" {
		t.Fatalf("status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"title":"Roadmap"}`)
}

func TestRES369(t *testing.T) {
	updated := `{"id":42,"title":"Export filtered reports as CSV","description":"Download the selected rows.","status":"open","created_at":"2026-12-01T09:00:00.000Z","updated_at":"2026-12-01T09:00:00.000Z"}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"idea":`+updated+`}`)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.Ideas.Update(context.Background(), 42, gist.IdeaParams{
		Title:       "Export filtered reports as CSV",
		Description: contentString("Download the selected rows."),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, result, updated)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ideas/42" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"title":"Export filtered reports as CSV","description":"Download the selected rows."}`)
}

func TestRES370(t *testing.T) {
	withoutDescription := `{"id":42,"title":"Export reports as CSV","description":null,"status":"open","created_at":"2026-12-01T09:00:00.000Z","updated_at":"2026-12-01T09:00:00.000Z"}`
	renamed := `{"id":42,"title":"Export filtered reports as CSV","description":"Download the filtered report.","status":"open","created_at":"2026-12-01T09:00:00.000Z","updated_at":"2026-12-01T09:00:00.000Z"}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"idea":`+withoutDescription+`}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"idea":`+renamed+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	extra := gist.Extra{"description": nil}
	nullResult, err := client.Ideas.Update(ctx, 42, gist.IdeaParams{Extra: extra})
	if err != nil {
		t.Fatalf("Update null: %v", err)
	}
	if nullResult["description"] != nil {
		t.Fatalf("description=%#v, want nil", nullResult["description"])
	}
	assertEqual(t, extra, gist.Extra{"description": nil})

	attrs := gist.IdeaParams{Title: "Export filtered reports as CSV"}
	omittedResult, err := client.Ideas.Update(ctx, 42, attrs)
	if err != nil {
		t.Fatalf("Update omitted: %v", err)
	}
	if omittedResult["description"] != "Download the filtered report." {
		t.Fatalf("description=%#v, want preserved", omittedResult["description"])
	}
	assertEqual(t, attrs, gist.IdeaParams{Title: "Export filtered reports as CSV"})

	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	for i, request := range requests {
		if request.Method != http.MethodPatch || request.RequestURI != "/ideas/42" {
			t.Fatalf("request %d=%#v", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
	}
	contentAssertJSONBody(t, requests[0], `{"description":null}`)
	contentAssertJSONBody(t, requests[1], `{"title":"Export filtered reports as CSV"}`)
}

func TestRES371(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"preview":`+ideasPreviewJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.Ideas.StatusPreview(context.Background(), 42, gist.IdeaStatusParams{Status: "in_progress"})
	if err != nil {
		t.Fatalf("StatusPreview: %v", err)
	}
	assertMapJSON(t, result, ideasPreviewJSON)
	if result["review"] != "review-token-42" || result["next_idea"] != "in_progress" {
		t.Fatalf("preview=%#v", result)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/status_preview" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"status":"in_progress"}`)
}

func TestRES372(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"preview":`+ideasPreviewJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.IdeaStatusParams{Status: "in_progress", UpdateBoth: contentBool(false)}
	result, err := client.Ideas.StatusPreview(context.Background(), 42, attrs)
	if err != nil {
		t.Fatalf("StatusPreview: %v", err)
	}
	assertMapJSON(t, result, ideasPreviewJSON)
	if result["review"] != "review-token-42" || result["can_update_both"] != true {
		t.Fatalf("preview=%#v", result)
	}
	if _, exists := result["version"]; exists {
		t.Fatalf("preview unexpectedly has version: %#v", result)
	}
	if attrs.Status != "in_progress" || attrs.UpdateBoth == nil || *attrs.UpdateBoth || attrs.Review != "" || attrs.Extra != nil {
		t.Fatalf("attrs changed: %#v", attrs)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/status_preview" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"status":"in_progress","update_both":false}`)
	decoded, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok || len(decoded) != 2 {
		t.Fatalf("body=%s, want only status and update_both", request.Body)
	}
	for _, forbidden := range []string{"review", "version", "post"} {
		if _, exists := decoded[forbidden]; exists {
			t.Fatalf("body=%s unexpectedly contains %s", request.Body, forbidden)
		}
	}
}

func TestRES373(t *testing.T) {
	updated := `{"id":42,"title":"Export reports as CSV","description":"Download the filtered report.","status":"in_progress","created_at":"2026-12-01T09:00:00.000Z","updated_at":"2026-12-29T12:00:00.000Z"}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"idea":`+updated+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.Ideas.ChangeStatus(context.Background(), 42, gist.IdeaStatusParams{
		Status: "in_progress",
		Review: "review-token-42",
	})
	if err != nil {
		t.Fatalf("ChangeStatus: %v", err)
	}
	assertMapJSON(t, result, updated)
	if result["status"] != "in_progress" {
		t.Fatalf("status=%#v", result["status"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/change_status" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"status":"in_progress","review":"review-token-42"}`)
}

func TestRES374(t *testing.T) {
	conflict := `{"errors":[{"code":"not_valid","field":"post","value":null,"message":"Feedback changed or already exists"}]}`
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusConflict, conflict)
	})
	client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := client.Ideas.ChangeStatus(context.Background(), 42, gist.IdeaStatusParams{
		Status: "in_progress",
		Review: "stale-review-token",
	})
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("got %T: %v, want *gist.APIError", err, err)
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
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ideas/42/change_status" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"status":"in_progress","review":"stale-review-token"}`)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestIdeasLazyPaging(t *testing.T) {
	firstPath := "/ideas?page=1&per_page=1&q=export+report&status=open"
	nextPath := "/ideas?page=2&per_page=1&q=export+report&status=open"
	secondIdea := strings.Replace(ideasIdea42JSON, `"id":42`, `"id":43`, 1)
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ideas":[`+ideasIdea42JSON+`],"total_count":2,"pages":{"next":"`+server.URL()+nextPath+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ideas":[`+secondIdea+`],"total_count":2,"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	page, err := client.Ideas.List(ctx, gist.IdeaListParams{Q: "export report", Status: "open", Page: 1, PerPage: 1})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if server.Count() != 1 {
		t.Fatalf("List prefetched: requests=%d, want 1", server.Count())
	}
	pager := page.Pager()
	first, err := pager.Next(ctx)
	if err != nil || first["id"] != jsonNumber("42") {
		t.Fatalf("first pager record=%#v, %v", first, err)
	}
	if server.Count() != 1 {
		t.Fatalf("pager prefetched: requests=%d, want 1", server.Count())
	}
	second, err := pager.Next(ctx)
	if err != nil || second["id"] != jsonNumber("43") {
		t.Fatalf("second pager record=%#v, %v", second, err)
	}
	done, err := pager.Next(ctx)
	if err != nil || done != nil {
		t.Fatalf("pager end=%#v, %v; want nil, nil", done, err)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].RequestURI != firstPath || requests[1].RequestURI != nextPath {
		t.Fatalf("request URIs=%q, %q", requests[0].RequestURI, requests[1].RequestURI)
	}
}

func TestIdeasLocalValidationAndWriteSafety(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		client := mustNewClient(t, contentNoRequestServer(t).URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "id is required"
			if invalid == "." || invalid == ".." {
				message = "id is invalid"
			}
			_, err := client.Ideas.Find(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.Ideas.Update(ctx, invalid, gist.IdeaParams{Title: "Changed"})
			requireArgError(t, err, message)
			_, err = client.Ideas.StatusPreview(ctx, invalid, gist.IdeaStatusParams{Status: "planned"})
			requireArgError(t, err, message)
			_, err = client.Ideas.ChangeStatus(ctx, invalid, gist.IdeaStatusParams{Status: "planned", Review: "review"})
			requireArgError(t, err, message)
		}
	})

	t.Run("find encodes path id", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"idea":{"id":"a.b/c"}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.Ideas.Find(context.Background(), "a.b/c"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		if got := contentSingleRequest(t, server).RequestURI; got != "/ideas/a%2Eb%2Fc" {
			t.Fatalf("RequestURI=%q", got)
		}
	})

	t.Run("lost writes make one attempt with retries", func(t *testing.T) {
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
			{
				name: "create",
				call: func() (map[string]any, error) {
					return client.Ideas.Create(ctx, gist.IdeaParams{Title: "Lost"})
				},
			},
			{
				name: "update",
				call: func() (map[string]any, error) {
					return client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Lost"})
				},
			},
			{
				name: "status_preview",
				call: func() (map[string]any, error) {
					return client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
				},
			},
			{
				name: "change_status",
				call: func() (map[string]any, error) {
					return client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{
						Status: "planned",
						Review: "lost-review",
					})
				},
			},
		}
		for index, tc := range calls {
			_, err := tc.call()
			var connErr *gist.ConnectionError
			if !errors.As(err, &connErr) {
				t.Fatalf("%s got %T: %v, want ConnectionError", tc.name, err, err)
			}
			if accepts() != index+1 {
				t.Fatalf("%s connections=%d, want %d", tc.name, accepts(), index+1)
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})
}

func TestIdeasScopesValidationAndHiddenWorkspace(t *testing.T) {
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	readOnly := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	notFoundIdea := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Idea"}]}`
	notFoundPost := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Post"}]}`
	responses := []struct {
		status int
		body   string
	}{
		{http.StatusUnauthorized, `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`},
		{http.StatusNotFound, notFoundIdea},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusForbidden, forbidden},
		{http.StatusForbidden, forbidden},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusForbidden, forbidden},
		{http.StatusForbidden, readOnly},
		{http.StatusNotFound, notFoundIdea},
		{http.StatusNotFound, notFoundPost},
		{http.StatusNotFound, notFoundPost},
	}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index >= len(responses) {
			t.Errorf("unexpected extra request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		writeJSONBody(w, responses[index].status, responses[index].body)
	})
	client, err := gist.NewClient("api-key", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	_, err = client.Ideas.List(ctx, gist.IdeaListParams{Q: "private"})
	var authErr *gist.AuthenticationError
	if !errors.As(err, &authErr) || authErr.Status != http.StatusUnauthorized || authErr.Code != "authentication_failed" || authErr.Message != "Access token is missing in the request" {
		t.Fatalf("List private err=%#v, want AuthenticationError 401", err)
	}

	_, err = client.Ideas.List(ctx, gist.IdeaListParams{Q: "hidden"})
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Idea" {
		t.Fatalf("List hidden err=%#v, want NotFoundError Couldn't find Idea", err)
	}

	_, err = client.Ideas.Create(ctx, gist.IdeaParams{Extra: gist.Extra{"title": ""}})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("Create empty err=%#v, want UnprocessableEntityError invalid_record", err)
	}

	_, err = client.Ideas.Create(ctx, gist.IdeaParams{Title: "Denied"})
	var permission *gist.PermissionError
	if !errors.As(err, &permission) || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("Create denied err=%#v, want PermissionError Feedback access denied", err)
	}

	_, err = client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Denied"})
	permission = nil
	if !errors.As(err, &permission) || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("Update denied err=%#v, want PermissionError Feedback access denied", err)
	}

	_, err = client.Ideas.List(ctx, gist.IdeaListParams{Status: "unknown"})
	unprocessable = nil
	if !errors.As(err, &unprocessable) || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("List unknown status err=%#v, want UnprocessableEntityError invalid_record", err)
	}

	_, err = client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
	permission = nil
	if !errors.As(err, &permission) || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("StatusPreview denied err=%#v, want PermissionError Feedback access denied", err)
	}

	_, err = client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
	permission = nil
	if !errors.As(err, &permission) || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("ChangeStatus read-only err=%#v, want PermissionError read only", err)
	}

	_, err = client.Ideas.Find(ctx, 99)
	notFound = nil
	if !errors.As(err, &notFound) || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Idea" {
		t.Fatalf("Find 99 err=%#v, want NotFoundError Couldn't find Idea", err)
	}

	_, err = client.Ideas.StatusPreview(ctx, 43, gist.IdeaStatusParams{Status: "planned"})
	notFound = nil
	if !errors.As(err, &notFound) || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Post" {
		t.Fatalf("StatusPreview hidden err=%#v, want NotFoundError Couldn't find Post", err)
	}

	_, err = client.Ideas.ChangeStatus(ctx, 43, gist.IdeaStatusParams{Status: "planned", Review: "review"})
	notFound = nil
	if !errors.As(err, &notFound) || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Post" {
		t.Fatalf("ChangeStatus hidden err=%#v, want NotFoundError Couldn't find Post", err)
	}

	requests := server.Requests()
	want := []struct {
		method string
		uri    string
		body   string
	}{
		{http.MethodGet, "/ideas?q=private", ""},
		{http.MethodGet, "/ideas?q=hidden", ""},
		{http.MethodPost, "/ideas", `{"title":""}`},
		{http.MethodPost, "/ideas", `{"title":"Denied"}`},
		{http.MethodPatch, "/ideas/42", `{"title":"Denied"}`},
		{http.MethodGet, "/ideas?status=unknown", ""},
		{http.MethodPost, "/ideas/42/status_preview", `{"status":"planned"}`},
		{http.MethodPost, "/ideas/42/change_status", `{"status":"planned"}`},
		{http.MethodGet, "/ideas/99", ""},
		{http.MethodPost, "/ideas/43/status_preview", `{"status":"planned"}`},
		{http.MethodPost, "/ideas/43/change_status", `{"status":"planned","review":"review"}`},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests=%d, want %d", len(requests), len(want))
	}
	for i, expected := range want {
		request := requests[i]
		if request.Method != expected.method || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want %s %s", i, request, expected.method, expected.uri)
		}
		if request.Header.Get("Authorization") != "Bearer api-key" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if expected.body != "" {
			contentAssertJSONBody(t, request, expected.body)
		}
	}
}

func TestIdeasExplicitApprovalGate(t *testing.T) {
	plannedPreview := strings.Replace(ideasPreviewJSON, `"next_idea":"in_progress"`, `"next_idea":"planned"`, 1)
	plannedIdea := strings.Replace(ideasIdea42JSON, `"status":"open"`, `"status":"planned"`, 1)
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	conflict := `{"errors":[{"code":"not_valid","field":"post","value":null,"message":"Feedback changed or already exists"}]}`
	responses := []struct {
		status int
		body   string
	}{
		{http.StatusOK, `{"preview":` + plannedPreview + `}`},
		{http.StatusConflict, conflict},
		{http.StatusUnprocessableEntity, invalid},
		{http.StatusOK, `{"idea":` + plannedIdea + `}`},
		{http.StatusUnprocessableEntity, invalid},
	}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index >= len(responses) {
			t.Errorf("unexpected extra request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		writeJSONBody(w, responses[index].status, responses[index].body)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	reviewed, err := client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
	if err != nil {
		t.Fatalf("StatusPreview: %v", err)
	}
	if reviewed["review"] != "review-token-42" || reviewed["next_idea"] != "planned" {
		t.Fatalf("preview=%#v", reviewed)
	}

	_, err = client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned", UpdateBoth: contentBool(true)})
	apiErr, ok := err.(*gist.APIError)
	if !ok || apiErr.Status != http.StatusConflict || apiErr.Code != "not_valid" || apiErr.Message != "Feedback changed or already exists" {
		t.Fatalf("preview update_both err=%#v, want plain APIError 409 not_valid", err)
	}

	_, err = client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("change without review err=%#v, want UnprocessableEntityError invalid_record", err)
	}

	review, _ := reviewed["review"].(string)
	changed, err := client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{Status: "planned", Review: review})
	if err != nil {
		t.Fatalf("ChangeStatus approved: %v", err)
	}
	if changed["status"] != "planned" {
		t.Fatalf("changed status=%#v, want planned", changed["status"])
	}

	_, err = client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Changed", Extra: gist.Extra{"status": "shipped"}})
	unprocessable = nil
	if !errors.As(err, &unprocessable) || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("Update with status err=%#v, want UnprocessableEntityError invalid_record", err)
	}

	requests := server.Requests()
	want := []struct {
		method string
		uri    string
		body   string
	}{
		{http.MethodPost, "/ideas/42/status_preview", `{"status":"planned"}`},
		{http.MethodPost, "/ideas/42/status_preview", `{"status":"planned","update_both":true}`},
		{http.MethodPost, "/ideas/42/change_status", `{"status":"planned"}`},
		{http.MethodPost, "/ideas/42/change_status", `{"status":"planned","review":"review-token-42"}`},
		{http.MethodPatch, "/ideas/42", `{"title":"Changed","status":"shipped"}`},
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
		contentAssertJSONBody(t, request, expected.body)
	}
}

func TestIdeasRetriesAndWriteSafety(t *testing.T) {
	responses := []struct {
		status int
		body   string
	}{
		{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
		{http.StatusOK, `{"ideas":[],"total_count":0,"pages":{}}`},
		{http.StatusTooManyRequests, `{"message":"Too many requests"}`},
		{http.StatusOK, `{"idea":` + ideasIdea42JSON + `}`},
		{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
		{http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`},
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

	page, err := client.Ideas.List(ctx, gist.IdeaListParams{Q: "retry"})
	if err != nil {
		t.Fatalf("List retry: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[]`)

	created, err := client.Ideas.Create(ctx, gist.IdeaParams{Title: "Retry"})
	if err != nil {
		t.Fatalf("Create retry: %v", err)
	}
	assertMapJSON(t, created, ideasIdea42JSON)

	_, err = client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Lost"})
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
		t.Fatalf("Update 503 err=%#v, want ServerError 503 Unavailable", err)
	}

	_, err = client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
	serverErr = nil
	if !errors.As(err, &serverErr) || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
		t.Fatalf("StatusPreview 503 err=%#v, want ServerError 503 Unavailable", err)
	}

	requests := server.Requests()
	want := []struct {
		method string
		uri    string
		body   string
	}{
		{http.MethodGet, "/ideas?q=retry", ""},
		{http.MethodGet, "/ideas?q=retry", ""},
		{http.MethodPost, "/ideas", `{"title":"Retry"}`},
		{http.MethodPost, "/ideas", `{"title":"Retry"}`},
		{http.MethodPatch, "/ideas/42", `{"title":"Lost"}`},
		{http.MethodPost, "/ideas/42/status_preview", `{"status":"planned"}`},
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
		if expected.body != "" {
			contentAssertJSONBody(t, request, expected.body)
		}
	}
	if len(pause.durations()) != 2 {
		t.Fatalf("pauses=%v, want 2 retry pauses", pause.durations())
	}
}

func TestIdeasResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.Ideas == nil {
		t.Fatal("client.Ideas is nil")
	}
	if client.Ideas != client.Ideas {
		t.Fatal("client.Ideas must be the same instance")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.Ideas == other.Ideas {
		t.Fatal("clients must not share an Ideas instance")
	}
	for _, formatted := range []string{
		client.String(),
		client.GoString(),
		client.Ideas.String(),
		client.Ideas.GoString(),
	} {
		if strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential: %q", formatted)
		}
	}
}
