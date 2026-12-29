package gist_test

import (
	"context"
	"errors"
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
		}
	})

	t.Run("percent-encodes path segments once", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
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
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		for i, method := range []string{http.MethodGet, http.MethodPatch} {
			if requests[i].Method != method || requests[i].RequestURI != "/insights/a%2Eb%2Fc%20%2B%40" {
				t.Fatalf("request %d=%#v, want %s encoded path", i, requests[i], method)
			}
			if requests[i].Header.Get("Authorization") != "Bearer tok" {
				t.Fatalf("request %d Authorization=%q", i, requests[i].Header.Get("Authorization"))
			}
		}
		if requests[0].Header.Get("Content-Type") != "" || len(requests[0].Body) != 0 {
			t.Fatalf("GET sent content type or body: %#v", requests[0])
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
