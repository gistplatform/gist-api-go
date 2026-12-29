package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

const ticketTypeJSON = `{"id":7,"name":"Refund request","description":"Customer refunds","icon":"refund","kind":"customer","states":[{"id":3,"category":"submitted","team_label":"New","customer_label":"Received","archived":false}],"fields":[{"id":11,"name":"Order","format":"text","options":[],"required_for_team":false,"required_for_customer":false,"required_to_close":false,"visible_to_customer":true,"description":null,"condition":null}]}`

const archivedTicketTypeJSON = `{"id":8,"name":"Old refunds","description":"Customer refunds","icon":"refund","kind":"customer","states":[{"id":3,"category":"submitted","team_label":"New","customer_label":"Received","archived":false}],"fields":[{"id":11,"name":"Order","format":"text","options":[],"required_for_team":false,"required_for_customer":false,"required_to_close":false,"visible_to_customer":true,"description":null,"condition":null}]}`

const ticketStateJSON = `{"id":3,"category":"submitted","team_label":"New","customer_label":"Received","archived":false}`

const archivedTicketStateJSON = `{"id":4,"category":"resolved","team_label":"Done","customer_label":"Finished","archived":true}`

const ticketJSON = `{"id":7,"number":42,"kind":"internal","title":"Refund escalation","description":null,"ticket_type":{"id":9,"name":"Refund request","icon":"refund"},"ticket_state":{"id":3,"category":"submitted","team_label":"New","customer_label":"Received"},"fields":[],"contact":null,"company_id":null,"team_assigned_id":null,"teammate_assigned_id":null,"open":true,"state":"open","snoozed_until":null,"conversation_id":null,"linked_conversation_id":42,"shared":false,"created_by":{"id":5,"name":"Ada"},"created_at":1735000000,"updated_at":1735000100,"state_changed_at":1735000000,"first_resolved_at":null,"last_resolved_at":null,"url":"https://api.getgist.com/tickets/7"}`

const otherTicketJSON = `{"id":8,"number":43,"kind":"internal","title":"Billing","description":null,"ticket_type":{"id":9,"name":"Refund request","icon":"refund"},"ticket_state":{"id":3,"category":"submitted","team_label":"New","customer_label":"Received"},"fields":[],"contact":null,"company_id":null,"team_assigned_id":null,"teammate_assigned_id":null,"open":true,"state":"open","snoozed_until":null,"conversation_id":null,"linked_conversation_id":42,"shared":false,"created_by":{"id":5,"name":"Ada"},"created_at":1735000000,"updated_at":1735000100,"state_changed_at":1735000000,"first_resolved_at":null,"last_resolved_at":null,"url":"https://api.getgist.com/tickets/8"}`

func TestRES329(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket_types":[`+ticketTypeJSON+`]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.TicketTypes.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketTypeJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{})
	if page.HasNextPage() {
		t.Fatal("single-page ticket types must not have next page")
	}
	next, err := page.NextPage(context.Background())
	if err != nil || next != nil {
		t.Fatalf("NextPage=%#v, %v; want nil, nil", next, err)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ticket_types" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES330(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ticket_types":[`+ticketTypeJSON+`]}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ticket_types":[`+archivedTicketTypeJSON+`]}`)
	})
	client := mustNewClient(t, server.URL())
	active, err := client.TicketTypes.List(context.Background())
	if err != nil {
		t.Fatalf("List active: %v", err)
	}
	archived, err := client.TicketTypes.List(context.Background(), gist.TicketTypeListParams{Archived: true})
	if err != nil {
		t.Fatalf("List archived: %v", err)
	}
	assertRecordsJSON(t, active.Records(), `[`+ticketTypeJSON+`]`)
	assertEqual(t, active.Pages, map[string]any{})
	if active.HasNextPage() {
		t.Fatal("active ticket types must not have next page")
	}
	assertRecordsJSON(t, archived.Records(), `[`+archivedTicketTypeJSON+`]`)
	assertEqual(t, archived.Pages, map[string]any{})
	if archived.HasNextPage() {
		t.Fatal("archived ticket types must not have next page")
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/ticket_types" {
		t.Fatalf("active request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != "/ticket_types?archived=true" {
		t.Fatalf("archived request=%#v", requests[1])
	}
}

func TestRES331(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket_type":`+ticketTypeJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.TicketTypes.Find(context.Background(), 7)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, ticketTypeJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ticket_types/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES332(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"7","message":"Couldn't find Ticket type"}]}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ticket_type":`+archivedTicketTypeJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	_, err := client.TicketTypes.Find(ctx, 7)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Ticket type" {
		t.Fatalf("status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
	}
	archived, err := client.TicketTypes.Find(ctx, 7, gist.TicketTypeFindParams{Archived: true})
	if err != nil {
		t.Fatalf("Find archived: %v", err)
	}
	assertMapJSON(t, archived, archivedTicketTypeJSON)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/ticket_types/7" {
		t.Fatalf("default request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != "/ticket_types/7?archived=true" {
		t.Fatalf("archived request=%#v", requests[1])
	}
}

func TestRES333(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket_states":[`+ticketStateJSON+`]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.TicketStates.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketStateJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{})
	if page.HasNextPage() {
		t.Fatal("single-page ticket states must not have next page")
	}
	next, err := page.NextPage(context.Background())
	if err != nil || next != nil {
		t.Fatalf("NextPage=%#v, %v; want nil, nil", next, err)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ticket_states" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES334(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket_states":[`+ticketStateJSON+`,`+archivedTicketStateJSON+`]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.TicketStates.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketStateJSON+`,`+archivedTicketStateJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{})
	if page.HasNextPage() {
		t.Fatal("ticket states must not have next page")
	}
	next, err := page.NextPage(context.Background())
	if err != nil || next != nil {
		t.Fatalf("NextPage=%#v, %v; want nil, nil", next, err)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ticket_states" {
		t.Fatalf("request=%#v", request)
	}
	if request.RawQuery != "" {
		t.Fatalf("ticket states sent query %q", request.RawQuery)
	}
}

func TestRES335(t *testing.T) {
	pageURL := "https://api.getgist.com/tickets?kind=internal&order=desc&order_by=updated_at&page=2&per_page=50"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tickets":[`+ticketJSON+`],"pages":{"first":"`+pageURL+`","last":"`+pageURL+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Tickets.List(context.Background(), gist.TicketListParams{
		Kind:    "internal",
		Page:    2,
		PerPage: 50,
		OrderBy: "updated_at",
		Order:   "desc",
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{"first": pageURL, "last": pageURL})
	if page.HasNextPage() {
		t.Fatal("numbered page without next must not have next page")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/tickets?kind=internal&order=desc&order_by=updated_at&page=2&per_page=50" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES336(t *testing.T) {
	cursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMDAwMDAwMDAwLDdd.1735000001000000"
	nextCursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMDAwMDAwMDAwLDhd.1735000001000000"
	nextPath := "/tickets?kind=internal&order=asc&order_by=updated_at&starting_after=" + nextCursor
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"tickets":{}}`)
		case 1:
			nextURL := server.URL() + nextPath
			writeJSONBody(w, http.StatusOK, `{"tickets":[`+ticketJSON+`],"pages":{"next":"`+nextURL+`","starting_after":"`+nextCursor+`"}}`)
		default:
			writeJSONBody(w, http.StatusOK, `{"tickets":{}}`)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	empty, err := client.Tickets.List(ctx, gist.TicketListParams{Kind: "customer"})
	if err != nil {
		t.Fatalf("List empty: %v", err)
	}
	assertRecordsJSON(t, empty.Records(), `[]`)
	assertEqual(t, empty.Pages, map[string]any{})
	if !empty.Empty() || empty.HasNextPage() {
		t.Fatalf("empty ticket page=%#v", empty)
	}
	next, err := empty.NextPage(ctx)
	if err != nil || next != nil {
		t.Fatalf("empty NextPage=%#v, %v; want nil, nil", next, err)
	}
	if count := server.Count(); count != 1 {
		t.Fatalf("requests after empty list=%d, want 1", count)
	}

	cursorPage, err := client.Tickets.List(ctx, gist.TicketListParams{
		Kind:          "internal",
		OrderBy:       "updated_at",
		Order:         "asc",
		StartingAfter: cursor,
	})
	if err != nil {
		t.Fatalf("List cursor: %v", err)
	}
	assertRecordsJSON(t, cursorPage.Records(), `[`+ticketJSON+`]`)
	assertEqual(t, cursorPage.Pages, map[string]any{
		"next":           server.URL() + nextPath,
		"starting_after": nextCursor,
	})
	if !cursorPage.HasNextPage() {
		t.Fatal("cursor page must have next page")
	}
	if count := server.Count(); count != 2 {
		t.Fatalf("requests before explicit NextPage=%d, want 2", count)
	}

	final, err := cursorPage.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if final == nil {
		t.Fatal("NextPage returned nil, want empty page")
	}
	assertRecordsJSON(t, final.Records(), `[]`)
	assertEqual(t, final.Pages, map[string]any{})
	if final.HasNextPage() {
		t.Fatal("final empty ticket page must not have next page")
	}
	stopped, err := final.NextPage(ctx)
	if err != nil || stopped != nil {
		t.Fatalf("final NextPage=%#v, %v; want nil, nil", stopped, err)
	}

	requests := server.Requests()
	wantURIs := []string{
		"/tickets?kind=customer",
		"/tickets?kind=internal&order=asc&order_by=updated_at&starting_after=" + cursor,
		nextPath,
	}
	if len(requests) != len(wantURIs) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantURIs))
	}
	for i, wantURI := range wantURIs {
		if requests[i].Method != http.MethodGet || requests[i].RequestURI != wantURI {
			t.Fatalf("request %d=%#v, want GET %s", i, requests[i], wantURI)
		}
		if requests[i].Header.Get("Content-Type") != "" || len(requests[i].Body) != 0 {
			t.Fatalf("request %d sent body or content type: %#v", i, requests[i])
		}
	}
}

func TestRES337(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+ticketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Find(context.Background(), 7)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, ticketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/tickets/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES338(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"7","message":"Couldn't find Ticket"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tickets.Find(context.Background(), 7)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Ticket" {
		t.Fatalf("status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/tickets/7" {
		t.Fatalf("request=%#v", request)
	}
}

func TestTicketReadsLocalValidationAndErrors(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "id is required"
			if invalid == "." || invalid == ".." {
				message = "id is invalid"
			}
			_, err := client.Tickets.Find(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.TicketTypes.Find(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.TicketTypes.Find(ctx, invalid, gist.TicketTypeFindParams{Archived: true})
			requireArgError(t, err, message)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("mapped permission and validation errors", func(t *testing.T) {
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			switch index {
			case 0:
				writeJSONBody(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_parameters","message":"Invalid kind"}]}`)
			case 1:
				writeJSONBody(w, http.StatusUnauthorized, `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`)
			default:
				writeJSONBody(w, http.StatusForbidden, ``)
			}
		})
		client, err := gist.NewClient("api-key", gist.WithBaseURL(server.URL()))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()
		_, err = client.Tickets.List(ctx, gist.TicketListParams{Kind: "other"})
		var badRequest *gist.BadRequestError
		if !errors.As(err, &badRequest) {
			t.Fatalf("kind got %T: %v, want BadRequestError", err, err)
		}
		if badRequest.Status != http.StatusBadRequest || badRequest.Code != "invalid_parameters" || badRequest.Message != "Invalid kind" {
			t.Fatalf("kind status=%d code=%#v message=%q", badRequest.Status, badRequest.Code, badRequest.Message)
		}
		_, err = client.TicketStates.List(ctx)
		var auth *gist.AuthenticationError
		if !errors.As(err, &auth) {
			t.Fatalf("states got %T: %v, want AuthenticationError", err, err)
		}
		if auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Access token is missing in the request" {
			t.Fatalf("states status=%d code=%#v message=%q", auth.Status, auth.Code, auth.Message)
		}
		_, err = client.TicketTypes.List(ctx)
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("types got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Message != "HTTP 403" {
			t.Fatalf("types status=%d message=%q", permission.Status, permission.Message)
		}
		requests := server.Requests()
		if len(requests) != 3 {
			t.Fatalf("requests=%d, want 3", len(requests))
		}
		wantURIs := []string{"/tickets?kind=other", "/ticket_states", "/ticket_types"}
		for i, wantURI := range wantURIs {
			if requests[i].Method != http.MethodGet || requests[i].RequestURI != wantURI {
				t.Fatalf("request %d=%#v, want GET %s", i, requests[i], wantURI)
			}
		}
	})
}

func TestRES339(t *testing.T) {
	filter := []any{
		map[string]any{
			"criteria": []any{
				map[string]any{"key": "kind", "operator": "=", "value": "internal"},
				map[string]any{"key": "title", "operator": "~", "value": "refund"},
			},
		},
		map[string]any{
			"criteria": []any{
				map[string]any{"key": "ticket_state_id", "operator": "IN", "value": []any{3, 5}},
			},
		},
	}
	pageURL := "https://api.getgist.com/tickets/search?created_since=1735000000&order=asc&order_by=created_at&page=2&per_page=10&updated_since=1735000100"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"tickets":[`+ticketJSON+`],"pages":{"first":"`+pageURL+`","last":"`+pageURL+`"}}`)
	})
	client, err := gist.NewClient("sk-gist-read-only", gist.WithBaseURL(server.URL()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	page, err := client.Tickets.Search(context.Background(), filter, gist.TicketSearchParams{
		Page:         2,
		PerPage:      10,
		OrderBy:      "created_at",
		Order:        "asc",
		CreatedSince: 1735000000,
		UpdatedSince: 1735000100,
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{"first": pageURL, "last": pageURL})
	if page.HasNextPage() {
		t.Fatal("search page without next link must not have next page")
	}
	next, err := page.NextPage(context.Background())
	if err != nil || next != nil {
		t.Fatalf("NextPage=%#v, %v; want nil, nil", next, err)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets/search?created_since=1735000000&order=asc&order_by=created_at&page=2&per_page=10&updated_since=1735000100" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type=%q, want application/json", request.Header.Get("Content-Type"))
	}
	assertMapJSON(t, decodeBodyJSON(t, request.Body), `{"filter_query":[{"criteria":[{"key":"kind","operator":"=","value":"internal"},{"key":"title","operator":"~","value":"refund"}]},{"criteria":[{"key":"ticket_state_id","operator":"IN","value":[3,5]}]}]}`)
}

func TestRES340(t *testing.T) {
	filter := []any{
		map[string]any{
			"criteria": []any{
				map[string]any{"key": "title", "operator": "~", "value": "refund"},
			},
		},
		map[string]any{
			"criteria": []any{
				map[string]any{"key": "ticket_state_id", "operator": "IN", "value": []any{3, 5}},
			},
		},
	}
	payloadJSON := `{"filter_query":[{"criteria":[{"key":"title","operator":"~","value":"refund"}]},{"criteria":[{"key":"ticket_state_id","operator":"IN","value":[3,5]}]}]}`
	cursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMDAwMDAwMDAwLDdd.1735000001000000"
	nextCursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMDAwMDAwMDAwLDhd.1735000001000000"
	basePath := "/tickets/search?created_since=1735000000&order=asc&order_by=updated_at&per_page=2&updated_since=1735000100"
	nextPath := basePath + "&starting_after=" + cursor
	lastPath := basePath + "&starting_after=" + nextCursor
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"tickets":{}}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"tickets":[`+ticketJSON+`],"pages":{"next":"`+server.URL()+nextPath+`","starting_after":"`+cursor+`"}}`)
		case 2:
			writeJSONBody(w, http.StatusOK, `{"tickets":[`+otherTicketJSON+`],"pages":{"next":"`+server.URL()+lastPath+`","starting_after":"`+nextCursor+`"}}`)
		default:
			writeJSONBody(w, http.StatusOK, `{"tickets":{}}`)
		}
	})
	client, err := gist.NewClient("sk-gist-read-only", gist.WithBaseURL(server.URL()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()
	empty, err := client.Tickets.Search(ctx, nil)
	if err != nil {
		t.Fatalf("Search empty: %v", err)
	}
	assertRecordsJSON(t, empty.Records(), `[]`)
	assertEqual(t, empty.Pages, map[string]any{})
	if !empty.Empty() || empty.HasNextPage() {
		t.Fatalf("empty ticket search page=%#v", empty)
	}
	stopped, err := empty.NextPage(ctx)
	if err != nil || stopped != nil {
		t.Fatalf("empty NextPage=%#v, %v; want nil, nil", stopped, err)
	}
	if count := server.Count(); count != 1 {
		t.Fatalf("requests after empty search=%d, want 1", count)
	}

	first, err := client.Tickets.Search(ctx, filter, gist.TicketSearchParams{
		PerPage:      2,
		OrderBy:      "updated_at",
		Order:        "asc",
		CreatedSince: 1735000000,
		UpdatedSince: 1735000100,
	})
	if err != nil {
		t.Fatalf("Search first page: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+ticketJSON+`]`)
	assertEqual(t, first.Pages, map[string]any{
		"next":           server.URL() + nextPath,
		"starting_after": cursor,
	})
	if !first.HasNextPage() {
		t.Fatal("first search page must have next page")
	}
	if count := server.Count(); count != 2 {
		t.Fatalf("requests before explicit NextPage=%d, want 2", count)
	}

	filter[0].(map[string]any)["criteria"].([]any)[0].(map[string]any)["value"] = "tampered"
	values := filter[1].(map[string]any)["criteria"].([]any)[0].(map[string]any)["value"].([]any)
	filter[1].(map[string]any)["criteria"].([]any)[0].(map[string]any)["value"] = append(values, 99)

	second, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("first NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[`+otherTicketJSON+`]`)
	assertEqual(t, second.Pages, map[string]any{
		"next":           server.URL() + lastPath,
		"starting_after": nextCursor,
	})
	if !second.HasNextPage() {
		t.Fatal("second search page must have next page")
	}
	if count := server.Count(); count != 3 {
		t.Fatalf("requests before second explicit NextPage=%d, want 3", count)
	}

	third, err := second.NextPage(ctx)
	if err != nil {
		t.Fatalf("second NextPage: %v", err)
	}
	assertRecordsJSON(t, third.Records(), `[]`)
	assertEqual(t, third.Pages, map[string]any{})
	if third.HasNextPage() {
		t.Fatal("final empty ticket search page must not have next page")
	}
	end, err := third.NextPage(ctx)
	if err != nil || end != nil {
		t.Fatalf("final NextPage=%#v, %v; want nil, nil", end, err)
	}

	requests := server.Requests()
	if len(requests) != 4 {
		t.Fatalf("requests=%d, want 4: %#v", len(requests), requests)
	}
	wantURIs := []string{"/tickets/search", basePath, nextPath, lastPath}
	wantBodies := []string{`{"filter_query":[]}`, payloadJSON, payloadJSON, payloadJSON}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != wantURIs[i] {
			t.Fatalf("request %d=%#v, want POST %s", i, request, wantURIs[i])
		}
		if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request %d Content-Type=%q, want application/json", i, request.Header.Get("Content-Type"))
		}
		assertMapJSON(t, decodeBodyJSON(t, request.Body), wantBodies[i])
	}
}

func TestTicketSearchFailuresAndTransport(t *testing.T) {
	t.Run("repeated next link stops auto iteration", func(t *testing.T) {
		filter := []any{
			map[string]any{
				"criteria": []any{
					map[string]any{"key": "kind", "operator": "=", "value": "internal"},
				},
			},
		}
		payloadJSON := `{"filter_query":[{"criteria":[{"key":"kind","operator":"=","value":"internal"}]}]}`
		firstPath := "/tickets/search?per_page=1"
		nextPath := "/tickets/search?per_page=1&starting_after=repeat"
		var server *captureServer
		server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusOK, `{"tickets":[`+ticketJSON+`],"pages":{"next":"`+server.URL()+nextPath+`"}}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"tickets":[`+otherTicketJSON+`],"pages":{"next":"`+server.URL()+nextPath+`"}}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		page, err := client.Tickets.Search(ctx, filter, gist.TicketSearchParams{PerPage: 1})
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		pager := page.Pager()
		var ids []any
		for {
			record, err := pager.Next(ctx)
			if err != nil {
				t.Fatalf("Pager.Next: %v", err)
			}
			if record == nil {
				break
			}
			ids = append(ids, record["id"])
		}
		assertEqual(t, ids, []any{jsonNumber("7"), jsonNumber("8")})
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2: %#v", len(requests), requests)
		}
		wantURIs := []string{firstPath, nextPath}
		for i, request := range requests {
			if request.Method != http.MethodPost || request.RequestURI != wantURIs[i] {
				t.Fatalf("request %d=%#v, want POST %s", i, request, wantURIs[i])
			}
			assertMapJSON(t, decodeBodyJSON(t, request.Body), payloadJSON)
		}
	})

	t.Run("503 never retries even with retries enabled", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
		})
		client, err := gist.NewClient(
			"sk-gist-read-only",
			gist.WithBaseURL(server.URL()),
			gist.WithMaxRetries(2),
			gist.WithPause(pause.record),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = client.Tickets.Search(context.Background(), []any{}, gist.TicketSearchParams{Page: 1})
		var serverErr *gist.ServerError
		if !errors.As(err, &serverErr) {
			t.Fatalf("got %T: %v, want ServerError", err, err)
		}
		if serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
			t.Fatalf("status=%d message=%q", serverErr.Status, serverErr.Message)
		}
		if count := server.Count(); count != 1 {
			t.Fatalf("requests=%d, want 1", count)
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPost || request.RequestURI != "/tickets/search?page=1" {
			t.Fatalf("request=%#v", request)
		}
		if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" || request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("headers=%v", request.Header)
		}
		assertMapJSON(t, decodeBodyJSON(t, request.Body), `{"filter_query":[]}`)
	})

	t.Run("mapped errors and permissions", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
			switch r.URL.RequestURI() {
			case "/tickets/search?page=1":
				writeJSONBody(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_parameters","message":"filter_query must be an array of blocks with criteria"}]}`)
			case "/tickets/search?page=0":
				writeJSONBody(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_parameters","message":"Invalid ticket pagination"}]}`)
			case "/tickets/search?order=desc":
				writeJSONBody(w, http.StatusUnauthorized, `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`)
			case "/tickets/search?order=asc":
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"Forbidden"}]}`)
			case "/tickets/search?per_page=1":
				writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":null,"message":"Couldn't find Ticket"}]}`)
			case "/tickets/search?per_page=2":
				writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
			default:
				t.Errorf("unexpected request %s", r.URL.RequestURI())
				w.WriteHeader(http.StatusInternalServerError)
			}
		})
		client, err := gist.NewClient("sk-gist-read-only", gist.WithBaseURL(server.URL()))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()

		_, err = client.Tickets.Search(ctx, "bad", gist.TicketSearchParams{Page: 1})
		var badRequest *gist.BadRequestError
		if !errors.As(err, &badRequest) {
			t.Fatalf("invalid filter got %T: %v, want BadRequestError", err, err)
		}
		if badRequest.Status != http.StatusBadRequest || badRequest.Code != "invalid_parameters" || badRequest.Message != "filter_query must be an array of blocks with criteria" {
			t.Fatalf("invalid filter status=%d code=%#v message=%q", badRequest.Status, badRequest.Code, badRequest.Message)
		}

		_, err = client.Tickets.Search(ctx, []any{}, gist.TicketSearchParams{Extra: gist.Extra{"page": 0}})
		if !errors.As(err, &badRequest) {
			t.Fatalf("pagination got %T: %v, want BadRequestError", err, err)
		}
		if badRequest.Status != http.StatusBadRequest || badRequest.Code != "invalid_parameters" || badRequest.Message != "Invalid ticket pagination" {
			t.Fatalf("pagination status=%d code=%#v message=%q", badRequest.Status, badRequest.Code, badRequest.Message)
		}

		_, err = client.Tickets.Search(ctx, []any{}, gist.TicketSearchParams{Order: "desc"})
		var auth *gist.AuthenticationError
		if !errors.As(err, &auth) {
			t.Fatalf("unauthorized got %T: %v, want AuthenticationError", err, err)
		}
		if auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Access token is missing in the request" {
			t.Fatalf("unauthorized status=%d code=%#v message=%q", auth.Status, auth.Code, auth.Message)
		}

		_, err = client.Tickets.Search(ctx, []any{}, gist.TicketSearchParams{Order: "asc"})
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("forbidden got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Forbidden" {
			t.Fatalf("forbidden status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}

		_, err = client.Tickets.Search(ctx, []any{}, gist.TicketSearchParams{PerPage: 1})
		var notFound *gist.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("missing got %T: %v, want NotFoundError", err, err)
		}
		if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Ticket" {
			t.Fatalf("missing status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
		}

		_, err = client.Tickets.Search(ctx, []any{}, gist.TicketSearchParams{PerPage: 2})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("errors body got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
			t.Fatalf("errors body status=%d message=%q", unprocessable.Status, unprocessable.Message)
		}

		requests := server.Requests()
		if len(requests) != 6 {
			t.Fatalf("requests=%d, want 6: %#v", len(requests), requests)
		}
		wantURIs := []string{
			"/tickets/search?page=1",
			"/tickets/search?page=0",
			"/tickets/search?order=desc",
			"/tickets/search?order=asc",
			"/tickets/search?per_page=1",
			"/tickets/search?per_page=2",
		}
		wantBodies := []string{
			`{"filter_query":"bad"}`,
			`{"filter_query":[]}`,
			`{"filter_query":[]}`,
			`{"filter_query":[]}`,
			`{"filter_query":[]}`,
			`{"filter_query":[]}`,
		}
		for i, request := range requests {
			if request.Method != http.MethodPost || request.RequestURI != wantURIs[i] {
				t.Fatalf("request %d=%#v, want POST %s", i, request, wantURIs[i])
			}
			if request.Header.Get("Authorization") != "Bearer sk-gist-read-only" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
			if request.Header.Get("Content-Type") != "application/json" {
				t.Fatalf("request %d Content-Type=%q, want application/json", i, request.Header.Get("Content-Type"))
			}
			assertMapJSON(t, decodeBodyJSON(t, request.Body), wantBodies[i])
		}
	})

	t.Run("unserializable filter query rejected locally", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		_, err := client.Tickets.Search(context.Background(), make(chan int))
		requireArgError(t, err, "filter_query must be JSON serializable")
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})
}
