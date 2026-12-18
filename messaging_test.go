package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func messagingOne(t *testing.T, server *captureServer, method, requestURI string) recordedRequest {
	t.Helper()
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%#v, want one %s %s", requests, method, requestURI)
	}
	request := requests[0]
	if request.Method != method || request.RequestURI != requestURI {
		t.Fatalf("request=%s %s, want %s %s", request.Method, request.RequestURI, method, requestURI)
	}
	return request
}

func messagingJSONBody(t *testing.T, request recordedRequest, wantJSON string) {
	t.Helper()
	if contentType := request.Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type=%q, want application/json", contentType)
	}
	assertEqual(t, decodeBodyJSON(t, request.Body), decodeBodyJSON(t, []byte(wantJSON)))
}

func TestRES101(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":1,"status":"open"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.List(context.Background(), gist.ConversationListParams{Status: "open", Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"status":"open"}]`)
	request := messagingOne(t, server, http.MethodGet, "/conversations?page=2&status=open")
	if len(request.Body) != 0 || request.Header.Get("Content-Type") != "" {
		t.Fatalf("GET sent body=%q Content-Type=%q, want bodyless GET", request.Body, request.Header.Get("Content-Type"))
	}
}

func TestRES102(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Len() != 0 {
		t.Fatalf("Len=%d, want 0", page.Len())
	}
	assertEqual(t, page.Records(), []map[string]any{})
	if page.HasNextPage() {
		t.Fatal("HasNextPage=true, want false")
	}
	messagingOne(t, server, http.MethodGet, "/conversations")
}

func TestRES103(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":[{"id":2}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.List(context.Background(), gist.ConversationListParams{
		StartingAfter: "abc",
		OrderBy:       "updated_at",
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":2}]`)
	messagingOne(t, server, http.MethodGet, "/conversations?order_by=updated_at&starting_after=abc")
}

func TestRES112(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"title":"Help"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"title":"Help"}`)
	messagingOne(t, server, http.MethodGet, "/conversations/5")

	t.Run("maps 404 to NotFoundError", func(t *testing.T) {
		notFoundServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Conversation not found"}]}`)
		})
		notFoundClient := mustNewClient(t, notFoundServer.URL())
		_, err := notFoundClient.Conversations.Find(context.Background(), 9)
		var notFound *gist.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("got %T: %v, want NotFoundError", err, err)
		}
		if notFound.Message != "Conversation not found" {
			t.Fatalf("message=%q", notFound.Message)
		}
		if notFoundServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", notFoundServer.Count())
		}
	})
}

func TestRES113(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, "", " "} {
		_, err := client.Conversations.Find(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	for _, id := range []any{".", ".."} {
		_, err := client.Conversations.Find(context.Background(), id)
		requireArgError(t, err, "id is invalid")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES114(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"conversation":{"id":3,"subject":"Help"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Create(context.Background(), gist.ConversationParams{
		Extra: gist.Extra{"subject": "Help"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"subject":"Help"}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations")
	messagingJSONBody(t, request, `{"subject":"Help"}`)

	t.Run("preserves extra zero false and null", func(t *testing.T) {
		extraServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"conversation":{"id":4}}`)
		})
		extraClient := mustNewClient(t, extraServer.URL())
		extra := gist.Extra{
			"subject":  "Help",
			"flag":     false,
			"zero":     0,
			"nullable": nil,
			"nested":   map[string]any{"enabled": false, "count": jsonNumber("0"), "note": nil},
		}
		if _, err := extraClient.Conversations.Create(context.Background(), gist.ConversationParams{Extra: extra}); err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := messagingOne(t, extraServer, http.MethodPost, "/conversations")
		messagingJSONBody(t, request, `{"subject":"Help","flag":false,"zero":0,"nullable":null,"nested":{"enabled":false,"count":0,"note":null}}`)
		if len(extra) != 5 || extra["flag"] != false || extra["nullable"] != nil {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES115(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"title":"Renamed"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Update(context.Background(), 5, gist.ConversationParams{Title: "Renamed"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"title":"Renamed"}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5")
	messagingJSONBody(t, request, `{"title":"Renamed"}`)
}

func TestRES116(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Conversations.Update(context.Background(), nil, gist.ConversationParams{Title: "x"})
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES117(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"state":"snoozed"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Update(context.Background(), 5, gist.ConversationParams{
		State:       "snoozed",
		SnoozeUntil: 1800000000,
		TeammateID:  9,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"state":"snoozed"}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5")
	messagingJSONBody(t, request, `{"state":"snoozed","snooze_until":1800000000,"teammate_id":9}`)
}

func TestRES118(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Delete(context.Background(), 5)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"deleted":true}`)
	request := messagingOne(t, server, http.MethodDelete, "/conversations/5")
	if len(request.Body) != 0 || request.Header.Get("Content-Type") != "" {
		t.Fatalf("DELETE sent body=%q Content-Type=%q, want bodyless", request.Body, request.Header.Get("Content-Type"))
	}
	_, err = client.Conversations.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid delete, want 1", server.Count())
	}
}

func TestRES119(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"messages":[{"id":11,"body":"Hi"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Conversations.Messages(context.Background(), 5, gist.ConversationMessagesParams{Page: 3})
	if err != nil {
		t.Fatalf("Messages: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":11,"body":"Hi"}]`)
	messagingOne(t, server, http.MethodGet, "/conversations/5/messages?page=3")
}

func TestRES120(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Conversations.Messages(context.Background(), nil)
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES121(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"message":{"id":12,"body":"Hello"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Reply(context.Background(), 5, gist.ConversationParams{Body: "Hello"})
	if err != nil {
		t.Fatalf("Reply: %v", err)
	}
	assertMapJSON(t, got, `{"id":12,"body":"Hello"}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations/5/messages")
	messagingJSONBody(t, request, `{"body":"Hello"}`)
}

func TestRES122(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Conversations.Reply(context.Background(), "", gist.ConversationParams{Body: "Hello"})
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES123(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"message":{"id":12}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Reply(context.Background(), 5, gist.ConversationParams{
		MessageType: "note",
		Body:        "x",
	})
	if err != nil {
		t.Fatalf("Reply: %v", err)
	}
	assertMapJSON(t, got, `{"id":12}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations/5/messages")
	messagingJSONBody(t, request, `{"message_type":"note","body":"x"}`)
}

func TestRES124(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"message":{"id":12}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"message_type": "note", "body": "x"}
	got, err := client.Conversations.Reply(context.Background(), 5, gist.ConversationParams{Extra: extra})
	if err != nil {
		t.Fatalf("Reply: %v", err)
	}
	assertMapJSON(t, got, `{"id":12}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations/5/messages")
	messagingJSONBody(t, request, `{"message_type":"note","body":"x"}`)
	if len(extra) != 2 || extra["message_type"] != "note" {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES125(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"message":{"id":12}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"message_type": "reply", "body": "x"}
	got, err := client.Conversations.Reply(context.Background(), 5, gist.ConversationParams{
		MessageType: "note",
		Extra:       extra,
	})
	if err != nil {
		t.Fatalf("Reply: %v", err)
	}
	assertMapJSON(t, got, `{"id":12}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations/5/messages")
	messagingJSONBody(t, request, `{"message_type":"note","body":"x"}`)
	if extra["message_type"] != "reply" {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES126(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"assignee_id":9}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Assign(context.Background(), 5, gist.ConversationParams{TeammateID: 9})
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"assignee_id":9}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5/assign")
	messagingJSONBody(t, request, `{"teammate_id":9}`)
	_, err = client.Conversations.Assign(context.Background(), nil, gist.ConversationParams{TeammateID: 9})
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid assign, want 1", server.Count())
	}
}

func TestRES127(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"assignee_id":3}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"teammate_id": 9, "assignee_id": 999}
	got, err := client.Conversations.Assign(context.Background(), 5, gist.ConversationParams{
		AssigneeID: 3,
		Extra:      extra,
	})
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"assignee_id":3}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5/assign")
	messagingJSONBody(t, request, `{"teammate_id":9,"assignee_id":3}`)
	if extra["assignee_id"] != 999 {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES128(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"assignee_id":null}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"assignee_id": 4}
	got, err := client.Conversations.Unassign(context.Background(), 5, gist.ConversationParams{
		TeammateID: 9,
		AssigneeID: 3,
		Extra:      extra,
	})
	if err != nil {
		t.Fatalf("Unassign: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"assignee_id":null}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5/assign")
	messagingJSONBody(t, request, `{"teammate_id":9,"assignee_id":null}`)
	if extra["assignee_id"] != 4 {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
	_, err = client.Conversations.Unassign(context.Background(), nil, gist.ConversationParams{TeammateID: 9})
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid unassign, want 1", server.Count())
	}
}

func TestRES129(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"priority":"high"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Prioritize(context.Background(), 5, gist.ConversationParams{Priority: "high"})
	if err != nil {
		t.Fatalf("Prioritize: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"priority":"high"}`)
	request := messagingOne(t, server, http.MethodPatch, "/conversations/5/priority")
	messagingJSONBody(t, request, `{"priority":"high"}`)
	_, err = client.Conversations.Prioritize(context.Background(), nil, gist.ConversationParams{Priority: "high"})
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid prioritize, want 1", server.Count())
	}
}

func TestRES130(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation_count":{"open":4,"closed":2}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Counts(context.Background())
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	assertMapJSON(t, got, `{"open":4,"closed":2}`)
	messagingOne(t, server, http.MethodGet, "/conversations/count")
}

func TestRES131(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation_count":{"Support":3}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.TeamCounts(context.Background())
	if err != nil {
		t.Fatalf("TeamCounts: %v", err)
	}
	assertMapJSON(t, got, `{"Support":3}`)
	messagingOne(t, server, http.MethodGet, "/conversations/count/teams")
}

func TestRES132(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation_count":{"Ada":5}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.TeammateCounts(context.Background())
	if err != nil {
		t.Fatalf("TeammateCounts: %v", err)
	}
	assertMapJSON(t, got, `{"Ada":5}`)
	messagingOne(t, server, http.MethodGet, "/conversations/count/teammates")
}

// This Ruby fixture checks literal pass-through. See TestEventIdentifiersAndConversationTags for live API inputs.
func TestRES133(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"tags":[{"id":1,"name":"billing"}]}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Tag(context.Background(), 5, gist.ConversationParams{Extra: gist.Extra{"tags": []string{"billing"}}})
	if err != nil {
		t.Fatalf("Tag: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"tags":[{"id":1,"name":"billing"}]}`)
	request := messagingOne(t, server, http.MethodPost, "/conversations/5/tags")
	messagingJSONBody(t, request, `{"tags":["billing"]}`)
	_, err = client.Conversations.Tag(context.Background(), nil, gist.ConversationParams{Tags: "x"})
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid tag, want 1", server.Count())
	}
}

func TestRES134(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversation":{"id":5,"tags":[]}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.Untag(context.Background(), 5, gist.ConversationParams{
		MessageID: 1,
		TagID:     2,
	})
	if err != nil {
		t.Fatalf("Untag: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"tags":[]}`)
	request := messagingOne(t, server, http.MethodDelete, "/conversations/5/tags")
	messagingJSONBody(t, request, `{"message_id":1,"tag_id":2}`)
	_, err = client.Conversations.Untag(context.Background(), nil, gist.ConversationParams{TagID: 2})
	requireArgError(t, err, "id is required")
	if server.Count() != 1 {
		t.Fatalf("requests=%d after invalid untag, want 1", server.Count())
	}
}

func TestRES203(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"events":[{"id":1,"name":"signup"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Events.List(context.Background(), gist.EventListParams{EventType: "all", Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"signup"}]`)
	messagingOne(t, server, http.MethodGet, "/events?event_type=all&page=2")
}

func TestRES204(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"events":[],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Events.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[]`)
	messagingOne(t, server, http.MethodGet, "/events")
}

// This Ruby fixture checks literal pass-through. See TestEventIdentifiersAndConversationTags for live API inputs.
func TestRES205(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"event":{"id":8,"event_name":"signup"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Events.Track(context.Background(), gist.EventParams{EventName: "signup", Extra: gist.Extra{"contact_id": 5}})
	if err != nil {
		t.Fatalf("Track: %v", err)
	}
	assertMapJSON(t, got, `{"id":8,"event_name":"signup"}`)
	request := messagingOne(t, server, http.MethodPost, "/events")
	messagingJSONBody(t, request, `{"event_name":"signup","contact_id":5}`)
}

func TestRES280(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tags":[{"id":1,"name":"VIP"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Tags.List(context.Background(), gist.TagListParams{Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"VIP"}]`)
	messagingOne(t, server, http.MethodGet, "/tags?page=2")
}

func TestRES281(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"tag":{"id":4,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tags.Create(context.Background(), gist.TagParams{Name: "VIP"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":4,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"name":"VIP"}`)
}

func TestRES282(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, name := range []string{" ", "", "\t\n"} {
		_, err := client.Tags.Create(context.Background(), gist.TagParams{Name: name})
		requireArgError(t, err, "name is required")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES283(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tags.Update(context.Background(), 5, gist.TagParams{Name: "VIP"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"id":5,"name":"VIP"}`)
}

func TestRES284(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.Update(context.Background(), nil, gist.TagParams{Name: "VIP"})
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES285(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.Update(context.Background(), 5, gist.TagParams{Name: " "})
	requireArgError(t, err, "name is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES286(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tags.TagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []map[string]any{{"email": "a@x.com"}},
		ID:       5,
	})
	if err != nil {
		t.Fatalf("TagContacts: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"name":"VIP","contacts":[{"email":"a@x.com"}],"id":5}`)
}

func TestRES287(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tags.TagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []any{map[string]any{"email": "a@x.com"}},
	})
	if err != nil {
		t.Fatalf("TagContacts: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"name":"VIP","contacts":[{"email":"a@x.com"}]}`)
}

func TestRES288(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.TagContacts(context.Background(), gist.TagContactsParams{
		Name:     "a",
		Contacts: []map[string]any{},
	})
	requireArgError(t, err, "contacts must be a non-empty array")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES289(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.TagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []any{"a@x.com"},
	})
	requireArgError(t, err, "each contact must be a map")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES290(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.TagContacts(context.Background(), gist.TagContactsParams{
		Name:     " ",
		Contacts: []map[string]any{{"email": "a@x.com"}},
	})
	requireArgError(t, err, "name is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES291(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact := map[string]any{"email": "a@x.com"}
	got, err := client.Tags.UntagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []map[string]any{contact},
		ID:       5,
	})
	if err != nil {
		t.Fatalf("UntagContacts: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"name":"VIP","contacts":[{"email":"a@x.com","untag":true}],"id":5}`)
	if len(contact) != 1 || contact["email"] != "a@x.com" {
		t.Fatalf("caller contact mutated: %#v", contact)
	}

	t.Run("preserves contact values in copies", func(t *testing.T) {
		copyServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
		})
		copyClient := mustNewClient(t, copyServer.URL())
		contact := map[string]any{"email": "a@x.com", "untag": false, "active": false, "zero": 0, "note": nil}
		_, err := copyClient.Tags.UntagContacts(context.Background(), gist.TagContactsParams{
			Name:     "VIP",
			Contacts: []map[string]any{contact},
		})
		if err != nil {
			t.Fatalf("UntagContacts: %v", err)
		}
		request := messagingOne(t, copyServer, http.MethodPost, "/tags")
		messagingJSONBody(t, request, `{"name":"VIP","contacts":[{"email":"a@x.com","untag":true,"active":false,"zero":0,"note":null}]}`)
		if contact["untag"] != false || contact["active"] != false || contact["zero"] != 0 || contact["note"] != nil {
			t.Fatalf("caller contact mutated: %#v", contact)
		}
	})
}

func TestRES292(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"name":"VIP"}}`)
	})
	client := mustNewClient(t, server.URL())
	first := map[string]any{"email": "a@x.com"}
	second := map[string]any{"email": "b@x.com"}
	got, err := client.Tags.UntagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []map[string]any{first, second},
	})
	if err != nil {
		t.Fatalf("UntagContacts: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"VIP"}`)
	request := messagingOne(t, server, http.MethodPost, "/tags")
	messagingJSONBody(t, request, `{"name":"VIP","contacts":[{"email":"a@x.com","untag":true},{"email":"b@x.com","untag":true}]}`)
	for _, contact := range []map[string]any{first, second} {
		if _, exists := contact["untag"]; exists {
			t.Fatalf("caller contact mutated: %#v", contact)
		}
	}
}

func TestRES293(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.UntagContacts(context.Background(), gist.TagContactsParams{
		Name:     "a",
		Contacts: "x",
	})
	requireArgError(t, err, "contacts must be a non-empty array")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES294(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.UntagContacts(context.Background(), gist.TagContactsParams{
		Name:     "VIP",
		Contacts: []any{"a@x.com"},
	})
	requireArgError(t, err, "each contact must be a map")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES295(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tag":{"id":5,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tags.Delete(context.Background(), 5)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"deleted":true}`)
	request := messagingOne(t, server, http.MethodDelete, "/tags/5")
	if len(request.Body) != 0 || request.Header.Get("Content-Type") != "" {
		t.Fatalf("DELETE sent body=%q Content-Type=%q, want bodyless", request.Body, request.Header.Get("Content-Type"))
	}
}

func TestRES296(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tags.Delete(context.Background(), "")
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES297(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teammates":[{"id":3,"name":"Ada"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Teammates.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":3,"name":"Ada"}]`)
	if page.HasNextPage() {
		t.Fatal("HasNextPage=true, want false")
	}
	messagingOne(t, server, http.MethodGet, "/teammates")
}

func TestRES298(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teammate":{"id":5,"name":"Ada"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teammates.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"Ada"}`)
	messagingOne(t, server, http.MethodGet, "/teammates/5")
}

func TestRES299(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Teammates.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES300(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Teammates.Find(context.Background(), " ")
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES301(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teammate":{"id":"a/b"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teammates.Find(context.Background(), "a/b")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"a/b"}`)
	messagingOne(t, server, http.MethodGet, "/teammates/a%2Fb")
}

func TestRES302(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teammate":{"id":5,"email":"a@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teammates.FindBy(context.Background(), gist.TeammateLookup{Email: "a@example.com"})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"email":"a@example.com"}`)
	messagingOne(t, server, http.MethodGet, "/teammates?email=a%40example.com")
}

func TestRES303(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Couldn't find Teammate"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Teammates.FindBy(context.Background(), gist.TeammateLookup{Email: "missing@example.com"})
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Message != "Couldn't find Teammate" {
		t.Fatalf("message=%q", notFound.Message)
	}
	messagingOne(t, server, http.MethodGet, "/teammates?email=missing%40example.com")
}

func TestRES304(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.TeammateLookup{{}, {Email: ""}, {Email: "   "}} {
		_, err := client.Teammates.FindBy(context.Background(), lookup)
		requireArgError(t, err, "email must not be blank")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES305(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teams":[{"id":1,"name":"Support"}],"pages":{"next":"https://api.getgist.com/teams?page=2"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Teams.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Support"}]`)
	if !page.HasNextPage() {
		t.Fatal("HasNextPage=false, want true")
	}
	messagingOne(t, server, http.MethodGet, "/teams")
}

func TestRES306(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"team":{"id":5,"name":"Support"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teams.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"Support"}`)
	messagingOne(t, server, http.MethodGet, "/teams/5")
}

func TestRES307(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":5,"name":"Support"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teams.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"Support"}`)
	messagingOne(t, server, http.MethodGet, "/teams/5")
}

func TestRES308(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Teams.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES309(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{" ", ""} {
		_, err := client.Teams.Find(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES310(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"team":{"id":"a/b"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Teams.Find(context.Background(), "a/b")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"a/b"}`)
	messagingOne(t, server, http.MethodGet, "/teams/a%2Fb")
}

func TestRES027(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"campaigns":[{"id":1,"name":"Launch"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Campaigns.List(context.Background(), gist.CampaignListParams{Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Launch"}]`)
	messagingOne(t, server, http.MethodGet, "/campaigns?page=2")
}

func TestRES028(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"campaign":{"id":9,"name":"Launch"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Campaigns.Find(context.Background(), 9)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":9,"name":"Launch"}`)
	messagingOne(t, server, http.MethodGet, "/campaigns/9")
}

func TestRES029(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":39,"email":"a@x.com"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Campaigns.Subscribe(context.Background(), 39, gist.CampaignParams{Email: "a@x.com"})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":39,"email":"a@x.com"}`)
	request := messagingOne(t, server, http.MethodPost, "/campaigns")
	messagingJSONBody(t, request, `{"email":"a@x.com","id":39}`)

	t.Run("returns 200 errors body unchanged", func(t *testing.T) {
		errorServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["Nope"]}`)
		})
		errorClient := mustNewClient(t, errorServer.URL())
		got, err := errorClient.Campaigns.Subscribe(context.Background(), 39, gist.CampaignParams{Email: "a@x.com"})
		if err != nil {
			t.Fatalf("Subscribe: %v", err)
		}
		assertMapJSON(t, got, `{"errors":["Nope"]}`)
		if errorServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", errorServer.Count())
		}
	})
}

func TestRES030(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":39,"email":"a@x.com"}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"email": "a@x.com", "id": 999}
	got, err := client.Campaigns.Subscribe(context.Background(), 39, gist.CampaignParams{Extra: extra})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":39,"email":"a@x.com"}`)
	request := messagingOne(t, server, http.MethodPost, "/campaigns")
	messagingJSONBody(t, request, `{"email":"a@x.com","id":39}`)
	if extra["id"] != 999 {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES031(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":3,"email":"a@example.com","unsubscribed":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Campaigns.Unsubscribe(context.Background(), 3, gist.CampaignParams{Email: "a@example.com"})
	if err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"email":"a@example.com","unsubscribed":true}`)
	request := messagingOne(t, server, http.MethodPost, "/campaigns")
	messagingJSONBody(t, request, `{"email":"a@example.com","id":3,"unsubscribed":true}`)
}

func TestRES032(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":3}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"email": "a@example.com", "id": 999, "unsubscribed": false}
	got, err := client.Campaigns.Unsubscribe(context.Background(), 3, gist.CampaignParams{Extra: extra})
	if err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":3}`)
	request := messagingOne(t, server, http.MethodPost, "/campaigns")
	messagingJSONBody(t, request, `{"email":"a@example.com","id":3,"unsubscribed":true}`)
	if extra["id"] != 999 || extra["unsubscribed"] != false {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES033(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	checks := []func() error{
		func() error { _, err := client.Campaigns.Find(context.Background(), nil); return err },
		func() error { _, err := client.Campaigns.Find(context.Background(), " "); return err },
		func() error {
			_, err := client.Campaigns.Subscribe(context.Background(), nil, gist.CampaignParams{Email: "a@x.com"})
			return err
		},
		func() error {
			_, err := client.Campaigns.Unsubscribe(context.Background(), nil, gist.CampaignParams{Email: "a@x.com"})
			return err
		},
		func() error {
			_, err := client.Campaigns.Unsubscribe(context.Background(), " ", gist.CampaignParams{Email: "a@x.com"})
			return err
		},
	}
	for index, check := range checks {
		requireArgError(t, check(), "id is required")
		if server.Count() != 0 {
			t.Fatalf("check %d made %d requests, want 0", index, server.Count())
		}
	}
}

func TestRES206(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"forms":[{"id":3,"title":"Contact us"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Forms.List(context.Background(), gist.FormListParams{Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":3,"title":"Contact us"}]`)
	messagingOne(t, server, http.MethodGet, "/forms?page=2")
}

func TestRES207(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"form":{"id":12,"title":"Contact us"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Forms.Find(context.Background(), 12)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":12,"title":"Contact us"}`)
	messagingOne(t, server, http.MethodGet, "/forms?form_id=12")
}

func TestRES208(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"form":{"id":"abc 1"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Forms.Find(context.Background(), "abc 1")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"abc 1"}`)
	messagingOne(t, server, http.MethodGet, "/forms?form_id=abc+1")
}

func TestRES209(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"form_subscriptions":[{"id":101,"email":"a@x.com"}],"page":{"next":"https://api.getgist.com/forms/5/submissions?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"form_subscriptions":[{"id":102,"email":"b@x.com"}]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Forms.Submissions(context.Background(), 5)
	if err != nil {
		t.Fatalf("Submissions: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":101,"email":"a@x.com"}]`)
	if !page.HasNextPage() {
		t.Fatal("HasNextPage=false, want true")
	}
	next, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if next == nil {
		t.Fatal("NextPage returned nil")
	}
	assertRecordsJSON(t, next.Records(), `[{"id":102,"email":"b@x.com"}]`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/forms/5/submissions" {
		t.Fatalf("first request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != "/forms/5/submissions?page=2" {
		t.Fatalf("second request=%#v", requests[1])
	}
}

func TestRES210(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"form_subscriptions":[{"id":101}]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Forms.Submissions(context.Background(), 5, gist.FormSubmissionListParams{PerPage: 10})
	if err != nil {
		t.Fatalf("Submissions: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":101}]`)
	messagingOne(t, server, http.MethodGet, "/forms/5/submissions?per_page=10")
}

func TestRES211(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":101,"email":"a@x.com"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Forms.Subscribe(context.Background(), 5, gist.FormSubscribeParams{
		Extra: gist.Extra{"email": "a@x.com"},
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":101,"email":"a@x.com"}`)
	request := messagingOne(t, server, http.MethodPost, "/forms/5/subscribe")
	messagingJSONBody(t, request, `{"email":"a@x.com"}`)

	t.Run("returns 200 errors body unchanged", func(t *testing.T) {
		errorServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["Nope"]}`)
		})
		errorClient := mustNewClient(t, errorServer.URL())
		got, err := errorClient.Forms.Subscribe(context.Background(), 5, gist.FormSubscribeParams{
			Extra: gist.Extra{"email": "a@x.com"},
		})
		if err != nil {
			t.Fatalf("Subscribe: %v", err)
		}
		assertMapJSON(t, got, `{"errors":["Nope"]}`)
		if errorServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", errorServer.Count())
		}
	})
}

func TestRES212(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	checks := []func() error{
		func() error { _, err := client.Forms.Find(context.Background(), nil); return err },
		func() error { _, err := client.Forms.Find(context.Background(), " "); return err },
		func() error {
			_, err := client.Forms.Subscribe(context.Background(), nil, gist.FormSubscribeParams{Extra: gist.Extra{"email": "a@x.com"}})
			return err
		},
		func() error { _, err := client.Forms.Submissions(context.Background(), nil); return err },
	}
	for index, check := range checks {
		requireArgError(t, check(), "id is required")
		if server.Count() != 0 {
			t.Fatalf("check %d made %d requests, want 0", index, server.Count())
		}
	}
}

func TestRES257(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"segments":[{"id":1,"name":"Active"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Segments.List(context.Background(), gist.SegmentListParams{
		Page:         2,
		PerPage:      10,
		IncludeCount: true,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Active"}]`)
	messagingOne(t, server, http.MethodGet, "/segments?include_count=true&page=2&per_page=10")
}

func TestRES258(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"segment":{"id":7,"name":"Active"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Segments.Find(context.Background(), 7, gist.SegmentFindParams{IncludeCount: true})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":7,"name":"Active"}`)
	messagingOne(t, server, http.MethodGet, "/segments/7?include_count=true")
}

func TestRES259(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusUnauthorized, `{"message":"Unauthorized"}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Segments.List(context.Background())
	var authErr *gist.AuthenticationError
	if !errors.As(err, &authErr) {
		t.Fatalf("got %T: %v, want AuthenticationError", err, err)
	}
	if authErr.Status != http.StatusUnauthorized || authErr.Message != "Unauthorized" {
		t.Fatalf("status=%d message=%q", authErr.Status, authErr.Message)
	}
	messagingOne(t, server, http.MethodGet, "/segments")
}

func TestRES260(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, " "} {
		_, err := client.Segments.Find(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES272(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"subscription_types":[{"id":1,"name":"Newsletter"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.SubscriptionTypes.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Newsletter"}]`)
	messagingOne(t, server, http.MethodGet, "/subscription_types")
}

func TestRES273(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"subscription_type":{"id":5,"name":"Newsletter"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.SubscriptionTypes.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":5,"name":"Newsletter"}`)
	messagingOne(t, server, http.MethodGet, "/subscription_types/5")
}

func TestRES274(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.SubscriptionTypes.Subscribe(context.Background(), 5, gist.SubscriptionTypeParams{Email: "a@x.com"})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	request := messagingOne(t, server, http.MethodPost, "/subscription_types/5")
	messagingJSONBody(t, request, `{"email":"a@x.com","subscribed_status":true}`)

	t.Run("returns 200 errors body unchanged", func(t *testing.T) {
		errorServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["Nope"]}`)
		})
		errorClient := mustNewClient(t, errorServer.URL())
		got, err := errorClient.SubscriptionTypes.Subscribe(context.Background(), 5, gist.SubscriptionTypeParams{Email: "a@x.com"})
		if err != nil {
			t.Fatalf("Subscribe: %v", err)
		}
		assertMapJSON(t, got, `{"errors":["Nope"]}`)
		if errorServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", errorServer.Count())
		}
	})
}

func TestRES275(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	})
	client := mustNewClient(t, server.URL())
	first, err := client.SubscriptionTypes.Subscribe(context.Background(), 5, gist.SubscriptionTypeParams{Email: "a@x.com"})
	if err != nil {
		t.Fatalf("Subscribe keyword: %v", err)
	}
	second, err := client.SubscriptionTypes.Subscribe(context.Background(), 5, gist.SubscriptionTypeParams{
		Extra: gist.Extra{"email": "a@x.com"},
	})
	if err != nil {
		t.Fatalf("Subscribe map: %v", err)
	}
	assertMapJSON(t, first, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	assertMapJSON(t, second, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	for _, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != "/subscription_types/5" {
			t.Fatalf("request=%#v, want POST /subscription_types/5", request)
		}
		messagingJSONBody(t, request, `{"email":"a@x.com","subscribed_status":true}`)
	}
}

func TestRES276(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.SubscriptionTypes.Subscribe(context.Background(), 5, gist.SubscriptionTypeParams{
		Email:            "a@x.com",
		SubscribedStatus: false,
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":77,"email":"a@x.com","subscribed_status":true}`)
	request := messagingOne(t, server, http.MethodPost, "/subscription_types/5")
	messagingJSONBody(t, request, `{"email":"a@x.com","subscribed_status":true}`)
}

func TestRES277(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":77,"email":"a@x.com","subscribed_status":false}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.SubscriptionTypes.Unsubscribe(context.Background(), 5, gist.SubscriptionTypeParams{Email: "a@x.com"})
	if err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":77,"email":"a@x.com","subscribed_status":false}`)
	request := messagingOne(t, server, http.MethodPost, "/subscription_types/5")
	messagingJSONBody(t, request, `{"email":"a@x.com","subscribed_status":false}`)
}

func TestRES278(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":77,"email":"a@x.com","subscribed_status":false}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.SubscriptionTypes.Unsubscribe(context.Background(), 5, gist.SubscriptionTypeParams{
		Email:            "a@x.com",
		SubscribedStatus: true,
	})
	if err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	assertMapJSON(t, got, `{"id":77,"email":"a@x.com","subscribed_status":false}`)
	request := messagingOne(t, server, http.MethodPost, "/subscription_types/5")
	messagingJSONBody(t, request, `{"email":"a@x.com","subscribed_status":false}`)
}

func TestRES279(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	checks := []func() error{
		func() error { _, err := client.SubscriptionTypes.Find(context.Background(), nil); return err },
		func() error { _, err := client.SubscriptionTypes.Find(context.Background(), " "); return err },
		func() error {
			_, err := client.SubscriptionTypes.Subscribe(context.Background(), nil, gist.SubscriptionTypeParams{Email: "a@x.com"})
			return err
		},
		func() error {
			_, err := client.SubscriptionTypes.Unsubscribe(context.Background(), nil, gist.SubscriptionTypeParams{Email: "a@x.com"})
			return err
		},
	}
	for index, check := range checks {
		requireArgError(t, check(), "id is required")
		if server.Count() != 0 {
			t.Fatalf("check %d made %d requests, want 0", index, server.Count())
		}
	}
}

func TestExplicitZeroMessagingValuesOverrideExtra(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	index, epoch := 0, int64(0)
	if _, err := client.Campaigns.Subscribe(ctx, 3, gist.CampaignParams{
		StartingEmailIndex: &index, Extra: gist.Extra{"starting_email_index": 2},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Events.Track(ctx, gist.EventParams{
		OccurredAt: &epoch, Extra: gist.Extra{"occurred_at": 1},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Forms.Subscribe(ctx, 4, gist.FormSubscribeParams{
		SubmittedAt: &epoch, Extra: gist.Extra{"submitted_at": 1},
	}); err != nil {
		t.Fatal(err)
	}
	requests := server.Requests()
	messagingJSONBody(t, requests[0], `{"id":3,"starting_email_index":0}`)
	messagingJSONBody(t, requests[1], `{"occurred_at":0}`)
	messagingJSONBody(t, requests[2], `{"submitted_at":0}`)
}

func TestEventIdentifiersAndConversationTags(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	for _, event := range []gist.EventParams{
		{EventName: "signup", ID: 5, Properties: map[string]any{"trial": false}},
		{EventName: "signup", UserID: "u1"},
		{EventName: "signup", Email: "a@example.com"},
	} {
		if _, err := client.Events.Track(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := client.Conversations.Tag(ctx, 5, gist.ConversationParams{Tags: "billing,trial", MessageID: 4}); err != nil {
		t.Fatal(err)
	}
	requests := server.Requests()
	messagingJSONBody(t, requests[0], `{"event_name":"signup","id":5,"properties":{"trial":false}}`)
	messagingJSONBody(t, requests[1], `{"event_name":"signup","user_id":"u1"}`)
	messagingJSONBody(t, requests[2], `{"event_name":"signup","email":"a@example.com"}`)
	messagingJSONBody(t, requests[3], `{"tags":"billing,trial","message_id":4}`)
}
