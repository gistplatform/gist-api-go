package gist_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const insightsExternal42JSON = `{"id":42,"origin":"external","quote":"Export all results","kind":"asked","said_at":"2026-12-01T09:00:00.000Z","source_name":"Requests","source_url":"https://example.org/cases/12","external_id":"case-12","conversation_id":null,"message_id":null,"quote_start":null,"quote_length":null,"idea_id":7,"contact_id":9,"found_by_ai":false}`

const insightsNative43JSON = `{"id":43,"origin":"gist","quote":"Export","kind":"asked","said_at":"2026-12-02T10:00:00.000Z","source_name":null,"source_url":null,"external_id":null,"conversation_id":42,"message_id":7,"quote_start":0,"quote_length":6,"idea_id":7,"contact_id":9,"found_by_ai":false}`

const insightsSecond44JSON = `{"id":44,"origin":"external","quote":"Export selected rows","kind":"asked","said_at":"2026-12-01T09:00:00.000Z","source_name":"Requests","source_url":"https://example.org/cases/12","external_id":"case-12","conversation_id":null,"message_id":null,"quote_start":null,"quote_length":null,"idea_id":7,"contact_id":9,"found_by_ai":false}`

const insightsCleared42JSON = `{"id":42,"origin":"external","quote":"Export all results","kind":"asked","said_at":"2026-12-01T09:00:00.000Z","source_name":"Requests","source_url":null,"external_id":"case-12","conversation_id":null,"message_id":null,"quote_start":null,"quote_length":null,"idea_id":null,"contact_id":9,"found_by_ai":false}`

func newInsightsClient(t *testing.T, token, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{gist.WithBaseURL(baseURL), gist.WithPause(func(time.Duration) {})}
	options = append(options, opts...)
	client, err := gist.NewClient(token, options...)
	if err != nil {
		t.Fatalf("NewClient(%q): %v", token, err)
	}
	return client
}

func insightBodyMap(t *testing.T, request recordedRequest) map[string]any {
	t.Helper()
	decoded, ok := decodeBodyJSON(t, request.Body).(map[string]any)
	if !ok {
		t.Fatalf("body=%s, want JSON object", request.Body)
	}
	return decoded
}

func assertInsightsPageHasNoTotalCountReader(t *testing.T, page *gist.Page) {
	t.Helper()
	pageType := reflect.TypeOf(page).Elem()
	if _, exists := pageType.FieldByName("TotalCount"); exists {
		t.Fatal("Page unexpectedly has a TotalCount field")
	}
	if _, exists := pageType.MethodByName("TotalCount"); exists {
		t.Fatal("Page unexpectedly has a TotalCount method")
	}
	if _, exists := reflect.TypeOf(page).MethodByName("TotalCount"); exists {
		t.Fatal("*Page unexpectedly has a TotalCount method")
	}
	if _, exists := page.Pages["total_count"]; exists {
		t.Fatalf("total_count leaked into page metadata: %#v", page.Pages)
	}
}

func TestRES389(t *testing.T) {
	path := "/insights?idea_id=7&kind=asked&origin=external&page=2&per_page=20&q=Export+report&source_name=Support+call"
	var server *captureServer
	server = newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		page := `{"first":"` + server.URL() + path + `","last":"` + server.URL() + path + `"}`
		writeJSONBody(w, http.StatusOK, `{"insights":[`+insightsExternal42JSON+`],"total_count":1,"pages":`+page+`}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Insights.List(context.Background(), gist.InsightListParams{
		Q:          "Export report",
		Origin:     "external",
		SourceName: "Support call",
		Kind:       "asked",
		IdeaID:     7,
		Page:       2,
		PerPage:    20,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+insightsExternal42JSON+`]`)
	assertEqual(t, page.Pages, map[string]any{
		"first": server.URL() + path,
		"last":  server.URL() + path,
	})
	if page.HasNextPage() {
		t.Fatal("page must not have a next page")
	}
	assertInsightsPageHasNoTotalCountReader(t, page)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != path {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES390(t *testing.T) {
	firstPath := "/insights?from=2026-01-01&page=1&per_page=1&to=2026-02-01"
	nextPath := "/insights?from=2026-01-01&page=2&per_page=1&to=2026-02-01"
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			next := server.URL() + nextPath
			writeJSONBody(w, http.StatusOK, `{"insights":[`+insightsExternal42JSON+`],"total_count":2,"pages":{"first":"`+server.URL()+firstPath+`","next":"`+next+`","last":"`+next+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"insights":[`+insightsSecond44JSON+`],"total_count":2,"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	first, err := client.Insights.List(ctx, gist.InsightListParams{
		From:    "2026-01-01",
		To:      "2026-02-01",
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+insightsExternal42JSON+`]`)
	assertEqual(t, first.Pages, map[string]any{
		"first": server.URL() + firstPath,
		"next":  server.URL() + nextPath,
		"last":  server.URL() + nextPath,
	})
	if !first.HasNextPage() {
		t.Fatal("first page must have a next page")
	}
	assertInsightsPageHasNoTotalCountReader(t, first)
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
	assertRecordsJSON(t, last.Records(), `[`+insightsSecond44JSON+`]`)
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
	for i, wantPath := range []string{firstPath, nextPath} {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != wantPath {
			t.Fatalf("request %d=%#v, want GET %s", i, request, wantPath)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
	}
}

func TestRES391(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	found, err := client.Insights.Find(context.Background(), 42)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, found, insightsExternal42JSON)
	for _, nullable := range []string{"conversation_id", "message_id", "quote_start", "quote_length"} {
		if value, exists := found[nullable]; !exists || value != nil {
			t.Fatalf("%s=%#v exists=%t, want explicit nil", nullable, value, exists)
		}
	}
	if found["idea_id"] != jsonNumber("7") || found["contact_id"] != jsonNumber("9") {
		t.Fatalf("links=%#v, %#v", found["idea_id"], found["contact_id"])
	}
	if found["found_by_ai"] != false || found["source_url"] != "https://example.org/cases/12" {
		t.Fatalf("found=%#v", found)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/insights/42" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES392(t *testing.T) {
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/insights/42":
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
		case "/insights/43":
			writeJSONBody(w, http.StatusForbidden, forbidden)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	readonly := newInsightsClient(t, "sk-gist-read-only", server.URL())
	oauth := newInsightsClient(t, "oauth-no-insights", server.URL())
	ctx := context.Background()

	found, err := readonly.Insights.Find(ctx, 42)
	if err != nil {
		t.Fatalf("read-only Find: %v", err)
	}
	assertMapJSON(t, found, insightsExternal42JSON)

	_, err = oauth.Insights.Find(ctx, 43)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("oauth Find err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}

	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	want := []struct {
		uri  string
		auth string
	}{
		{"/insights/42", "Bearer sk-gist-read-only"},
		{"/insights/43", "Bearer oauth-no-insights"},
	}
	for i, expected := range want {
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

func TestRES393(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.InsightParams{
		Origin:     "external",
		Kind:       "asked",
		Quote:      "Export all results",
		SaidAt:     "2026-12-01T09:00:00Z",
		SourceName: contentString("Requests"),
		SourceURL:  contentString("https://example.org/cases/12"),
		ExternalID: contentString("case-12"),
		IdeaID:     7,
		ContactID:  9,
		RequestID:  "case-12",
	}
	original := gist.InsightParams{
		Origin:     "external",
		Kind:       "asked",
		Quote:      "Export all results",
		SaidAt:     "2026-12-01T09:00:00Z",
		SourceName: contentString("Requests"),
		SourceURL:  contentString("https://example.org/cases/12"),
		ExternalID: contentString("case-12"),
		IdeaID:     7,
		ContactID:  9,
		RequestID:  "case-12",
	}
	result, err := client.Insights.Create(context.Background(), attrs)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, result, insightsExternal42JSON)
	if _, exists := result["request_id"]; exists {
		t.Fatalf("result unexpectedly contains request_id: %#v", result)
	}
	assertEqual(t, attrs, original)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/insights" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"origin":"external","kind":"asked","quote":"Export all results","said_at":"2026-12-01T09:00:00Z","source_name":"Requests","source_url":"https://example.org/cases/12","external_id":"case-12","idea_id":7,"contact_id":9,"request_id":"case-12"}`)
}

func TestRES394(t *testing.T) {
	conflict := `{"errors":[{"code":"not_unique","field":"request_id","value":null,"message":"Request already used"}]}`
	disabled := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Insight"}]}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsNative43JSON+`}`)
		case 1:
			writeJSONBody(w, http.StatusConflict, conflict)
		case 2:
			writeJSONBody(w, http.StatusNotFound, disabled)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	pause := &pauseRecorder{}
	retrying := newInsightsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	gistAttrs := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     contentInt(0),
		QuoteLength:    contentInt(6),
		Kind:           "asked",
		IdeaID:         7,
		RequestID:      "gist-1",
	}
	gistOriginal := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     contentInt(0),
		QuoteLength:    contentInt(6),
		Kind:           "asked",
		IdeaID:         7,
		RequestID:      "gist-1",
	}
	result, err := client.Insights.Create(ctx, gistAttrs)
	if err != nil {
		t.Fatalf("Create gist: %v", err)
	}
	assertMapJSON(t, result, insightsNative43JSON)
	if result["quote"] != "Export" || result["quote_start"] != jsonNumber("0") || result["quote_length"] != jsonNumber("6") {
		t.Fatalf("gist result=%#v", result)
	}
	if _, exists := result["request_id"]; exists {
		t.Fatalf("result unexpectedly contains request_id: %#v", result)
	}
	assertEqual(t, gistAttrs, gistOriginal)

	conflictAttrs := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     contentInt(0),
		QuoteLength:    contentInt(6),
		Kind:           "struggled",
		IdeaID:         7,
		RequestID:      "gist-1",
	}
	conflictOriginal := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     contentInt(0),
		QuoteLength:    contentInt(6),
		Kind:           "struggled",
		IdeaID:         7,
		RequestID:      "gist-1",
	}
	_, err = retrying.Insights.Create(ctx, conflictAttrs)
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("conflict got %T: %v, want plain *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "not_unique" || apiErr.Message != "Request already used" {
		t.Fatalf("conflict status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	assertEqual(t, apiErr.Errors, []map[string]any{{
		"code":    "not_unique",
		"field":   "request_id",
		"value":   nil,
		"message": "Request already used",
	}})
	assertEqual(t, conflictAttrs, conflictOriginal)

	disabledAttrs := gist.InsightParams{
		Origin:    "external",
		Kind:      "asked",
		Quote:     "Export",
		SaidAt:    "2026-12-01T09:00:00Z",
		RequestID: "disabled-1",
	}
	disabledOriginal := gist.InsightParams{
		Origin:    "external",
		Kind:      "asked",
		Quote:     "Export",
		SaidAt:    "2026-12-01T09:00:00Z",
		RequestID: "disabled-1",
	}
	_, err = client.Insights.Create(ctx, disabledAttrs)
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Insight" {
		t.Fatalf("disabled err=%#v, want NotFoundError 404 not_found Couldn't find Insight", err)
	}
	assertEqual(t, disabledAttrs, disabledOriginal)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}

	requests := server.Requests()
	wantBodies := []string{
		`{"origin":"gist","conversation_id":42,"message_id":7,"quote":"Export","quote_start":0,"quote_length":6,"kind":"asked","idea_id":7,"request_id":"gist-1"}`,
		`{"origin":"gist","conversation_id":42,"message_id":7,"quote":"Export","quote_start":0,"quote_length":6,"kind":"struggled","idea_id":7,"request_id":"gist-1"}`,
		`{"origin":"external","kind":"asked","quote":"Export","said_at":"2026-12-01T09:00:00Z","request_id":"disabled-1"}`,
	}
	if len(requests) != len(wantBodies) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantBodies))
	}
	for i, wantBody := range wantBodies {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != "/insights" {
			t.Fatalf("request %d=%#v, want POST /insights", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, wantBody)
	}
	if !strings.Contains(string(requests[0].Body), `"quote_start":0`) {
		t.Fatalf("gist body=%s, want explicit zero quote_start", requests[0].Body)
	}
	decodedFirst := insightBodyMap(t, requests[0])
	value, exists := decodedFirst["quote_start"]
	if !exists || value != jsonNumber("0") {
		t.Fatalf("quote_start=%#v exists=%t, want explicit 0", value, exists)
	}
}

func TestRES395(t *testing.T) {
	updated := `{"id":42,"origin":"external","quote":"Export all rows","kind":"struggled","said_at":"2026-12-02T10:00:00.000Z","source_name":"Support call","source_url":"https://example.org/cases/13","external_id":"case-13","conversation_id":null,"message_id":null,"quote_start":null,"quote_length":null,"idea_id":8,"contact_id":9,"found_by_ai":false}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"insight":`+updated+`}`)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.InsightParams{
		Kind:       "struggled",
		Quote:      "Export all rows",
		SaidAt:     "2026-12-02T10:00:00Z",
		SourceName: contentString("Support call"),
		SourceURL:  contentString("https://example.org/cases/13"),
		ExternalID: contentString("case-13"),
		ContactID:  9,
		IdeaID:     8,
	}
	original := gist.InsightParams{
		Kind:       "struggled",
		Quote:      "Export all rows",
		SaidAt:     "2026-12-02T10:00:00Z",
		SourceName: contentString("Support call"),
		SourceURL:  contentString("https://example.org/cases/13"),
		ExternalID: contentString("case-13"),
		ContactID:  9,
		IdeaID:     8,
	}
	result, err := client.Insights.Update(context.Background(), 42, attrs)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, result, updated)
	if result["kind"] != "struggled" || result["quote"] != "Export all rows" || result["idea_id"] != jsonNumber("8") {
		t.Fatalf("updated=%#v", result)
	}
	assertEqual(t, attrs, original)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/insights/42" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"kind":"struggled","quote":"Export all rows","said_at":"2026-12-02T10:00:00Z","source_name":"Support call","source_url":"https://example.org/cases/13","external_id":"case-13","contact_id":9,"idea_id":8}`)
}

func TestRES396(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"insight":`+insightsCleared42JSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.InsightParams{Extra: gist.Extra{"idea_id": nil, "source_url": nil}}
	result, err := client.Insights.Update(context.Background(), 42, attrs)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, result, insightsCleared42JSON)
	for _, cleared := range []string{"idea_id", "source_url"} {
		if value, exists := result[cleared]; !exists || value != nil {
			t.Fatalf("%s=%#v exists=%t, want explicit nil", cleared, value, exists)
		}
	}
	assertEqual(t, attrs, gist.InsightParams{Extra: gist.Extra{"idea_id": nil, "source_url": nil}})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/insights/42" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"idea_id":null,"source_url":null}`)
	if string(request.Body) != `{"idea_id":null,"source_url":null}` {
		t.Fatalf("body=%s, want explicit JSON nulls", request.Body)
	}
	decoded := insightBodyMap(t, request)
	if len(decoded) != 2 {
		t.Fatalf("body=%s, want only idea_id and source_url", request.Body)
	}
	for _, key := range []string{"idea_id", "source_url"} {
		value, exists := decoded[key]
		if !exists || value != nil {
			t.Fatalf("%s=%#v exists=%t, want explicit null", key, value, exists)
		}
	}
}

func TestRES397(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"queued"}}`)
	})
	client := mustNewClient(t, server.URL())
	confirm := true
	attrs := gist.InsightExtractionParams{
		RequestID: "interview-42",
		Confirm:   &confirm,
		Messages: []map[string]any{
			{"from": "teammate", "text": "We export every Friday."},
			{"from": "customer", "text": "Need a calendar for me@example.org"},
			{"from": "assistant", "text": "I can share a sample."},
		},
	}
	original := gist.InsightExtractionParams{
		RequestID: "interview-42",
		Confirm:   contentBool(true),
		Messages: []map[string]any{
			{"from": "teammate", "text": "We export every Friday."},
			{"from": "customer", "text": "Need a calendar for me@example.org"},
			{"from": "assistant", "text": "I can share a sample."},
		},
	}
	result, err := client.Insights.Extract(context.Background(), attrs)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	assertMapJSON(t, result, `{"status":"queued"}`)
	assertEqual(t, attrs, original)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/insights/extractions" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"request_id":"interview-42","confirm":true,"messages":[{"from":"teammate","text":"We export every Friday."},{"from":"customer","text":"Need a calendar for me@example.org"},{"from":"assistant","text":"I can share a sample."}]}`)
	body := insightBodyMap(t, request)
	if len(body) != 3 || body["request_id"] != "interview-42" || body["confirm"] != true {
		t.Fatalf("body=%#v, want exact request_id, confirm true and messages", body)
	}
	messages, ok := body["messages"].([]any)
	if !ok || len(messages) != 3 {
		t.Fatalf("messages=%#v, want 3 ordered messages", body["messages"])
	}
	for index, want := range []struct{ from, text string }{
		{"teammate", "We export every Friday."},
		{"customer", "Need a calendar for me@example.org"},
		{"assistant", "I can share a sample."},
	} {
		message, ok := messages[index].(map[string]any)
		if !ok || message["from"] != want.from || message["text"] != want.text || len(message) != 2 {
			t.Fatalf("message[%d]=%#v, want from=%q text=%q", index, messages[index], want.from, want.text)
		}
	}
}

func TestRES398(t *testing.T) {
	marker := "Need a calendar for me@example.org"
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	readonlyError := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	authentication := `{"errors":[{"code":"authentication_failed","message":"Invalid access token"}]}`
	conflict := `{"errors":[{"code":"not_unique","field":"request_id","value":null,"message":"Request already used"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	completed := `{"status":"completed","candidates":[{"quote":"Need a calendar"}]}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0, 1, 2:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 3:
			writeJSONBody(w, http.StatusForbidden, readonlyError)
		case 4:
			writeJSONBody(w, http.StatusUnauthorized, authentication)
		case 5:
			writeJSONBody(w, http.StatusConflict, conflict)
		case 6:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 7:
			writeJSONBody(w, http.StatusOK, `{"extraction":`+completed+`}`)
		case 8:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newInsightsClient(t, "sk-gist-read-only", server.URL())
	oauth := newInsightsClient(t, "oauth-no-extraction", server.URL())
	pause := &pauseRecorder{}
	retrying := newInsightsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()
	messages := []map[string]any{
		{"from": "teammate", "text": "We export every Friday."},
		{"from": "customer", "text": marker},
	}
	originalMessages := []map[string]any{
		{"from": "teammate", "text": "We export every Friday."},
		{"from": "customer", "text": marker},
	}
	missingConfirm := gist.InsightExtractionParams{RequestID: "interview-43", Messages: messages}
	falseConfirm := gist.InsightExtractionParams{RequestID: "interview-44", Confirm: contentBool(false), Messages: messages}
	noRequestID := gist.InsightExtractionParams{Confirm: contentBool(true), Messages: messages}
	validAttrs := gist.InsightExtractionParams{RequestID: "interview-45", Confirm: contentBool(true), Messages: messages}
	conflictAttrs := gist.InsightExtractionParams{
		RequestID: "interview-45",
		Confirm:   contentBool(true),
		Messages:  []map[string]any{{"from": "customer", "text": "Other transcript"}},
	}
	retryAttrs := gist.InsightExtractionParams{RequestID: "retry-1", Confirm: contentBool(true), Messages: messages}
	failedAttrs := gist.InsightExtractionParams{RequestID: "fail-1", Confirm: contentBool(true), Messages: messages}
	timeoutAttrs := gist.InsightExtractionParams{RequestID: "timeout-1", Confirm: contentBool(true), Messages: messages}
	assertSafe := func(t *testing.T, err error, forbidden ...string) {
		t.Helper()
		if err == nil {
			t.Fatal("expected error")
		}
		for _, text := range []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%#v", err)} {
			for _, secret := range forbidden {
				if strings.Contains(text, secret) {
					t.Fatalf("diagnostic %q leaked %q", text, secret)
				}
			}
		}
	}

	for _, payload := range []gist.InsightExtractionParams{missingConfirm, falseConfirm, noRequestID} {
		_, err := client.Insights.Extract(ctx, payload)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
			t.Fatalf("extract %#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", payload, err)
		}
		assertSafe(t, err, marker, "tok", "sk-gist-read-only")
	}

	_, err := readonly.Insights.Extract(ctx, validAttrs)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("read-only extract err=%#v, want PermissionError 403 action_forbidden This API key is read only", err)
	}
	assertSafe(t, err, marker, "sk-gist-read-only")

	_, err = oauth.Insights.Extract(ctx, validAttrs)
	auth, ok := err.(*gist.AuthenticationError)
	if !ok || auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Invalid access token" {
		t.Fatalf("oauth extract err=%#v, want AuthenticationError 401 authentication_failed Invalid access token", err)
	}
	assertSafe(t, err, marker, "oauth-no-extraction")

	_, err = retrying.Insights.Extract(ctx, conflictAttrs)
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("conflict got %T: %v, want plain *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "not_unique" || apiErr.Message != "Request already used" {
		t.Fatalf("conflict status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	assertEqual(t, apiErr.Errors, []map[string]any{{
		"code":    "not_unique",
		"field":   "request_id",
		"value":   nil,
		"message": "Request already used",
	}})
	assertSafe(t, err, marker, "tok")

	result, err := retrying.Insights.Extract(ctx, retryAttrs)
	if err != nil {
		t.Fatalf("Extract 429 retry: %v", err)
	}
	assertMapJSON(t, result, completed)

	_, err = retrying.Insights.Extract(ctx, failedAttrs)
	serverErr, ok := err.(*gist.ServerError)
	if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
		t.Fatalf("failed extract err=%#v, want ServerError 503 Unavailable", err)
	}
	assertSafe(t, err, marker, "tok")

	assertEqual(t, messages, originalMessages)
	for _, formatted := range []string{
		client.String(), client.GoString(), client.Insights.String(), client.Insights.GoString(),
		readonly.String(), readonly.GoString(), readonly.Insights.String(), readonly.Insights.GoString(),
		oauth.String(), oauth.GoString(), oauth.Insights.String(), oauth.Insights.GoString(),
		retrying.String(), retrying.GoString(), retrying.Insights.String(), retrying.Insights.GoString(),
	} {
		for _, secret := range []string{marker, "tok", "sk-gist-read-only", "oauth-no-extraction"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	messagesJSON := `[{"from":"teammate","text":"We export every Friday."},{"from":"customer","text":"Need a calendar for me@example.org"}]`
	wantRequests := []struct {
		auth string
		body string
	}{
		{"Bearer tok", `{"request_id":"interview-43","messages":` + messagesJSON + `}`},
		{"Bearer tok", `{"request_id":"interview-44","confirm":false,"messages":` + messagesJSON + `}`},
		{"Bearer tok", `{"confirm":true,"messages":` + messagesJSON + `}`},
		{"Bearer sk-gist-read-only", `{"request_id":"interview-45","confirm":true,"messages":` + messagesJSON + `}`},
		{"Bearer oauth-no-extraction", `{"request_id":"interview-45","confirm":true,"messages":` + messagesJSON + `}`},
		{"Bearer tok", `{"request_id":"interview-45","confirm":true,"messages":[{"from":"customer","text":"Other transcript"}]}`},
		{"Bearer tok", `{"request_id":"retry-1","confirm":true,"messages":` + messagesJSON + `}`},
		{"Bearer tok", `{"request_id":"retry-1","confirm":true,"messages":` + messagesJSON + `}`},
		{"Bearer tok", `{"request_id":"fail-1","confirm":true,"messages":` + messagesJSON + `}`},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != "/insights/extractions" {
			t.Fatalf("request %d=%#v, want POST /insights/extractions", i, request)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		contentAssertJSONBody(t, request, expected.body)
		body := insightBodyMap(t, request)
		switch i {
		case 0:
			if _, exists := body["confirm"]; exists {
				t.Fatalf("missing confirmation body=%s unexpectedly contains confirm", request.Body)
			}
		case 1:
			value, exists := body["confirm"]
			if !exists || value != false {
				t.Fatalf("false confirmation body=%s, want explicit confirm false", request.Body)
			}
		case 2:
			if _, exists := body["request_id"]; exists {
				t.Fatalf("missing request_id body=%s unexpectedly contains request_id", request.Body)
			}
		}
		if messagesValue, exists := body["messages"]; exists {
			ordered, ok := messagesValue.([]any)
			if !ok || len(ordered) == 0 {
				t.Fatalf("request %d messages=%#v", i, messagesValue)
			}
			first, ok := ordered[0].(map[string]any)
			if !ok {
				t.Fatalf("request %d first message=%#v", i, ordered[0])
			}
			wantFrom := "teammate"
			if i == 5 {
				wantFrom = "customer"
			}
			if first["from"] != wantFrom {
				t.Fatalf("request %d first message from=%#v, want %q", i, first["from"], wantFrom)
			}
			if len(ordered) > 1 {
				second, ok := ordered[1].(map[string]any)
				if !ok || second["from"] != "customer" || second["text"] != marker {
					t.Fatalf("request %d second message=%#v", i, ordered[1])
				}
			}
		}
	}
	if string(requests[6].Body) != string(requests[7].Body) {
		t.Fatalf("retry bodies differ: %s vs %s", requests[6].Body, requests[7].Body)
	}
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	t.Run("read timeout never replays extract", func(t *testing.T) {
		slow, count := startSlowServer(t, true, `{"extraction":{"status":"queued"}}`)
		timeoutPause := &pauseRecorder{}
		timeoutClient := mustNewClient(t, slow.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(timeoutPause.record))
		_, err := timeoutClient.Insights.Extract(ctx, timeoutAttrs)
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
		if len(timeoutPause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", timeoutPause.durations())
		}
		assertSafe(t, err, marker, "tok")
	})
}

func TestRES399(t *testing.T) {
	opaquePath := "/insights/extractions/interview%2F42%20%2B%40%2Ev1"
	completedPath := "/insights/extractions/interview-42"
	failedPath := "/insights/extractions/failed-42"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.RequestURI {
		case opaquePath:
			writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"running","candidates":[]}}`)
		case completedPath:
			writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"completed","candidates":[{"quote":"Need a calendar","from":"customer"}]}}`)
		case failedPath:
			writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"failed","error":"outcome_unknown"}}`)
		default:
			t.Errorf("unexpected request %s", r.RequestURI)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	running, err := client.Insights.Extraction(ctx, "interview/42 +@.v1")
	if err != nil {
		t.Fatalf("Extraction opaque: %v", err)
	}
	assertMapJSON(t, running, `{"status":"running","candidates":[]}`)
	completed, err := client.Insights.Extraction(ctx, "interview-42")
	if err != nil {
		t.Fatalf("Extraction completed: %v", err)
	}
	assertMapJSON(t, completed, `{"status":"completed","candidates":[{"quote":"Need a calendar","from":"customer"}]}`)
	failed, err := client.Insights.Extraction(ctx, "failed-42")
	if err != nil {
		t.Fatalf("Extraction failed: %v", err)
	}
	assertMapJSON(t, failed, `{"status":"failed","error":"outcome_unknown"}`)

	wantURIs := []string{opaquePath, completedPath, failedPath}
	requests := server.Requests()
	if len(requests) != len(wantURIs) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantURIs))
	}
	for i, wantURI := range wantURIs {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != wantURI {
			t.Fatalf("request %d=%#v, want GET %s", i, request, wantURI)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
	}
}

func TestRES400(t *testing.T) {
	sharedPath := "/insights/extractions/shared-42"
	invalidPath := "/insights/extractions/bad%2Eid"
	oauthPath := "/insights/extractions/oauth-42"
	retryPath := "/insights/extractions/retry-42"
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	missing := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find InsightExtraction"}]}`
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	authentication := `{"errors":[{"code":"authentication_failed","message":"Invalid access token"}]}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"completed","candidates":[{"quote":"Need a calendar"}]}}`)
		case 1:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 2:
			writeJSONBody(w, http.StatusNotFound, missing)
		case 3:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 4:
			writeJSONBody(w, http.StatusUnauthorized, authentication)
		case 5:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 6:
			writeJSONBody(w, http.StatusOK, `{"extraction":{"status":"queued"}}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := newInsightsClient(t, "tok", server.URL())
	readonly := newInsightsClient(t, "sk-gist-read-only", server.URL())
	other := newInsightsClient(t, "other-full-key", server.URL())
	oauth := newInsightsClient(t, "oauth-no-extraction", server.URL())
	pause := &pauseRecorder{}
	retrying := newInsightsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	result, err := client.Insights.Extraction(ctx, "shared-42")
	if err != nil {
		t.Fatalf("Extraction shared: %v", err)
	}
	assertMapJSON(t, result, `{"status":"completed","candidates":[{"quote":"Need a calendar"}]}`)

	_, err = readonly.Insights.Extraction(ctx, "shared-42")
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("read-only extraction err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	if strings.Contains(err.Error(), "sk-gist-read-only") || strings.Contains(fmt.Sprintf("%#v", err), "sk-gist-read-only") {
		t.Fatalf("read-only extraction diagnostic leaked credential: %v", err)
	}

	_, err = other.Insights.Extraction(ctx, "shared-42")
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find InsightExtraction" {
		t.Fatalf("other-key extraction err=%#v, want NotFoundError 404 not_found Couldn't find InsightExtraction", err)
	}
	if strings.Contains(err.Error(), "other-full-key") || strings.Contains(fmt.Sprintf("%#v", err), "other-full-key") {
		t.Fatalf("other-key extraction diagnostic leaked credential: %v", err)
	}

	_, err = client.Insights.Extraction(ctx, "bad.id")
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("invalid id extraction err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}

	_, err = oauth.Insights.Extraction(ctx, "oauth-42")
	auth, ok := err.(*gist.AuthenticationError)
	if !ok || auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Invalid access token" {
		t.Fatalf("oauth extraction err=%#v, want AuthenticationError 401 authentication_failed Invalid access token", err)
	}
	if strings.Contains(err.Error(), "oauth-no-extraction") || strings.Contains(fmt.Sprintf("%#v", err), "oauth-no-extraction") {
		t.Fatalf("oauth extraction diagnostic leaked credential: %v", err)
	}

	queued, err := retrying.Insights.Extraction(ctx, "retry-42")
	if err != nil {
		t.Fatalf("Extraction 503 retry: %v", err)
	}
	assertMapJSON(t, queued, `{"status":"queued"}`)

	formatted := []string{
		client.String(), client.GoString(), client.Insights.String(), client.Insights.GoString(),
		retrying.String(), retrying.GoString(), retrying.Insights.String(), retrying.Insights.GoString(),
		readonly.String(), readonly.GoString(), readonly.Insights.String(), readonly.Insights.GoString(),
		other.String(), other.GoString(), other.Insights.String(), other.Insights.GoString(),
		oauth.String(), oauth.GoString(), oauth.Insights.String(), oauth.Insights.GoString(),
	}
	for _, secret := range []string{"tok", "sk-gist-read-only", "other-full-key", "oauth-no-extraction", "Need a calendar"} {
		for _, text := range formatted {
			if strings.Contains(text, secret) {
				t.Fatalf("formatted value %q leaked %q", text, secret)
			}
		}
	}
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{sharedPath, "Bearer tok"},
		{sharedPath, "Bearer sk-gist-read-only"},
		{sharedPath, "Bearer other-full-key"},
		{invalidPath, "Bearer tok"},
		{oauthPath, "Bearer oauth-no-extraction"},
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

func TestInsightsExplicitZeroNullsAndOmissions(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0, 1:
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsNative43JSON+`}`)
		case 2:
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	omitted := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		Kind:           "asked",
		IdeaID:         7,
		RequestID:      "gist-omit",
	}
	if _, err := client.Insights.Create(ctx, omitted); err != nil {
		t.Fatalf("Create omitted offsets: %v", err)
	}
	explicit := gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     contentInt(0),
		QuoteLength:    contentInt(6),
		Kind:           "asked",
		IdeaID:         7,
		RequestID:      "gist-zero",
	}
	if _, err := client.Insights.Create(ctx, explicit); err != nil {
		t.Fatalf("Create explicit zero offsets: %v", err)
	}
	if _, err := client.Insights.Update(ctx, 42, gist.InsightParams{Kind: "struggled"}); err != nil {
		t.Fatalf("Update omitted links: %v", err)
	}

	requests := server.Requests()
	if len(requests) != 3 {
		t.Fatalf("requests=%d, want 3", len(requests))
	}
	omittedBody := insightBodyMap(t, requests[0])
	for _, key := range []string{"quote_start", "quote_length"} {
		if _, exists := omittedBody[key]; exists {
			t.Fatalf("omitted create body=%s unexpectedly contains %s", requests[0].Body, key)
		}
	}
	explicitBody := insightBodyMap(t, requests[1])
	if explicitBody["quote_start"] != jsonNumber("0") || explicitBody["quote_length"] != jsonNumber("6") {
		t.Fatalf("explicit create body=%s, want quote_start 0 and quote_length 6", requests[1].Body)
	}
	updateBody := insightBodyMap(t, requests[2])
	if len(updateBody) != 1 || updateBody["kind"] != "struggled" {
		t.Fatalf("omitted update body=%s, want only kind", requests[2].Body)
	}
	for _, key := range []string{"idea_id", "source_url", "contact_id", "source_name", "external_id"} {
		if _, exists := updateBody[key]; exists {
			t.Fatalf("omitted update body=%s unexpectedly contains %s", requests[2].Body, key)
		}
	}
	for i, request := range requests {
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request %d Content-Type=%q, want application/json", i, request.Header.Get("Content-Type"))
		}
	}
}

func TestInsightsExtraMergeAndCallerSafety(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()

	createExtra := gist.Extra{"quote": "Old", "source_url": nil}
	createAttrs := gist.InsightParams{
		Origin: "external",
		Kind:   "asked",
		Quote:  "New",
		SaidAt: "2026-12-01T09:00:00Z",
		Extra:  createExtra,
	}
	if _, err := client.Insights.Create(ctx, createAttrs); err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertEqual(t, createExtra, gist.Extra{"quote": "Old", "source_url": nil})

	updateExtra := gist.Extra{"kind": "asked", "idea_id": nil}
	updateAttrs := gist.InsightParams{Kind: "struggled", Extra: updateExtra}
	if _, err := client.Insights.Update(ctx, 42, updateAttrs); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertEqual(t, updateExtra, gist.Extra{"kind": "asked", "idea_id": nil})

	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	contentAssertJSONBody(t, requests[0], `{"origin":"external","kind":"asked","quote":"New","said_at":"2026-12-01T09:00:00Z","source_url":null}`)
	contentAssertJSONBody(t, requests[1], `{"kind":"struggled","idea_id":null}`)
}

func TestInsightsLocalValidationAndWriteSafety(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		client := mustNewClient(t, contentNoRequestServer(t).URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "id is required"
			if invalid == "." || invalid == ".." {
				message = "id is invalid"
			}
			_, err := client.Insights.Find(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.Insights.Update(ctx, invalid, gist.InsightParams{Kind: "asked"})
			requireArgError(t, err, message)
			requestMessage := "request_id is required"
			if invalid == "." || invalid == ".." {
				requestMessage = "request_id is invalid"
			}
			_, err = client.Insights.Extraction(ctx, invalid)
			requireArgError(t, err, requestMessage)
		}
	})

	t.Run("percent-encodes path segments once", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.RequestURI, "/extractions/") {
				writeJSONBody(w, http.StatusOK, `{"extraction":`+insightsExternal42JSON+`}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		found, err := client.Insights.Find(ctx, "a.b/c +@")
		if err != nil {
			t.Fatalf("Find: %v", err)
		}
		assertMapJSON(t, found, insightsExternal42JSON)
		updated, err := client.Insights.Update(ctx, "a.b/c +@", gist.InsightParams{Kind: "asked"})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		assertMapJSON(t, updated, insightsExternal42JSON)
		extraction, err := client.Insights.Extraction(ctx, "a.b/c +@")
		if err != nil {
			t.Fatalf("Extraction: %v", err)
		}
		assertMapJSON(t, extraction, insightsExternal42JSON)
		requests := server.Requests()
		if len(requests) != 3 {
			t.Fatalf("requests=%d, want 3", len(requests))
		}
		for i, expected := range []struct {
			method string
			uri    string
		}{
			{http.MethodGet, "/insights/a%2Eb%2Fc%20%2B%40"},
			{http.MethodPatch, "/insights/a%2Eb%2Fc%20%2B%40"},
			{http.MethodGet, "/insights/extractions/a%2Eb%2Fc%20%2B%40"},
		} {
			if requests[i].Method != expected.method || requests[i].RequestURI != expected.uri {
				t.Fatalf("request %d=%#v, want %s %s", i, requests[i], expected.method, expected.uri)
			}
			if requests[i].Header.Get("Authorization") != "Bearer tok" {
				t.Fatalf("request %d Authorization=%q", i, requests[i].Header.Get("Authorization"))
			}
		}
		for _, index := range []int{0, 2} {
			if requests[index].Header.Get("Content-Type") != "" || len(requests[index].Body) != 0 {
				t.Fatalf("GET sent content type or body: %#v", requests[index])
			}
		}
		contentAssertJSONBody(t, requests[1], `{"kind":"asked"}`)
	})

	t.Run("lost responses never replay create or update", func(t *testing.T) {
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
					return client.Insights.Create(ctx, gist.InsightParams{Origin: "external", Kind: "asked", Quote: "Lost"})
				},
			},
			{
				name: "update",
				call: func() (map[string]any, error) {
					return client.Insights.Update(ctx, 42, gist.InsightParams{Kind: "struggled"})
				},
			},
			{
				name: "extract",
				call: func() (map[string]any, error) {
					return client.Insights.Extract(ctx, gist.InsightExtractionParams{
						RequestID: "interview-lost",
						Confirm:   contentBool(true),
						Messages:  []map[string]any{{"from": "customer", "text": "Lost transcript"}},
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

func TestInsightsScopesValidationAndHTTP200Errors(t *testing.T) {
	authError := `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`
	readOnlyError := `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	notFound := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Insight"}]}`
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	shared := `{"errors":["Something went wrong. Please try again later."]}`

	t.Run("authentication and hidden resources", func(t *testing.T) {
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusUnauthorized, authError)
				return
			}
			writeJSONBody(w, http.StatusNotFound, notFound)
		})
		client := newInsightsClient(t, "api-key", server.URL())
		ctx := context.Background()
		_, err := client.Insights.List(ctx)
		var auth *gist.AuthenticationError
		if !errors.As(err, &auth) || auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Access token is missing in the request" {
			t.Fatalf("List err=%#v, want AuthenticationError 401", err)
		}
		_, err = client.Insights.Find(ctx, 44)
		var missing *gist.NotFoundError
		if !errors.As(err, &missing) || missing.Status != http.StatusNotFound || missing.Code != "not_found" || missing.Message != "Couldn't find Insight" {
			t.Fatalf("Find err=%#v, want NotFoundError Couldn't find Insight", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		for i, uri := range []string{"/insights", "/insights/44"} {
			if requests[i].Method != http.MethodGet || requests[i].RequestURI != uri {
				t.Fatalf("request %d=%#v, want GET %s", i, requests[i], uri)
			}
			if requests[i].Header.Get("Authorization") != "Bearer api-key" {
				t.Fatalf("request %d Authorization=%q", i, requests[i].Header.Get("Authorization"))
			}
			if requests[i].Header.Get("Content-Type") != "" || len(requests[i].Body) != 0 {
				t.Fatalf("request %d sent content type or body: %#v", i, requests[i])
			}
		}
	})

	t.Run("oauth write scope denial", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusForbidden, forbidden)
		})
		oauth := newInsightsClient(t, "oauth-read-insights", server.URL())
		ctx := context.Background()
		_, err := oauth.Insights.Create(ctx, gist.InsightParams{Origin: "external", Kind: "asked", Quote: "Export"})
		permission, ok := err.(*gist.PermissionError)
		if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
			t.Fatalf("create err=%#v, want PermissionError Feedback access denied", err)
		}
		_, err = oauth.Insights.Update(ctx, 42, gist.InsightParams{Kind: "struggled"})
		permission, ok = err.(*gist.PermissionError)
		if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
			t.Fatalf("update err=%#v, want PermissionError Feedback access denied", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		for i, want := range []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodPost, "/insights", `{"origin":"external","kind":"asked","quote":"Export"}`},
			{http.MethodPatch, "/insights/42", `{"kind":"struggled"}`},
		} {
			if requests[i].Method != want.method || requests[i].RequestURI != want.uri {
				t.Fatalf("request %d=%#v, want %s %s", i, requests[i], want.method, want.uri)
			}
			if requests[i].Header.Get("Authorization") != "Bearer oauth-read-insights" {
				t.Fatalf("request %d Authorization=%q", i, requests[i].Header.Get("Authorization"))
			}
			contentAssertJSONBody(t, requests[i], want.body)
		}
	})

	t.Run("read-only key writes", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusForbidden, readOnlyError)
		})
		readonly := newInsightsClient(t, "sk-gist-read-only", server.URL())
		ctx := context.Background()
		createPayload := gist.InsightParams{
			Origin: "external", Kind: "asked", Quote: "Export", SaidAt: "2026-12-01T09:00:00Z",
		}
		_, err := readonly.Insights.Create(ctx, createPayload)
		permission, ok := err.(*gist.PermissionError)
		if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("create err=%#v, want PermissionError read only", err)
		}
		updatePayload := gist.InsightParams{Extra: gist.Extra{"source_url": nil}}
		_, err = readonly.Insights.Update(ctx, 42, updatePayload)
		permission, ok = err.(*gist.PermissionError)
		if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("update err=%#v, want PermissionError read only", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/insights" {
			t.Fatalf("request 0=%#v", requests[0])
		}
		if requests[1].Method != http.MethodPatch || requests[1].RequestURI != "/insights/42" {
			t.Fatalf("request 1=%#v", requests[1])
		}
		for i, request := range requests {
			if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
		}
		contentAssertJSONBody(t, requests[0], `{"origin":"external","kind":"asked","quote":"Export","said_at":"2026-12-01T09:00:00Z"}`)
		contentAssertJSONBody(t, requests[1], `{"source_url":null}`)
	})

	t.Run("validation and HTTP 200 errors", func(t *testing.T) {
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			switch index {
			case 0, 1, 2:
				writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
			default:
				writeJSONBody(w, http.StatusOK, shared)
			}
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		requireUnprocessable := func(t *testing.T, err error, status int, code, message string) {
			t.Helper()
			unprocessable, ok := err.(*gist.UnprocessableEntityError)
			if !ok || unprocessable.Status != status || unprocessable.Message != message {
				t.Fatalf("err=%#v, want UnprocessableEntityError status=%d message=%q", err, status, message)
			}
			if code != "" && unprocessable.Code != code {
				t.Fatalf("code=%#v, want %q", unprocessable.Code, code)
			}
		}

		// Page 0 is omitted by the typed field; use Extra to send the malformed wire value.
		_, err := client.Insights.List(ctx, gist.InsightListParams{Extra: gist.Extra{"page": 0}})
		requireUnprocessable(t, err, http.StatusUnprocessableEntity, "invalid_record", "Invalid Feedback parameters")

		nestedPayload := gist.InsightParams{
			Origin: "external", Kind: "asked", Quote: "Export", SaidAt: "2026-12-01T09:00:00Z",
			Extra: gist.Extra{"metadata": map[string]any{"private": true}},
		}
		nestedOriginal := gist.InsightParams{
			Origin: "external", Kind: "asked", Quote: "Export", SaidAt: "2026-12-01T09:00:00Z",
			Extra: gist.Extra{"metadata": map[string]any{"private": true}},
		}
		_, err = client.Insights.Create(ctx, nestedPayload)
		requireUnprocessable(t, err, http.StatusUnprocessableEntity, "invalid_record", "Invalid Feedback parameters")
		assertEqual(t, nestedPayload, nestedOriginal)

		_, err = client.Insights.Update(ctx, 45, gist.InsightParams{Origin: "gist"})
		requireUnprocessable(t, err, http.StatusUnprocessableEntity, "invalid_record", "Invalid Feedback parameters")

		_, err = client.Insights.List(ctx, gist.InsightListParams{Q: "error200"})
		requireUnprocessable(t, err, http.StatusOK, "", "Something went wrong. Please try again later.")
		_, err = client.Insights.Find(ctx, 46)
		requireUnprocessable(t, err, http.StatusOK, "", "Something went wrong. Please try again later.")

		requests := server.Requests()
		want := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodGet, "/insights?page=0", ""},
			{http.MethodPost, "/insights", `{"origin":"external","kind":"asked","quote":"Export","said_at":"2026-12-01T09:00:00Z","metadata":{"private":true}}`},
			{http.MethodPatch, "/insights/45", `{"origin":"gist"}`},
			{http.MethodGet, "/insights?q=error200", ""},
			{http.MethodGet, "/insights/46", ""},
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
	})
}

func TestInsightsRetriesAndWriteSafety(t *testing.T) {
	rateLimit := `{"message":"Too many requests"}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"insights":[`+insightsExternal42JSON+`],"total_count":1,"pages":{}}`)
		case 2:
			writeJSONBody(w, http.StatusTooManyRequests, rateLimit)
		case 3:
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsExternal42JSON+`}`)
		case 4:
			writeJSONBody(w, http.StatusTooManyRequests, rateLimit)
		case 5:
			writeJSONBody(w, http.StatusOK, `{"insight":`+insightsCleared42JSON+`}`)
		case 6, 7:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	pause := &pauseRecorder{}
	client := newInsightsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	retryCreatePayload := gist.InsightParams{
		Origin: "external", Kind: "asked", Quote: "Export", SaidAt: "2026-12-01T09:00:00Z", RequestID: "retry-1",
	}
	failedCreatePayload := gist.InsightParams{
		Origin: "external", Kind: "asked", Quote: "Lost", SaidAt: "2026-12-01T09:00:00Z", RequestID: "fail-1",
	}
	updatePayload := gist.InsightParams{Extra: gist.Extra{"idea_id": nil, "source_url": nil}}
	timeoutPayload := gist.InsightParams{Kind: "struggled"}

	page, err := client.Insights.List(ctx, gist.InsightListParams{Q: "retry"})
	if err != nil {
		t.Fatalf("List 503 retry: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+insightsExternal42JSON+`]`)
	assertEqual(t, page.Pages, map[string]any{})

	created, err := client.Insights.Create(ctx, retryCreatePayload)
	if err != nil {
		t.Fatalf("Create 429 retry: %v", err)
	}
	assertMapJSON(t, created, insightsExternal42JSON)

	updated, err := client.Insights.Update(ctx, 42, updatePayload)
	if err != nil {
		t.Fatalf("Update 429 retry: %v", err)
	}
	assertMapJSON(t, updated, insightsCleared42JSON)

	_, err = client.Insights.Create(ctx, failedCreatePayload)
	serverErr, ok := err.(*gist.ServerError)
	if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
		t.Fatalf("failed create err=%#v, want ServerError 503 Unavailable", err)
	}
	_, err = client.Insights.Update(ctx, 43, timeoutPayload)
	serverErr, ok = err.(*gist.ServerError)
	if !ok || serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
		t.Fatalf("failed update err=%#v, want ServerError 503 Unavailable", err)
	}

	want := []struct {
		method string
		uri    string
		body   string
	}{
		{http.MethodGet, "/insights?q=retry", ""},
		{http.MethodGet, "/insights?q=retry", ""},
		{http.MethodPost, "/insights", `{"origin":"external","kind":"asked","quote":"Export","said_at":"2026-12-01T09:00:00Z","request_id":"retry-1"}`},
		{http.MethodPost, "/insights", `{"origin":"external","kind":"asked","quote":"Export","said_at":"2026-12-01T09:00:00Z","request_id":"retry-1"}`},
		{http.MethodPatch, "/insights/42", `{"idea_id":null,"source_url":null}`},
		{http.MethodPatch, "/insights/42", `{"idea_id":null,"source_url":null}`},
		{http.MethodPost, "/insights", `{"origin":"external","kind":"asked","quote":"Lost","said_at":"2026-12-01T09:00:00Z","request_id":"fail-1"}`},
		{http.MethodPatch, "/insights/43", `{"kind":"struggled"}`},
	}
	requests := server.Requests()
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
	if len(pause.durations()) != 3 {
		t.Fatalf("pauses=%v, want 3 retry pauses", pause.durations())
	}

	t.Run("read timeout never replays create or update", func(t *testing.T) {
		for _, name := range []string{"create", "update"} {
			t.Run(name, func(t *testing.T) {
				slow, count := startSlowServer(t, true, `{"insight":`+insightsExternal42JSON+`}`)
				pause := &pauseRecorder{}
				client := mustNewClient(t, slow.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
				ctx := context.Background()
				var err error
				if name == "create" {
					_, err = client.Insights.Create(ctx, gist.InsightParams{Origin: "external", Kind: "asked", Quote: "Lost"})
				} else {
					_, err = client.Insights.Update(ctx, 43, gist.InsightParams{Kind: "struggled"})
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
}

func TestInsightsResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.Insights == nil {
		t.Fatal("client.Insights is nil")
	}
	if client.Insights != client.Insights {
		t.Fatal("client.Insights must be the same instance")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.Insights == other.Insights {
		t.Fatal("clients must not share an Insights instance")
	}
	for _, formatted := range []string{
		client.String(),
		client.GoString(),
		client.Insights.String(),
		client.Insights.GoString(),
	} {
		if formatted == "" || formatted == "secret-token" || strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential or is empty: %q", formatted)
		}
	}
}
