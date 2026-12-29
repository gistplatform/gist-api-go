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

const createdCustomerTicketJSON = `{"id":7,"number":42,"kind":"customer","title":"Refund","description":"Charged twice","ticket_type":{"id":9,"name":"Refund request","icon":"refund"},"ticket_state":{"id":3,"category":"submitted","team_label":"New","customer_label":"Received"},"fields":{"14":"Size","15":true},"contact":{"id":42,"email":"ada@example.com"},"company_id":12,"team_assigned_id":null,"teammate_assigned_id":5,"open":true,"state":"open","conversation_id":101,"linked_conversation_id":null,"shared":false,"unknown_provider":{"destination":"kept"}}`

const internalTicketJSON = `{"id":8,"number":43,"kind":"internal","title":"Stock","team_assigned_id":6,"teammate_assigned_id":5}`

const nullTeamTicketJSON = `{"id":9,"number":44,"kind":"internal","title":"Stock","team_assigned_id":null,"teammate_assigned_id":5}`

const followUpTicketJSON = `{"id":10,"number":45,"kind":"customer","title":"Follow up","team_assigned_id":null,"teammate_assigned_id":null}`

const convertedTicketJSON = `{"id":7,"number":42,"kind":"customer","title":"Charged twice","conversation_id":42,"team_assigned_id":null,"teammate_assigned_id":null,"unknown_field":{"retained":true}}`

const updatedTicketJSON = `{"id":7,"number":42,"kind":"internal","title":"Recount","description":null,"company_id":12,"fields":{"14":"Billing","15":null,"16":3,"17":false},"unknown_field":{"retained":true}}`

const ticketNoteJSON = `{"id":21,"ticket_id":7,"message_type":"note","is_inbound":false,"created_at":1735000200,"updated_at":1735000200,"channel":"api","author":{"type":"teammate","id":5,"email":"ada@example.com"},"body":"Stock checked"}`

const botTicketNoteJSON = `{"id":22,"ticket_id":7,"message_type":"note","is_inbound":false,"created_at":1735000200,"updated_at":1735000200,"channel":"api","author":{"type":"bot"},"body":"Automated note"}`

const reviewedTicketNoteJSON = `{"id":23,"ticket_id":7,"message_type":"note","is_inbound":false,"created_at":1735000200,"updated_at":1735000200,"channel":"api","author":{"type":"teammate","id":5,"email":"ada@example.com"},"body":"Reviewing"}`

var (
	assignedTeammateTicketJSON = strings.Replace(ticketJSON, `"teammate_assigned_id":null`, `"teammate_assigned_id":5`, 1)
	assignedTeamTicketJSON     = strings.Replace(ticketJSON, `"team_assigned_id":null`, `"team_assigned_id":9`, 1)
	closedTicketJSON           = strings.Replace(ticketJSON, `"state":"open"`, `"state":"closed"`, 1)
	snoozedTicketJSON          = strings.Replace(
		strings.Replace(ticketJSON, `"state":"open"`, `"state":"snoozed"`, 1),
		`"snoozed_until":null`, `"snoozed_until":1800000000`, 1,
	)
	unlinkedTicketJSON      = strings.Replace(ticketJSON, `"linked_conversation_id":42`, `"linked_conversation_id":null`, 1)
	unlinkedOtherTicketJSON = strings.Replace(otherTicketJSON, `"linked_conversation_id":42`, `"linked_conversation_id":null`, 1)
	sharedTicketJSON        = strings.Replace(ticketJSON, `"shared":false`, `"shared":true`, 1)
	sharedOtherTicketJSON   = strings.Replace(otherTicketJSON, `"shared":false`, `"shared":true`, 1)
	deletedTicketJSON       = strings.Replace(ticketJSON, `"title":"Refund escalation"`, `"title":"Deleted ticket"`, 1)
	actorDeletedTicketJSON  = strings.Replace(ticketJSON, `"title":"Refund escalation"`, `"title":"Deleted"`, 1)
)

func TestRES341(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ticket":`+createdCustomerTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	fields := map[string]any{"14": "Size", "15": true}
	got, err := client.Tickets.Create(context.Background(), gist.TicketParams{
		TicketTypeID:      9,
		TicketStateID:     3,
		CompanyID:         12,
		Title:             "Refund",
		Description:       contentString("Charged twice"),
		Fields:            fields,
		SkipNotifications: contentBool(false),
		Contact:           map[string]any{"email": "ada@example.com"},
		Message:           map[string]any{"body": "I was charged twice", "from": map[string]any{"type": "contact"}},
		TeammateID:        5,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, createdCustomerTicketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{
		"ticket_type_id":9,
		"ticket_state_id":3,
		"company_id":12,
		"title":"Refund",
		"description":"Charged twice",
		"fields":{"14":"Size","15":true},
		"skip_notifications":false,
		"contact":{"email":"ada@example.com"},
		"message":{"body":"I was charged twice","from":{"type":"contact"}},
		"teammate_id":5
	}`)
	assertMapJSON(t, fields, `{"14":"Size","15":true}`)
}

func TestRES342(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusCreated, `{"ticket":`+internalTicketJSON+`}`)
		case 1:
			writeJSONBody(w, http.StatusCreated, `{"ticket":`+nullTeamTicketJSON+`}`)
		default:
			writeJSONBody(w, http.StatusCreated, `{"ticket":`+followUpTicketJSON+`}`)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	contact := map[string]any{"id": 42}
	from := map[string]any{"type": "bot"}
	first, err := client.Tickets.Create(ctx, gist.TicketParams{
		TicketTypeID:       10,
		Title:              "Stock",
		Contact:            contact,
		ConversationID:     77,
		TeammateAssignedID: 5,
		From:               from,
	})
	if err != nil {
		t.Fatalf("Create omitted team: %v", err)
	}
	explicitNull := gist.Extra{"team_assigned_id": nil}
	second, err := client.Tickets.Create(ctx, gist.TicketParams{
		TicketTypeID:       10,
		Title:              "Stock",
		Contact:            contact,
		ConversationID:     77,
		TeammateAssignedID: 5,
		From:               from,
		Extra:              explicitNull,
	})
	if err != nil {
		t.Fatalf("Create explicit null team: %v", err)
	}
	message := map[string]any{"body": "We are on it", "from": map[string]any{"type": "teammate", "email": "ada@example.com"}}
	third, err := client.Tickets.Create(ctx, gist.TicketParams{
		TicketTypeID:      9,
		Title:             "Follow up",
		Contact:           map[string]any{"user_id": "buyer-1"},
		Message:           message,
		Email:             "ada@example.com",
		SkipNotifications: contentBool(false),
	})
	if err != nil {
		t.Fatalf("Create customer teammate message: %v", err)
	}
	assertMapJSON(t, first, internalTicketJSON)
	assertEqual(t, first["team_assigned_id"], jsonNumber("6"))
	assertMapJSON(t, second, nullTeamTicketJSON)
	if value, exists := second["team_assigned_id"]; !exists || value != nil {
		t.Fatalf("explicit null team=%#v exists=%t, want explicit null", value, exists)
	}
	assertMapJSON(t, third, followUpTicketJSON)
	requests := server.Requests()
	if len(requests) != 3 {
		t.Fatalf("requests=%d, want 3", len(requests))
	}
	wantBodies := []string{
		`{"ticket_type_id":10,"title":"Stock","contact":{"id":42},"conversation_id":77,"teammate_assigned_id":5,"from":{"type":"bot"}}`,
		`{"ticket_type_id":10,"title":"Stock","contact":{"id":42},"conversation_id":77,"team_assigned_id":null,"teammate_assigned_id":5,"from":{"type":"bot"}}`,
		`{"ticket_type_id":9,"title":"Follow up","contact":{"user_id":"buyer-1"},"message":{"body":"We are on it","from":{"type":"teammate","email":"ada@example.com"}},"email":"ada@example.com","skip_notifications":false}`,
	}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != "/tickets" {
			t.Fatalf("request %d=%#v", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, wantBodies[i])
	}
	assertEqual(t, contact, map[string]any{"id": 42})
	assertEqual(t, from, map[string]any{"type": "bot"})
	assertMapJSON(t, message, `{"body":"We are on it","from":{"type":"teammate","email":"ada@example.com"}}`)
	if value, exists := explicitNull["team_assigned_id"]; !exists || value != nil {
		t.Fatalf("caller extra mutated: %#v", explicitNull)
	}
}

func TestRES343(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ticket":`+convertedTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Conversations.ConvertToTicket(context.Background(), 42, gist.TicketParams{
		TicketTypeID:      9,
		Title:             "Charged twice",
		SkipNotifications: contentBool(false),
		TeammateID:        5,
	})
	if err != nil {
		t.Fatalf("ConvertToTicket: %v", err)
	}
	assertMapJSON(t, got, convertedTicketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/conversations/42/convert" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"ticket_type_id":9,"title":"Charged twice","skip_notifications":false,"teammate_id":5}`)
}

func TestRES344(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusCreated, `{"ticket":`+convertedTicketJSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusConflict, `{"ticket":`+convertedTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	first, err := client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
	if err != nil {
		t.Fatalf("first ConvertToTicket: %v", err)
	}
	assertMapJSON(t, first, convertedTicketJSON)
	_, err = client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
	apiErr, ok := err.(*gist.APIError)
	if !ok {
		t.Fatalf("second ConvertToTicket got %T: %v, want plain *gist.APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Message != "HTTP 409" {
		t.Fatalf("status=%d message=%q, want 409 HTTP 409", apiErr.Status, apiErr.Message)
	}
	assertMapJSON(t, decodeBodyJSON(t, []byte(apiErr.Body)), `{"ticket":`+convertedTicketJSON+`}`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != "/conversations/42/convert" {
			t.Fatalf("request %d=%#v", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, `{"ticket_type_id":9}`)
	}
}

func TestRES345(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+updatedTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Update(context.Background(), 7, gist.TicketParams{
		Title:         "Recount",
		CompanyID:     12,
		TicketStateID: 3,
		TicketTypeID:  9,
		From:          map[string]any{"type": "bot"},
		Extra:         gist.Extra{"description": nil},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, updatedTicketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{
		"title":"Recount",
		"description":null,
		"company_id":12,
		"ticket_state_id":3,
		"ticket_type_id":9,
		"from":{"type":"bot"}
	}`)
}

func TestRES346(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+updatedTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	fields := map[string]any{"14": "Billing", "15": nil, "16": 3, "17": false}
	got, err := client.Tickets.Update(context.Background(), 7, gist.TicketParams{
		Title:             "Recount",
		Fields:            fields,
		SkipNotifications: contentBool(false),
		From:              map[string]any{"type": "teammate", "teammate_id": 5},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, updatedTicketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{
		"title":"Recount",
		"fields":{"14":"Billing","15":null,"16":3,"17":false},
		"skip_notifications":false,
		"from":{"type":"teammate","teammate_id":5}
	}`)
	body := decodeBodyJSON(t, request.Body).(map[string]any)
	for _, forbidden := range []string{"contact", "message", "conversation_id", "team_assigned_id", "teammate_assigned_id"} {
		if _, exists := body[forbidden]; exists {
			t.Fatalf("update added forbidden key %q: %#v", forbidden, body)
		}
	}
	assertEqual(t, fields, map[string]any{"14": "Billing", "15": nil, "16": 3, "17": false})
}

func TestRES347(t *testing.T) {
	pageURL := "https://api.getgist.com/tickets/7/messages?order=desc&order_by=created_at&page=2&per_page=50"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"messages":[`+ticketNoteJSON+`],"pages":{"first":"`+pageURL+`","last":"`+pageURL+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Tickets.Messages(context.Background(), 7, gist.TicketMessagesParams{
		Page:    2,
		PerPage: 50,
		OrderBy: "created_at",
		Order:   "desc",
	})
	if err != nil {
		t.Fatalf("Messages: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[`+ticketNoteJSON+`]`)
	assertEqual(t, page.Pages, map[string]any{"first": pageURL, "last": pageURL})
	if page.HasNextPage() {
		t.Fatal("numbered messages page without next must not have next page")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/tickets/7/messages?order=desc&order_by=created_at&page=2&per_page=50" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES348(t *testing.T) {
	cursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMTUwMDAwMDAwLDdd.1735000200000000"
	nextCursor := "WyJ1cGRhdGVkX2F0IiwiYXNjIiwxNzM1MDAwMTAwMDAwMDAwLDZd.1735000200000000"
	firstPath := "/tickets/7/messages?order=asc&order_by=updated_at&per_page=1&starting_after=" + cursor
	nextPath := "/tickets/7/messages?order=asc&order_by=updated_at&per_page=1&starting_after=" + nextCursor
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"messages":[`+ticketNoteJSON+`],"pages":{"next":"`+server.URL()+nextPath+`","starting_after":"`+cursor+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"messages":[],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	first, err := client.Tickets.Messages(ctx, 7, gist.TicketMessagesParams{
		PerPage:       1,
		OrderBy:       "updated_at",
		Order:         "asc",
		StartingAfter: cursor,
	})
	if err != nil {
		t.Fatalf("Messages cursor: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+ticketNoteJSON+`]`)
	assertEqual(t, first.Pages, map[string]any{
		"next":           server.URL() + nextPath,
		"starting_after": cursor,
	})
	if !first.HasNextPage() {
		t.Fatal("cursor messages page must have next page")
	}
	if server.Count() != 1 {
		t.Fatalf("requests before explicit NextPage=%d, want 1", server.Count())
	}
	empty, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if empty == nil {
		t.Fatal("NextPage returned nil, want empty page")
	}
	assertRecordsJSON(t, empty.Records(), `[]`)
	assertEqual(t, empty.Pages, map[string]any{})
	if !empty.Empty() || empty.HasNextPage() {
		t.Fatalf("empty messages page=%#v", empty)
	}
	stopped, err := empty.NextPage(ctx)
	if err != nil || stopped != nil {
		t.Fatalf("empty NextPage=%#v, %v; want nil, nil", stopped, err)
	}
	requests := server.Requests()
	wantURIs := []string{firstPath, nextPath}
	if len(requests) != len(wantURIs) {
		t.Fatalf("requests=%d, want %d: %#v", len(requests), len(wantURIs), requests)
	}
	for i, wantURI := range wantURIs {
		if requests[i].Method != http.MethodGet || requests[i].RequestURI != wantURI {
			t.Fatalf("request %d=%#v, want GET %s", i, requests[i], wantURI)
		}
		if requests[i].Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, requests[i].Header.Get("Authorization"))
		}
		if requests[i].Header.Get("Content-Type") != "" || len(requests[i].Body) != 0 {
			t.Fatalf("request %d sent body or content type: %#v", i, requests[i])
		}
	}
}

func TestRES349(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"message":`+ticketNoteJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.AddNote(context.Background(), 7, gist.TicketParams{
		TeammateID:  5,
		Body:        "Stock checked",
		MessageType: "note",
	})
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}
	assertMapJSON(t, got, ticketNoteJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/messages" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"teammate_id":5,"body":"Stock checked","message_type":"note"}`)
	if strings.HasPrefix(request.Path, "/conversations/") {
		t.Fatalf("add_note called conversation endpoint: %#v", request)
	}
}

func TestRES350(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"message":`+botTicketNoteJSON+`}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"message":`+reviewedTicketNoteJSON+`}`)
		default:
			writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"internal_ticket_notes_only","message":"Internal tickets accept notes only."}]}`)
		}
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	bot, err := client.Tickets.AddNote(ctx, 7, gist.TicketParams{
		From: map[string]any{"type": "bot"},
		Body: "Automated note",
	})
	if err != nil {
		t.Fatalf("AddNote bot: %v", err)
	}
	assertMapJSON(t, bot, botTicketNoteJSON)
	if author, ok := bot["author"].(map[string]any); !ok || author["type"] != "bot" {
		t.Fatalf("bot author=%#v", bot["author"])
	}
	human, err := client.Tickets.AddNote(ctx, 7, gist.TicketParams{
		Email: "ada@example.com",
		Body:  "Reviewing",
	})
	if err != nil {
		t.Fatalf("AddNote email: %v", err)
	}
	assertMapJSON(t, human, reviewedTicketNoteJSON)
	if author, ok := human["author"].(map[string]any); !ok || author["type"] != "teammate" || author["email"] != "ada@example.com" {
		t.Fatalf("human author=%#v", human["author"])
	}
	_, err = client.Tickets.AddNote(ctx, 7, gist.TicketParams{
		TeammateID:  5,
		Body:        "Public?",
		MessageType: "reply",
	})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("reply got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "internal_ticket_notes_only" || unprocessable.Message != "Internal tickets accept notes only." {
		t.Fatalf("reply status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	requests := server.Requests()
	if len(requests) != 3 {
		t.Fatalf("requests=%d, want 3", len(requests))
	}
	wantBodies := []string{
		`{"from":{"type":"bot"},"body":"Automated note"}`,
		`{"email":"ada@example.com","body":"Reviewing"}`,
		`{"teammate_id":5,"body":"Public?","message_type":"reply"}`,
	}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/messages" {
			t.Fatalf("request %d=%#v, want POST /tickets/7/messages", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, wantBodies[i])
	}
}

func TestRES351(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+assignedTeammateTicketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Assign(context.Background(), 7, gist.TicketParams{
		AssigneeID: 5,
		From:       map[string]any{"type": "bot"},
	})
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}
	assertMapJSON(t, got, assignedTeammateTicketJSON)
	if got["teammate_assigned_id"] != jsonNumber("5") {
		t.Fatalf("teammate_assigned_id=%#v", got["teammate_assigned_id"])
	}
	if value, exists := got["team_assigned_id"]; !exists || value != nil {
		t.Fatalf("team_assigned_id=%#v exists=%t, want null", value, exists)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7/assign" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"assignee_id":5,"from":{"type":"bot"}}`)
}

func TestRES352(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ticket":`+assignedTeamTicketJSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ticket":`+ticketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	team, err := client.Tickets.Assign(ctx, 7, gist.TicketParams{
		AssigneeID:   9,
		AssigneeType: "team",
	})
	if err != nil {
		t.Fatalf("Assign team: %v", err)
	}
	cleared, err := client.Tickets.Assign(ctx, 7, gist.TicketParams{
		Extra: gist.Extra{"assignee_id": nil},
	})
	if err != nil {
		t.Fatalf("Assign null: %v", err)
	}
	assertMapJSON(t, team, assignedTeamTicketJSON)
	assertMapJSON(t, cleared, ticketJSON)
	if team["team_assigned_id"] != jsonNumber("9") {
		t.Fatalf("team_assigned_id=%#v", team["team_assigned_id"])
	}
	if value, exists := team["teammate_assigned_id"]; !exists || value != nil {
		t.Fatalf("teammate_assigned_id=%#v exists=%t, want null", value, exists)
	}
	if value, exists := cleared["team_assigned_id"]; !exists || value != nil {
		t.Fatalf("cleared team_assigned_id=%#v exists=%t, want null", value, exists)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	wantBodies := []string{
		`{"assignee_id":9,"assignee_type":"team"}`,
		`{"assignee_id":null}`,
	}
	for i, request := range requests {
		if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7/assign" {
			t.Fatalf("request %d=%#v, want PATCH /tickets/7/assign", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, wantBodies[i])
	}
	body := decodeBodyJSON(t, requests[1].Body).(map[string]any)
	if value, exists := body["assignee_id"]; !exists || value != nil {
		t.Fatalf("explicit null assignee_id=%#v exists=%t", value, exists)
	}
}

func TestRES353(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+closedTicketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.ChangeStatus(context.Background(), 7, gist.TicketParams{
		State: "closed",
		From:  map[string]any{"type": "bot"},
	})
	if err != nil {
		t.Fatalf("ChangeStatus: %v", err)
	}
	assertMapJSON(t, got, closedTicketJSON)
	if got["state"] != "closed" {
		t.Fatalf("state=%#v", got["state"])
	}
	if value, exists := got["snoozed_until"]; !exists || value != nil {
		t.Fatalf("snoozed_until=%#v exists=%t, want null", value, exists)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7/status" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"state":"closed","from":{"type":"bot"}}`)
}

func TestRES354(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ticket":`+snoozedTicketJSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"use_conversation","message":"Use the conversation for this customer ticket."}]}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	got, err := client.Tickets.ChangeStatus(ctx, 7, gist.TicketParams{
		State:       "snoozed",
		SnoozeUntil: 1800000000,
		Email:       "ada@example.com",
	})
	if err != nil {
		t.Fatalf("ChangeStatus snooze: %v", err)
	}
	assertMapJSON(t, got, snoozedTicketJSON)
	if got["state"] != "snoozed" || got["snoozed_until"] != jsonNumber("1800000000") {
		t.Fatalf("state=%#v snoozed_until=%#v", got["state"], got["snoozed_until"])
	}
	_, err = client.Tickets.ChangeStatus(ctx, 8, gist.TicketParams{
		State:      "closed",
		TeammateID: 5,
	})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("customer ticket got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "use_conversation" || unprocessable.Message != "Use the conversation for this customer ticket." {
		t.Fatalf("customer ticket status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	wantURIs := []string{"/tickets/7/status", "/tickets/8/status"}
	wantBodies := []string{
		`{"state":"snoozed","snooze_until":1800000000,"email":"ada@example.com"}`,
		`{"state":"closed","teammate_id":5}`,
	}
	for i, request := range requests {
		if request.Method != http.MethodPatch || request.RequestURI != wantURIs[i] {
			t.Fatalf("request %d=%#v, want PATCH %s", i, request, wantURIs[i])
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, wantBodies[i])
	}
}

func TestRES355(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+ticketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Link(context.Background(), 7, gist.TicketParams{
		ConversationID: 42,
		From:           map[string]any{"type": "bot"},
	})
	if err != nil {
		t.Fatalf("Link: %v", err)
	}
	assertMapJSON(t, got, ticketJSON)
	if got["linked_conversation_id"] != jsonNumber("42") {
		t.Fatalf("linked_conversation_id=%#v", got["linked_conversation_id"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/link" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"conversation_id":42,"from":{"type":"bot"}}`)
}

func TestRES356(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"other_contact","message":"Choose a conversation with the same contact."}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Tickets.Link(context.Background(), 7, gist.TicketParams{ConversationID: 43})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "other_contact" || unprocessable.Message != "Choose a conversation with the same contact." {
		t.Fatalf("status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/link" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"conversation_id":43}`)
}

func TestRES357(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+unlinkedTicketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Unlink(context.Background(), 7, gist.TicketParams{
		ConversationID: 42,
		TeammateID:     5,
	})
	if err != nil {
		t.Fatalf("Unlink: %v", err)
	}
	assertMapJSON(t, got, unlinkedTicketJSON)
	if value, exists := got["linked_conversation_id"]; !exists || value != nil {
		t.Fatalf("linked_conversation_id=%#v exists=%t, want null", value, exists)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/tickets/7/link" || request.RawQuery != "" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"conversation_id":42,"teammate_id":5}`)
}

func TestRES358(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ticket":`+unlinkedOtherTicketJSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"shared","message":"A shared ticket cannot be unlinked or moved."}]}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	got, err := client.Tickets.Unlink(ctx, 8, gist.TicketParams{ConversationID: 42})
	if err != nil {
		t.Fatalf("Unlink: %v", err)
	}
	assertMapJSON(t, got, unlinkedOtherTicketJSON)
	if value, exists := got["linked_conversation_id"]; !exists || value != nil {
		t.Fatalf("linked_conversation_id=%#v exists=%t, want null", value, exists)
	}
	_, err = client.Tickets.Unlink(ctx, 9, gist.TicketParams{ConversationID: 42})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "shared" || unprocessable.Message != "A shared ticket cannot be unlinked or moved." {
		t.Fatalf("status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	wantURIs := []string{"/tickets/8/link", "/tickets/9/link"}
	for i, request := range requests {
		if request.Method != http.MethodDelete || request.RequestURI != wantURIs[i] || request.RawQuery != "" {
			t.Fatalf("request %d=%#v, want DELETE %s with no query", i, request, wantURIs[i])
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, `{"conversation_id":42}`)
	}
}

func TestRES359(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+sharedTicketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Share(context.Background(), 7, gist.TicketParams{
		From: map[string]any{"type": "bot"},
	})
	if err != nil {
		t.Fatalf("Share: %v", err)
	}
	assertMapJSON(t, got, sharedTicketJSON)
	if got["shared"] != true {
		t.Fatalf("shared=%#v, want true", got["shared"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/share" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"from":{"type":"bot"}}`)
}

func TestRES360(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"ticket":`+sharedOtherTicketJSON+`}`)
			return
		}
		writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"already_shared","message":"This conversation already shares a ticket."}]}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	got, err := client.Tickets.Share(ctx, 8)
	if err != nil {
		t.Fatalf("Share: %v", err)
	}
	assertMapJSON(t, got, sharedOtherTicketJSON)
	if got["shared"] != true {
		t.Fatalf("shared=%#v, want true", got["shared"])
	}
	_, err = client.Tickets.Share(ctx, 7)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "already_shared" || unprocessable.Message != "This conversation already shares a ticket." {
		t.Fatalf("status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	wantURIs := []string{"/tickets/8/share", "/tickets/7/share"}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != wantURIs[i] {
			t.Fatalf("request %d=%#v, want POST %s", i, request, wantURIs[i])
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		if string(request.Body) != "{}" {
			t.Fatalf("request %d body=%q, want {}", i, string(request.Body))
		}
		contentAssertJSONBody(t, request, `{}`)
	}
}

func TestRES361(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+deletedTicketJSON+`,"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Tickets.Delete(context.Background(), 7)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, deletedTicketJSON)
	if got["id"] != jsonNumber("7") {
		t.Fatalf("id=%#v, want 7", got["id"])
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/tickets/7" || request.RawQuery != "" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("DELETE sent body or content type: %#v", request)
	}
}

func TestRES362(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ticket":`+actorDeletedTicketJSON+`}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	got, err := client.Tickets.Delete(ctx, 7, gist.TicketParams{
		From: map[string]any{"type": "bot"},
	})
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, actorDeletedTicketJSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/tickets/7" || request.RawQuery != "" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"from":{"type":"bot"}}`)

	baseURL, accepts := startClosingServer(t)
	pause := &pauseRecorder{}
	retrying, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = retrying.Tickets.Delete(ctx, 8)
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("lost delete got %T: %v, want ConnectionError", err, err)
	}
	if accepts() != 1 {
		t.Fatalf("connections=%d, want 1", accepts())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestTicketLinkShareDeleteFailuresAndTransport(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			ticketMessage := "ticket_id is required"
			idMessage := "id is required"
			if invalid == "." || invalid == ".." {
				ticketMessage = "ticket_id is invalid"
				idMessage = "id is invalid"
			}
			_, err := client.Tickets.Link(ctx, invalid, gist.TicketParams{ConversationID: 42})
			requireArgError(t, err, ticketMessage)
			_, err = client.Tickets.Unlink(ctx, invalid, gist.TicketParams{ConversationID: 42})
			requireArgError(t, err, ticketMessage)
			_, err = client.Tickets.Share(ctx, invalid)
			requireArgError(t, err, ticketMessage)
			_, err = client.Tickets.Delete(ctx, invalid)
			requireArgError(t, err, idMessage)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("path ids encode once", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ticket":{"id":7}}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		if _, err := client.Tickets.Link(ctx, "a.b/c", gist.TicketParams{ConversationID: 42}); err != nil {
			t.Fatalf("Link: %v", err)
		}
		if _, err := client.Tickets.Unlink(ctx, "a.b/c", gist.TicketParams{ConversationID: 42}); err != nil {
			t.Fatalf("Unlink: %v", err)
		}
		if _, err := client.Tickets.Share(ctx, "a.b/c"); err != nil {
			t.Fatalf("Share: %v", err)
		}
		if _, err := client.Tickets.Delete(ctx, "a.b/c"); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		requests := server.Requests()
		want := []struct {
			method string
			uri    string
		}{
			{http.MethodPost, "/tickets/a%2Eb%2Fc/link"},
			{http.MethodDelete, "/tickets/a%2Eb%2Fc/link"},
			{http.MethodPost, "/tickets/a%2Eb%2Fc/share"},
			{http.MethodDelete, "/tickets/a%2Eb%2Fc"},
		}
		if len(requests) != len(want) {
			t.Fatalf("requests=%d, want %d", len(requests), len(want))
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
		}
	})

	t.Run("actor fields pass through", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ticket":{"id":7}}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		if _, err := client.Tickets.Link(ctx, 7, gist.TicketParams{
			ConversationID: 42, Email: "ada@example.com",
		}); err != nil {
			t.Fatalf("Link: %v", err)
		}
		if _, err := client.Tickets.Unlink(ctx, 8, gist.TicketParams{
			ConversationID: 42, From: map[string]any{"type": "teammate", "teammate_id": 5},
		}); err != nil {
			t.Fatalf("Unlink: %v", err)
		}
		if _, err := client.Tickets.Share(ctx, 9, gist.TicketParams{TeammateID: 5}); err != nil {
			t.Fatalf("Share: %v", err)
		}
		if _, err := client.Tickets.Delete(ctx, 10, gist.TicketParams{Email: "ada@example.com"}); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		requests := server.Requests()
		want := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodPost, "/tickets/7/link", `{"conversation_id":42,"email":"ada@example.com"}`},
			{http.MethodDelete, "/tickets/8/link", `{"conversation_id":42,"from":{"type":"teammate","teammate_id":5}}`},
			{http.MethodPost, "/tickets/9/share", `{"teammate_id":5}`},
			{http.MethodDelete, "/tickets/10", `{"email":"ada@example.com"}`},
		}
		if len(requests) != len(want) {
			t.Fatalf("requests=%d, want %d", len(requests), len(want))
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
			contentAssertJSONBody(t, request, want[i].body)
		}
	})

	t.Run("maps unlink body, auth, permission, unavailable and customer-ticket refusals", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			switch index {
			case 0:
				writeJSONBody(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_parameters","message":"Provide conversation_id in the JSON body."}]}`)
			case 1:
				writeJSONBody(w, http.StatusUnauthorized, `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`)
			case 2:
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`)
			case 3:
				writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"10","message":"Couldn't find Ticket"}]}`)
			default:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"use_conversation","message":"Use the conversation for this customer ticket."}]}`)
			}
		})
		client, err := gist.NewClient("api-key", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()

		_, err = client.Tickets.Unlink(ctx, 7, gist.TicketParams{ConversationID: 42})
		var badRequest *gist.BadRequestError
		if !errors.As(err, &badRequest) {
			t.Fatalf("unlink body got %T: %v, want BadRequestError", err, err)
		}
		if badRequest.Status != http.StatusBadRequest || badRequest.Code != "invalid_parameters" || badRequest.Message != "Provide conversation_id in the JSON body." {
			t.Fatalf("unlink body status=%d code=%#v message=%q", badRequest.Status, badRequest.Code, badRequest.Message)
		}

		_, err = client.Tickets.Link(ctx, 8, gist.TicketParams{ConversationID: 42})
		var auth *gist.AuthenticationError
		if !errors.As(err, &auth) {
			t.Fatalf("link auth got %T: %v, want AuthenticationError", err, err)
		}
		if auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Access token is missing in the request" {
			t.Fatalf("link auth status=%d code=%#v message=%q", auth.Status, auth.Code, auth.Message)
		}

		_, err = client.Tickets.Share(ctx, 9)
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("share scope got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("share scope status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}

		_, err = client.Tickets.Delete(ctx, 10)
		var notFound *gist.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("delete unavailable got %T: %v, want NotFoundError", err, err)
		}
		if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Ticket" {
			t.Fatalf("delete unavailable status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
		}

		_, err = client.Tickets.Link(ctx, 11, gist.TicketParams{ConversationID: 43})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("customer link got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "use_conversation" || unprocessable.Message != "Use the conversation for this customer ticket." {
			t.Fatalf("customer link status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
		}

		requests := server.Requests()
		if len(requests) != 5 {
			t.Fatalf("requests=%d, want 5", len(requests))
		}
		want := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodDelete, "/tickets/7/link", `{"conversation_id":42}`},
			{http.MethodPost, "/tickets/8/link", `{"conversation_id":42}`},
			{http.MethodPost, "/tickets/9/share", `{}`},
			{http.MethodDelete, "/tickets/10", ""},
			{http.MethodPost, "/tickets/11/link", `{"conversation_id":43}`},
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
			if request.Header.Get("Authorization") != "Bearer api-key" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
			if want[i].body == "" {
				if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
					t.Fatalf("request %d sent body or content type: %#v", i, request)
				}
			} else {
				contentAssertJSONBody(t, request, want[i].body)
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})

	t.Run("429 retries on writes", func(t *testing.T) {
		calls := []struct {
			name   string
			method string
			uri    string
			body   string
			call   func(context.Context, *gist.Client) (map[string]any, error)
		}{
			{"link", http.MethodPost, "/tickets/7/link", `{"conversation_id":42}`, func(ctx context.Context, c *gist.Client) (map[string]any, error) {
				return c.Tickets.Link(ctx, 7, gist.TicketParams{ConversationID: 42})
			}},
			{"unlink", http.MethodDelete, "/tickets/8/link", `{"conversation_id":42}`, func(ctx context.Context, c *gist.Client) (map[string]any, error) {
				return c.Tickets.Unlink(ctx, 8, gist.TicketParams{ConversationID: 42})
			}},
			{"share", http.MethodPost, "/tickets/9/share", `{}`, func(ctx context.Context, c *gist.Client) (map[string]any, error) {
				return c.Tickets.Share(ctx, 9)
			}},
			{"delete", http.MethodDelete, "/tickets/10", "", func(ctx context.Context, c *gist.Client) (map[string]any, error) {
				return c.Tickets.Delete(ctx, 10)
			}},
		}
		for _, tc := range calls {
			t.Run(tc.name, func(t *testing.T) {
				pause := &pauseRecorder{}
				server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
					if index == 0 {
						writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
						return
					}
					writeJSONBody(w, http.StatusOK, `{"ticket":{"id":7}}`)
				})
				client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
				got, err := tc.call(context.Background(), client)
				if err != nil {
					t.Fatalf("%s 429 retry: %v", tc.name, err)
				}
				if got["id"] != jsonNumber("7") {
					t.Fatalf("%s id=%#v, want 7", tc.name, got["id"])
				}
				requests := server.Requests()
				if len(requests) != 2 {
					t.Fatalf("%s requests=%d, want 2", tc.name, len(requests))
				}
				for i, request := range requests {
					if request.Method != tc.method || request.RequestURI != tc.uri {
						t.Fatalf("%s request %d=%#v, want %s %s", tc.name, i, request, tc.method, tc.uri)
					}
					if tc.body == "" {
						if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
							t.Fatalf("%s request %d sent body or content type: %#v", tc.name, i, request)
						}
					} else {
						contentAssertJSONBody(t, request, tc.body)
					}
				}
				if len(pause.durations()) != 1 {
					t.Fatalf("%s pauses=%v, want 1", tc.name, pause.durations())
				}
			})
		}
	})

	t.Run("lost write responses make one attempt with retries", func(t *testing.T) {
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
				name: "link",
				call: func() (map[string]any, error) {
					return client.Tickets.Link(ctx, 7, gist.TicketParams{ConversationID: 42})
				},
			},
			{
				name: "unlink",
				call: func() (map[string]any, error) {
					return client.Tickets.Unlink(ctx, 8, gist.TicketParams{ConversationID: 42})
				},
			},
			{
				name: "share",
				call: func() (map[string]any, error) {
					return client.Tickets.Share(ctx, 9)
				},
			},
			{
				name: "delete",
				call: func() (map[string]any, error) {
					return client.Tickets.Delete(ctx, 10)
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

	t.Run("503 writes make one attempt with retries", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
		})
		client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		ctx := context.Background()
		calls := []struct {
			name string
			call func() (map[string]any, error)
		}{
			{
				name: "link",
				call: func() (map[string]any, error) {
					return client.Tickets.Link(ctx, 7, gist.TicketParams{ConversationID: 42})
				},
			},
			{
				name: "unlink",
				call: func() (map[string]any, error) {
					return client.Tickets.Unlink(ctx, 8, gist.TicketParams{ConversationID: 42})
				},
			},
			{
				name: "share",
				call: func() (map[string]any, error) {
					return client.Tickets.Share(ctx, 9)
				},
			},
			{
				name: "delete",
				call: func() (map[string]any, error) {
					return client.Tickets.Delete(ctx, 10)
				},
			},
		}
		for index, tc := range calls {
			_, err := tc.call()
			var serverErr *gist.ServerError
			if !errors.As(err, &serverErr) {
				t.Fatalf("%s got %T: %v, want ServerError", tc.name, err, err)
			}
			if serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
				t.Fatalf("%s status=%d message=%q", tc.name, serverErr.Status, serverErr.Message)
			}
			if server.Count() != index+1 {
				t.Fatalf("%s requests=%d, want %d", tc.name, server.Count(), index+1)
			}
		}
		requests := server.Requests()
		wantMethods := []string{http.MethodPost, http.MethodDelete, http.MethodPost, http.MethodDelete}
		wantURIs := []string{"/tickets/7/link", "/tickets/8/link", "/tickets/9/share", "/tickets/10"}
		for i, request := range requests {
			if request.Method != wantMethods[i] || request.RequestURI != wantURIs[i] {
				t.Fatalf("request %d=%#v, want %s %s", i, request, wantMethods[i], wantURIs[i])
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})
}

func TestTicketPrivateActivityFailuresAndTransport(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "ticket_id is required"
			if invalid == "." || invalid == ".." {
				message = "ticket_id is invalid"
			}
			_, err := client.Tickets.Messages(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.Tickets.AddNote(ctx, invalid, gist.TicketParams{Body: "Note"})
			requireArgError(t, err, message)
			_, err = client.Tickets.Assign(ctx, invalid, gist.TicketParams{AssigneeID: 5})
			requireArgError(t, err, message)
			_, err = client.Tickets.ChangeStatus(ctx, invalid, gist.TicketParams{State: "closed"})
			requireArgError(t, err, message)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("path ids encode once", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"messages":[],"message":{"id":21},"ticket":{"id":7}}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		if _, err := client.Tickets.Messages(ctx, "a.b/c"); err != nil {
			t.Fatalf("Messages: %v", err)
		}
		if _, err := client.Tickets.AddNote(ctx, "a.b/c", gist.TicketParams{Body: "Note"}); err != nil {
			t.Fatalf("AddNote: %v", err)
		}
		if _, err := client.Tickets.Assign(ctx, "a.b/c", gist.TicketParams{AssigneeID: 5}); err != nil {
			t.Fatalf("Assign: %v", err)
		}
		if _, err := client.Tickets.ChangeStatus(ctx, "a.b/c", gist.TicketParams{State: "closed"}); err != nil {
			t.Fatalf("ChangeStatus: %v", err)
		}
		requests := server.Requests()
		want := []struct {
			method string
			uri    string
		}{
			{http.MethodGet, "/tickets/a%2Eb%2Fc/messages"},
			{http.MethodPost, "/tickets/a%2Eb%2Fc/messages"},
			{http.MethodPatch, "/tickets/a%2Eb%2Fc/assign"},
			{http.MethodPatch, "/tickets/a%2Eb%2Fc/status"},
		}
		if len(requests) != len(want) {
			t.Fatalf("requests=%d, want %d", len(requests), len(want))
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
		}
	})

	t.Run("mapped paging, auth, scope, unavailable and validation errors", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			switch index {
			case 0:
				writeJSONBody(w, http.StatusBadRequest, `{"errors":[{"code":"invalid_parameters","message":"Invalid ticket pagination"}]}`)
			case 1:
				writeJSONBody(w, http.StatusUnauthorized, `{"errors":[{"code":"authentication_failed","message":"Access token is missing in the request"}]}`)
			case 2:
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`)
			case 3:
				writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"9","message":"Couldn't find Ticket"}]}`)
			case 4:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"not_valid","field":"body","message":"Write a note within the message limit."}]}`)
			default:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"use_conversation","message":"Use the conversation for this customer ticket."}]}`)
			}
		})
		client, err := gist.NewClient("api-key", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		ctx := context.Background()

		_, err = client.Tickets.Messages(ctx, 7, gist.TicketMessagesParams{Extra: gist.Extra{"page": 0}})
		var badRequest *gist.BadRequestError
		if !errors.As(err, &badRequest) {
			t.Fatalf("messages paging got %T: %v, want BadRequestError", err, err)
		}
		if badRequest.Status != http.StatusBadRequest || badRequest.Code != "invalid_parameters" || badRequest.Message != "Invalid ticket pagination" {
			t.Fatalf("messages paging status=%d code=%#v message=%q", badRequest.Status, badRequest.Code, badRequest.Message)
		}

		_, err = client.Tickets.AddNote(ctx, 8, gist.TicketParams{Email: "ada@example.com", Body: "Note"})
		var auth *gist.AuthenticationError
		if !errors.As(err, &auth) {
			t.Fatalf("note auth got %T: %v, want AuthenticationError", err, err)
		}
		if auth.Status != http.StatusUnauthorized || auth.Code != "authentication_failed" || auth.Message != "Access token is missing in the request" {
			t.Fatalf("note auth status=%d code=%#v message=%q", auth.Status, auth.Code, auth.Message)
		}

		_, err = client.Tickets.Assign(ctx, 7, gist.TicketParams{AssigneeID: 5})
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("assign scope got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("assign scope status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}

		_, err = client.Tickets.ChangeStatus(ctx, 9, gist.TicketParams{State: "closed"})
		var notFound *gist.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("status unavailable got %T: %v, want NotFoundError", err, err)
		}
		if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Ticket" {
			t.Fatalf("status unavailable status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
		}

		_, err = client.Tickets.AddNote(ctx, 8, gist.TicketParams{TeammateID: 5, Body: " "})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("note validation got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "not_valid" || unprocessable.Message != "Write a note within the message limit." {
			t.Fatalf("note validation status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
		}

		_, err = client.Tickets.Messages(ctx, 10)
		unprocessable = nil
		if !errors.As(err, &unprocessable) {
			t.Fatalf("customer messages got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "use_conversation" || unprocessable.Message != "Use the conversation for this customer ticket." {
			t.Fatalf("customer messages status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
		}

		requests := server.Requests()
		if len(requests) != 6 {
			t.Fatalf("requests=%d, want 6", len(requests))
		}
		wantRequests := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodGet, "/tickets/7/messages?page=0", ""},
			{http.MethodPost, "/tickets/8/messages", `{"email":"ada@example.com","body":"Note"}`},
			{http.MethodPatch, "/tickets/7/assign", `{"assignee_id":5}`},
			{http.MethodPatch, "/tickets/9/status", `{"state":"closed"}`},
			{http.MethodPost, "/tickets/8/messages", `{"teammate_id":5,"body":" "}`},
			{http.MethodGet, "/tickets/10/messages", ""},
		}
		for i, request := range requests {
			if request.Method != wantRequests[i].method || request.RequestURI != wantRequests[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, wantRequests[i].method, wantRequests[i].uri)
			}
			if request.Header.Get("Authorization") != "Bearer api-key" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
			if wantRequests[i].body == "" {
				if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
					t.Fatalf("request %d sent body or content type: %#v", i, request)
				}
			} else {
				contentAssertJSONBody(t, request, wantRequests[i].body)
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})

	t.Run("GET messages retries transient failures", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"messages":[],"pages":{}}`)
		})
		client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		page, err := client.Tickets.Messages(context.Background(), 7)
		if err != nil {
			t.Fatalf("Messages 503 retry: %v", err)
		}
		assertRecordsJSON(t, page.Records(), `[]`)
		assertEqual(t, page.Pages, map[string]any{})
		if server.Count() != 2 {
			t.Fatalf("503 requests=%d, want 2", server.Count())
		}
		if len(pause.durations()) != 1 {
			t.Fatalf("503 pauses=%v, want 1", pause.durations())
		}

		slow, count := startSlowServer(t, true, `{"messages":[],"pages":{}}`)
		slowClient := mustNewClient(t, slow.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		timeoutPage, err := slowClient.Tickets.Messages(context.Background(), 6)
		if err != nil {
			t.Fatalf("Messages timeout retry: %v", err)
		}
		assertRecordsJSON(t, timeoutPage.Records(), `[]`)
		assertEqual(t, timeoutPage.Pages, map[string]any{})
		if count.Load() != 2 {
			t.Fatalf("timeout requests=%d, want 2", count.Load())
		}
		if len(pause.durations()) != 2 {
			t.Fatalf("timeout pauses=%v, want 2", pause.durations())
		}
	})

	t.Run("429 retries on writes", func(t *testing.T) {
		t.Run("add_note", func(t *testing.T) {
			pause := &pauseRecorder{}
			server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
				if index == 0 {
					writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
					return
				}
				writeJSONBody(w, http.StatusOK, `{"message":{"id":21,"body":"Retry note"}}`)
			})
			client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
			got, err := client.Tickets.AddNote(context.Background(), 7, gist.TicketParams{TeammateID: 5, Body: "Retry note"})
			if err != nil {
				t.Fatalf("AddNote 429 retry: %v", err)
			}
			assertMapJSON(t, got, `{"id":21,"body":"Retry note"}`)
			requests := server.Requests()
			if len(requests) != 2 {
				t.Fatalf("requests=%d, want 2", len(requests))
			}
			for i, request := range requests {
				if request.Method != http.MethodPost || request.RequestURI != "/tickets/7/messages" {
					t.Fatalf("request %d=%#v, want POST /tickets/7/messages", i, request)
				}
				contentAssertJSONBody(t, request, `{"teammate_id":5,"body":"Retry note"}`)
			}
			if len(pause.durations()) != 1 {
				t.Fatalf("pauses=%v, want 1", pause.durations())
			}
		})

		t.Run("assign", func(t *testing.T) {
			pause := &pauseRecorder{}
			server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
				if index == 0 {
					writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
					return
				}
				writeJSONBody(w, http.StatusOK, `{"ticket":`+assignedTeammateTicketJSON+`}`)
			})
			client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
			got, err := client.Tickets.Assign(context.Background(), 7, gist.TicketParams{AssigneeID: 5})
			if err != nil {
				t.Fatalf("Assign 429 retry: %v", err)
			}
			if got["teammate_assigned_id"] != jsonNumber("5") {
				t.Fatalf("teammate_assigned_id=%#v", got["teammate_assigned_id"])
			}
			requests := server.Requests()
			if len(requests) != 2 {
				t.Fatalf("requests=%d, want 2", len(requests))
			}
			for i, request := range requests {
				if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7/assign" {
					t.Fatalf("request %d=%#v, want PATCH /tickets/7/assign", i, request)
				}
				contentAssertJSONBody(t, request, `{"assignee_id":5}`)
			}
			if len(pause.durations()) != 1 {
				t.Fatalf("pauses=%v, want 1", pause.durations())
			}
		})

		t.Run("change_status", func(t *testing.T) {
			pause := &pauseRecorder{}
			server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
				if index == 0 {
					writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
					return
				}
				writeJSONBody(w, http.StatusOK, `{"ticket":`+closedTicketJSON+`}`)
			})
			client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
			got, err := client.Tickets.ChangeStatus(context.Background(), 7, gist.TicketParams{State: "closed"})
			if err != nil {
				t.Fatalf("ChangeStatus 429 retry: %v", err)
			}
			if got["state"] != "closed" {
				t.Fatalf("state=%#v", got["state"])
			}
			requests := server.Requests()
			if len(requests) != 2 {
				t.Fatalf("requests=%d, want 2", len(requests))
			}
			for i, request := range requests {
				if request.Method != http.MethodPatch || request.RequestURI != "/tickets/7/status" {
					t.Fatalf("request %d=%#v, want PATCH /tickets/7/status", i, request)
				}
				contentAssertJSONBody(t, request, `{"state":"closed"}`)
			}
			if len(pause.durations()) != 1 {
				t.Fatalf("pauses=%v, want 1", pause.durations())
			}
		})
	})

	t.Run("lost write responses make one attempt with retries", func(t *testing.T) {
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
				name: "add_note",
				call: func() (map[string]any, error) {
					return client.Tickets.AddNote(ctx, 7, gist.TicketParams{TeammateID: 5, Body: "Lost"})
				},
			},
			{
				name: "assign",
				call: func() (map[string]any, error) {
					return client.Tickets.Assign(ctx, 8, gist.TicketParams{AssigneeID: 5})
				},
			},
			{
				name: "change_status",
				call: func() (map[string]any, error) {
					return client.Tickets.ChangeStatus(ctx, 9, gist.TicketParams{State: "closed"})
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

	t.Run("503 writes make one attempt with retries", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
		})
		client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		ctx := context.Background()
		calls := []struct {
			name string
			call func() (map[string]any, error)
		}{
			{
				name: "add_note",
				call: func() (map[string]any, error) {
					return client.Tickets.AddNote(ctx, 7, gist.TicketParams{TeammateID: 5, Body: "Unavailable"})
				},
			},
			{
				name: "assign",
				call: func() (map[string]any, error) {
					return client.Tickets.Assign(ctx, 8, gist.TicketParams{AssigneeID: 5})
				},
			},
			{
				name: "change_status",
				call: func() (map[string]any, error) {
					return client.Tickets.ChangeStatus(ctx, 9, gist.TicketParams{State: "closed"})
				},
			},
		}
		for index, tc := range calls {
			_, err := tc.call()
			var serverErr *gist.ServerError
			if !errors.As(err, &serverErr) {
				t.Fatalf("%s got %T: %v, want ServerError", tc.name, err, err)
			}
			if serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
				t.Fatalf("%s status=%d message=%q", tc.name, serverErr.Status, serverErr.Message)
			}
			if server.Count() != index+1 {
				t.Fatalf("%s requests=%d, want %d", tc.name, server.Count(), index+1)
			}
		}
		requests := server.Requests()
		wantURIs := []string{"/tickets/7/messages", "/tickets/8/assign", "/tickets/9/status"}
		wantMethods := []string{http.MethodPost, http.MethodPatch, http.MethodPatch}
		for i, request := range requests {
			if request.Method != wantMethods[i] || request.RequestURI != wantURIs[i] {
				t.Fatalf("request %d=%#v, want %s %s", i, request, wantMethods[i], wantURIs[i])
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})
}

func TestTicketWritesLocalValidationAndErrors(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "id is required"
			if invalid == "." || invalid == ".." {
				message = "id is invalid"
			}
			_, err := client.Tickets.Update(ctx, invalid, gist.TicketParams{Title: "Changed"})
			requireArgError(t, err, message)
			conversationMessage := "conversation_id is required"
			if invalid == "." || invalid == ".." {
				conversationMessage = "conversation_id is invalid"
			}
			_, err = client.Conversations.ConvertToTicket(ctx, invalid, gist.TicketParams{TicketTypeID: 9})
			requireArgError(t, err, conversationMessage)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("path ids encode once", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ticket":{"id":7}}`)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		if _, err := client.Tickets.Update(ctx, "a.b/c", gist.TicketParams{Title: "Changed"}); err != nil {
			t.Fatalf("Update: %v", err)
		}
		if _, err := client.Conversations.ConvertToTicket(ctx, "a.b/c", gist.TicketParams{TicketTypeID: 9}); err != nil {
			t.Fatalf("ConvertToTicket: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		want := []struct {
			method string
			uri    string
		}{
			{http.MethodPatch, "/tickets/a%2Eb%2Fc"},
			{http.MethodPost, "/conversations/a%2Eb%2Fc/convert"},
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
		}
	})

	t.Run("mapped validation and scope denial", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			switch index {
			case 0:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"not_valid","field":"title","value":null,"message":"Enter a title."}]}`)
			case 1:
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"Forbidden"}]}`)
			case 2:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"not_valid","field":"contact","value":null,"message":"Unknown field contact"}]}`)
			case 3:
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"Forbidden"}]}`)
			case 4:
				writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"not_valid","field":"message","value":null,"message":"Unknown field message"}]}`)
			default:
				writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"Forbidden"}]}`)
			}
		})
		client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		ctx := context.Background()

		_, err := client.Tickets.Create(ctx, gist.TicketParams{
			TicketTypeID: 9, Title: "Refund", Contact: map[string]any{"id": 42},
		})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("create validation got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "not_valid" || unprocessable.Message != "Enter a title." {
			t.Fatalf("create validation status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
		}
		if len(unprocessable.Errors) != 1 || unprocessable.Errors[0]["field"] != "title" {
			t.Fatalf("create validation errors=%#v", unprocessable.Errors)
		}

		_, err = client.Tickets.Create(ctx, gist.TicketParams{
			TicketTypeID: 9, Title: "Denied", Contact: map[string]any{"id": 42},
		})
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("create forbidden got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Forbidden" {
			t.Fatalf("create forbidden status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}

		_, err = client.Tickets.Update(ctx, 7, gist.TicketParams{
			Title: "Denied", Extra: gist.Extra{"contact": map[string]any{"id": 42}},
		})
		unprocessable = nil
		if !errors.As(err, &unprocessable) {
			t.Fatalf("update validation got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "not_valid" || unprocessable.Message != "Unknown field contact" {
			t.Fatalf("update validation status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
		}

		_, err = client.Tickets.Update(ctx, 7, gist.TicketParams{Title: "Denied"})
		permission = nil
		if !errors.As(err, &permission) {
			t.Fatalf("update forbidden got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Message != "Forbidden" {
			t.Fatalf("update forbidden status=%d message=%q", permission.Status, permission.Message)
		}

		_, err = client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{
			TicketTypeID: 9, Extra: gist.Extra{"message": map[string]any{"body": "not allowed"}},
		})
		unprocessable = nil
		if !errors.As(err, &unprocessable) {
			t.Fatalf("convert validation got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != "Unknown field message" {
			t.Fatalf("convert validation status=%d message=%q", unprocessable.Status, unprocessable.Message)
		}

		_, err = client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
		permission = nil
		if !errors.As(err, &permission) {
			t.Fatalf("convert forbidden got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Message != "Forbidden" {
			t.Fatalf("convert forbidden status=%d message=%q", permission.Status, permission.Message)
		}

		requests := server.Requests()
		if len(requests) != 6 {
			t.Fatalf("requests=%d, want 6: %#v", len(requests), requests)
		}
		want := []struct {
			method string
			uri    string
			body   string
		}{
			{http.MethodPost, "/tickets", `{"ticket_type_id":9,"title":"Refund","contact":{"id":42}}`},
			{http.MethodPost, "/tickets", `{"ticket_type_id":9,"title":"Denied","contact":{"id":42}}`},
			{http.MethodPatch, "/tickets/7", `{"title":"Denied","contact":{"id":42}}`},
			{http.MethodPatch, "/tickets/7", `{"title":"Denied"}`},
			{http.MethodPost, "/conversations/42/convert", `{"ticket_type_id":9,"message":{"body":"not allowed"}}`},
			{http.MethodPost, "/conversations/42/convert", `{"ticket_type_id":9}`},
		}
		for i, request := range requests {
			if request.Method != want[i].method || request.RequestURI != want[i].uri {
				t.Fatalf("request %d=%#v, want %s %s", i, request, want[i].method, want[i].uri)
			}
			if request.Header.Get("Authorization") != "Bearer tok" {
				t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
			}
			contentAssertJSONBody(t, request, want[i].body)
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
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
					return client.Tickets.Create(ctx, gist.TicketParams{
						TicketTypeID: 9, Title: "Lost", Contact: map[string]any{"id": 42},
					})
				},
			},
			{
				name: "convert",
				call: func() (map[string]any, error) {
					return client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
				},
			},
			{
				name: "update",
				call: func() (map[string]any, error) {
					return client.Tickets.Update(ctx, 8, gist.TicketParams{Title: "Lost"})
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

	t.Run("503 writes make one attempt with retries", func(t *testing.T) {
		pause := &pauseRecorder{}
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
		})
		client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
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
					return client.Tickets.Create(ctx, gist.TicketParams{
						TicketTypeID: 9, Title: "Unavailable", Contact: map[string]any{"id": 42},
					})
				},
			},
			{
				name: "convert",
				call: func() (map[string]any, error) {
					return client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
				},
			},
			{
				name: "update",
				call: func() (map[string]any, error) {
					return client.Tickets.Update(ctx, 9, gist.TicketParams{Title: "Unavailable"})
				},
			},
		}
		for index, tc := range calls {
			_, err := tc.call()
			var serverErr *gist.ServerError
			if !errors.As(err, &serverErr) {
				t.Fatalf("%s got %T: %v, want ServerError", tc.name, err, err)
			}
			if serverErr.Status != http.StatusServiceUnavailable || serverErr.Message != "Unavailable" {
				t.Fatalf("%s status=%d message=%q", tc.name, serverErr.Status, serverErr.Message)
			}
			if server.Count() != index+1 {
				t.Fatalf("%s requests=%d, want %d", tc.name, server.Count(), index+1)
			}
		}
		requests := server.Requests()
		wantURIs := []string{"/tickets", "/conversations/42/convert", "/tickets/9"}
		for i, request := range requests {
			if request.RequestURI != wantURIs[i] {
				t.Fatalf("request %d=%#v, want %s", i, request, wantURIs[i])
			}
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})
}
