package gist_test

import (
	"context"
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
