package gist_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

func exampleJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func exampleClient(handler http.HandlerFunc) (*gist.Client, func()) {
	server := httptest.NewServer(handler)
	client, err := gist.NewClient("test-token", gist.WithBaseURL(server.URL), gist.WithMaxRetries(0))
	if err != nil {
		server.Close()
		panic(err)
	}
	return client, server.Close
}

func examplePagedContactsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("page") {
	case "":
		exampleJSON(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=2"}}`)
	case "2":
		exampleJSON(w, http.StatusOK, `{"contacts":[{"id":2}],"pages":{}}`)
	default:
		http.NotFound(w, r)
	}
}

func Example() {
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/contacts":
			exampleJSON(w, http.StatusCreated, `{"contact":{"id":42,"email":"ada@example.com"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/contacts":
			exampleJSON(w, http.StatusOK, `{"contacts":[{"email":"ada@example.com"}],"pages":{}}`)
		default:
			http.NotFound(w, r)
		}
	}
	client, closeServer := exampleClient(handler)
	defer closeServer()
	ctx := context.Background()

	contact, err := client.Contacts.Create(ctx, gist.ContactParams{
		Email: "ada@example.com",
		Name:  "Ada Lovelace",
	})
	if err != nil {
		panic(err)
	}
	id, err := contact["id"].(json.Number).Int64()
	if err != nil {
		panic(err)
	}
	fmt.Println(id)

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 50})
	if err != nil {
		panic(err)
	}
	for _, record := range page.Items {
		fmt.Println(record["email"])
	}
	// Output:
	// 42
	// ada@example.com
}

func ExampleNewClient() {
	client, err := gist.NewClient(
		"Bearer your-token",
		gist.WithBaseURL("https://api.getgist.com/"),
		gist.WithOpenTimeout(5*time.Second),
		gist.WithReadTimeout(30*time.Second),
		gist.WithMaxRetries(2),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(client.BaseURL())
	fmt.Println(client)
	// Output:
	// https://api.getgist.com
	// gist.Client{base_url="https://api.getgist.com"}
}

func ExampleContacts_FindBy() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("email") != "ada@example.com" {
			http.Error(w, "unexpected lookup", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"contact":{"id":42,"email":"ada@example.com"}}`)
	})
	defer closeServer()

	contact, err := client.Contacts.FindBy(context.Background(), gist.ContactLookup{Email: "ada@example.com"})
	if err != nil {
		panic(err)
	}
	fmt.Println(contact["id"], contact["email"])
	// Output: 42 ada@example.com
}

func ExampleContacts_Create_extra() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		company, hasCompany := body["company_id"]
		tags, hasTags := body["tags"].([]any)
		if !hasCompany || company != nil || !hasTags || len(tags) != 0 {
			http.Error(w, "expected explicit null company_id and empty tags", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusCreated, `{"contact":{"id":42}}`)
	})
	defer closeServer()

	contact, err := client.Contacts.Create(context.Background(), gist.ContactParams{
		ID:    42,
		Extra: gist.Extra{"company_id": nil, "tags": []string{}},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(contact["id"])
	// Output: 42
}

func ExampleStores_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/ecommerce/stores/s1" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		name, hasName := body["name"].(string)
		_, hasStatus := body["status"]
		if !hasName || name != "" || !hasStatus || body["status"] != nil {
			http.Error(w, "expected explicit empty name and null status", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ecommerce_store":{"store_id":"s1","name":""}}`)
	})
	defer closeServer()

	empty := ""
	store, err := client.Ecommerce.Stores.Update(context.Background(), "s1", gist.StoreParams{
		Name:  &empty,
		Extra: gist.Extra{"status": nil},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", store["name"])
	// Output: ""
}

func ExamplePage_NextPage() {
	client, closeServer := exampleClient(examplePagedContactsHandler)
	defer closeServer()
	ctx := context.Background()

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 1})
	if err != nil {
		panic(err)
	}
	fmt.Println(page.Len(), page.HasNextPage(), page.At(0)["id"])

	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(next.Len(), next.Empty(), next.At(0)["id"])
	// Output:
	// 1 true 1
	// 1 false 2
}

func ExamplePager_Next() {
	client, closeServer := exampleClient(examplePagedContactsHandler)
	defer closeServer()
	ctx := context.Background()

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 1})
	if err != nil {
		panic(err)
	}
	pager := page.Pager()
	for {
		record, err := pager.Next(ctx)
		if err != nil {
			panic(err)
		}
		if record == nil {
			break
		}
		fmt.Println(record["id"])
	}
	// Output:
	// 1
	// 2
}

func ExampleConversations_Search() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/conversations/search" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		filter, ok := body["filter_query"].([]any)
		if !ok || len(filter) != 0 {
			http.Error(w, "expected empty filter_query array", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			exampleJSON(w, http.StatusOK, `{"conversations":[{"id":102}],"pages":{}}`)
			return
		}
		exampleJSON(w, http.StatusOK, `{"conversations":[{"id":101}],"pages":{"next":"/conversations/search?page=2"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	page, err := client.Conversations.Search(ctx, nil, gist.ConversationSearchParams{PerPage: 50})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], next.At(0)["id"])
	// Output: 101 102
}

func ExampleTickets_Search() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tickets/search" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		filter, ok := body["filter_query"].([]any)
		if !ok || len(filter) != 1 {
			http.Error(w, "expected filter_query criteria", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			exampleJSON(w, http.StatusOK, `{"tickets":[{"id":8}],"pages":{}}`)
			return
		}
		exampleJSON(w, http.StatusOK, `{"tickets":[{"id":7}],"pages":{"next":"/tickets/search?page=2"}}`)
	})
	defer closeServer()
	ctx := context.Background()
	criteria := []map[string]any{
		{"criteria": []map[string]any{{"key": "kind", "operator": "=", "value": "internal"}}},
	}

	page, err := client.Tickets.Search(ctx, criteria, gist.TicketSearchParams{PerPage: 1})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], next.At(0)["id"])
	// Output: 7 8
}

func ExampleTickets_Create() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tickets" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["ticket_type_id"] == nil || body["title"] != "Refund" || body["skip_notifications"] != false {
			http.Error(w, "unexpected ticket body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusCreated, `{"ticket":{"id":7,"kind":"customer","title":"Refund"}}`)
	})
	defer closeServer()
	description := "Charged twice"
	skipNotifications := false

	ticket, err := client.Tickets.Create(context.Background(), gist.TicketParams{
		TicketTypeID:      9,
		Title:             "Refund",
		Description:       &description,
		Fields:            map[string]any{"14": "Size", "15": true},
		SkipNotifications: &skipNotifications,
		Contact:           map[string]any{"email": "ada@example.com"},
		Message:           map[string]any{"body": "I was charged twice", "from": map[string]any{"type": "contact"}},
		TeammateID:        5,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["title"])
	// Output: 7 Refund
}

func ExampleConversations_ConvertToTicket() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/conversations/42/convert" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["ticket_type_id"] == nil || body["skip_notifications"] != false {
			http.Error(w, "unexpected conversion body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusCreated, `{"ticket":{"id":9,"kind":"customer","title":"Charged twice"}}`)
	})
	defer closeServer()
	skipNotifications := false

	ticket, err := client.Conversations.ConvertToTicket(context.Background(), 42, gist.TicketParams{
		TicketTypeID:      9,
		Title:             "Charged twice",
		SkipNotifications: &skipNotifications,
		TeammateID:        5,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["title"])
	// Output: 9 Charged twice
}

func ExampleTickets_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/tickets/7" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		description, hasDescription := body["description"]
		if body["title"] != "Recount" || !hasDescription || description != nil {
			http.Error(w, "expected explicit null description", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"title":"Recount"}}`)
	})
	defer closeServer()

	ticket, err := client.Tickets.Update(context.Background(), 7, gist.TicketParams{
		Title:  "Recount",
		Fields: map[string]any{"14": "Billing", "15": nil, "16": 3, "17": false},
		Extra:  gist.Extra{"description": nil},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["title"])
	// Output: 7 Recount
}

func ExampleTickets_Messages() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/tickets/7/messages" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("per_page") != "1" || r.URL.Query().Get("order_by") != "updated_at" || r.URL.Query().Get("order") != "asc" {
			http.Error(w, "unexpected query", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			exampleJSON(w, http.StatusOK, `{"messages":[{"id":22}],"pages":{}}`)
			return
		}
		exampleJSON(w, http.StatusOK, `{"messages":[{"id":21}],"pages":{"next":"/tickets/7/messages?order=asc&order_by=updated_at&page=2&per_page=1"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	page, err := client.Tickets.Messages(ctx, 7, gist.TicketMessagesParams{
		PerPage: 1,
		OrderBy: "updated_at",
		Order:   "asc",
	})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], next.At(0)["id"])
	// Output: 21 22
}

func ExampleTickets_AddNote() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tickets/7/messages" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["teammate_id"] == nil || body["body"] != "Stock checked" || body["message_type"] != "note" {
			http.Error(w, "unexpected note body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"message":{"id":21,"message_type":"note","body":"Stock checked"}}`)
	})
	defer closeServer()

	note, err := client.Tickets.AddNote(context.Background(), 7, gist.TicketParams{
		TeammateID:  5,
		Body:        "Stock checked",
		MessageType: "note",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(note["id"], note["body"])
	// Output: 21 Stock checked
}

func ExampleTickets_Assign() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/tickets/7/assign" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["assignee_type"] == "team" {
			if body["assignee_id"] == nil || body["assignee_type"] != "team" {
				http.Error(w, "unexpected team assignment body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"team_assigned_id":9,"teammate_assigned_id":null}}`)
			return
		}
		if value, exists := body["assignee_id"]; !exists || value != nil {
			http.Error(w, "expected explicit null assignee_id", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"team_assigned_id":null,"teammate_assigned_id":null}}`)
	})
	defer closeServer()
	ctx := context.Background()

	assigned, err := client.Tickets.Assign(ctx, 7, gist.TicketParams{
		AssigneeID:   9,
		AssigneeType: "team",
	})
	if err != nil {
		panic(err)
	}
	cleared, err := client.Tickets.Assign(ctx, 7, gist.TicketParams{
		Extra: gist.Extra{"assignee_id": nil},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(assigned["team_assigned_id"], cleared["team_assigned_id"])
	// Output: 9 <nil>
}

func ExampleTickets_ChangeStatus() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/tickets/7/status" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["state"] != "snoozed" || body["email"] != "ada@example.com" || body["snooze_until"] == nil {
			http.Error(w, "unexpected status body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"state":"snoozed","snoozed_until":1800000000}}`)
	})
	defer closeServer()

	ticket, err := client.Tickets.ChangeStatus(context.Background(), 7, gist.TicketParams{
		State:       "snoozed",
		SnoozeUntil: 1800000000,
		Email:       "ada@example.com",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["state"], ticket["snoozed_until"])
	// Output: snoozed 1800000000
}

func ExampleTickets_Link() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tickets/7/link" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		from, ok := body["from"].(map[string]any)
		if body["conversation_id"] != json.Number("42") || !ok || from["type"] != "bot" {
			http.Error(w, "unexpected link body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"linked_conversation_id":42}}`)
	})
	defer closeServer()

	ticket, err := client.Tickets.Link(context.Background(), 7, gist.TicketParams{
		ConversationID: 42,
		From:           map[string]any{"type": "bot"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["linked_conversation_id"])
	// Output: 7 42
}

func ExampleTickets_Unlink() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/tickets/7/link" || r.URL.RawQuery != "" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["conversation_id"] != json.Number("42") || body["teammate_id"] != json.Number("5") {
			http.Error(w, "unexpected unlink body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":7,"linked_conversation_id":null}}`)
	})
	defer closeServer()

	ticket, err := client.Tickets.Unlink(context.Background(), 7, gist.TicketParams{
		ConversationID: 42,
		TeammateID:     5,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["linked_conversation_id"])
	// Output: 7 <nil>
}

func ExampleTickets_Share() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tickets/8/share" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) != 0 {
			http.Error(w, "expected empty actor attrs", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":8,"shared":true}}`)
	})
	defer closeServer()

	// Ticket 8 is a distinct pre-linked ticket; share never reuses an unlinked ticket.
	ticket, err := client.Tickets.Share(context.Background(), 8)
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["shared"])
	// Output: 8 true
}

func ExampleTickets_Delete() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/tickets/10" || r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "" || r.ContentLength > 0 {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ticket":{"id":10,"title":"Deleted"}}`)
	})
	defer closeServer()

	ticket, err := client.Tickets.Delete(context.Background(), 10)
	if err != nil {
		panic(err)
	}
	fmt.Println(ticket["id"], ticket["title"])
	// Output: 10 Deleted
}

func ExampleIdeas_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ideas" ||
			r.URL.Query().Get("q") != "export report" || r.URL.Query().Get("status") != "open" ||
			r.URL.Query().Get("page") != "1" || r.URL.Query().Get("per_page") != "20" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"ideas":[{"id":42,"title":"Export reports as CSV","status":"open"}],"total_count":1,"pages":{}}`)
	})
	defer closeServer()

	page, err := client.Ideas.List(context.Background(), gist.IdeaListParams{
		Q:       "export report",
		Status:  "open",
		Page:    1,
		PerPage: 20,
	})
	if err != nil {
		panic(err)
	}
	for _, idea := range page.Items {
		fmt.Println(idea["id"], idea["status"])
	}
	// Output: 42 open
}

func ExampleIdeas_Find() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ideas/42" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"idea":{"id":42,"title":"Export reports as CSV","status":"open"}}`)
	})
	defer closeServer()

	// Use the idea ID, never the ID of the linked post.
	idea, err := client.Ideas.Find(context.Background(), 42)
	if err != nil {
		panic(err)
	}
	fmt.Println(idea["id"], idea["title"])
	// Output: 42 Export reports as CSV
}

func ExampleIdeas_Create() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["title"] != "Export reports as CSV" || body["description"] != "Download the filtered report." {
			http.Error(w, "unexpected create body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"idea":{"id":42,"title":"Export reports as CSV","status":"open"}}`)
	})
	defer closeServer()

	description := "Download the filtered report."
	idea, err := client.Ideas.Create(context.Background(), gist.IdeaParams{
		Title:       "Export reports as CSV",
		Description: &description,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(idea["id"], idea["title"])
	// Output: 42 Export reports as CSV
}

func ExampleIdeas_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/ideas/42" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if value, hasDescription := body["description"]; hasDescription {
			if value != nil {
				http.Error(w, "expected explicit null description", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"idea":{"id":42,"description":null}}`)
			return
		}
		if body["title"] != "Export filtered reports as CSV" {
			http.Error(w, "unexpected update body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"idea":{"id":42,"title":"Export filtered reports as CSV","description":"Download the filtered report."}}`)
	})
	defer closeServer()
	ctx := context.Background()

	// Omitting description preserves it; Extra with a nil value clears it.
	renamed, err := client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Export filtered reports as CSV"})
	if err != nil {
		panic(err)
	}
	cleared, err := client.Ideas.Update(ctx, 42, gist.IdeaParams{Extra: gist.Extra{"description": nil}})
	if err != nil {
		panic(err)
	}
	fmt.Println(renamed["description"], cleared["description"])
	// Output: Download the filtered report. <nil>
}

func ExampleIdeas_StatusPreview() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas/42/status_preview" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["status"] != "in_progress" || len(body) != 1 {
			http.Error(w, "unexpected preview body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"preview":{"topic_id":42,"idea":"open","next_idea":"in_progress","post":"planned","next_post":"planned","state":"published","can_update_both":true,"review":"review-token-42"}}`)
	})
	defer closeServer()

	// Preview only reads; it never changes the idea or linked post.
	preview, err := client.Ideas.StatusPreview(context.Background(), 42, gist.IdeaStatusParams{Status: "in_progress"})
	if err != nil {
		panic(err)
	}
	fmt.Println(preview["topic_id"], preview["next_idea"])
	// Output: 42 in_progress
}

func ExampleIdeas_ChangeStatus() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/ideas/42/status_preview":
			if body["status"] != "in_progress" || len(body) != 1 {
				http.Error(w, "unexpected preview body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"preview":{"topic_id":42,"idea":"open","next_idea":"in_progress","post":"planned","next_post":"planned","state":"published","can_update_both":true,"review":"review-token-42"}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/ideas/42/change_status":
			if body["status"] != "in_progress" || body["review"] != "review-token-42" || len(body) != 2 {
				http.Error(w, "unexpected change_status body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"idea":{"id":42,"status":"in_progress"}}`)
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	preview, err := client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "in_progress"})
	if err != nil {
		panic(err)
	}
	review, ok := preview["review"].(string)
	if !ok || review == "" {
		panic("preview did not return a review")
	}
	fmt.Printf("Idea %v → %v, post %v → %v. Apply? [y/N] ",
		preview["idea"], preview["next_idea"], preview["post"], preview["next_post"])
	input := strings.NewReader("y\n") // Simulated caller input for this example. Use os.Stdin in a CLI.
	var answer string
	if _, err := fmt.Fscanln(input, &answer); err == nil && answer == "y" {
		changed, err := client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{
			Status: "in_progress",
			Review: review,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(changed["id"], changed["status"])
	}
	// Output: Idea open → in_progress, post planned → planned. Apply? [y/N] 42 in_progress
}

func ExampleIdeaIssues_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ideas/42/issues" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"issues":[{"id":7,"provider":"linear","identifier":"ENG-7","title":"Export reports"}],"providers":[{"provider":"app-27","name":"Acme Issues","revision":"r1"}],"github_destination":{"repository":"acme/widgets","repository_id":"33","visibility":"private"}}`)
	})
	defer closeServer()

	result, err := client.IdeaIssues.List(context.Background(), 42)
	if err != nil {
		panic(err)
	}
	issues, _ := result["issues"].([]any)
	first, _ := issues[0].(map[string]any)
	github, _ := result["github_destination"].(map[string]any)
	fmt.Println(len(issues), first["provider"], first["identifier"], github["repository"])
	// Output: 1 linear ENG-7 acme/widgets
}

func ExampleIdeaIssues_Search() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas/42/issues/search" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["provider"] != "app-27" || body["query"] != "Export report" || len(body) != 2 {
			http.Error(w, "unexpected search body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"issues":[{"external_id":"ext-7","identifier":"ENG-7","title":"Export report"}]}`)
	})
	defer closeServer()

	result, err := client.IdeaIssues.Search(context.Background(), 42, gist.IdeaIssueSearchParams{
		Provider: "app-27",
		Query:    "Export report",
	})
	if err != nil {
		panic(err)
	}
	issues, _ := result["issues"].([]any)
	first, _ := issues[0].(map[string]any)
	fmt.Println(len(issues), first["external_id"], first["identifier"])
	// Output: 1 ext-7 ENG-7
}

func ExampleIdeaIssues_Create() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas/42/issues" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch {
		case body["identifier"] == "ENG-7" && len(body) == 1:
			exampleJSON(w, http.StatusOK, `{"issues":[{"id":7,"provider":"linear","identifier":"ENG-7","title":"Export reports"}],"jira_destination":{"revision":"jira-r1","required_fields":[]}}`)
		case body["title"] == "Export reports" && body["request_id"] == "create-1" && body["confirm"] == true && body["destination"] == "linear-destination-v1" && len(body) == 4:
			exampleJSON(w, http.StatusOK, `{"issues":[{"id":7,"provider":"linear","identifier":"ENG-7","title":"Export reports"},{"id":8,"provider":"linear","identifier":"ENG-8","title":"Export reports"}]}`)
		default:
			http.Error(w, "unexpected create body", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	// Link an existing Linear issue (the API's default provider).
	linked, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-7"})
	if err != nil {
		panic(err)
	}
	// Create a new issue only after the caller approves and supplies request_id.
	confirmed := true
	created, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Title:       "Export reports",
		RequestID:   "create-1",
		Confirm:     &confirmed,
		Destination: "linear-destination-v1",
	})
	if err != nil {
		panic(err)
	}
	linkedIssues, _ := linked["issues"].([]any)
	createdIssues, _ := created["issues"].([]any)
	fmt.Println(len(linkedIssues), len(createdIssues))
	// Output: 1 2
}

func ExampleIdeaIssues_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/ideas/42/issues/7" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["sync"] != false || body["confirm"] != true || len(body) != 2 {
			http.Error(w, "unexpected update body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"issues":[{"id":7,"provider":"linear","identifier":"ENG-7","sync":false}],"providers":[{"provider":"app-27","name":"Acme Issues"}]}`)
	})
	defer closeServer()

	syncEnabled := false
	confirmed := true
	result, err := client.IdeaIssues.Update(context.Background(), 42, 7, gist.IdeaIssueParams{
		Sync:    &syncEnabled,
		Confirm: &confirmed,
	})
	if err != nil {
		panic(err)
	}
	issues, _ := result["issues"].([]any)
	first, _ := issues[0].(map[string]any)
	fmt.Println(len(issues), first["sync"], result["providers"] != nil)
	// Output: 1 false true
}

func ExampleIdeaIssues_Refresh() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas/42/issues/7/refresh" ||
			r.ContentLength != 0 || r.Header.Get("Content-Type") != "" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"issues":[{"id":7,"provider":"linear","identifier":"ENG-7","sync":true}]}`)
	})
	defer closeServer()

	result, err := client.IdeaIssues.Refresh(context.Background(), 42, 7)
	if err != nil {
		panic(err)
	}
	issues, _ := result["issues"].([]any)
	first, _ := issues[0].(map[string]any)
	fmt.Println(len(issues), first["sync"])
	// Output: 1 true
}

func ExampleIdeaIssues_StatusEvent() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ideas/42/issues/7/status" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["delivery_id"] != "123e4567-e89b-12d3-a456-426614174000" ||
			body["external_id"] != "ext-7" || body["state_type"] != "completed" ||
			body["timestamp"] != float64(1800000000) || len(body) != 4 {
			http.Error(w, "unexpected status event body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"accepted":true}`)
	})
	defer closeServer()

	result, err := client.IdeaIssues.StatusEvent(context.Background(), 42, 7, gist.IdeaIssueParams{
		DeliveryID: "123e4567-e89b-12d3-a456-426614174000",
		Timestamp:  1800000000,
		ExternalID: "ext-7",
		StateType:  "completed",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result["accepted"])
	// Output: true
}

func ExampleIdeaIssues_Unlink() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/ideas/42/issues/7" || r.URL.RawQuery != "" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body["confirm"] != true || len(body) != 1 {
			http.Error(w, "unexpected unlink body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"issues":[]}`)
	})
	defer closeServer()

	confirmed := true
	result, err := client.IdeaIssues.Unlink(context.Background(), 42, 7, gist.IdeaIssueParams{Confirm: &confirmed})
	if err != nil {
		panic(err)
	}
	issues, _ := result["issues"].([]any)
	fmt.Println(len(issues))
	// Output: 0
}

func ExampleInsights_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/insights" ||
			r.URL.Query().Get("q") != "Export report" || r.URL.Query().Get("origin") != "external" ||
			r.URL.Query().Get("from") != "2026-01-01" || r.URL.Query().Get("to") != "2026-02-01" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			exampleJSON(w, http.StatusOK, `{"insights":[{"id":44,"said_at":"2026-12-02T10:00:00.000Z"}],"total_count":2,"pages":{}}`)
			return
		}
		exampleJSON(w, http.StatusOK, `{"insights":[{"id":42,"said_at":"2026-12-01T09:00:00.000Z"}],"total_count":2,"pages":{"next":"/insights?from=2026-01-01&origin=external&page=2&per_page=1&q=Export+report&to=2026-02-01"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	page, err := client.Insights.List(ctx, gist.InsightListParams{
		Q:       "Export report",
		Origin:  "external",
		From:    "2026-01-01",
		To:      "2026-02-01",
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], next.At(0)["id"])
	// Output: 42 44
}

func ExampleInsights_Find() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/insights/42" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"insight":{"id":42,"origin":"external","quote":"Export all results","kind":"asked","source_url":"https://example.org/cases/12","idea_id":7,"found_by_ai":false}}`)
	})
	defer closeServer()

	found, err := client.Insights.Find(context.Background(), 42)
	if err != nil {
		panic(err)
	}
	fmt.Println(found["id"], found["kind"], found["idea_id"], found["found_by_ai"])
	// Output: 42 asked 7 false
}

func ExampleInsights_Create() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/insights" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch body["origin"] {
		case "external":
			if body["quote"] != "Export all results" || body["request_id"] != "case-12" ||
				body["idea_id"] != float64(7) || body["contact_id"] != float64(9) ||
				body["source_name"] != "Requests" || body["source_url"] != "https://example.org/cases/12" {
				http.Error(w, "unexpected external body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"insight":{"id":42,"origin":"external","quote":"Export all results","kind":"asked"}}`)
		case "gist":
			start, hasStart := body["quote_start"]
			length, hasLength := body["quote_length"]
			if body["quote"] != "Export" || body["request_id"] != "gist-1" ||
				!hasStart || start != float64(0) || !hasLength || length != float64(6) {
				http.Error(w, "unexpected gist body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"insight":{"id":43,"origin":"gist","quote":"Export","quote_start":0,"quote_length":6,"kind":"asked"}}`)
		default:
			http.Error(w, "unexpected origin", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	sourceName := "Requests"
	sourceURL := "https://example.org/cases/12"
	externalID := "case-12"
	external, err := client.Insights.Create(ctx, gist.InsightParams{
		Origin:     "external",
		Kind:       "asked",
		Quote:      "Export all results",
		SaidAt:     "2026-12-01T09:00:00Z",
		SourceName: &sourceName,
		SourceURL:  &sourceURL,
		ExternalID: &externalID,
		IdeaID:     7,
		ContactID:  9,
		RequestID:  "case-12",
	})
	if err != nil {
		panic(err)
	}
	// QuoteStart and QuoteLength are pointers so an explicit zero offset is sent.
	quoteStart := 0
	quoteLength := 6
	native, err := client.Insights.Create(ctx, gist.InsightParams{
		Origin:         "gist",
		ConversationID: 42,
		MessageID:      7,
		Quote:          "Export",
		QuoteStart:     &quoteStart,
		QuoteLength:    &quoteLength,
		Kind:           "asked",
		IdeaID:         7,
		RequestID:      "gist-1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(external["id"], native["id"], native["quote_start"], native["quote_length"])
	// Output: 42 43 0 6
}

func ExampleInsights_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/insights/42" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if idea, hasIdea := body["idea_id"]; hasIdea {
			source, hasSource := body["source_url"]
			if len(body) != 2 || idea != nil || !hasSource || source != nil {
				http.Error(w, "expected explicit null idea_id and source_url", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"insight":{"id":42,"idea_id":null,"source_url":null,"kind":"asked"}}`)
			return
		}
		if _, hasSource := body["source_url"]; hasSource || body["kind"] != "struggled" || body["quote"] != "Export all rows" || len(body) != 2 {
			http.Error(w, "unexpected update body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"insight":{"id":42,"idea_id":7,"source_url":"https://example.org/cases/12","kind":"struggled","quote":"Export all rows"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	// Omitting idea_id and source_url preserves them; Extra with nil values sends explicit JSON nulls.
	updated, err := client.Insights.Update(ctx, 42, gist.InsightParams{Kind: "struggled", Quote: "Export all rows"})
	if err != nil {
		panic(err)
	}
	cleared, err := client.Insights.Update(ctx, 42, gist.InsightParams{
		Extra: gist.Extra{"idea_id": nil, "source_url": nil},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(updated["kind"], updated["idea_id"], cleared["idea_id"], cleared["source_url"])
	// Output: struggled 7 <nil> <nil>
}

func ExampleInsights_Extract() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/insights/extractions" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		messages, ok := body["messages"].([]any)
		if !ok || len(messages) != 2 || body["request_id"] != "interview-42" || body["confirm"] != true {
			http.Error(w, "unexpected extraction body", http.StatusBadRequest)
			return
		}
		first, _ := messages[0].(map[string]any)
		second, _ := messages[1].(map[string]any)
		if first["from"] != "teammate" || second["from"] != "customer" || second["text"] != "Need a calendar for me@example.org" {
			http.Error(w, "unexpected message order", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"extraction":{"status":"queued"}}`)
	})
	defer closeServer()

	confirm := true
	submitted, err := client.Insights.Extract(context.Background(), gist.InsightExtractionParams{
		RequestID: "interview-42",
		Confirm:   &confirm,
		Messages: []map[string]any{
			{"from": "teammate", "text": "We export every Friday."},
			{"from": "customer", "text": "Need a calendar for me@example.org"},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(submitted["status"])
	// Output: queued
}

func ExampleInsights_Extraction() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/insights/extractions/interview-42" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"extraction":{"status":"completed","candidates":[{"message":1,"kind":"asked","quote":"Need a calendar"}]}}`)
	})
	defer closeServer()

	extraction, err := client.Insights.Extraction(context.Background(), "interview-42")
	if err != nil {
		panic(err)
	}
	candidates, _ := extraction["candidates"].([]any)
	fmt.Println(extraction["status"], len(candidates))
	// Output: completed 1
}

func ExampleNewsItems_ShippingPreview() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/news_centers/3/news_items/shipping_preview" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ideas, ok := body["idea_ids"].([]any)
		shipPosts, hasShipPosts := body["ship_posts_on_publish"]
		if !ok || len(body) != 2 || len(ideas) != 2 || ideas[0] != json.Number("42") || ideas[1] != json.Number("57") ||
			!hasShipPosts || shipPosts != false {
			http.Error(w, "unexpected shipping preview body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"preview":{"review":"shipping-review-token-3","changes":[{"topic_id":42,"idea":"open","next_idea":"shipped","post":"planned","next_post":"planned","state":"published","live_title":"Export reports","can_update_both":true,"notification":"followers","stops_release":false,"shared_release":false},{"topic_id":57,"idea":"planned","next_idea":"shipped","post":null,"next_post":null,"state":null,"live_title":null,"can_update_both":false,"notification":"none","stops_release":false,"shared_release":false}],"server_extra":"kept"}}`)
	})
	defer closeServer()

	// Preview only inspects effects; nothing is published. Never log the
	// returned review token or send it as shipping_review.
	shipPostsOnPublish := false
	preview, err := client.NewsItems.ShippingPreview(context.Background(), 3, gist.NewsItemShippingPreviewParams{
		IdeaIDs:            []any{42, 57},
		ShipPostsOnPublish: &shipPostsOnPublish,
	})
	if err != nil {
		panic(err)
	}
	changes, _ := preview["changes"].([]any)
	for _, change := range changes {
		item, _ := change.(map[string]any)
		fmt.Println(item["topic_id"], item["idea"], item["next_idea"], item["post"], item["next_post"], item["state"])
	}
	// Output:
	// 42 open shipped planned planned published
	// 57 planned shipped <nil> <nil> <nil>
}

func ExampleBoards_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/boards" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			exampleJSON(w, http.StatusOK, `{"boards":[{"id":4,"name":"Integrations"}],"total_count":2,"pages":{}}`)
			return
		}
		if r.URL.Query().Get("page") != "1" || r.URL.Query().Get("per_page") != "20" {
			http.Error(w, "unexpected paging", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"boards":[{"id":3,"name":"Feature requests"}],"total_count":2,"pages":{"next":"/boards?page=2&per_page=20"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	page, err := client.Boards.List(ctx, gist.BoardListParams{Page: 1, PerPage: 20})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["name"], next.At(0)["name"])
	// Output: Feature requests Integrations
}

func ExampleBoards_Find() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/boards/3" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"board":{"id":3,"name":"Feature requests"}}`)
	})
	defer closeServer()

	board, err := client.Boards.Find(context.Background(), 3)
	if err != nil {
		panic(err)
	}
	fmt.Println(board["id"], board["name"])
	// Output: 3 Feature requests
}

func ExampleRoadmap_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/roadmap" ||
			r.URL.Query().Get("board_id") != "3" || r.URL.Query().Get("status") != "planned" ||
			r.URL.Query().Get("page") != "2" || r.URL.Query().Get("per_page") != "20" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"roadmap":[{"id":7,"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":3,"status":"planned","votes":12,"published_at":"2026-12-20T10:00:00.000Z"}],"total_count":1,"pages":{}}`)
	})
	defer closeServer()

	page, err := client.Roadmap.List(context.Background(), gist.RoadmapListParams{
		BoardID: 3,
		Status:  "planned",
		Page:    2,
		PerPage: 20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], page.At(0)["title"], page.At(0)["status"])
	// Output: 7 Export filtered reports planned
}

func ExampleRoadmap_Find() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/roadmap/7" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"post":{"id":7,"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":3,"status":"planned","votes":12,"published_at":"2026-12-20T10:00:00.000Z"}}`)
	})
	defer closeServer()

	post, err := client.Roadmap.Find(context.Background(), 7)
	if err != nil {
		panic(err)
	}
	fmt.Println(post["id"], post["title"], post["status"])
	// Output: 7 Export filtered reports planned
}

func ExamplePosts_List() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		pageNumber := r.URL.Query().Get("page")
		if r.Method != http.MethodGet || r.URL.Path != "/posts" ||
			r.URL.Query().Get("state") != "draft" || r.URL.Query().Get("idea_id") != "42" ||
			(pageNumber != "1" && pageNumber != "2") || r.URL.Query().Get("per_page") != "1" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if pageNumber == "2" {
			exampleJSON(w, http.StatusOK, `{"posts":[{"id":9,"idea_id":58,"state":"draft","version":2}],"total_count":2,"pages":{}}`)
			return
		}
		exampleJSON(w, http.StatusOK, `{"posts":[{"id":7,"idea_id":42,"state":"draft","version":2}],"total_count":2,"pages":{"next":"/posts?idea_id=42&page=2&per_page=1&state=draft"}}`)
	})
	defer closeServer()
	ctx := context.Background()

	page, err := client.Posts.List(ctx, gist.PostListParams{
		State:   "draft",
		IdeaID:  42,
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		panic(err)
	}
	next, err := page.NextPage(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(page.At(0)["id"], next.At(0)["id"], next.HasNextPage())
	// Output: 7 9 false
}

func ExamplePosts_Find() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/posts/7" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"post":{"id":7,"idea_id":42,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}}`)
	})
	defer closeServer()

	found, err := client.Posts.Find(context.Background(), 7)
	if err != nil {
		panic(err)
	}
	draft, _ := found["draft"].(map[string]any)
	fmt.Println(found["state"], found["version"], draft["title"], found["live"])
	// Output: draft 2 Export filtered report <nil>
}

func ExamplePosts_Create() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/posts" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) != 1 || body["idea_id"] != json.Number("42") {
			http.Error(w, "unexpected create body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"post":{"id":7,"idea_id":42,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}}`)
	})
	defer closeServer()

	created, err := client.Posts.Create(context.Background(), gist.PostParams{IdeaID: 42})
	if err != nil {
		panic(err)
	}
	fmt.Println(created["id"], created["state"], created["idea_id"])
	// Output: 7 draft 42
}

func ExamplePosts_Update() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/posts/7" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		board, hasBoard := body["board_id"]
		assignee, hasAssignee := body["assignee_id"]
		if len(body) != 5 || body["title"] != "Export filtered reports" ||
			body["body_html"] != "<p>Download the selected rows.</p>" ||
			body["version"] != json.Number("2") || !hasBoard || board != nil || !hasAssignee || assignee != nil {
			http.Error(w, "expected explicit null board_id and assignee_id", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"post":{"id":7,"idea_id":42,"state":"draft","version":3,"status":"planned","draft":{"title":"Export filtered reports","body_html":"<p>Download the selected rows.</p>","board_id":null,"assignee_id":null},"live":null,"votes":12}}`)
	})
	defer closeServer()

	updated, err := client.Posts.Update(context.Background(), 7, gist.PostParams{
		Title:    "Export filtered reports",
		BodyHTML: "<p>Download the selected rows.</p>",
		Version:  2,
		Extra:    gist.Extra{"board_id": nil, "assignee_id": nil},
	})
	if err != nil {
		panic(err)
	}
	draft, _ := updated["draft"].(map[string]any)
	fmt.Println(updated["version"], draft["board_id"], draft["assignee_id"])
	// Output: 3 <nil> <nil>
}

func ExamplePosts_Preview() {
	const draft = `{"id":7,"idea_id":42,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/posts/7/preview" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) != 2 || body["version"] != json.Number("2") || body["status"] != "planned" {
			http.Error(w, "unexpected preview body", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"preview":{"post":`+draft+`,"status":"planned","idea_status":"open","audience":{"news_center_id":null,"ideas_on":true,"roadmap_on":true,"show_considering":false,"site_live":false},"names":[],"image_alts":[],"links":[],"images":0,"review":"post-review-token-7"}}`)
	})
	defer closeServer()

	// Preview reads only; it never writes. Inspect the snapshot and keep the
	// returned review for an explicitly approved Publish call.
	preview, err := client.Posts.Preview(context.Background(), 7, gist.PostPreviewParams{
		Version: 2,
		Status:  "planned",
	})
	if err != nil {
		panic(err)
	}
	post, _ := preview["post"].(map[string]any)
	draftSnapshot, _ := post["draft"].(map[string]any)
	fmt.Println(preview["status"], preview["idea_status"], draftSnapshot["title"])
	// Output: planned open Export filtered report
}

func ExamplePosts_Publish() {
	const draft = `{"id":7,"idea_id":42,"state":"draft","version":2,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":null,"votes":12}`
	const published = `{"id":7,"idea_id":42,"state":"published","version":3,"status":"planned","draft":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"live":{"title":"Export filtered report","body_html":"<p>Download the selected rows.</p>","board_id":3,"assignee_id":5},"votes":12}`
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/posts/7/preview":
			if len(body) != 2 || body["version"] != json.Number("2") || body["status"] != "planned" {
				http.Error(w, "unexpected preview body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"preview":{"post":`+draft+`,"status":"planned","idea_status":"open","audience":{"news_center_id":null,"ideas_on":true,"roadmap_on":true,"show_considering":false,"site_live":false},"names":[],"image_alts":[],"links":[],"images":0,"review":"post-review-token-7"}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/posts/7/publish":
			if len(body) != 3 || body["version"] != json.Number("2") || body["status"] != "planned" || body["review"] != "post-review-token-7" {
				http.Error(w, "unexpected publish body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"post":`+published+`}`)
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	preview, err := client.Posts.Preview(ctx, 7, gist.PostPreviewParams{
		Version: 2,
		Status:  "planned",
	})
	if err != nil {
		panic(err)
	}
	review, ok := preview["review"].(string)
	post, _ := preview["post"].(map[string]any)
	if !ok || review == "" || post == nil {
		panic("preview did not return a review and snapshot")
	}
	draftSnapshot, _ := post["draft"].(map[string]any)
	fmt.Printf("Publish %q as %v? [y/N] ", draftSnapshot["title"], preview["status"])
	input := strings.NewReader("y\n") // Simulated caller input for this example. Use os.Stdin in a CLI.
	var answer string
	if _, err := fmt.Fscanln(input, &answer); err == nil && answer == "y" {
		published, err := client.Posts.Publish(ctx, 7, gist.PostPublishParams{
			Version: 2,
			Status:  "planned",
			Review:  review,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(published["state"], published["version"])
	}
	// Output: Publish "Export filtered report" as planned? [y/N] published 3
}

func ExamplePosts_Unpublish() {
	const current = `{"id":9,"idea_id":57,"state":"published","version":4,"status":"in_progress","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`
	const unpublished = `{"id":9,"idea_id":57,"state":"unpublished","version":5,"status":"in_progress","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/posts/9":
			exampleJSON(w, http.StatusOK, `{"post":`+current+`}`)
		case r.Method == http.MethodPost && r.URL.Path == "/posts/9/unpublish":
			var body map[string]any
			decoder := json.NewDecoder(r.Body)
			decoder.UseNumber()
			if err := decoder.Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if len(body) != 1 || body["version"] != json.Number("4") {
				http.Error(w, "unexpected unpublish body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"post":`+unpublished+`}`)
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	// Unpublish is independent: read the current post, inspect its version,
	// then ask for separate explicit approval before sending version only.
	inspected, err := client.Posts.Find(ctx, 9)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Unpublish post 9 (currently %v at version %v)? [y/N] ", inspected["state"], inspected["version"])
	input := strings.NewReader("y\n") // Simulated caller input for this example. Use os.Stdin in a CLI.
	var answer string
	if _, err := fmt.Fscanln(input, &answer); err == nil && answer == "y" {
		unpublished, err := client.Posts.Unpublish(ctx, 9, gist.PostUnpublishParams{Version: inspected["version"]})
		if err != nil {
			panic(err)
		}
		fmt.Println(unpublished["state"], unpublished["version"])
	}
	// Output: Unpublish post 9 (currently published at version 4)? [y/N] unpublished 5
}

func ExamplePosts_StatusPreview() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/posts/8/status_preview" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		updateBoth, hasUpdateBoth := body["update_both"]
		if len(body) != 3 || body["version"] != json.Number("4") || body["status"] != "planned" ||
			!hasUpdateBoth || updateBoth != false {
			http.Error(w, "expected explicit false update_both", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusOK, `{"preview":{"topic_id":57,"idea":"planned","next_idea":"planned","post":"in_progress","next_post":"planned","state":"published","live_title":"Scheduled exports","can_update_both":true,"notification":"followers","review":"status-review-token-8","stops_release":false,"shared_release":false}}`)
	})
	defer closeServer()

	// Preview reads only; explicit false update_both is sent and preserved.
	updateBoth := false
	preview, err := client.Posts.StatusPreview(context.Background(), 8, gist.PostStatusParams{
		Version:    4,
		Status:     "planned",
		UpdateBoth: &updateBoth,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(preview["topic_id"], preview["post"], preview["next_post"])
	// Output: 57 in_progress planned
}

func ExamplePosts_ChangeStatus() {
	const previewJSON = `{"topic_id":57,"idea":"planned","next_idea":"planned","post":"in_progress","next_post":"planned","state":"published","live_title":"Scheduled exports","can_update_both":true,"notification":"followers","review":"status-review-token-8","stops_release":false,"shared_release":false}`
	const changed = `{"id":8,"idea_id":57,"state":"published","version":5,"status":"planned","draft":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"live":{"title":"Scheduled exports","body_html":"<p>Run exports on a schedule.</p>","board_id":3,"assignee_id":null},"votes":8}`
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		updateBoth, hasUpdateBoth := body["update_both"]
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/posts/8/status_preview":
			if len(body) != 3 || body["version"] != json.Number("4") || body["status"] != "planned" ||
				!hasUpdateBoth || updateBoth != false {
				http.Error(w, "unexpected status preview body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"preview":`+previewJSON+`}`)
		case r.Method == http.MethodPost && r.URL.Path == "/posts/8/change_status":
			if len(body) != 4 || body["version"] != json.Number("4") || body["status"] != "planned" ||
				!hasUpdateBoth || updateBoth != false || body["review"] != "status-review-token-8" {
				http.Error(w, "unexpected change status body", http.StatusBadRequest)
				return
			}
			exampleJSON(w, http.StatusOK, `{"post":`+changed+`}`)
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	defer closeServer()
	ctx := context.Background()

	updateBoth := false
	preview, err := client.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{
		Version:    4,
		Status:     "planned",
		UpdateBoth: &updateBoth,
	})
	if err != nil {
		panic(err)
	}
	review, ok := preview["review"].(string)
	if !ok || review == "" {
		panic("preview did not return a review")
	}
	fmt.Printf("Change post 8 from %v to %v (idea %v to %v)? [y/N] ",
		preview["post"], preview["next_post"], preview["idea"], preview["next_idea"])
	input := strings.NewReader("y\n") // Simulated caller input for this example. Use os.Stdin in a CLI.
	var answer string
	if _, err := fmt.Fscanln(input, &answer); err == nil && answer == "y" {
		changed, err := client.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{
			Version:    4,
			Status:     "planned",
			UpdateBoth: &updateBoth,
			Review:     review,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(changed["status"], changed["version"], changed["state"])
	}
	// Output: Change post 8 from in_progress to planned (idea planned to planned)? [y/N] planned 5 published
}

func ExampleAPIError_errorsAs() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-123")
		exampleJSON(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Contact not found","field":"id"}]}`)
	})
	defer closeServer()

	_, err := client.Contacts.Find(context.Background(), 42)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		panic(fmt.Sprintf("want NotFoundError, got %T", err))
	}
	var apiErr *gist.APIError
	if !errors.As(err, &apiErr) {
		panic(fmt.Sprintf("want APIError, got %T", err))
	}
	fmt.Printf("%d %v %s\n", apiErr.Status, apiErr.Code, apiErr.Message)
	fmt.Println(apiErr.Headers["x-request-id"][0])
	// Output:
	// 404 not_found Contact not found
	// req-123
}

func ExampleContacts_Find_unexpectedResponse() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		exampleJSON(w, http.StatusOK, `[1]`)
	})
	defer closeServer()

	_, err := client.Contacts.Find(context.Background(), 5)
	var apiErr *gist.APIError
	if !errors.As(err, &apiErr) {
		panic(fmt.Sprintf("want APIError, got %T", err))
	}
	fmt.Println(apiErr.Status, apiErr.Body, apiErr.Message)
	// Output: 200 [1] Unexpected response body (HTTP 200)
}

func ExampleUnprocessableEntityError() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		exampleJSON(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
	})
	defer closeServer()

	_, err := client.Contacts.Create(context.Background(), gist.ContactParams{Email: "ada@example.com"})
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok {
		panic(fmt.Sprintf("want UnprocessableEntityError, got %T", err))
	}
	fmt.Println(unprocessable.Status, unprocessable.Message)
	// Output: 200 Something went wrong. Please try again later.
}

func ExampleAssets_Upload() {
	client, closeServer := exampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/assets" ||
			!strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data; boundary=GistAPI-") ||
			r.ContentLength <= 0 {
			http.Error(w, "unexpected upload request", http.StatusBadRequest)
			return
		}
		exampleJSON(w, http.StatusCreated, `{"asset":{"url":"https://cdn.example/cover.png","content_type":"image/png","size":4}}`)
	})
	defer closeServer()

	asset, err := client.Assets.Upload(context.Background(), strings.NewReader("data"), gist.UploadOptions{
		Filename:    "cover.png",
		ContentType: "image/png",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(asset["url"], asset["content_type"])
	// Output: https://cdn.example/cover.png image/png
}
