package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES068(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1,"email":"a@example.com"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Contacts.List(context.Background(), gist.ContactListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"email":"a@example.com"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/contacts?page=2&per_page=10" {
		t.Fatalf("request=%#v", requests[0])
	}
}

func TestRES069(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":5,"email":"a@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Contacts.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"email":"a@example.com"}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].Method != http.MethodGet || requests[0].RequestURI != "/contacts/5" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestRES070(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Contacts.Find(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES071(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Contact not found"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Contacts.Find(context.Background(), 404)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Message != "Contact not found" {
		t.Fatalf("message=%q", notFound.Message)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES072(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":"a b"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Contacts.Find(context.Background(), "a b")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"a b"}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/contacts/a%20b" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestRES073(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":"a/b"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Contacts.Find(context.Background(), "a/b")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"a/b"}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/contacts/a%2Fb" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestRES104(t *testing.T) {
	filter := []any{map[string]any{"field": "state", "operator": "=", "value": "open"}}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), filter, gist.ConversationSearchParams{PerPage: 1})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != http.MethodPost || request.RequestURI != "/conversations/search?per_page=1" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type=%q", request.Header.Get("Content-Type"))
	}
	assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{
		"filter_query": []any{map[string]any{"field": "state", "operator": "=", "value": "open"}},
	})
}

func TestRES105(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":[],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	if _, err := client.Conversations.Search(context.Background(), nil); err != nil {
		t.Fatalf("Search: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/conversations/search" {
		t.Fatalf("request=%#v", requests[0])
	}
	assertEqual(t, decodeBodyJSON(t, requests[0].Body), map[string]any{"filter_query": []any{}})
}

func TestRES106(t *testing.T) {
	filter := []any{map[string]any{"field": "state", "operator": "=", "value": "open"}}
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{"next":"`+server.URL()+`/conversations/search?page=2&per_page=1"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), filter, gist.ConversationSearchParams{PerPage: 1})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	// Mutating the original input must not change the replayed body.
	filter[0].(map[string]any)["value"] = "closed"
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"id":2}]`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2 POSTs", requests)
	}
	if requests[0].RequestURI != "/conversations/search?per_page=1" {
		t.Fatalf("first URI=%q", requests[0].RequestURI)
	}
	if requests[1].RequestURI != "/conversations/search?page=2&per_page=1" {
		t.Fatalf("second URI=%q", requests[1].RequestURI)
	}
	for _, request := range requests {
		if request.Method != http.MethodPost || request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request=%#v", request)
		}
		assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{
			"filter_query": []any{map[string]any{"field": "state", "operator": "=", "value": "open"}},
		})
	}
}

func TestRES107(t *testing.T) {
	filter := []any{map[string]any{"field": "state", "operator": "=", "value": "open"}}
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{"next":"`+server.URL()+`/conversations/search?page=2&per_page=1"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), filter, gist.ConversationSearchParams{PerPage: 1})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	pager := page.Pager()
	first, err := pager.Next(context.Background())
	if err != nil || first["id"] != jsonNumber("1") {
		t.Fatalf("first=%#v err=%v", first, err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d before advancing, want 1", server.Count())
	}
	second, err := pager.Next(context.Background())
	if err != nil || second["id"] != jsonNumber("2") {
		t.Fatalf("second=%#v err=%v", second, err)
	}
	if server.Count() != 2 {
		t.Fatalf("requests=%d after second page, want 2", server.Count())
	}
	end, err := pager.Next(context.Background())
	if err != nil || end != nil {
		t.Fatalf("end=%#v err=%v, want nil nil", end, err)
	}
	for _, request := range server.Requests() {
		if request.Method != http.MethodPost {
			t.Fatalf("method=%q, want POST", request.Method)
		}
		assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{
			"filter_query": []any{map[string]any{"field": "state", "operator": "=", "value": "open"}},
		})
	}
}

func TestRES108(t *testing.T) {
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{"next":"`+server.URL()+`/conversations/search?starting_after=xyz"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"id":2}]`)
	requests := server.Requests()
	if len(requests) != 2 || requests[1].Method != http.MethodPost {
		t.Fatalf("requests=%#v", requests)
	}
	if requests[1].RequestURI != "/conversations/search?starting_after=xyz" {
		t.Fatalf("second URI=%q", requests[1].RequestURI)
	}
	assertEqual(t, decodeBodyJSON(t, requests[1].Body), map[string]any{"filter_query": []any{}})
}

func TestRES109(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{"next":"https://evil.example/conversations/search?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"id":2}]`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	if requests[1].Method != http.MethodPost || requests[1].RequestURI != "/conversations/search?page=2" {
		t.Fatalf("second request=%#v", requests[1])
	}
	if requests[1].Host == "evil.example" {
		t.Fatalf("posted to foreign host: %q", requests[1].Host)
	}
	assertEqual(t, decodeBodyJSON(t, requests[1].Body), map[string]any{"filter_query": []any{}})
}

func TestRES110(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
	})
	client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := client.Conversations.Search(context.Background(), nil)
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestRES111(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if page.Len() != 0 || len(page.Records()) != 0 {
		t.Fatalf("page len=%d records=%#v, want empty", page.Len(), page.Records())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
