package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES001(t *testing.T) {
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"articles":[{"id":1,"slug_id":"how-to"}],"page":{"next":"`+server.URL()+`/articles?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"articles":[{"id":2,"slug_id":"next-article"}]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Articles.List(context.Background(), gist.ArticleListParams{Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"slug_id":"how-to"}]`)
	if !page.HasNextPage() {
		t.Fatal("initial page must have next page")
	}
	second, err := page.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"id":2,"slug_id":"next-article"}]`)
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/articles?page=1&per_page=10" {
		t.Fatalf("first request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != "/articles?page=2" {
		t.Fatalf("second request=%#v", requests[1])
	}
}

func TestRES002(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"article":{"id":1,"slug_id":"how-to"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Articles.Find(context.Background(), "how-to")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"slug_id":"how-to"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/articles/how-to" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES003(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Articles.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Articles.Find(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES004(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"article":{"id":1,"title":"How to"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Articles.Create(context.Background(), gist.ArticleParams{
		Translations: map[string]any{"en": map[string]any{"title": "How to"}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"title":"How to"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/articles" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"translations":{"en":{"title":"How to"}}}`)
}

func TestRES005(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Articles.Create(context.Background(), gist.ArticleParams{
		Translations: map[string]any{"en": map[string]any{"title": "How to"}},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES006(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"article":{"id":1,"title":"Updated"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Articles.Update(context.Background(), "how-to", gist.ArticleParams{
		Extra: gist.Extra{"title": "Updated"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"title":"Updated"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/articles/how-to" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"title":"Updated"}`)
}

func TestRES007(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.ArticleParams{Extra: gist.Extra{"title": "Updated"}}
	_, err := client.Articles.Update(context.Background(), nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Articles.Update(context.Background(), ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES008(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Articles.Update(context.Background(), "how-to", gist.ArticleParams{
		Extra: gist.Extra{"title": "Updated"},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES009(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"message":"Article deleted successfully."}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Articles.Delete(context.Background(), "how-to")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"message":"Article deleted successfully."}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/articles/how-to" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("bodyless DELETE sent body or content type: %#v", request)
	}
}

func TestRES010(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Articles.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Articles.Delete(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES011(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Articles.Delete(context.Background(), "how-to")
	contentRequireUnprocessable(t, err, "Something went wrong. Please try again later.")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES012(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"articles":[{"id":3,"slug_id":"refunds"}]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Articles.Search(context.Background(), gist.ArticleSearchParams{SearchText: "refund"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":3,"slug_id":"refunds"}]`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/articles/search?search_text=refund" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES013(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"articles":[{"id":4,"slug_id":"all"}]}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Articles.Search(context.Background())
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":4,"slug_id":"all"}]`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/articles/search" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES014(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"knowledgebase_setting":{"enabled":true}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Articles.Settings(context.Background())
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	assertMapJSON(t, got, `{"enabled":true}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/articles/settings" {
		t.Fatalf("request=%#v", request)
	}
}

func TestContentArticlesWireAndPrecedence(t *testing.T) {
	t.Run("list query and extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"articles":[],"page":{}}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{"status": "draft", "flag": false, "zero": 0, "drop": nil}
		_, err := client.Articles.List(context.Background(), gist.ArticleListParams{
			Page:         2,
			PerPage:      10,
			Order:        "asc",
			OrderBy:      "created_at",
			Status:       "published",
			CollectionID: "cat+1",
			AuthorID:     7,
			Extra:        extra,
		})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		request := contentSingleRequest(t, server)
		want := "/articles?author_id=7&collection_id=cat%2B1&flag=false&order=asc&order_by=created_at&page=2&per_page=10&status=published&zero=0"
		if request.RequestURI != want {
			t.Fatalf("RequestURI=%q, want %q", request.RequestURI, want)
		}
		if extra["status"] != "draft" || extra["flag"] != false || extra["zero"] != 0 || len(extra) != 4 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("search query and extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"articles":[],"page":{}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Articles.Search(context.Background(), gist.ArticleSearchParams{
			SearchText: "refund policy",
			Language:   "en",
			Page:       2,
			PerPage:    5,
			Order:      "desc",
			OrderBy:    "updated_at",
			Extra:      gist.Extra{"language": "fr", "extra": "x", "drop": nil},
		})
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		request := contentSingleRequest(t, server)
		want := "/articles/search?extra=x&language=en&order=desc&order_by=updated_at&page=2&per_page=5&search_text=refund+policy"
		if request.RequestURI != want {
			t.Fatalf("RequestURI=%q, want %q", request.RequestURI, want)
		}
	})

	t.Run("create typed fields override extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"article":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		translations := map[string]any{"en": map[string]any{"title": "How to", "html_text": "<p>Hi</p>"}}
		extra := gist.Extra{
			"parent_id":     "old",
			"secondary_ids": []string{"old"},
			"custom":        map[string]any{"nested": []any{true, nil, 3}},
		}
		_, err := client.Articles.Create(context.Background(), gist.ArticleParams{
			Translations: translations,
			ParentID:     contentString("cat-1"),
			SecondaryIDs: []string{"c1", "c2"},
			Extra:        extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := contentSingleRequest(t, server)
		contentAssertJSONBody(t, request, `{
			"translations":{"en":{"title":"How to","html_text":"<p>Hi</p>"}},
			"parent_id":"cat-1",
			"secondary_ids":["c1","c2"],
			"custom":{"nested":[true,null,3]}
		}`)
		if extra["parent_id"] != "old" || translations["en"].(map[string]any)["title"] != "How to" {
			t.Fatal("caller input mutated")
		}
	})

	t.Run("explicit empty and null values", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"article":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Articles.Create(context.Background(), gist.ArticleParams{
			Translations: map[string]any{"en": nil},
			ParentID:     contentString(""),
			SecondaryIDs: []string{},
			Extra:        gist.Extra{"parent_id": "ignored"},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{"translations":{"en":null},"parent_id":"","secondary_ids":[]}`)
	})

	t.Run("update typed fields override extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"article":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Articles.Update(context.Background(), "how-to", gist.ArticleParams{
			Translations: map[string]any{"en": map[string]any{"title": "New"}},
			ParentID:     contentString("cat-2"),
			SecondaryIDs: []string{"c3"},
			Extra:        gist.Extra{"parent_id": "old", "unknown": false},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.Method != http.MethodPatch || request.RequestURI != "/articles/how-to" {
			t.Fatalf("request=%#v", request)
		}
		contentAssertJSONBody(t, request, `{
			"translations":{"en":{"title":"New"}},
			"parent_id":"cat-2",
			"secondary_ids":["c3"],
			"unknown":false
		}`)
	})

	t.Run("find encodes path id and preserves large integer", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"article":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.Articles.Find(context.Background(), "a.b/c"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.RequestURI != "/articles/a%2Eb%2Fc" {
			t.Fatalf("RequestURI=%q", request.RequestURI)
		}
	})

	t.Run("search next page follows server link without search text", func(t *testing.T) {
		var server *captureServer
		server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusOK, `{"articles":[{"id":1}],"page":{"next":"`+server.URL()+`/articles/search?page=2"}}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"articles":[{"id":2}],"page":{}}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Articles.Search(context.Background(), gist.ArticleSearchParams{SearchText: "refund", PerPage: 1})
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
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		if requests[0].RequestURI != "/articles/search?per_page=1&search_text=refund" {
			t.Fatalf("first RequestURI=%q", requests[0].RequestURI)
		}
		if requests[1].RequestURI != "/articles/search?page=2" {
			t.Fatalf("second RequestURI=%q", requests[1].RequestURI)
		}
	})
}
