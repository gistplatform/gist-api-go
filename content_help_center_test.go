package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES325(t *testing.T) {
	url := "https://api.getgist.com/help_center/contents?language=en&page=1&per_page=20"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"items":[{"type":"collection","id":42,"name":"Guides","position":1},{"type":"collection","id":57,"name":"Help","position":2}],"page":{"first":"`+url+`","last":"`+url+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.HelpCenter.Contents(context.Background(), gist.HelpCenterContentsListParams{
		Language: "en",
		Page:     1,
		PerPage:  20,
	})
	if err != nil {
		t.Fatalf("Contents: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"type":"collection","id":42,"name":"Guides","position":1},{"type":"collection","id":57,"name":"Help","position":2}]`)
	assertEqual(t, page.Pages, map[string]any{"first": url, "last": url})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/help_center/contents?language=en&page=1&per_page=20" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES326(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"items":[],"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.HelpCenter.Contents(context.Background())
	if err != nil {
		t.Fatalf("Contents: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[]`)
	if !page.Empty() || page.Len() != 0 {
		t.Fatalf("page is not empty: %#v", page)
	}
	assertEqual(t, page.Pages, map[string]any{})
	if page.HasNextPage() {
		t.Fatal("empty page must not have next page")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/help_center/contents" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES327(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"success":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.HelpCenter.UpdateContents(context.Background(), gist.HelpCenterContentsParams{
		Order: []any{"collection_42", "collection_57"},
	})
	if err != nil {
		t.Fatalf("UpdateContents: %v", err)
	}
	assertMapJSON(t, got, `{"success":true}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/help_center/contents" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"order":["collection_42","collection_57"]}`)
}

func TestRES328(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 2 {
			writeJSONBody(w, http.StatusUnprocessableEntity, `{"message":"Only collections can be removed or placed on home"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"success":true}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	ordered, err := client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{
		Order: []any{"collection_42", "collection_57"},
	})
	if err != nil {
		t.Fatalf("UpdateContents order: %v", err)
	}
	removed, err := client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{
		Remove: []any{"collection_57"},
	})
	if err != nil {
		t.Fatalf("UpdateContents remove: %v", err)
	}
	assertMapJSON(t, ordered, `{"success":true}`)
	assertMapJSON(t, removed, `{"success":true}`)
	_, err = client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{
		Order: []any{"article_7"},
	})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != "Only collections can be removed or placed on home" {
		t.Fatalf("status=%d message=%q", unprocessable.Status, unprocessable.Message)
	}
	requests := server.Requests()
	if len(requests) != 3 {
		t.Fatalf("requests=%d, want 3", len(requests))
	}
	bodies := []string{
		`{"order":["collection_42","collection_57"]}`,
		`{"remove":["collection_57"]}`,
		`{"order":["article_7"]}`,
	}
	for i, request := range requests {
		if request.Method != http.MethodPatch || request.RequestURI != "/help_center/contents" {
			t.Fatalf("request %d=%#v", i, request)
		}
		if request.Header.Get("Authorization") != "Bearer tok" {
			t.Fatalf("request %d Authorization=%q", i, request.Header.Get("Authorization"))
		}
		contentAssertJSONBody(t, request, bodies[i])
	}
}

func TestHelpCenterContentsValidationAndWriteSafety(t *testing.T) {
	t.Run("mixed actions raise flat 422", func(t *testing.T) {
		message := "Supply one array of order, move or remove and optional position for move only"
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusUnprocessableEntity, `{"message":"`+message+`"}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.HelpCenter.UpdateContents(context.Background(), gist.HelpCenterContentsParams{
			Order: []any{"collection_42"},
			Move:  []any{"collection_57"},
		})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != message {
			t.Fatalf("status=%d message=%q", unprocessable.Status, unprocessable.Message)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/help_center/contents" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{"order":["collection_42"],"move":["collection_57"]}`)
	})

	t.Run("read-only update raises permission error", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.HelpCenter.UpdateContents(context.Background(), gist.HelpCenterContentsParams{
			Order: []any{"collection_42"},
		})
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/help_center/contents" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{"order":["collection_42"]}`)
	})

	t.Run("lost update patches make one attempt", func(t *testing.T) {
		baseURL, accepts := startClosingServer(t)
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = client.HelpCenter.UpdateContents(context.Background(), gist.HelpCenterContentsParams{
			Order: []any{"collection_42"},
		})
		var connErr *gist.ConnectionError
		if !errors.As(err, &connErr) {
			t.Fatalf("got %T: %v, want ConnectionError", err, err)
		}
		if accepts() != 1 {
			t.Fatalf("connections=%d, want 1", accepts())
		}
		if len(pause.durations()) != 0 {
			t.Fatalf("pauses=%v, want none", pause.durations())
		}
	})
}
