package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	testAPIKey       = "test-demo-key-not-real"
	secretMarker     = "RESPONSE-SECRET-DATA-98765"
	collectionsSkip  = "the API returns 500 until convertfox-external-api#97 is fixed"
	expectedTeammate = "teammate@example.com"
)

func envGetter(values map[string]string, calls *[]string) func(string) string {
	return func(name string) string {
		if calls != nil {
			*calls = append(*calls, name)
		}
		return values[name]
	}
}

func fastRunOptions() []runOption {
	return []runOption{
		withSleep(func(time.Duration) {}),
		withPause(func(time.Duration) {}),
	}
}

func runCommand(t *testing.T, baseURL string, env map[string]string, options ...runOption) (int, string, string, []string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var calls []string
	code := run(context.Background(), envGetter(env, &calls), &stdout, &stderr, baseURL, options...)
	return code, stdout.String(), stderr.String(), calls
}

func TestCommandConstantsAndMissingCredentials(t *testing.T) {
	if defaultBaseURL != "https://api.getgist.com" {
		t.Fatalf("default base URL = %q, want hardcoded https://api.getgist.com", defaultBaseURL)
	}
	if demoWorkspaceID != "4uowcpnl" {
		t.Fatalf("demo workspace ID = %q, want 4uowcpnl", demoWorkspaceID)
	}

	for _, tc := range []struct {
		name string
		key  string
	}{
		{"empty", ""},
		{"whitespace", "  \t "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.Method+" "+r.URL.Path)
				writeJSON(w, http.StatusOK, map[string]any{"workspace_id": demoWorkspaceID})
			}))
			defer server.Close()

			code, stdout, stderr, calls := runCommand(t, server.URL,
				map[string]string{"GIST_API_KEY": tc.key, "GIST_API_BASE_URL": "http://127.0.0.1:1"},
				fastRunOptions()...)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, "GIST_API_KEY") || !strings.Contains(stderr, "usage:") {
				t.Fatalf("stderr = %q, want usage mentioning GIST_API_KEY", stderr)
			}
			if len(requests) != 0 {
				t.Fatalf("requests = %v, want none", requests)
			}
			if !reflect.DeepEqual(calls, []string{"GIST_API_KEY"}) {
				t.Fatalf("env lookups = %v, want only GIST_API_KEY", calls)
			}
		})
	}
}

type guardServer struct {
	mu       sync.Mutex
	status   int
	body     string
	requests []recordedRequest
}

func (g *guardServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, recordedRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Body:   append([]byte(nil), body...),
		Status: g.status,
		Auth:   r.Header.Get("Authorization"),
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(g.status)
	if _, err := w.Write([]byte(g.body)); err != nil {
		return
	}
}

func TestRunAbortsOnGuardFailuresWithZeroWrites(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		body         string
		wantErr      string
		wantRequests int
	}{
		{
			name:         "workspace mismatch",
			status:       http.StatusOK,
			body:         `{"workspace_id":"different","secret":"` + secretMarker + `"}`,
			wantErr:      "abort: workspace identity mismatch",
			wantRequests: 1,
		},
		{
			name:         "workspace missing",
			status:       http.StatusOK,
			body:         `{"secret":"` + secretMarker + `"}`,
			wantErr:      "abort: workspace identity mismatch",
			wantRequests: 1,
		},
		{
			name:         "workspace not string",
			status:       http.StatusOK,
			body:         `{"workspace_id":123,"secret":"` + secretMarker + `"}`,
			wantErr:      "abort: workspace identity mismatch",
			wantRequests: 1,
		},
		{
			name:         "unauthorized",
			status:       http.StatusUnauthorized,
			body:         `{"errors":[{"message":"` + secretMarker + `"}]}`,
			wantErr:      "abort: token_info failed",
			wantRequests: 1,
		},
		{
			name:         "two hundreds errors body",
			status:       http.StatusOK,
			body:         `{"errors":["` + secretMarker + `"]}`,
			wantErr:      "abort: token_info failed",
			wantRequests: 1,
		},
		{
			name:         "invalid json",
			status:       http.StatusOK,
			body:         `not json ` + secretMarker,
			wantErr:      "abort: token_info failed",
			wantRequests: 1,
		},
		{
			name:         "server error not retried",
			status:       http.StatusInternalServerError,
			body:         `{"errors":[{"message":"` + secretMarker + `"}]}`,
			wantErr:      "abort: token_info failed",
			wantRequests: 1,
		},
		{
			name:         "bad gateway retried by get",
			status:       http.StatusBadGateway,
			body:         `{"errors":[{"message":"` + secretMarker + `"}]}`,
			wantErr:      "abort: token_info failed",
			wantRequests: 3,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			guard := &guardServer{status: tc.status, body: tc.body}
			server := httptest.NewServer(guard)
			defer server.Close()

			code, stdout, stderr, _ := runCommand(t, server.URL,
				map[string]string{"GIST_API_KEY": testAPIKey}, fastRunOptions()...)
			if code != 1 {
				t.Fatalf("exit code = %d, want 1", code)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty", stdout)
			}
			if strings.TrimSpace(stderr) != tc.wantErr {
				t.Fatalf("stderr = %q, want %q", stderr, tc.wantErr)
			}
			combined := stdout + stderr
			for _, forbidden := range []string{testAPIKey, secretMarker} {
				if strings.Contains(combined, forbidden) {
					t.Fatalf("output leaked forbidden value %q: %q", forbidden, combined)
				}
			}

			guard.mu.Lock()
			requests := append([]recordedRequest(nil), guard.requests...)
			guard.mu.Unlock()
			if len(requests) != tc.wantRequests {
				t.Fatalf("request count = %d, want %d", len(requests), tc.wantRequests)
			}
			for _, request := range requests {
				if request.Method != http.MethodGet || request.Path != "/token/info" {
					t.Fatalf("guard request = %s %s, want only GET /token/info", request.Method, request.Path)
				}
				if request.Auth != "Bearer "+testAPIKey {
					t.Fatalf("guard request authorization header mismatch")
				}
			}
		})
	}
}

type fakeOptions struct {
	empty                  map[string]bool
	noNextPage             bool
	failSegments           bool
	failContactDelete      bool
	contactAfterDeleteWait int
	badTokenSucceeds       bool
}

type recordedRequest struct {
	Method      string
	Path        string
	RawQuery    string
	ContentType string
	Auth        string
	Body        []byte
	Status      int
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

type fakeGist struct {
	mu             sync.Mutex
	opts           fakeOptions
	requests       []recordedRequest
	contactDeleted bool
	contactWait    int
}

func newFakeGist(opts fakeOptions) *fakeGist {
	return &fakeGist{opts: opts}
}

func (f *fakeGist) empty(name string) bool {
	return f.opts.empty != nil && f.opts.empty[name]
}

func (f *fakeGist) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()

	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	f.route(rec, r, body)
	f.requests = append(f.requests, recordedRequest{
		Method:      r.Method,
		Path:        r.URL.Path,
		RawQuery:    r.URL.RawQuery,
		ContentType: r.Header.Get("Content-Type"),
		Auth:        r.Header.Get("Authorization"),
		Body:        append([]byte(nil), body...),
		Status:      rec.status,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	payload, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "encoding error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(payload); err != nil {
		return
	}
}

func items(records ...map[string]any) []any {
	out := make([]any, 0, len(records))
	for _, record := range records {
		out = append(out, record)
	}
	return out
}

func listEnvelope(key string, records ...map[string]any) map[string]any {
	return map[string]any{key: items(records...), "pages": map[string]any{}}
}

func (f *fakeGist) route(w http.ResponseWriter, r *http.Request, body []byte) {
	auth := r.Header.Get("Authorization")
	if auth == "Bearer bad" {
		if f.opts.badTokenSucceeds {
			writeJSON(w, http.StatusOK, listEnvelope("teammates"))
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"errors": []any{map[string]any{"message": secretMarker}},
		})
		return
	}
	if auth != "Bearer "+testAPIKey {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"errors": []any{map[string]any{"message": secretMarker}},
		})
		return
	}

	path := r.URL.Path
	q := r.URL.Query()
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if path == "/" || len(parts) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
		return
	}

	switch parts[0] {
	case "token":
		if r.Method == http.MethodGet && path == "/token/info" {
			writeJSON(w, http.StatusOK, map[string]any{
				"workspace_id": demoWorkspaceID,
				"token_type":   "Bearer",
				"expires_in":   0,
				"secret":       secretMarker,
			})
			return
		}
	case "teammates":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if email := q.Get("email"); email != "" {
				writeJSON(w, http.StatusOK, map[string]any{
					"teammate": map[string]any{"id": 101, "email": email},
				})
				return
			}
			if f.empty("teammates") {
				writeJSON(w, http.StatusOK, listEnvelope("teammates"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("teammates", map[string]any{
				"id": 101, "email": expectedTeammate, "secret": secretMarker,
			}))
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{
				"teammate": map[string]any{"id": 101, "email": expectedTeammate},
			})
			return
		}
	case "teams":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if f.empty("teams") {
				writeJSON(w, http.StatusOK, listEnvelope("teams"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("teams", map[string]any{"id": 201, "name": "Team"}))
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{"team": map[string]any{"id": 201, "name": "Team"}})
			return
		}
	case "segments":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if f.opts.failSegments {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
					"errors": []any{map[string]any{"message": secretMarker}},
				})
				return
			}
			if f.empty("segments") {
				writeJSON(w, http.StatusOK, listEnvelope("segments"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("segments", map[string]any{"id": 301}))
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{"segment": map[string]any{"id": 301}})
			return
		}
	case "forms":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if formID := q.Get("form_id"); formID != "" {
				id, _ := strconv.Atoi(formID)
				writeJSON(w, http.StatusOK, map[string]any{"form": map[string]any{"id": id}})
				return
			}
			if f.empty("forms") {
				writeJSON(w, http.StatusOK, listEnvelope("forms"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("forms", map[string]any{"id": 401}))
			return
		}
	case "campaigns":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if f.empty("campaigns") {
				writeJSON(w, http.StatusOK, listEnvelope("campaigns"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("campaigns", map[string]any{"id": 501}))
			return
		}
		if r.Method == http.MethodPost && len(parts) == 1 {
			b := decodeBody(body)
			if scalarText(b["email"]) == "" || scalarText(b["id"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{"campaign": map[string]any{"id": 501}})
			return
		}
	case "subscription_types":
		if r.Method == http.MethodGet && len(parts) == 1 {
			if f.empty("subscription_types") {
				writeJSON(w, http.StatusOK, listEnvelope("subscription_types"))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("subscription_types", map[string]any{"id": 601}))
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{"subscription_type": map[string]any{"id": 601}})
			return
		}
	case "events":
		if r.Method == http.MethodGet && len(parts) == 1 {
			writeJSON(w, http.StatusOK, listEnvelope("events", map[string]any{"id": 901}))
			return
		}
		if r.Method == http.MethodPost && len(parts) == 1 {
			b := decodeBody(body)
			if scalarText(b["event_name"]) == "" || scalarText(b["email"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"event": map[string]any{"id": 901}})
			return
		}
	case "contacts":
		f.routeContacts(w, r, body, q, parts)
		return
	case "conversations":
		f.routeConversations(w, r, body, q, parts)
		return
	case "company_properties":
		if r.Method == http.MethodGet && len(parts) == 1 {
			writeJSON(w, http.StatusOK, listEnvelope("company_properties", map[string]any{"id": 3001}))
			return
		}
	case "companies":
		f.routeCompanies(w, r, body, q, parts)
		return
	case "pipelines":
		f.routePipelines(w, r, body, parts)
		return
	case "deals":
		f.routeDeals(w, r, body, q, parts)
		return
	case "assets":
		if r.Method == http.MethodPost && len(parts) == 1 {
			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(ct, "multipart/form-data; boundary=") ||
				!bytes.Contains(body, []byte(`name="file"`)) ||
				!bytes.Contains(body, []byte("Content-Type: image/png")) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"asset": map[string]any{"id": 4001, "url": "https://cdn.example.com/uploads/smoke.png"},
			})
			return
		}
	case "collections":
		if r.Method == http.MethodGet && len(parts) == 1 {
			writeJSON(w, http.StatusOK, listEnvelope("collections", map[string]any{"id": "col-1601"}))
			return
		}
		if r.Method == http.MethodPost && len(parts) == 1 {
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{
				"collection": map[string]any{"id": "col-1601", "translations": b["translations"]},
			})
			return
		}
		if len(parts) == 2 {
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, map[string]any{"collection": map[string]any{"id": "col-1601"}})
				return
			}
			if r.Method == http.MethodDelete {
				writeJSON(w, http.StatusOK, map[string]any{"message": "deleted"})
				return
			}
		}
	case "articles":
		f.routeArticles(w, r, body, q, parts)
		return
	case "news_centers":
		f.routeNews(w, r, body, parts)
		return
	case "tags":
		if r.Method == http.MethodPost && len(parts) == 1 {
			b := decodeBody(body)
			name := scalarText(b["name"])
			if name == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"tag": map[string]any{"id": 2001, "name": name}})
			return
		}
		if r.Method == http.MethodDelete && len(parts) == 2 {
			writeJSON(w, http.StatusOK, map[string]any{"tag": map[string]any{"id": 2001}})
			return
		}
	case "ecommerce":
		f.routeEcommerce(w, r, body, parts)
		return
	}

	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found", "path": path})
}

func (f *fakeGist) routeContacts(w http.ResponseWriter, r *http.Request, body []byte, q url.Values, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			if email := q.Get("email"); email != "" {
				writeJSON(w, http.StatusOK, map[string]any{
					"contact": map[string]any{"id": 701, "email": email},
				})
				return
			}
			if q.Get("page") == "2" {
				writeJSON(w, http.StatusOK, listEnvelope("contacts", map[string]any{"id": 702}))
				return
			}
			if f.opts.noNextPage {
				writeJSON(w, http.StatusOK, listEnvelope("contacts", map[string]any{"id": 701}))
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"contacts": items(map[string]any{"id": 701}),
				"pages":    map[string]any{"next": "/contacts?page=2&per_page=2"},
			})
			return
		case http.MethodPost:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{
				"contact": map[string]any{
					"id":     701,
					"email":  b["email"],
					"name":   b["name"],
					"secret": secretMarker,
				},
			})
			return
		}
	}
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			if parts[1] == "701" && f.contactDeleted {
				switch {
				case f.contactWait > 0:
					f.contactWait--
					writeJSON(w, http.StatusOK, map[string]any{"contact": map[string]any{"id": 701}})
				case f.contactWait < 0:
					writeJSON(w, http.StatusOK, map[string]any{"contact": map[string]any{"id": 701}})
				default:
					writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
				}
				return
			}
			id, _ := strconv.Atoi(parts[1])
			writeJSON(w, http.StatusOK, map[string]any{
				"contact": map[string]any{"id": id, "name": "contact"},
			})
			return
		case http.MethodDelete:
			if f.opts.failContactDelete {
				writeJSON(w, http.StatusForbidden, map[string]any{
					"errors": []any{map[string]any{"message": secretMarker}},
				})
				return
			}
			f.contactDeleted = true
			f.contactWait = f.opts.contactAfterDeleteWait
			writeJSON(w, http.StatusOK, map[string]any{"contact": map[string]any{"id": 701}})
			return
		}
	}
	if len(parts) == 3 {
		switch parts[2] {
		case "companies":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, listEnvelope("companies", map[string]any{"id": 1101}))
				return
			}
			if r.Method == http.MethodPost {
				b := decodeBody(body)
				if scalarText(b["id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"company": map[string]any{"id": 1101}})
				return
			}
		case "notes":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, listEnvelope("notes", map[string]any{"id": 2101}))
				return
			}
			if r.Method == http.MethodPost {
				b := decodeBody(body)
				if scalarText(b["content"]) == "" || scalarText(b["author_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2101, "content": b["content"]}})
				return
			}
		}
	}
	if len(parts) == 4 && parts[2] == "companies" && r.Method == http.MethodDelete {
		writeJSON(w, http.StatusOK, map[string]any{"company": map[string]any{"id": 1101}})
		return
	}
	if len(parts) == 4 && parts[2] == "notes" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2101}})
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2101, "content": b["content"]}})
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2101}})
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
		}
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeConversations(w http.ResponseWriter, r *http.Request, body []byte, q url.Values, parts []string) {
	if len(parts) == 1 && r.Method == http.MethodPost {
		b := decodeBody(body)
		from, _ := b["from"].(map[string]any)
		if scalarText(from["email"]) == "" || scalarText(b["body"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"conversation": map[string]any{"id": 801}})
		return
	}
	if len(parts) == 2 && parts[1] == "search" && r.Method == http.MethodPost {
		b := decodeBody(body)
		if _, ok := b["filter_query"]; !ok {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		if q.Get("page") == "2" {
			writeJSON(w, http.StatusOK, listEnvelope("conversations", map[string]any{"id": 802}))
			return
		}
		if f.opts.noNextPage {
			writeJSON(w, http.StatusOK, listEnvelope("conversations", map[string]any{"id": 801}))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"conversations": items(map[string]any{"id": 801}),
			"pages":         map[string]any{"next": "/conversations/search?page=2&per_page=1"},
		})
		return
	}
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"conversation": map[string]any{"id": 801}})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"conversation": map[string]any{"id": 801, "state": b["state"]}})
			return
		}
	}
	if len(parts) == 3 {
		switch parts[2] {
		case "messages":
			if r.Method == http.MethodGet {
				if q.Get("with_notes") != "true" {
					writeJSON(w, http.StatusBadRequest, map[string]any{"message": secretMarker})
					return
				}
				if f.empty("teammates") {
					writeJSON(w, http.StatusOK, listEnvelope("messages", map[string]any{"id": 901}))
					return
				}
				writeJSON(w, http.StatusOK, listEnvelope("messages",
					map[string]any{"id": 901}, map[string]any{"id": 902}, map[string]any{"id": 903}))
				return
			}
			if r.Method == http.MethodPost {
				b := decodeBody(body)
				from, _ := b["from"].(map[string]any)
				if scalarText(b["message_type"]) == "" || scalarText(b["body"]) == "" ||
					scalarText(from["teammate_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"message": map[string]any{"id": 901}})
				return
			}
		case "assign":
			if r.Method == http.MethodPatch {
				b := decodeBody(body)
				if scalarText(b["teammate_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"conversation": map[string]any{"id": 801}})
				return
			}
		case "tags":
			if r.Method == http.MethodPost {
				b := decodeBody(body)
				name := scalarText(b["tags"])
				if name == "" || scalarText(b["message_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"conversation": map[string]any{
						"id":   801,
						"tags": items(map[string]any{"id": 1001, "name": name}),
					},
				})
				return
			}
			if r.Method == http.MethodDelete {
				b := decodeBody(body)
				if scalarText(b["tag_id"]) == "" || scalarText(b["message_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"conversation": map[string]any{"id": 801}})
				return
			}
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeCompanies(w http.ResponseWriter, r *http.Request, body []byte, q url.Values, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			if externalID := q.Get("external_id"); externalID != "" {
				writeJSON(w, http.StatusOK, map[string]any{
					"company": map[string]any{"id": 1101, "external_id": externalID},
				})
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("companies", map[string]any{"id": 1101}))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["external_id"]) == "" || scalarText(b["name"]) == "" || scalarText(b["domain"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"company": map[string]any{
					"id":          1101,
					"external_id": b["external_id"],
					"name":        b["name"],
					"domain":      b["domain"],
				},
			})
			return
		}
	}
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"company": map[string]any{"id": 1101}})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			if scalarText(b["name"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"company": map[string]any{"id": 1101, "name": b["name"]}})
			return
		}
	}
	if len(parts) == 3 {
		switch parts[2] {
		case "contacts":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, listEnvelope("contacts", map[string]any{"id": 701}))
				return
			}
		case "notes":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, listEnvelope("notes", map[string]any{"id": 2201}))
				return
			}
			if r.Method == http.MethodPost {
				b := decodeBody(body)
				if scalarText(b["content"]) == "" || scalarText(b["author_id"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2201, "content": b["content"]}})
				return
			}
		}
	}
	if len(parts) == 4 && parts[2] == "notes" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2201}})
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2201, "content": b["content"]}})
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"note": map[string]any{"id": 2201}})
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
		}
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routePipelines(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, listEnvelope("pipelines", map[string]any{"id": 1401}))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["name"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"pipeline": map[string]any{"id": 1401, "name": b["name"]}})
			return
		}
	}
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"pipeline": map[string]any{"id": 1401}})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"pipeline": map[string]any{"id": 1401, "name": b["name"]}})
			return
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"pipeline": map[string]any{"id": 1401}})
			return
		}
	}
	if len(parts) == 3 && parts[2] == "stages" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, listEnvelope("stages", map[string]any{"id": 1402}))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["name"]) == "" || scalarText(b["probability"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"stage": map[string]any{"id": 1402, "name": b["name"]}})
			return
		}
	}
	if len(parts) == 4 && parts[2] == "stages" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"stage": map[string]any{"id": 1402}})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"stage": map[string]any{"id": 1402, "name": b["name"]}})
			return
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"stage": map[string]any{"id": 1402}})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeDeals(w http.ResponseWriter, r *http.Request, body []byte, q url.Values, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			if externalID := q.Get("external_id"); externalID != "" {
				writeJSON(w, http.StatusOK, map[string]any{
					"deal": map[string]any{"id": 1501, "external_id": externalID},
				})
				return
			}
			if pipelineID := q.Get("pipeline_id"); pipelineID != "" {
				writeJSON(w, http.StatusOK, listEnvelope("deals", map[string]any{"id": 1501}))
				return
			}
			writeJSON(w, http.StatusOK, listEnvelope("deals"))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["external_id"]) == "" || scalarText(b["name"]) == "" || scalarText(b["stage_id"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"deal": map[string]any{"id": 1501, "name": b["name"]}})
			return
		}
	}
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"deal": map[string]any{"id": 1501}})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			writeJSON(w, http.StatusOK, map[string]any{"deal": map[string]any{"id": 1501, "name": b["name"]}})
			return
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"deal": map[string]any{"id": 1501}})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeArticles(w http.ResponseWriter, r *http.Request, body []byte, q url.Values, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, listEnvelope("articles", map[string]any{"id": 1701}))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["parent_id"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"article": map[string]any{"id": 1701}})
			return
		}
	}
	if len(parts) == 2 {
		switch parts[1] {
		case "search":
			if r.Method == http.MethodGet {
				if q.Get("search_text") == "" {
					writeJSON(w, http.StatusBadRequest, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, listEnvelope("articles", map[string]any{"id": 1701}))
				return
			}
		case "settings":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, map[string]any{
					"knowledgebase_setting": map[string]any{"id": 5001, "enabled": true},
				})
				return
			}
		default:
			switch r.Method {
			case http.MethodGet:
				writeJSON(w, http.StatusOK, map[string]any{"article": map[string]any{"id": 1701}})
				return
			case http.MethodPatch:
				writeJSON(w, http.StatusOK, map[string]any{"article": map[string]any{"id": 1701}})
				return
			case http.MethodDelete:
				writeJSON(w, http.StatusOK, map[string]any{"message": "deleted"})
				return
			}
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeNews(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 1 && r.Method == http.MethodGet {
		if f.empty("news_centers") {
			writeJSON(w, http.StatusOK, listEnvelope("news_centers"))
			return
		}
		writeJSON(w, http.StatusOK, listEnvelope("news_centers", map[string]any{"id": 1801}))
		return
	}
	if len(parts) == 2 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"news_center": map[string]any{"id": 1801}})
		return
	}
	if len(parts) == 3 && parts[2] == "news_items" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, listEnvelope("news_items", map[string]any{"id": 1802}))
			return
		case http.MethodPost:
			b := decodeBody(body)
			if scalarText(b["author_id"]) == "" || scalarText(b["status"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"news_item": map[string]any{"id": 1802}})
			return
		}
	}
	if len(parts) == 4 && parts[2] == "news_items" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"news_item": map[string]any{"id": 1802}})
			return
		case http.MethodPatch:
			writeJSON(w, http.StatusOK, map[string]any{"news_item": map[string]any{"id": 1802}})
			return
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"message": "deleted"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeEcommerce(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) < 2 {
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
		return
	}
	if parts[1] == "stores" {
		if len(parts) == 2 {
			switch r.Method {
			case http.MethodGet:
				writeJSON(w, http.StatusOK, listEnvelope("ecommerce_stores"))
				return
			case http.MethodPost:
				b := decodeBody(body)
				if scalarText(b["name"]) == "" || scalarText(b["domain"]) == "" || scalarText(b["currency_code"]) == "" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"ecommerce_store": map[string]any{
						"store_id":      "store-1901",
						"name":          b["name"],
						"domain":        b["domain"],
						"currency_code": b["currency_code"],
					},
				})
				return
			}
		}
		if len(parts) == 3 {
			switch r.Method {
			case http.MethodGet:
				writeJSON(w, http.StatusOK, map[string]any{
					"ecommerce_store": map[string]any{"store_id": "store-1901"},
				})
				return
			case http.MethodPatch:
				b := decodeBody(body)
				writeJSON(w, http.StatusOK, map[string]any{
					"ecommerce_store": map[string]any{"store_id": "store-1901", "name": b["name"]},
				})
				return
			}
		}
		if len(parts) >= 4 {
			switch parts[3] {
			case "customers":
				f.routeEcommerceCustomers(w, r, body, parts)
				return
			case "categories":
				f.routeEcommerceCategories(w, r, body, parts)
				return
			case "products":
				f.routeEcommerceProducts(w, r, body, parts)
				return
			case "orders":
				f.routeEcommerceOrders(w, r, body, parts)
				return
			}
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeEcommerceCustomers(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 4 && r.Method == http.MethodPost {
		b := decodeBody(body)
		if scalarText(b["customer_id"]) == "" || scalarText(b["email_address"]) == "" ||
			scalarText(b["first_name"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_customer": map[string]any{"id": b["customer_id"], "email_address": b["email_address"]},
		})
		return
	}
	if len(parts) == 5 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_customer": map[string]any{"id": parts[4]},
			})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			if scalarText(b["last_name"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_customer": map[string]any{"id": parts[4], "last_name": b["last_name"]},
			})
			return
		}
	}
	if len(parts) == 6 && parts[5] == "cart" {
		if r.Method == http.MethodPost {
			b := decodeBody(body)
			if scalarText(b["order_total"]) == "" || scalarText(b["checkout_url"]) == "" ||
				scalarText(b["currency_code"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_cart": map[string]any{"id": "cart-1901"},
			})
			return
		}
		if r.Method == http.MethodDelete {
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_cart": map[string]any{"id": "cart-1901"},
			})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeEcommerceCategories(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 4 && r.Method == http.MethodPost {
		b := decodeBody(body)
		if scalarText(b["category_id"]) == "" || scalarText(b["name"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_category": map[string]any{"id": b["category_id"], "name": b["name"]},
		})
		return
	}
	if len(parts) == 5 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_category": map[string]any{"id": parts[4]},
			})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			if scalarText(b["name"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_category": map[string]any{"id": parts[4], "name": b["name"]},
			})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeEcommerceProducts(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 4 && r.Method == http.MethodPost {
		b := decodeBody(body)
		if scalarText(b["product_id"]) == "" || scalarText(b["title"]) == "" || scalarText(b["price"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_product": map[string]any{"id": b["product_id"], "title": b["title"]},
		})
		return
	}
	if len(parts) == 5 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_product": map[string]any{"id": parts[4]},
			})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			if scalarText(b["title"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_product": map[string]any{"id": parts[4], "title": b["title"]},
			})
			return
		}
	}
	if len(parts) == 6 && parts[5] == "variants" && r.Method == http.MethodPost {
		b := decodeBody(body)
		if scalarText(b["product_variant_id"]) == "" || scalarText(b["title"]) == "" ||
			scalarText(b["price"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_product_variant": map[string]any{
				"id": b["product_variant_id"], "title": b["title"],
			},
		})
		return
	}
	if len(parts) == 7 && parts[5] == "variants" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_product_variant": map[string]any{"id": parts[6]},
			})
			return
		case http.MethodPatch:
			b := decodeBody(body)
			if scalarText(b["title"]) == "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ecommerce_product_variant": map[string]any{"id": parts[6], "title": b["title"]},
			})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) routeEcommerceOrders(w http.ResponseWriter, r *http.Request, body []byte, parts []string) {
	if len(parts) == 4 && r.Method == http.MethodPost {
		b := decodeBody(body)
		if scalarText(b["order_id"]) == "" || scalarText(b["customer_id"]) == "" ||
			scalarText(b["currency_code"]) == "" || scalarText(b["order_total"]) == "" ||
			scalarText(b["financial_status"]) == "" || scalarText(b["processed_at"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_order": map[string]any{"id": b["order_id"], "financial_status": b["financial_status"]},
		})
		return
	}
	if len(parts) == 5 && r.Method == http.MethodPatch {
		b := decodeBody(body)
		if scalarText(b["financial_status"]) == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": secretMarker})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ecommerce_order": map[string]any{"id": parts[4], "financial_status": b["financial_status"]},
		})
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
}

func (f *fakeGist) snapshot() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]recordedRequest, len(f.requests))
	for i, request := range f.requests {
		copied := request
		copied.Body = append([]byte(nil), request.Body...)
		out[i] = copied
	}
	return out
}

func decodeBody(body []byte) map[string]any {
	if len(body) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var value map[string]any
	if err := dec.Decode(&value); err != nil {
		return nil
	}
	return value
}

func decodeRequestJSON(t *testing.T, request recordedRequest) map[string]any {
	t.Helper()
	value := decodeBody(request.Body)
	if value == nil {
		t.Fatalf("request %s %s body is not a JSON object", request.Method, request.Path)
	}
	return value
}

func scalarText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case json.Number:
		return typed.String()
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case bool:
		return strconv.FormatBool(typed)
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}

func mapField(t *testing.T, value map[string]any, key string) map[string]any {
	t.Helper()
	child, ok := value[key].(map[string]any)
	if !ok {
		t.Fatalf("field %q is not an object (got %T)", key, value[key])
	}
	return child
}

func listField(t *testing.T, value map[string]any, key string) []any {
	t.Helper()
	child, ok := value[key].([]any)
	if !ok {
		t.Fatalf("field %q is not an array (got %T)", key, value[key])
	}
	return child
}

func requestsMatching(requests []recordedRequest, method, path string) []recordedRequest {
	var out []recordedRequest
	for _, request := range requests {
		if request.Method == method && request.Path == path {
			out = append(out, request)
		}
	}
	return out
}

func requireOneRequest(t *testing.T, requests []recordedRequest, method, path string) recordedRequest {
	t.Helper()
	matched := requestsMatching(requests, method, path)
	if len(matched) != 1 {
		t.Fatalf("%s %s count = %d, want 1", method, path, len(matched))
	}
	return matched[0]
}

func requireRequests(t *testing.T, requests []recordedRequest, method, path string, want int) []recordedRequest {
	t.Helper()
	matched := requestsMatching(requests, method, path)
	if len(matched) != want {
		t.Fatalf("%s %s count = %d, want %d", method, path, len(matched), want)
	}
	return matched
}

func queryValue(t *testing.T, request recordedRequest, key string) string {
	t.Helper()
	values, err := url.ParseQuery(request.RawQuery)
	if err != nil {
		t.Fatalf("invalid raw query %q: %v", request.RawQuery, err)
	}
	return values.Get(key)
}

type stepExpectation struct {
	status string
	name   string
	reason string
}

var statusLinePattern = regexp.MustCompile(`^(OK   |SKIP |FAIL )(.+)$`)

func parseOutput(t *testing.T, stdout string) ([]stepExpectation, int, int, int) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	var steps []stepExpectation
	var passed, failed, skipped int
	summarySeen := false
	for _, line := range lines {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "counts: ") {
			if summarySeen {
				t.Fatalf("duplicate summary line in %q", stdout)
			}
			summarySeen = true
			if _, err := fmt.Sscanf(line, "counts: passed=%d failed=%d skipped=%d", &passed, &failed, &skipped); err != nil {
				t.Fatalf("invalid summary line %q: %v", line, err)
			}
			continue
		}
		if summarySeen {
			t.Fatalf("status line after summary: %q", line)
		}
		matches := statusLinePattern.FindStringSubmatch(line)
		if matches == nil {
			t.Fatalf("unexpected output line %q", line)
		}
		prefix := matches[1]
		rest := matches[2]
		status := strings.TrimSpace(prefix)
		if status == "OK" {
			steps = append(steps, stepExpectation{status: "OK", name: rest})
			continue
		}
		parts := strings.SplitN(rest, ": ", 2)
		if len(parts) != 2 || parts[1] == "" {
			t.Fatalf("status line %q lacks a safe reason", line)
		}
		steps = append(steps, stepExpectation{status: status, name: parts[0], reason: parts[1]})
	}
	if !summarySeen {
		t.Fatalf("missing counts summary in %q", stdout)
	}
	return steps, passed, failed, skipped
}

func findStep(steps []stepExpectation, name string) (stepExpectation, bool) {
	for _, step := range steps {
		if step.name == name {
			return step, true
		}
	}
	return stepExpectation{}, false
}

func assertCountsMatch(t *testing.T, steps []stepExpectation, passed, failed, skipped int) {
	t.Helper()
	var ok, fail, skip int
	for _, step := range steps {
		switch step.status {
		case "OK":
			ok++
		case "FAIL":
			fail++
		case "SKIP":
			skip++
		}
	}
	if passed != ok || failed != fail || skipped != skip {
		t.Fatalf("counts passed=%d failed=%d skipped=%d do not match lines ok=%d fail=%d skip=%d",
			passed, failed, skipped, ok, fail, skip)
	}
}

func assertOutputSafe(t *testing.T, stdout, stderr string) {
	t.Helper()
	combined := stdout + stderr
	for _, forbidden := range []string{
		testAPIKey,
		secretMarker,
		expectedTeammate,
		"@example.com",
		"@mailinator.com",
		"t3test-go-",
		"http://",
		"https://",
		"secret",
	} {
		if strings.Contains(combined, forbidden) {
			t.Fatalf("output contains forbidden value %q", forbidden)
		}
	}
}

func expectedHappySteps() []stepExpectation {
	ok := func(name string) stepExpectation {
		return stepExpectation{status: "OK", name: name}
	}
	return []stepExpectation{
		ok("teammates.list"),
		ok("teams.list"),
		ok("teammates.find"),
		ok("teams.find"),
		ok("segments.list"),
		ok("segments.find"),
		ok("forms.list"),
		ok("forms.find"),
		ok("campaigns.list"),
		ok("campaigns.find"),
		ok("subscription_types.list"),
		ok("subscription_types.find"),
		ok("events.list"),
		ok("contacts.create"),
		ok("contacts.find"),
		ok("contacts.find_by"),
		ok("contacts.create upsert"),
		ok("contacts.list"),
		ok("contacts.list next_page"),
		ok("events.track"),
		ok("conversations.create"),
		ok("conversations.reply"),
		ok("conversations.note"),
		ok("conversations.assign"),
		ok("conversations.unassign"),
		ok("conversations.update close"),
		ok("conversations.messages"),
		ok("conversations.tag"),
		ok("conversations.untag"),
		ok("token_info"),
		ok("company_properties.list"),
		ok("companies.create"),
		ok("companies.find"),
		ok("companies.find_by"),
		ok("companies.update"),
		ok("companies.list"),
		ok("contacts.add_company"),
		ok("contacts.companies"),
		ok("companies.contacts"),
		ok("contacts.remove_company"),
		ok("contact_notes.create"),
		ok("contact_notes.find"),
		ok("contact_notes.update"),
		ok("contact_notes.list"),
		ok("contact_notes.delete"),
		ok("company_notes.create"),
		ok("company_notes.find"),
		ok("company_notes.update"),
		ok("company_notes.list"),
		ok("company_notes.delete"),
		ok("pipelines.create"),
		ok("pipelines.find"),
		ok("pipelines.update"),
		ok("pipelines.list"),
		ok("stages.create"),
		ok("stages.find"),
		ok("stages.update"),
		ok("stages.list"),
		ok("deals.create"),
		ok("deals.find_by"),
		ok("deals.find"),
		ok("deals.update"),
		ok("deals.list"),
		ok("deals.delete"),
		ok("stages.delete"),
		ok("pipelines.delete"),
		ok("assets.upload"),
		ok("collections.create"),
		ok("collections.find"),
		{status: "SKIP", name: "collections.update", reason: collectionsSkip},
		ok("collections.list"),
		ok("articles.create"),
		ok("articles.find"),
		ok("articles.update"),
		ok("articles.list"),
		ok("articles.search"),
		ok("articles.settings"),
		ok("articles.delete"),
		ok("collections.delete"),
		ok("news_centers.list"),
		ok("news_centers.find"),
		ok("news_items.create"),
		ok("news_items.find"),
		ok("news_items.update"),
		ok("news_items.list"),
		ok("news_items.delete"),
		ok("ecommerce.stores.list"),
		ok("ecommerce.stores.create"),
		ok("ecommerce.stores.find"),
		ok("ecommerce.stores.update"),
		ok("ecommerce.customers.create"),
		ok("ecommerce.customers.find"),
		ok("ecommerce.customers.update"),
		ok("ecommerce.categories.create"),
		ok("ecommerce.categories.find"),
		ok("ecommerce.categories.update"),
		ok("ecommerce.products.create"),
		ok("ecommerce.products.find"),
		ok("ecommerce.products.update"),
		ok("ecommerce.variants.create"),
		ok("ecommerce.variants.find"),
		ok("ecommerce.variants.update"),
		ok("ecommerce.carts.create"),
		ok("ecommerce.carts.delete"),
		ok("ecommerce.orders.create"),
		ok("ecommerce.orders.update"),
		ok("conversations.search"),
		ok("conversations.search next_page"),
		ok("teammates.find_by"),
		ok("campaigns.list for unsubscribe"),
		ok("campaigns.subscribe"),
		ok("campaigns.unsubscribe"),
		ok("tags.create"),
		ok("tags.tag_contacts"),
		ok("tags.untag_contacts"),
		ok("tags.delete"),
		ok("contacts.delete"),
		ok("contacts.find after delete"),
		ok("bad access token"),
		ok("unreachable base_url"),
	}
}

func TestRunHappyPathSmokeFlow(t *testing.T) {
	fake := newFakeGist(fakeOptions{})
	server := httptest.NewServer(fake)
	defer server.Close()

	code, stdout, stderr, envCalls := runCommand(t, server.URL,
		map[string]string{"GIST_API_KEY": testAPIKey, "GIST_API_BASE_URL": "http://127.0.0.1:1"},
		fastRunOptions()...)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !reflect.DeepEqual(envCalls, []string{"GIST_API_KEY"}) {
		t.Fatalf("env lookups = %v, want only GIST_API_KEY", envCalls)
	}
	assertOutputSafe(t, stdout, stderr)

	steps, passed, failed, skipped := parseOutput(t, stdout)
	assertCountsMatch(t, steps, passed, failed, skipped)
	expected := expectedHappySteps()
	if len(steps) != len(expected) {
		t.Fatalf("step count = %d, want %d", len(steps), len(expected))
	}
	if !reflect.DeepEqual(steps, expected) {
		for i := range expected {
			if i >= len(steps) || steps[i] != expected[i] {
				var got stepExpectation
				if i < len(steps) {
					got = steps[i]
				}
				t.Fatalf("step %d = %+v, want %+v", i, got, expected[i])
			}
		}
	}
	if passed != len(expectedHappySteps())-1 {
		t.Fatalf("passed count = %d, want %d", passed, len(expectedHappySteps())-1)
	}
	if failed != 0 || skipped != 1 {
		t.Fatalf("failed=%d skipped=%d, want 0 and 1", failed, skipped)
	}

	requests := fake.snapshot()
	if len(requests) == 0 {
		t.Fatal("no requests recorded")
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/token/info" || requests[0].Status != http.StatusOK {
		t.Fatalf("first request = %s %s (%d), want successful GET /token/info", requests[0].Method, requests[0].Path, requests[0].Status)
	}
	firstWrite := -1
	firstTokenInfo := -1
	for i, request := range requests {
		if request.Method != http.MethodGet && firstWrite == -1 {
			firstWrite = i
		}
		if request.Method == http.MethodGet && request.Path == "/token/info" && firstTokenInfo == -1 {
			firstTokenInfo = i
		}
	}
	if firstTokenInfo != 0 || firstWrite <= firstTokenInfo {
		t.Fatalf("guard ordering first token_info=%d first write=%d", firstTokenInfo, firstWrite)
	}
	tokenInfoRequests := requireRequests(t, requests, http.MethodGet, "/token/info", 2)
	for _, request := range tokenInfoRequests {
		if request.Status != http.StatusOK {
			t.Fatalf("token_info status = %d, want 200", request.Status)
		}
	}

	contactCreate := requireRequests(t, requests, http.MethodPost, "/contacts", 2)[0]
	contactBody := decodeRequestJSON(t, contactCreate)
	contactEmail := scalarText(contactBody["email"])
	emailPattern := regexp.MustCompile(`^(t3test-go-[0-9a-f]+-contact)@example\.com$`)
	emailMatch := emailPattern.FindStringSubmatch(contactEmail)
	if emailMatch == nil {
		t.Fatalf("contact email %q does not use unique t3test-go prefix and example.com", contactEmail)
	}
	runPrefix := strings.TrimSuffix(emailMatch[1], "-contact")
	label := func(suffix string) string { return runPrefix + "-" + suffix }
	if got := scalarText(contactBody["name"]); got != label("contact") {
		t.Fatalf("contact name = %q, want %q", got, label("contact"))
	}

	// GET /contacts is used by find_by and both list pages; locate the email lookup.
	contactLookups := requestsMatching(requests, http.MethodGet, "/contacts")
	var emailLookup *recordedRequest
	var listFirst *recordedRequest
	for i := range contactLookups {
		request := contactLookups[i]
		if queryValue(t, request, "email") == contactEmail {
			emailLookup = &request
		}
		if queryValue(t, request, "per_page") == "2" && queryValue(t, request, "page") == "" {
			listFirst = &request
		}
	}
	if emailLookup == nil {
		t.Fatal("missing contacts.find_by request with contact email")
	}
	if listFirst == nil {
		t.Fatal("missing contacts.list first page request with per_page=2")
	}
	listNext := false
	for _, request := range contactLookups {
		if queryValue(t, request, "page") == "2" && queryValue(t, request, "per_page") == "2" {
			listNext = true
		}
	}
	if !listNext {
		t.Fatal("missing contacts.list next page request")
	}
	contactCreates := requireRequests(t, requests, http.MethodPost, "/contacts", 2)
	upsertBody := decodeRequestJSON(t, contactCreates[1])
	if scalarText(upsertBody["email"]) != contactEmail ||
		scalarText(upsertBody["name"]) != label("contact-updated") {
		t.Fatalf("contacts upsert body mismatch: email=%q name=%q",
			scalarText(upsertBody["email"]), scalarText(upsertBody["name"]))
	}

	track := requireOneRequest(t, requests, http.MethodPost, "/events")
	trackBody := decodeRequestJSON(t, track)
	if scalarText(trackBody["event_name"]) != label("event") ||
		scalarText(trackBody["email"]) != contactEmail {
		t.Fatalf("events.track body mismatch")
	}

	conversationCreate := requireOneRequest(t, requests, http.MethodPost, "/conversations")
	conversationBody := decodeRequestJSON(t, conversationCreate)
	from := mapField(t, conversationBody, "from")
	if scalarText(from["email"]) != contactEmail || scalarText(conversationBody["body"]) != "Smoke test" {
		t.Fatal("conversations.create body mismatch")
	}
	replies := requireRequests(t, requests, http.MethodPost, "/conversations/801/messages", 2)
	replyBody := decodeRequestJSON(t, replies[0])
	noteBody := decodeRequestJSON(t, replies[1])
	if scalarText(replyBody["message_type"]) != "reply" ||
		scalarText(replyBody["body"]) != "Smoke reply" ||
		scalarText(mapField(t, replyBody, "from")["teammate_id"]) != "101" ||
		scalarText(mapField(t, replyBody, "from")["type"]) != "teammate" {
		t.Fatal("conversations.reply body mismatch")
	}
	if scalarText(noteBody["message_type"]) != "note" ||
		scalarText(noteBody["body"]) != "Smoke note" ||
		scalarText(mapField(t, noteBody, "from")["teammate_id"]) != "101" {
		t.Fatal("conversations.note body mismatch")
	}
	assigns := requireRequests(t, requests, http.MethodPatch, "/conversations/801/assign", 2)
	assignBody := decodeRequestJSON(t, assigns[0])
	unassignBody := decodeRequestJSON(t, assigns[1])
	if scalarText(assignBody["teammate_id"]) != "101" ||
		scalarText(assignBody["assignee_id"]) != "101" ||
		scalarText(assignBody["assignee_type"]) != "teammate" {
		t.Fatal("conversations.assign body mismatch")
	}
	if scalarText(unassignBody["teammate_id"]) != "101" {
		t.Fatal("conversations.unassign teammate_id mismatch")
	}
	if value, exists := unassignBody["assignee_id"]; !exists || value != nil {
		t.Fatalf("conversations.unassign assignee_id = %#v, want explicit null", value)
	}
	closeBody := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/conversations/801"))
	if scalarText(closeBody["state"]) != "closed" || scalarText(closeBody["teammate_id"]) != "101" {
		t.Fatal("conversations.update close body mismatch")
	}
	messages := requireOneRequest(t, requests, http.MethodGet, "/conversations/801/messages")
	if queryValue(t, messages, "with_notes") != "true" {
		t.Fatal("conversations.messages missing with_notes=true")
	}
	conversationTag := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/conversations/801/tags"))
	if scalarText(conversationTag["message_id"]) != "901" ||
		scalarText(conversationTag["tags"]) != label("conversation-tag") {
		t.Fatal("conversations.tag body mismatch")
	}
	conversationUntag := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodDelete, "/conversations/801/tags"))
	if scalarText(conversationUntag["message_id"]) != "901" || scalarText(conversationUntag["tag_id"]) != "1001" {
		t.Fatal("conversations.untag body mismatch")
	}

	companyCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/companies"))
	if scalarText(companyCreate["external_id"]) != label("company-external") ||
		scalarText(companyCreate["name"]) != label("company") ||
		scalarText(companyCreate["domain"]) != label("company")+".example.com" {
		t.Fatal("companies.create body mismatch")
	}
	companyFindByRequests := requestsMatching(requests, http.MethodGet, "/companies")
	foundCompanyLookup := false
	for _, request := range companyFindByRequests {
		if queryValue(t, request, "external_id") == label("company-external") {
			foundCompanyLookup = true
		}
	}
	if !foundCompanyLookup {
		t.Fatal("missing companies.find_by external_id lookup")
	}
	companyUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/companies/1101"))
	if scalarText(companyUpdate["name"]) != label("company-updated") {
		t.Fatal("companies.update body mismatch")
	}
	requireOneRequest(t, requests, http.MethodGet, "/companies/1101")
	requireOneRequest(t, requests, http.MethodGet, "/companies/1101/contacts")
	requireOneRequest(t, requests, http.MethodDelete, "/contacts/701/companies/1101")
	requireOneRequest(t, requests, http.MethodGet, "/contacts/701/companies")
	addCompany := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/contacts/701/companies"))
	if scalarText(addCompany["id"]) != "1101" {
		t.Fatal("contacts.add_company body mismatch")
	}

	contactNoteCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/contacts/701/notes"))
	if scalarText(contactNoteCreate["content"]) != "Smoke note" || scalarText(contactNoteCreate["author_id"]) != "101" {
		t.Fatal("contact_notes.create body mismatch")
	}
	contactNoteUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/contacts/701/notes/2101"))
	if scalarText(contactNoteUpdate["content"]) != "Smoke note 2" {
		t.Fatal("contact_notes.update body mismatch")
	}
	companyNoteCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/companies/1101/notes"))
	if scalarText(companyNoteCreate["content"]) != "Smoke note" || scalarText(companyNoteCreate["author_id"]) != "101" {
		t.Fatal("company_notes.create body mismatch")
	}
	companyNoteUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/companies/1101/notes/2201"))
	if scalarText(companyNoteUpdate["content"]) != "Smoke note 2" {
		t.Fatal("company_notes.update body mismatch")
	}
	requireOneRequest(t, requests, http.MethodGet, "/contacts/701/notes")
	requireOneRequest(t, requests, http.MethodDelete, "/contacts/701/notes/2101")
	requireOneRequest(t, requests, http.MethodGet, "/companies/1101/notes")
	requireOneRequest(t, requests, http.MethodDelete, "/companies/1101/notes/2201")

	pipelineCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/pipelines"))
	if scalarText(pipelineCreate["name"]) != label("pipeline") {
		t.Fatal("pipelines.create name mismatch")
	}
	pipelineStages := listField(t, pipelineCreate, "stages")
	if len(pipelineStages) != 1 {
		t.Fatalf("pipelines.create stages length = %d, want 1", len(pipelineStages))
	}
	stageSeed, ok := pipelineStages[0].(map[string]any)
	if !ok || scalarText(stageSeed["name"]) != label("pipeline-stage") || scalarText(stageSeed["probability"]) != "10" {
		t.Fatal("pipelines.create stages body mismatch")
	}
	pipelineUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/pipelines/1401"))
	if scalarText(pipelineUpdate["name"]) != label("pipeline-updated") {
		t.Fatal("pipelines.update body mismatch")
	}
	stageCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/pipelines/1401/stages"))
	if scalarText(stageCreate["name"]) != label("stage") || scalarText(stageCreate["probability"]) != "50" {
		t.Fatal("stages.create body mismatch")
	}
	stageUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/pipelines/1401/stages/1402"))
	if scalarText(stageUpdate["name"]) != label("stage-updated") {
		t.Fatal("stages.update body mismatch")
	}
	dealCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/deals"))
	if scalarText(dealCreate["external_id"]) != label("deal-external") ||
		scalarText(dealCreate["name"]) != label("deal") ||
		scalarText(dealCreate["stage_id"]) != "1402" {
		t.Fatal("deals.create body mismatch")
	}
	dealList := requestsMatching(requests, http.MethodGet, "/deals")
	if len(dealList) == 0 {
		t.Fatal("missing deals.list request")
	}
	foundDealPipeline := false
	for _, request := range dealList {
		if queryValue(t, request, "pipeline_id") == "1401" {
			foundDealPipeline = true
		}
	}
	if !foundDealPipeline {
		t.Fatal("deals.list missing pipeline_id=1401")
	}
	requireOneRequest(t, requests, http.MethodGet, "/deals/1501")
	dealUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/deals/1501"))
	if scalarText(dealUpdate["name"]) != label("deal-updated") {
		t.Fatal("deals.update body mismatch")
	}
	requireOneRequest(t, requests, http.MethodDelete, "/deals/1501")
	requireOneRequest(t, requests, http.MethodDelete, "/pipelines/1401/stages/1402")
	requireOneRequest(t, requests, http.MethodDelete, "/pipelines/1401")

	upload := requireOneRequest(t, requests, http.MethodPost, "/assets")
	if !strings.Contains(upload.ContentType, "multipart/form-data; boundary=") {
		t.Fatalf("assets.upload content type = %q", upload.ContentType)
	}
	if !bytes.Contains(upload.Body, []byte(`filename="`+label("asset")+`.png"`)) ||
		!bytes.Contains(upload.Body, []byte("Content-Type: image/png")) ||
		!bytes.Contains(upload.Body, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		t.Fatal("assets.upload multipart body mismatch")
	}

	collectionCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/collections"))
	collectionTranslations := mapField(t, collectionCreate, "translations")
	collectionEn := mapField(t, collectionTranslations, "en")
	if scalarText(collectionEn["name"]) != label("collection") {
		t.Fatal("collections.create body mismatch")
	}
	requireOneRequest(t, requests, http.MethodGet, "/collections/col-1601")
	articleCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/articles"))
	if scalarText(articleCreate["parent_id"]) != "col-1601" {
		t.Fatalf("articles.create parent_id = %q, want col-1601", scalarText(articleCreate["parent_id"]))
	}
	articleTrans := mapField(t, mapField(t, articleCreate, "translations"), "en")
	if scalarText(articleTrans["title"]) != label("article") ||
		scalarText(articleTrans["description"]) != "Smoke" ||
		scalarText(articleTrans["html_text"]) != "<p>Smoke test</p>" ||
		scalarText(articleTrans["status"]) != "draft" ||
		scalarText(articleTrans["author_id"]) != "101" {
		t.Fatal("articles.create translation mismatch")
	}
	articleUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/articles/1701"))
	articleUpdateEn := mapField(t, mapField(t, articleUpdate, "translations"), "en")
	if scalarText(articleUpdateEn["title"]) != label("article-updated") {
		t.Fatal("articles.update title mismatch")
	}
	articleSearch := requireOneRequest(t, requests, http.MethodGet, "/articles/search")
	if queryValue(t, articleSearch, "search_text") != label("article") {
		t.Fatal("articles.search search_text mismatch")
	}
	requireOneRequest(t, requests, http.MethodGet, "/articles/settings")
	requireOneRequest(t, requests, http.MethodDelete, "/articles/1701")
	requireOneRequest(t, requests, http.MethodDelete, "/collections/col-1601")

	requireOneRequest(t, requests, http.MethodGet, "/news_centers")
	requireOneRequest(t, requests, http.MethodGet, "/news_centers/1801")
	newsCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/news_centers/1801/news_items"))
	newsEn := mapField(t, mapField(t, newsCreate, "translations"), "en")
	if scalarText(newsCreate["author_id"]) != "101" ||
		scalarText(newsCreate["status"]) != "draft" ||
		scalarText(newsEn["title"]) != label("news") ||
		scalarText(newsEn["content"]) != "<p>Smoke</p>" {
		t.Fatal("news_items.create body mismatch")
	}
	newsUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/news_centers/1801/news_items/1802"))
	newsUpdateEn := mapField(t, mapField(t, newsUpdate, "translations"), "en")
	if scalarText(newsUpdateEn["title"]) != label("news-updated") {
		t.Fatal("news_items.update title mismatch")
	}
	if _, exists := newsUpdate["author_id"]; exists {
		t.Fatal("news_items.update should not resend author_id")
	}
	if _, exists := newsUpdate["status"]; exists {
		t.Fatal("news_items.update should not resend status")
	}
	requireOneRequest(t, requests, http.MethodGet, "/news_centers/1801/news_items")
	requireOneRequest(t, requests, http.MethodDelete, "/news_centers/1801/news_items/1802")

	requireOneRequest(t, requests, http.MethodGet, "/ecommerce/stores")
	storeCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores"))
	if scalarText(storeCreate["name"]) != label("store") ||
		scalarText(storeCreate["domain"]) != "https://"+label("store")+".example.com" ||
		scalarText(storeCreate["currency_code"]) != "USD" {
		t.Fatal("ecommerce.stores.create body mismatch")
	}
	storeUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901"))
	if scalarText(storeUpdate["name"]) != label("store") {
		t.Fatal("ecommerce.stores.update body mismatch")
	}
	customerCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/customers"))
	if scalarText(customerCreate["customer_id"]) != label("customer") ||
		scalarText(customerCreate["email_address"]) != label("customer")+"@mailinator.com" ||
		scalarText(customerCreate["first_name"]) != label("customer-first") {
		t.Fatal("ecommerce.customers.create body mismatch")
	}
	customerUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901/customers/"+label("customer")))
	if scalarText(customerUpdate["last_name"]) != label("customer-last") {
		t.Fatal("ecommerce.customers.update body mismatch")
	}
	categoryCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/categories"))
	if scalarText(categoryCreate["category_id"]) != label("category") ||
		scalarText(categoryCreate["name"]) != label("category") {
		t.Fatal("ecommerce.categories.create body mismatch")
	}
	categoryUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901/categories/"+label("category")))
	if scalarText(categoryUpdate["name"]) != label("category-updated") {
		t.Fatal("ecommerce.categories.update body mismatch")
	}
	productCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/products"))
	if scalarText(productCreate["product_id"]) != label("product") ||
		scalarText(productCreate["title"]) != label("product") ||
		scalarText(productCreate["price"]) != "1000" {
		t.Fatal("ecommerce.products.create body mismatch")
	}
	productUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901/products/"+label("product")))
	if scalarText(productUpdate["title"]) != label("product-updated") {
		t.Fatal("ecommerce.products.update body mismatch")
	}
	variantCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/products/"+label("product")+"/variants"))
	if scalarText(variantCreate["product_variant_id"]) != label("variant") ||
		scalarText(variantCreate["title"]) != label("variant") ||
		scalarText(variantCreate["price"]) != "1000" {
		t.Fatal("ecommerce.variants.create body mismatch")
	}
	variantUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901/products/"+label("product")+"/variants/"+label("variant")))
	if scalarText(variantUpdate["title"]) != label("variant-updated") {
		t.Fatal("ecommerce.variants.update body mismatch")
	}
	cartCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/customers/"+label("customer")+"/cart"))
	if scalarText(cartCreate["currency_code"]) != "USD" ||
		scalarText(cartCreate["order_total"]) != "1000" ||
		scalarText(cartCreate["checkout_url"]) != "https://"+label("checkout")+".example.com/cart" {
		t.Fatal("ecommerce.carts.create body mismatch")
	}
	cartItems := listField(t, cartCreate, "line_items")
	if len(cartItems) != 1 {
		t.Fatalf("cart line_items length = %d, want 1", len(cartItems))
	}
	cartItem, ok := cartItems[0].(map[string]any)
	if !ok ||
		scalarText(cartItem["product_id"]) != label("product") ||
		scalarText(cartItem["product_variant_id"]) != label("variant") ||
		scalarText(cartItem["quantity"]) != "1" ||
		scalarText(cartItem["price"]) != "1000" {
		t.Fatal("ecommerce.carts.create line_items mismatch")
	}
	requireOneRequest(t, requests, http.MethodDelete, "/ecommerce/stores/store-1901/customers/"+label("customer")+"/cart")
	orderCreate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPost, "/ecommerce/stores/store-1901/orders"))
	processedAt := scalarText(orderCreate["processed_at"])
	if scalarText(orderCreate["order_id"]) != label("order") ||
		scalarText(orderCreate["customer_id"]) != label("customer") ||
		scalarText(orderCreate["currency_code"]) != "USD" ||
		scalarText(orderCreate["order_total"]) != "1000" ||
		scalarText(orderCreate["financial_status"]) != "pending" ||
		!regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$`).MatchString(processedAt) {
		t.Fatal("ecommerce.orders.create body mismatch")
	}
	orderUpdate := decodeRequestJSON(t, requireOneRequest(t, requests, http.MethodPatch, "/ecommerce/stores/store-1901/orders/"+label("order")))
	if scalarText(orderUpdate["financial_status"]) != "paid" {
		t.Fatal("ecommerce.orders.update body mismatch")
	}
	if len(listField(t, orderUpdate, "line_items")) != 1 {
		t.Fatal("ecommerce.orders.update missing line_items")
	}

	searchRequests := requireRequests(t, requests, http.MethodPost, "/conversations/search", 2)
	if queryValue(t, searchRequests[0], "per_page") != "1" || queryValue(t, searchRequests[0], "page") != "" {
		t.Fatal("conversations.search first page query mismatch")
	}
	if queryValue(t, searchRequests[1], "page") != "2" || queryValue(t, searchRequests[1], "per_page") != "1" {
		t.Fatal("conversations.search next page query mismatch")
	}
	if !bytes.Equal(searchRequests[0].Body, searchRequests[1].Body) {
		t.Fatal("conversations.search next page did not re-post identical body")
	}
	searchBody := decodeRequestJSON(t, searchRequests[0])
	filterQuery := listField(t, searchBody, "filter_query")
	if len(filterQuery) != 1 {
		t.Fatalf("filter_query length = %d, want 1", len(filterQuery))
	}
	filterItem, ok := filterQuery[0].(map[string]any)
	if !ok {
		t.Fatal("filter_query item is not an object")
	}
	criteria := listField(t, filterItem, "criteria")
	if len(criteria) != 1 {
		t.Fatalf("criteria length = %d, want 1", len(criteria))
	}
	criterion, ok := criteria[0].(map[string]any)
	if !ok || scalarText(criterion["key"]) != "state" || scalarText(criterion["operator"]) != "IN" {
		t.Fatal("filter_query criterion mismatch")
	}
	states := listField(t, criterion, "value")
	if len(states) != 2 || scalarText(states[0]) != "open" || scalarText(states[1]) != "closed" {
		t.Fatal("filter_query state values mismatch")
	}

	teammateLookup := requestsMatching(requests, http.MethodGet, "/teammates")
	foundTeammateLookup := false
	for _, request := range teammateLookup {
		if queryValue(t, request, "email") == expectedTeammate {
			foundTeammateLookup = true
		}
	}
	if !foundTeammateLookup {
		t.Fatal("missing teammates.find_by email lookup")
	}
	campaignPosts := requireRequests(t, requests, http.MethodPost, "/campaigns", 2)
	subscribeBody := decodeRequestJSON(t, campaignPosts[0])
	unsubscribeBody := decodeRequestJSON(t, campaignPosts[1])
	if scalarText(subscribeBody["id"]) != "501" ||
		scalarText(subscribeBody["email"]) != contactEmail {
		t.Fatal("campaigns.subscribe body mismatch")
	}
	if scalarText(unsubscribeBody["id"]) != "501" ||
		scalarText(unsubscribeBody["email"]) != contactEmail ||
		scalarText(unsubscribeBody["unsubscribed"]) != "true" {
		t.Fatal("campaigns.unsubscribe body mismatch")
	}

	tagPosts := requireRequests(t, requests, http.MethodPost, "/tags", 3)
	tagCreate := decodeRequestJSON(t, tagPosts[0])
	tagContacts := decodeRequestJSON(t, tagPosts[1])
	tagUntagContacts := decodeRequestJSON(t, tagPosts[2])
	if scalarText(tagCreate["name"]) != label("tag") ||
		scalarText(tagContacts["name"]) != label("tag") ||
		scalarText(tagUntagContacts["name"]) != label("tag") {
		t.Fatal("tags create/tag/untag name mismatch")
	}
	tagContactsList := listField(t, tagContacts, "contacts")
	if len(tagContactsList) != 1 {
		t.Fatalf("tags.tag_contacts contacts length = %d, want 1", len(tagContactsList))
	}
	tagContact, ok := tagContactsList[0].(map[string]any)
	if !ok || scalarText(tagContact["email"]) != contactEmail {
		t.Fatal("tags.tag_contacts email mismatch")
	}
	if _, exists := tagContact["untag"]; exists {
		t.Fatal("tags.tag_contacts should not force untag")
	}
	untagContactsList := listField(t, tagUntagContacts, "contacts")
	if len(untagContactsList) != 1 {
		t.Fatalf("tags.untag_contacts contacts length = %d, want 1", len(untagContactsList))
	}
	untagContact, ok := untagContactsList[0].(map[string]any)
	if !ok || scalarText(untagContact["email"]) != contactEmail || scalarText(untagContact["untag"]) != "true" {
		t.Fatal("tags.untag_contacts body mismatch")
	}
	requireOneRequest(t, requests, http.MethodDelete, "/tags/2001")

	deleteIndex := -1
	afterDeleteFind := -1
	for i, request := range requests {
		if request.Method == http.MethodDelete && request.Path == "/contacts/701" {
			deleteIndex = i
			if request.Status != http.StatusOK {
				t.Fatalf("contacts.delete status = %d, want 200", request.Status)
			}
		}
	}
	for i := deleteIndex + 1; i < len(requests); i++ {
		if requests[i].Method == http.MethodGet && requests[i].Path == "/contacts/701" {
			afterDeleteFind = i
			if requests[i].Status != http.StatusNotFound {
				t.Fatalf("contacts.find after delete status = %d, want 404", requests[i].Status)
			}
			break
		}
	}
	if deleteIndex < 0 || afterDeleteFind <= deleteIndex {
		t.Fatal("missing contacts.find after contacts.delete")
	}

	badToken := false
	for _, request := range requests {
		if request.Auth == "Bearer bad" {
			badToken = true
			if request.Method != http.MethodGet || request.Path != "/teammates" || request.Status != http.StatusUnauthorized {
				t.Fatalf("bad token request = %s %s (%d)", request.Method, request.Path, request.Status)
			}
		}
	}
	if !badToken {
		t.Fatal("missing bad access token check request")
	}
}

func TestRunSkipsUseExplicitReasons(t *testing.T) {
	fake := newFakeGist(fakeOptions{
		empty: map[string]bool{
			"teammates":          true,
			"teams":              true,
			"segments":           true,
			"forms":              true,
			"campaigns":          true,
			"subscription_types": true,
			"news_centers":       true,
		},
		noNextPage: true,
	})
	server := httptest.NewServer(fake)
	defer server.Close()

	code, stdout, stderr, _ := runCommand(t, server.URL,
		map[string]string{"GIST_API_KEY": testAPIKey}, fastRunOptions()...)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	assertOutputSafe(t, stdout, stderr)
	steps, passed, failed, skipped := parseOutput(t, stdout)
	assertCountsMatch(t, steps, passed, failed, skipped)
	if failed != 0 {
		t.Fatalf("failed = %d, want 0", failed)
	}

	wantSkips := map[string]string{
		"teammates.find":                 "the list is empty",
		"teams.find":                     "the list is empty",
		"segments.find":                  "the list is empty",
		"forms.find":                     "the list is empty",
		"campaigns.find":                 "the list is empty",
		"subscription_types.find":        "the list is empty",
		"contacts.list next_page":        "there is no next page",
		"conversations.reply":            "no teammate is available",
		"conversations.note":             "no teammate is available",
		"conversations.assign":           "no teammate is available",
		"conversations.unassign":         "no teammate is available",
		"conversations.update close":     "no teammate is available",
		"contact_notes.create":           "no teammate is available",
		"contact_notes.find":             "note was not created",
		"contact_notes.update":           "note was not created",
		"contact_notes.delete":           "note was not created",
		"company_notes.create":           "no teammate is available",
		"company_notes.find":             "note was not created",
		"company_notes.update":           "note was not created",
		"company_notes.delete":           "note was not created",
		"collections.update":             collectionsSkip,
		"articles.create":                "no teammate is available",
		"articles.find":                  "article was not created",
		"articles.update":                "article was not created",
		"articles.delete":                "article was not created",
		"news_items":                     "there is no news center",
		"conversations.search next_page": "there is no next page",
		"teammates.find_by":              "no teammate email",
		"campaigns.subscribe":            "no campaign",
		"campaigns.unsubscribe":          "no campaign",
	}
	gotSkips := map[string]string{}
	for _, step := range steps {
		if step.status == "SKIP" {
			gotSkips[step.name] = step.reason
		}
		if step.status == "FAIL" {
			t.Fatalf("unexpected failure step %+v", step)
		}
	}
	if !reflect.DeepEqual(gotSkips, wantSkips) {
		t.Fatalf("skips = %#v, want %#v", gotSkips, wantSkips)
	}
	if skipped != len(wantSkips) {
		t.Fatalf("skipped count = %d, want %d", skipped, len(wantSkips))
	}
	// Lists still run without a teammate, and lifecycle-friendly steps still pass.
	for _, name := range []string{
		"contact_notes.list", "company_notes.list", "articles.list", "articles.search",
		"articles.settings", "conversations.tag", "conversations.untag", "ecommerce.orders.update",
	} {
		step, ok := findStep(steps, name)
		if !ok || step.status != "OK" {
			t.Fatalf("step %s = %+v (present=%t), want OK", name, step, ok)
		}
	}
}

func TestRunFailuresRemainFailuresAndRedactErrors(t *testing.T) {
	fake := newFakeGist(fakeOptions{
		failSegments:      true,
		failContactDelete: true,
	})
	server := httptest.NewServer(fake)
	defer server.Close()

	code, stdout, stderr, _ := runCommand(t, server.URL,
		map[string]string{"GIST_API_KEY": testAPIKey}, fastRunOptions()...)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	assertOutputSafe(t, stdout, stderr)
	steps, passed, failed, skipped := parseOutput(t, stdout)
	assertCountsMatch(t, steps, passed, failed, skipped)
	if failed != 4 || skipped != 1 {
		t.Fatalf("failed=%d skipped=%d, want 4 and 1\nstdout:\n%s", failed, skipped, stdout)
	}

	want := map[string]string{
		"segments.list":              "unprocessable entity",
		"segments.find":              "segments.list failed",
		"contacts.delete":            "permission denied",
		"contacts.find after delete": "contacts.delete did not succeed",
		"collections.update":         collectionsSkip,
	}
	for name, reason := range want {
		step, ok := findStep(steps, name)
		if !ok {
			t.Fatalf("missing step %s", name)
		}
		if step.reason != reason {
			t.Fatalf("step %s reason = %q, want %q", name, step.reason, reason)
		}
	}
	segmentsFind, _ := findStep(steps, "segments.find")
	if segmentsFind.status != "FAIL" {
		t.Fatalf("segments.find status = %q, want FAIL (failed prerequisite is not skipped)", segmentsFind.status)
	}
	afterDelete, _ := findStep(steps, "contacts.find after delete")
	if afterDelete.status != "FAIL" {
		t.Fatalf("contacts.find after delete status = %q, want FAIL", afterDelete.status)
	}

	requests := fake.snapshot()
	requireRequests(t, requests, http.MethodGet, "/segments/301", 0)
	for _, request := range requests {
		if request.Method == http.MethodGet && request.Path == "/contacts/701" {
			// Only the pre-delete find is allowed; the poll must not run after a failed delete.
			if request.Status == http.StatusNotFound {
				t.Fatal("contacts.find after delete polled after failed contacts.delete")
			}
		}
	}
}

func TestRunBoundedDeletePollingAndExpectedErrorFailures(t *testing.T) {
	t.Run("polls until 404", func(t *testing.T) {
		fake := newFakeGist(fakeOptions{contactAfterDeleteWait: 2})
		server := httptest.NewServer(fake)
		defer server.Close()

		var sleepCalls []time.Duration
		options := []runOption{
			withPause(func(time.Duration) {}),
			withSleep(func(duration time.Duration) { sleepCalls = append(sleepCalls, duration) }),
		}
		code, stdout, stderr, _ := runCommand(t, server.URL,
			map[string]string{"GIST_API_KEY": testAPIKey}, options...)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		assertOutputSafe(t, stdout, stderr)
		steps, passed, failed, skipped := parseOutput(t, stdout)
		assertCountsMatch(t, steps, passed, failed, skipped)
		if failed != 0 {
			t.Fatalf("failed = %d, want 0", failed)
		}
		if len(sleepCalls) != 2 {
			t.Fatalf("sleep calls = %d, want 2", len(sleepCalls))
		}
		for _, duration := range sleepCalls {
			if duration != 2*time.Second {
				t.Fatalf("sleep duration = %s, want 2s", duration)
			}
		}
	})

	t.Run("bounded polling failure", func(t *testing.T) {
		fake := newFakeGist(fakeOptions{contactAfterDeleteWait: -1})
		server := httptest.NewServer(fake)
		defer server.Close()

		var sleepCalls []time.Duration
		options := []runOption{
			withPause(func(time.Duration) {}),
			withSleep(func(duration time.Duration) { sleepCalls = append(sleepCalls, duration) }),
		}
		code, stdout, stderr, _ := runCommand(t, server.URL,
			map[string]string{"GIST_API_KEY": testAPIKey}, options...)
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		assertOutputSafe(t, stdout, stderr)
		steps, passed, failed, skipped := parseOutput(t, stdout)
		assertCountsMatch(t, steps, passed, failed, skipped)
		if failed != 1 {
			t.Fatalf("failed = %d, want 1\nstdout:\n%s", failed, stdout)
		}
		step, ok := findStep(steps, "contacts.find after delete")
		if !ok || step.status != "FAIL" || step.reason != "expected NotFoundError to be raised" {
			t.Fatalf("contacts.find after delete = %+v (present=%t)", step, ok)
		}
		if len(sleepCalls) != 10 {
			t.Fatalf("sleep calls = %d, want 10", len(sleepCalls))
		}

		requests := fake.snapshot()
		deleteIndex := -1
		for i, request := range requests {
			if request.Method == http.MethodDelete && request.Path == "/contacts/701" {
				deleteIndex = i
			}
		}
		if deleteIndex < 0 {
			t.Fatal("missing contacts.delete")
		}
		polls := 0
		for i := deleteIndex + 1; i < len(requests); i++ {
			if requests[i].Method == http.MethodGet && requests[i].Path == "/contacts/701" {
				polls++
			}
		}
		if polls != 10 {
			t.Fatalf("post-delete polls = %d, want 10", polls)
		}
	})

	t.Run("bad token check failure", func(t *testing.T) {
		fake := newFakeGist(fakeOptions{badTokenSucceeds: true})
		server := httptest.NewServer(fake)
		defer server.Close()

		code, stdout, stderr, _ := runCommand(t, server.URL,
			map[string]string{"GIST_API_KEY": testAPIKey}, fastRunOptions()...)
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		assertOutputSafe(t, stdout, stderr)
		steps, passed, failed, skipped := parseOutput(t, stdout)
		assertCountsMatch(t, steps, passed, failed, skipped)
		if failed != 1 {
			t.Fatalf("failed = %d, want 1\nstdout:\n%s", failed, stdout)
		}
		step, ok := findStep(steps, "bad access token")
		if !ok || step.status != "FAIL" || step.reason != "expected AuthenticationError to be raised" {
			t.Fatalf("bad access token = %+v (present=%t)", step, ok)
		}
	})
}

func TestUpdatedRecordRejectsMissingOrStaleValues(t *testing.T) {
	for _, record := range []map[string]any{nil, {}, {"name": "before"}} {
		if _, err := updatedRecord(record, nil, "name", "after"); err == nil {
			t.Error("accepted missing or stale update")
		}
	}
	if _, err := updatedRecord(map[string]any{"id": json.Number("5")}, nil, "id", 5); err != nil {
		t.Fatal(err)
	}
}
