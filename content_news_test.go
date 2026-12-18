package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES213(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"news_centers":[{"id":1,"name":"Updates"}],"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.NewsCenters.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Updates"}]`)
	if page.HasNextPage() {
		t.Fatal("news centers are not paginated")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/news_centers" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES214(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"news_center":{"id":1,"name":"Updates"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.NewsCenters.Find(context.Background(), 1)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Updates"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/news_centers/1" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES215(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsCenters.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.NewsCenters.Find(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES216(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.NewsCenters.Find(context.Background(), 1)
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES217(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"news_items":[{"id":11,"title":"Shipping update"}],"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.NewsItems.List(context.Background(), 7, gist.NewsItemListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":11,"title":"Shipping update"}]`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/news_centers/7/news_items?page=2&per_page=10" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES218(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.List(context.Background(), nil)
	requireArgError(t, err, "news_center_id is required")
	_, err = client.NewsItems.List(context.Background(), ".")
	requireArgError(t, err, "news_center_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES219(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"news_item":{"id":11,"title":"Shipping update"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.NewsItems.Find(context.Background(), 7, 11)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":11,"title":"Shipping update"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/news_centers/7/news_items/11" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES220(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Find(context.Background(), nil, 11)
	requireArgError(t, err, "news_center_id is required")
	_, err = client.NewsItems.Find(context.Background(), ".", 11)
	requireArgError(t, err, "news_center_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES221(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Find(context.Background(), 7, nil)
	requireArgError(t, err, "id is required")
	_, err = client.NewsItems.Find(context.Background(), 7, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES222(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"news_item":{"id":11,"title":"Shipping update"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.NewsItems.Create(context.Background(), 7, gist.NewsItemParams{
		Extra: gist.Extra{"title": "Shipping update"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":11,"title":"Shipping update"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/news_centers/7/news_items" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"title":"Shipping update"}`)
}

func TestRES223(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.NewsItemParams{Extra: gist.Extra{"title": "Shipping update"}}
	_, err := client.NewsItems.Create(context.Background(), nil, params)
	requireArgError(t, err, "news_center_id is required")
	_, err = client.NewsItems.Create(context.Background(), ".", params)
	requireArgError(t, err, "news_center_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES224(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Create(context.Background(), 7, gist.NewsItemParams{
		Extra: gist.Extra{"title": "Shipping update"},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES225(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"news_item":{"id":11,"title":"Updated"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.NewsItems.Update(context.Background(), 7, 11, gist.NewsItemParams{
		Extra: gist.Extra{"title": "Updated"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":11,"title":"Updated"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/news_centers/7/news_items/11" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"title":"Updated"}`)
}

func TestRES226(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.NewsItemParams{Extra: gist.Extra{"title": "Updated"}}
	_, err := client.NewsItems.Update(context.Background(), nil, 11, params)
	requireArgError(t, err, "news_center_id is required")
	_, err = client.NewsItems.Update(context.Background(), ".", 11, params)
	requireArgError(t, err, "news_center_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES227(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.NewsItemParams{Extra: gist.Extra{"title": "Updated"}}
	_, err := client.NewsItems.Update(context.Background(), 7, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.NewsItems.Update(context.Background(), 7, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES228(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Update(context.Background(), 7, 11, gist.NewsItemParams{
		Extra: gist.Extra{"title": "Updated"},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES229(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"message":"News item deleted successfully."}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.NewsItems.Delete(context.Background(), 7, 11)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"message":"News item deleted successfully."}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/news_centers/7/news_items/11" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES230(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Delete(context.Background(), nil, 11)
	requireArgError(t, err, "news_center_id is required")
	_, err = client.NewsItems.Delete(context.Background(), ".", 11)
	requireArgError(t, err, "news_center_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES231(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Delete(context.Background(), 7, nil)
	requireArgError(t, err, "id is required")
	_, err = client.NewsItems.Delete(context.Background(), 7, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES232(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.NewsItems.Delete(context.Background(), 7, 11)
	contentRequireUnprocessable(t, err, "Something went wrong. Please try again later.")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestContentNewsWireAndPrecedence(t *testing.T) {
	t.Run("list query and extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"news_items":[{"id":1}],"page":{}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.NewsItems.List(context.Background(), 7, gist.NewsItemListParams{
			Page:    2,
			PerPage: 10,
			Status:  "live",
			Label:   "Release",
			OrderBy: "published_at",
			Order:   "asc",
			Extra:   gist.Extra{"status": "draft", "flag": false, "zero": 0, "drop": nil},
		})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		request := contentSingleRequest(t, server)
		want := "/news_centers/7/news_items?flag=false&label=Release&order=asc&order_by=published_at&page=2&per_page=10&status=live&zero=0"
		if request.RequestURI != want {
			t.Fatalf("RequestURI=%q, want %q", request.RequestURI, want)
		}
	})

	t.Run("create sends all fields and preserves false and zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"news_item":{"id":11}}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{
			"status":          "draft",
			"is_pinned":       true,
			"cover_image_url": nil,
			"custom":          "keep",
		}
		params := gist.NewsItemParams{
			AuthorID: 42,
			Status:   contentString("live"),
			Translations: map[string]any{"en": map[string]any{
				"title":   "Hello",
				"content": "<p>Hi</p>",
				"excerpt": nil,
			}},
			Labels:           []string{"Release", "News"},
			IsPinned:         contentBool(false),
			SendAsPost:       contentBool(true),
			ReactionsEnabled: contentBool(false),
			DeliverSilently:  contentBool(false),
			ScheduledAt:      1800000000,
			ExpirationAt:     int64(1900000000),
			PublishedAt:      "1700000000",
			CoverImageURL:    contentString("https://cdn.example/cover.png"),
			Extra:            extra,
		}
		if _, err := client.NewsItems.Create(context.Background(), 7, params); err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"author_id":42,
			"status":"live",
			"translations":{"en":{"title":"Hello","content":"<p>Hi</p>","excerpt":null}},
			"labels":["Release","News"],
			"is_pinned":false,
			"send_as_post":true,
			"reactions_enabled":false,
			"deliver_silently":false,
			"scheduled_at":1800000000,
			"expiration_at":1900000000,
			"published_at":"1700000000",
			"cover_image_url":"https://cdn.example/cover.png",
			"custom":"keep"
		}`)
		if extra["status"] != "draft" || extra["is_pinned"] != true {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("update sends explicit empty, false and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"news_item":{"id":11}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.NewsItems.Update(context.Background(), 7, 11, gist.NewsItemParams{
			AuthorID:     "42",
			Status:       contentString(""),
			Translations: map[string]any{"fr": nil},
			Labels:       []string{},
			IsPinned:     contentBool(false),
			Extra:        gist.Extra{"author_id": 1, "cover_image_url": nil, "scheduled_at": nil, "custom": 0},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"author_id":"42",
			"status":"",
			"translations":{"fr":null},
			"labels":[],
			"is_pinned":false,
			"cover_image_url":null,
			"scheduled_at":null,
			"custom":0
		}`)
	})

	t.Run("find encodes both path ids", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"news_item":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.NewsItems.Find(context.Background(), "a.b/c", "i.d/e"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		if got := contentSingleRequest(t, server).RequestURI; got != "/news_centers/a%2Eb%2Fc/news_items/i%2Ed%2Fe" {
			t.Fatalf("RequestURI=%q", got)
		}
	})

	t.Run("news centers find encodes path id", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"news_center":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.NewsCenters.Find(context.Background(), "a.b/c"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		if got := contentSingleRequest(t, server).RequestURI; got != "/news_centers/a%2Eb%2Fc" {
			t.Fatalf("RequestURI=%q", got)
		}
	})
}
