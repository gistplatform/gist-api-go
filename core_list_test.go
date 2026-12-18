package gist_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCORE032(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"https://api.getgist.com/contacts?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	_, err = page.NextPage(context.Background())
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("NextPage got %T: %v, want UnprocessableEntityError", err, err)
	}
	pager := page.Pager()
	record, err := pager.Next(context.Background())
	if err != nil || record == nil {
		t.Fatalf("first pager record=%#v err=%v", record, err)
	}
	_, err = pager.Next(context.Background())
	if !errors.As(err, &unprocessable) {
		t.Fatalf("pager got %T: %v, want UnprocessableEntityError", err, err)
	}
	record, err = pager.Next(context.Background())
	if err != nil || record != nil {
		t.Fatalf("pager after failure record=%#v err=%v, want nil, nil", record, err)
	}
}

func TestCORE061(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1,"name":"Support"},{"id":2,"name":"Sales"}]}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Len() != 2 || page.Empty() {
		t.Fatalf("len=%d empty=%t, want 2 false", page.Len(), page.Empty())
	}
	first := page.At(0)
	if first["id"] != jsonNumber("1") || first["name"] != "Support" {
		t.Fatalf("first=%#v", first)
	}
	if page.Items[0]["id"] != jsonNumber("1") {
		t.Fatalf("Items[0]=%#v", page.Items[0])
	}
	iterateIDs := func(records []map[string]any) []any {
		ids := make([]any, 0, len(records))
		for _, record := range records {
			ids = append(ids, record["id"])
		}
		return ids
	}
	assertEqual(t, iterateIDs(page.Items), []any{jsonNumber("1"), jsonNumber("2")})
	assertEqual(t, iterateIDs(page.Records()), []any{jsonNumber("1"), jsonNumber("2")})
}

func TestCORE062(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}]}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	copied := page.Records()
	copied = append(copied, map[string]any{"id": 2})
	if page.Len() != 1 {
		t.Fatalf("Len()=%d, want 1", page.Len())
	}
	remaining := page.Records()
	if len(remaining) != 1 || remaining[0]["id"] != jsonNumber("1") {
		t.Fatalf("Records()=%#v, want original one record", remaining)
	}
}

func TestCORE063(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Len() != 0 || !page.Empty() || page.At(0) != nil {
		t.Fatalf("len=%d empty=%t at0=%#v, want 0 true nil", page.Len(), page.Empty(), page.At(0))
	}
}

func TestCORE064(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `null`)
			return
		}
		writeJSONBody(w, http.StatusOK, `[]`)
	})
	client := mustListClient(t, server.URL())
	for i := 0; i < 2; i++ {
		page, err := client.Contacts.List(context.Background())
		if err != nil {
			t.Fatalf("List %d: %v", i, err)
		}
		if page.Len() != 0 || !page.Empty() || len(page.Pages) != 0 {
			t.Fatalf("list %d: len=%d pages=%#v, want empty page", i, page.Len(), page.Pages)
		}
	}
}

func TestCORE065(t *testing.T) {
	link := "https://api.getgist.com/contacts?page=2"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{"next":"`+link+`"}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertEqual(t, page.Pages, map[string]any{"next": link})
	if !page.HasNextPage() {
		t.Fatal("HasNextPage()=false, want true")
	}
}

func TestCORE066(t *testing.T) {
	link := "https://api.getgist.com/contacts?page=2"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":null,"page":{"next":"`+link+`"}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertEqual(t, page.Pages, map[string]any{"next": link})
	if !page.HasNextPage() {
		t.Fatal("HasNextPage()=false, want true")
	}
}

func TestCORE067(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[]}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Pages) != 0 {
		t.Fatalf("Pages=%#v, want empty", page.Pages)
	}
	if page.HasNextPage() {
		t.Fatal("HasNextPage()=true, want false")
	}
	next, err := page.NextPage(context.Background())
	if err != nil || next != nil {
		t.Fatalf("NextPage=%v err=%v, want nil nil", next, err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE068(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{"next":""}}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{"next":123}}`)
		default:
			writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{"next":"https://api.getgist.com/contacts?page=2"}}`)
		}
	})
	client := mustListClient(t, server.URL())
	want := []bool{false, false, true}
	for i, expected := range want {
		page, err := client.Contacts.List(context.Background())
		if err != nil {
			t.Fatalf("List %d: %v", i, err)
		}
		if page.HasNextPage() != expected {
			t.Fatalf("case %d: HasNextPage()=%t, want %t", i, page.HasNextPage(), expected)
		}
		if i == 0 {
			next, err := page.NextPage(context.Background())
			if err != nil || next != nil {
				t.Fatalf("empty next: NextPage=%v err=%v, want nil nil", next, err)
			}
		}
	}
	if server.Count() != 3 {
		t.Fatalf("requests=%d, want 3", server.Count())
	}
}

func TestCORE069(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	next, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if next == nil || next.Len() != 1 || next.At(0)["id"] != jsonNumber("2") {
		t.Fatalf("next=%#v", next)
	}
	if next.HasNextPage() {
		t.Fatal("next.HasNextPage()=true, want false")
	}
	if again, err := next.NextPage(context.Background()); err != nil || again != nil {
		t.Fatalf("next.NextPage=%v err=%v, want nil nil", again, err)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != "/contacts?page=2" {
		t.Fatalf("second request=%#v", requests[1])
	}
	if len(requests[1].Body) != 0 || requests[1].Header.Get("Content-Type") != "" {
		t.Fatalf("GET next page body=%q content-type=%q", requests[1].Body, requests[1].Header.Get("Content-Type"))
	}
}

func TestCORE070(t *testing.T) {
	filter := []any{map[string]any{"key": "state", "operator": "=", "value": "open"}}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1}],"pages":{"next":"/conversations/search?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Conversations.Search(context.Background(), filter)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	next, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if next == nil || next.Len() != 1 || next.At(0)["id"] != jsonNumber("2") {
		t.Fatalf("next=%#v", next)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2 POSTs", requests)
	}
	for _, request := range requests {
		if request.Method != http.MethodPost {
			t.Fatalf("method=%q, want POST", request.Method)
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("content-type=%q", request.Header.Get("Content-Type"))
		}
		var body any
		if err := decodeJSONInto(request.Body, &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		assertEqual(t, body, map[string]any{"filter_query": []any{map[string]any{"key": "state", "operator": "=", "value": "open"}}})
	}
	if requests[1].RequestURI != "/conversations/search?page=2" {
		t.Fatalf("second URI=%q", requests[1].RequestURI)
	}
}

func TestCORE071(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"name":"Ada"}],"pages":{"next":"https://api.getgist.com/contacts?page=2"}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, text := range []string{fmt.Sprint(page), fmt.Sprintf("%#v", page)} {
		if !strings.Contains(text, "size=1") || !strings.Contains(text, "next_page=true") {
			t.Fatalf("representation=%q must contain size=1 and next_page=true", text)
		}
		if strings.Contains(text, "Ada") {
			t.Fatalf("representation=%q must not include records", text)
		}
	}
}

func TestCORE072(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1},{"id":2}],"pages":{"next":"/contacts?page=2"}}`)
		case "page=2":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":3}],"pages":{"next":"/contacts?page=3"}}`)
		case "page=3":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":4}],"pages":{}}`)
		default:
			t.Errorf("unexpected query %q", r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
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
	assertEqual(t, ids, []any{jsonNumber("1"), jsonNumber("2"), jsonNumber("3"), jsonNumber("4")})
	var uris []string
	for _, request := range server.Requests() {
		uris = append(uris, request.RequestURI)
	}
	assertEqual(t, uris, []string{"/contacts", "/contacts?page=2", "/contacts?page=3"})
}

func TestCORE073(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "" {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	pager := page.Pager()
	if server.Count() != 1 {
		t.Fatalf("requests=%d before iteration, want 1", server.Count())
	}
	first, err := pager.Next(context.Background())
	if err != nil || first["id"] != jsonNumber("1") {
		t.Fatalf("first=%#v err=%v", first, err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d after first record, want 1 (no prefetch)", server.Count())
	}
	second, err := pager.Next(context.Background())
	if err != nil || second["id"] != jsonNumber("2") {
		t.Fatalf("second=%#v err=%v", second, err)
	}
	if server.Count() != 2 {
		t.Fatalf("requests=%d after second record, want 2", server.Count())
	}
	end, err := pager.Next(context.Background())
	if err != nil || end != nil {
		t.Fatalf("end=%#v err=%v, want nil nil", end, err)
	}
}

func TestCORE074(t *testing.T) {
	link := "/contacts?page=2"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "" {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"`+link+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{"next":"`+link+`"}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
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
	assertEqual(t, ids, []any{jsonNumber("1"), jsonNumber("2")})
	if server.Count() != 2 {
		t.Fatalf("requests=%d, want 2 (repeated link not refetched)", server.Count())
	}
}

func TestCORE075(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1,"name":"Support"}],"pages":{"next":"https://api.getgist.com/contacts?page=2"}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page == nil {
		t.Fatal("List returned nil page")
	}
	records := page.Records()
	assertEqual(t, records, []map[string]any{{"id": jsonNumber("1"), "name": "Support"}})
	if !page.HasNextPage() {
		t.Fatal("HasNextPage()=false, want true")
	}
}

func TestCORE076(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if !page.Empty() || len(page.Records()) != 0 || page.HasNextPage() {
		t.Fatalf("page len=%d records=%#v next=%t", page.Len(), page.Records(), page.HasNextPage())
	}
}

func TestCORE077(t *testing.T) {
	link := "https://api.getgist.com/contacts?page=2"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "" {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"`+link+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertEqual(t, second.Records(), []map[string]any{{"id": jsonNumber("2")}})
	if second.HasNextPage() {
		t.Fatal("second.HasNextPage()=true, want false")
	}
	if again, err := second.NextPage(context.Background()); err != nil || again != nil {
		t.Fatalf("second.NextPage=%v err=%v, want nil nil", again, err)
	}
	requests := server.Requests()
	if len(requests) != 2 || requests[1].RequestURI != "/contacts?page=2" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE078(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/contacts" {
			link := "https://api.getgist.com/teams?starting_after=abc&order_by=updated_at"
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"page":{"next":"`+link+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"page":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertEqual(t, second.Records(), []map[string]any{{"id": jsonNumber("2")}})
	requests := server.Requests()
	if len(requests) != 2 || requests[1].RequestURI != "/teams?starting_after=abc&order_by=updated_at" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE079(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/contacts" {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"https://evil.example/teams?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertEqual(t, second.Records(), []map[string]any{{"id": jsonNumber("2")}})
	requests := server.Requests()
	if len(requests) != 2 || requests[1].RequestURI != "/teams?page=2" {
		t.Fatalf("requests=%#v", requests)
	}
	if requests[1].Host == "evil.example" || strings.Contains(requests[1].Host, "evil.example") {
		t.Fatalf("followed foreign host: %#v", requests[1].Host)
	}
}

func TestCORE080(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=2"}}`)
		case "page=2":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{"next":"/contacts?page=3"}}`)
		case "page=3":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":3}],"pages":{}}`)
		default:
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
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
	assertEqual(t, ids, []any{jsonNumber("1"), jsonNumber("2"), jsonNumber("3")})
	if server.Count() != 3 {
		t.Fatalf("requests=%d, want 3", server.Count())
	}
}

func TestCORE081(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=a"}}`)
		case "page=a":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{"next":"/contacts?page=b"}}`)
		case "page=b":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":3}],"pages":{"next":"/contacts?page=a"}}`)
		default:
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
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
	assertEqual(t, ids, []any{jsonNumber("1"), jsonNumber("2"), jsonNumber("3")})
	requests := server.Requests()
	if len(requests) != 3 {
		t.Fatalf("requests=%#v, want initial + page_a + page_b once", requests)
	}
	queries := map[string]int{}
	for _, request := range requests {
		queries[request.RawQuery]++
	}
	if queries["page=a"] != 1 || queries["page=b"] != 1 {
		t.Fatalf("queries=%#v", queries)
	}
}

func runLinkResolutionCase(t *testing.T, link, expectedRequestURI string) {
	t.Helper()
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":`+mustJSONString(t, link)+`}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage(%q): %v", link, err)
	}
	assertEqual(t, second.Records(), []map[string]any{{"id": jsonNumber("2")}})
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != expectedRequestURI {
		t.Fatalf("follow link %q: request=%#v, want GET %s", link, requests[1], expectedRequestURI)
	}
}

func TestCORE082(t *testing.T) { runLinkResolutionCase(t, "@evil.com/x", "/@evil.com/x") }
func TestCORE083(t *testing.T) { runLinkResolutionCase(t, ".evil.com/x", "/.evil.com/x") }
func TestCORE084(t *testing.T) { runLinkResolutionCase(t, "evil", "/evil") }
func TestCORE085(t *testing.T) { runLinkResolutionCase(t, "x/../@evil.com", "/x/../@evil.com") }
func TestCORE086(t *testing.T) {
	runLinkResolutionCase(t, "https://evil.com/teams?page=2", "/teams?page=2")
}
func TestCORE087(t *testing.T) { runLinkResolutionCase(t, "//evil.com/x", "/x") }

func runInvalidLinkCase(t *testing.T, link string) {
	t.Helper()
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{"next":`+mustJSONString(t, link)+`}}`)
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	next, err := page.NextPage(context.Background())
	if err == nil {
		t.Fatalf("NextPage(%q) returned %#v, want Error", link, next)
	}
	if !strings.Contains(err.Error(), "Invalid pagination link") {
		t.Fatalf("error=%q, want Invalid pagination link", err.Error())
	}
	if strings.Contains(err.Error(), "tok") {
		t.Fatalf("error leaks token: %q", err.Error())
	}
	var baseErr *gist.Error
	if !errors.As(err, &baseErr) {
		t.Fatalf("error %T must be SDK Error", err)
	}
	var apiErr *gist.APIError
	if errors.As(err, &apiErr) {
		t.Fatalf("invalid link error must not be APIError: %T", err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want initial request only", server.Count())
	}
}

func TestCORE088(t *testing.T) { runInvalidLinkCase(t, "mailto:x") }
func TestCORE089(t *testing.T) { runInvalidLinkCase(t, "evil.com:80/x") }
func TestCORE090(t *testing.T) { runInvalidLinkCase(t, "ftp://api.getgist.com/teams") }
func TestCORE091(t *testing.T) { runInvalidLinkCase(t, "http://exa mple.com/teams") }

func mustListClient(t *testing.T, baseURL string) *gist.Client {
	t.Helper()
	client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func mustJSONString(t *testing.T, value string) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return string(encoded)
}

func decodeJSONInto(data []byte, target any) error {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	return decoder.Decode(target)
}
