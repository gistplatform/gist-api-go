package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES034(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"collections":[{"id":1,"slug_id":"getting-started"}],"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Collections.List(context.Background(), gist.CollectionListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"slug_id":"getting-started"}]`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/collections?page=2&per_page=10" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES035(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"collection":{"id":1,"slug_id":"getting-started"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Collections.Find(context.Background(), "getting-started")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"slug_id":"getting-started"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/collections/getting-started" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES036(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Collections.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Collections.Find(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES037(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"collection":{"id":1,"name":"Getting started"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Collections.Create(context.Background(), gist.CollectionParams{
		Translations: map[string]any{"en": map[string]any{"name": "Getting started"}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Getting started"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/collections" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"translations":{"en":{"name":"Getting started"}}}`)
}

func TestRES038(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Collections.Create(context.Background(), gist.CollectionParams{
		Translations: map[string]any{"en": map[string]any{"name": "Getting started"}},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES039(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"collection":{"id":1,"name":"Updated"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Collections.Update(context.Background(), "getting-started", gist.CollectionParams{
		Extra: gist.Extra{"name": "Updated"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Updated"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/collections/getting-started" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"name":"Updated"}`)
}

func TestRES040(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CollectionParams{Extra: gist.Extra{"name": "Updated"}}
	_, err := client.Collections.Update(context.Background(), nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Collections.Update(context.Background(), ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES041(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Collections.Update(context.Background(), "getting-started", gist.CollectionParams{
		Extra: gist.Extra{"name": "Updated"},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES042(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"message":"Collection deleted successfully."}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Collections.Delete(context.Background(), "getting-started")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"message":"Collection deleted successfully."}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/collections/getting-started" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES043(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Collections.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Collections.Delete(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES044(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Collections.Delete(context.Background(), "getting-started")
	contentRequireUnprocessable(t, err, "Something went wrong. Please try again later.")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestContentCollectionsWireAndPrecedence(t *testing.T) {
	t.Run("list query and extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"collections":[{"id":1}],"page":{}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Collections.List(context.Background(), gist.CollectionListParams{
			Page:    2,
			PerPage: 10,
			Order:   "asc",
			OrderBy: "created_at",
			Extra:   gist.Extra{"order": "desc", "flag": false, "zero": 0, "drop": nil},
		})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		request := contentSingleRequest(t, server)
		want := "/collections?flag=false&order=asc&order_by=created_at&page=2&per_page=10&zero=0"
		if request.RequestURI != want {
			t.Fatalf("RequestURI=%q, want %q", request.RequestURI, want)
		}
	})

	t.Run("create typed fields override extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"collection":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		translations := map[string]any{"en": map[string]any{"name": "Help", "description": "Docs", "icon": "book"}}
		extra := gist.Extra{"parent_collection_id": "old", "custom": map[string]any{"keep": true}}
		_, err := client.Collections.Create(context.Background(), gist.CollectionParams{
			Translations:       translations,
			ParentCollectionID: contentString("parent-1"),
			Extra:              extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := contentSingleRequest(t, server)
		contentAssertJSONBody(t, request, `{
			"translations":{"en":{"name":"Help","description":"Docs","icon":"book"}},
			"parent_collection_id":"parent-1",
			"custom":{"keep":true}
		}`)
		if extra["parent_collection_id"] != "old" || translations["en"].(map[string]any)["name"] != "Help" {
			t.Fatal("caller input mutated")
		}
	})

	t.Run("update typed fields and explicit values", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"collection":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Collections.Update(context.Background(), "getting-started", gist.CollectionParams{
			Translations:       map[string]any{"fr": map[string]any{"name": "Aide"}},
			ParentCollectionID: contentString(""),
			Extra:              gist.Extra{"parent_collection_id": "old", "unknown": 0},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/collections/getting-started" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{
			"translations":{"fr":{"name":"Aide"}},
			"parent_collection_id":"",
			"unknown":0
		}`)
	})

	t.Run("find encodes path id", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"collection":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.Collections.Find(context.Background(), "a.b/c"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		if got := contentSingleRequest(t, server).RequestURI; got != "/collections/a%2Eb%2Fc" {
			t.Fatalf("RequestURI=%q", got)
		}
	})
}

func TestRES321(t *testing.T) {
	url := "https://api.getgist.com/collections/42/contents?language=en&page=2&per_page=10"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"items":[{"type":"article","id":7,"title":"Reset","language":"en","status":"published","position":1},{"type":"collection","id":8,"name":"Guides","position":2}],"page":{"first":"`+url+`","last":"`+url+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Collections.Contents(context.Background(), "42", gist.CollectionContentsListParams{
		Language: "en",
		Page:     2,
		PerPage:  10,
	})
	if err != nil {
		t.Fatalf("Contents: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"type":"article","id":7,"title":"Reset","language":"en","status":"published","position":1},{"type":"collection","id":8,"name":"Guides","position":2}]`)
	assertEqual(t, page.Pages, map[string]any{"first": url, "last": url})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/collections/42/contents?language=en&page=2&per_page=10" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES322(t *testing.T) {
	nextPath := "/collections/42/contents?language=en&page=2&per_page=1"
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			next := server.URL() + nextPath
			writeJSONBody(w, http.StatusOK, `{"items":[{"type":"article","id":7,"title":"Reset","language":"en","status":"published","position":1}],"page":{"next":"`+next+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"items":[{"type":"article","id":9,"title":"Billing","language":"en","status":"draft","position":2}],"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	first, err := client.Collections.Contents(ctx, "42", gist.CollectionContentsListParams{
		Language: "en",
		Page:     1,
		PerPage:  1,
	})
	if err != nil {
		t.Fatalf("Contents: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[{"type":"article","id":7,"title":"Reset","language":"en","status":"published","position":1}]`)
	if first.Pages["next"] != server.URL()+nextPath {
		t.Fatalf("next=%#v, want %q", first.Pages["next"], server.URL()+nextPath)
	}
	if !first.HasNextPage() {
		t.Fatal("first page must have next page")
	}
	second, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"type":"article","id":9,"title":"Billing","language":"en","status":"draft","position":2}]`)
	if second.HasNextPage() {
		t.Fatal("second page must not have next page")
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/collections/42/contents?language=en&page=1&per_page=1" {
		t.Fatalf("first request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != nextPath {
		t.Fatalf("second request=%#v", requests[1])
	}
}

func TestRES323(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"success":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
		Order: []any{"article_7", "collection_8"},
	})
	if err != nil {
		t.Fatalf("UpdateContents: %v", err)
	}
	assertMapJSON(t, got, `{"success":true}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/collections/42/contents" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"order":["article_7","collection_8"]}`)
}

func TestRES324(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"success":true}`)
	})
	client := mustNewClient(t, server.URL())
	entries := []any{"article_7", map[string]any{"type": "collection", "id": 8}}
	got, err := client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
		Move:     entries,
		Position: contentInt(1),
	})
	if err != nil {
		t.Fatalf("UpdateContents: %v", err)
	}
	assertMapJSON(t, got, `{"success":true}`)
	assertEqual(t, entries, []any{"article_7", map[string]any{"type": "collection", "id": 8}})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/collections/42/contents" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	contentAssertJSONBody(t, request, `{"move":["article_7",{"type":"collection","id":8}],"position":1}`)
}

func TestCollectionsContentsValidationAndWriteSafety(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "collection_id is required"
			if invalid == "." || invalid == ".." {
				message = "collection_id is invalid"
			}
			_, err := client.Collections.Contents(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.Collections.UpdateContents(ctx, invalid, gist.CollectionContentsParams{
				Order: []any{"article_7"},
			})
			requireArgError(t, err, message)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("invalid position raises flat 422", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusUnprocessableEntity, `{"message":"Position must be a positive integer"}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
			Move:     []any{"article_7"},
			Position: contentInt(0),
		})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != "Position must be a positive integer" {
			t.Fatalf("status=%d message=%q", unprocessable.Status, unprocessable.Message)
		}
		if unprocessable.Body != `{"message":"Position must be a positive integer"}` {
			t.Fatalf("body=%q", unprocessable.Body)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/collections/42/contents" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{"move":["article_7"],"position":0}`)
	})

	t.Run("position without move raises flat 422", func(t *testing.T) {
		message := "Supply one array of order, move or remove and optional position for move only"
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusUnprocessableEntity, `{"message":"`+message+`"}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
			Order:    []any{"article_7"},
			Position: contentInt(1),
		})
		var unprocessable *gist.UnprocessableEntityError
		if !errors.As(err, &unprocessable) {
			t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
		}
		if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Message != message {
			t.Fatalf("status=%d message=%q", unprocessable.Status, unprocessable.Message)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/collections/42/contents" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{"order":["article_7"],"position":1}`)
	})

	t.Run("read-only update raises permission error", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
			Order: []any{"article_7"},
		})
		var permission *gist.PermissionError
		if !errors.As(err, &permission) {
			t.Fatalf("got %T: %v, want PermissionError", err, err)
		}
		if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
			t.Fatalf("status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/collections/42/contents" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{"order":["article_7"]}`)
	})

	t.Run("lost update patches make one attempt", func(t *testing.T) {
		baseURL, accepts := startClosingServer(t)
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = client.Collections.UpdateContents(context.Background(), "42", gist.CollectionContentsParams{
			Order: []any{"article_7"},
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
