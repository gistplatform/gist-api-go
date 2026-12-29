package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES311(t *testing.T) {
	redirectsURL := "https://api.getgist.com/article_redirects?page=2&per_page=10"
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"redirects":[{"id":8,"source_id":42}],"total_count":1,"page":{"first":"`+redirectsURL+`","last":"`+redirectsURL+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.ArticleRedirects.List(context.Background(), gist.ArticleRedirectListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":8,"source_id":42}]`)
	assertEqual(t, page.Pages, map[string]any{"first": redirectsURL, "last": redirectsURL})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/article_redirects?page=2&per_page=10" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
}

func TestRES312(t *testing.T) {
	nextPath := "/article_redirects?locale=en&q=100%25+old&page=2&per_page=1"
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			next := server.URL() + nextPath
			writeJSONBody(w, http.StatusOK, `{"redirects":[{"id":8,"source_id":42}],"total_count":2,"page":{"next":"`+next+`"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"redirects":[{"id":9,"source_id":43}],"total_count":2,"page":{}}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	first, err := client.ArticleRedirects.List(ctx, gist.ArticleRedirectListParams{
		Locale:  "en",
		Q:       "100% old",
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[{"id":8,"source_id":42}]`)
	if !first.HasNextPage() {
		t.Fatal("first page must have next page")
	}
	if first.Pages["next"] != server.URL()+nextPath {
		t.Fatalf("next=%#v, want %q", first.Pages["next"], server.URL()+nextPath)
	}
	second, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	assertRecordsJSON(t, second.Records(), `[{"id":9,"source_id":43}]`)
	if second.HasNextPage() {
		t.Fatal("second page must not have next page")
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/article_redirects?locale=en&page=1&per_page=1&q=100%25+old" {
		t.Fatalf("first request=%#v", requests[0])
	}
	if requests[1].Method != http.MethodGet || requests[1].RequestURI != nextPath {
		t.Fatalf("second request=%#v", requests[1])
	}
}

func TestRES313(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"redirect":{"id":8,"source_id":42},"extra":"ignored"}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.ArticleRedirects.Find(context.Background(), 8)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":8,"source_id":42}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/article_redirects/8" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent body or content type: %#v", request)
	}
}

func TestRES314(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","field":"id","value":"999","message":"Couldn't find Article redirect"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.ArticleRedirects.Find(context.Background(), 999)
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Article redirect" {
		t.Fatalf("status=%d code=%#v message=%q", notFound.Status, notFound.Code, notFound.Message)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/article_redirects/999" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES315(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"redirect":{"id":8}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.ArticleRedirects.Create(context.Background(), gist.ArticleRedirectParams{
		FromURL:    "/article/42-old.md?ref=email",
		Locale:     "en",
		TargetType: "article",
		TargetID:   71,
		Anchor:     contentString("#tags"),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":8}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/article_redirects" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"from_url":"/article/42-old.md?ref=email","locale":"en","target_type":"article","target_id":71,"anchor":"#tags"}`)
}

func TestRES316(t *testing.T) {
	source := "/article/42-café%2Ev2.md/"
	created := `{"id":8,"source_id":42,"from_url":"https://help.example.org/en/article/42-caf%C3%A9%2Ev2","locale":"en","target_type":"help_center","target_id":null,"anchor":null,"target_title":"Help center","to_url":"https://help.example.org/en","status":"active"}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"redirect":`+created+`}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.ArticleRedirects.Create(context.Background(), gist.ArticleRedirectParams{
		FromURL:    source,
		Locale:     "en",
		TargetType: "help_center",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, created)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/article_redirects" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"from_url":"`+source+`","locale":"en","target_type":"help_center"}`)
}

func TestRES317(t *testing.T) {
	updated := `{"id":8,"target_type":"collection","target_id":99,"anchor":null}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"redirect":`+updated+`}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.ArticleRedirects.Update(context.Background(), 8, gist.ArticleRedirectParams{
		TargetType: "collection",
		TargetID:   99,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, updated)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/article_redirects/8" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"target_type":"collection","target_id":99}`)
}

func TestRES318(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusUnprocessableEntity, `{"errors":[{"code":"not_valid","field":"from_url","value":null,"message":"Unsupported field"}]}`)
	})
	client := mustNewClient(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := client.ArticleRedirects.Update(context.Background(), 8, gist.ArticleRedirectParams{
		FromURL: "/article/42-new",
		Locale:  "en",
	})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "not_valid" || unprocessable.Message != "Unsupported field" {
		t.Fatalf("status=%d code=%#v message=%q", unprocessable.Status, unprocessable.Code, unprocessable.Message)
	}
	assertEqual(t, unprocessable.Errors, []map[string]any{{
		"code":    "not_valid",
		"field":   "from_url",
		"value":   nil,
		"message": "Unsupported field",
	}})
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/article_redirects/8" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"from_url":"/article/42-new","locale":"en"}`)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestRES319(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"id":8,"deleted":true}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.ArticleRedirects.Delete(context.Background(), 8)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"id":8,"deleted":true}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/article_redirects/8" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("DELETE sent body or content type: %#v", request)
	}
}

func TestRES320(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusForbidden, `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.ArticleRedirects.Delete(context.Background(), 8)
	var permission *gist.PermissionError
	if !errors.As(err, &permission) {
		t.Fatalf("got %T: %v, want PermissionError", err, err)
	}
	if permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("status=%d code=%#v message=%q", permission.Status, permission.Code, permission.Message)
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/article_redirects/8" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("DELETE sent body or content type: %#v", request)
	}
}

func TestArticleRedirectsLocalValidationAndWriteSafety(t *testing.T) {
	t.Run("invalid ids do not dispatch", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		for _, invalid := range []any{nil, "", " ", ".", ".."} {
			message := "id is required"
			if invalid == "." || invalid == ".." {
				message = "id is invalid"
			}
			_, err := client.ArticleRedirects.Find(ctx, invalid)
			requireArgError(t, err, message)
			_, err = client.ArticleRedirects.Update(ctx, invalid, gist.ArticleRedirectParams{TargetType: "help_center"})
			requireArgError(t, err, message)
			_, err = client.ArticleRedirects.Delete(ctx, invalid)
			requireArgError(t, err, message)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("find encodes path id", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"redirect":{"id":"a.b/c"}}`)
		})
		client := mustNewClient(t, server.URL())
		if _, err := client.ArticleRedirects.Find(context.Background(), "a.b/c"); err != nil {
			t.Fatalf("Find: %v", err)
		}
		if got := contentSingleRequest(t, server).RequestURI; got != "/article_redirects/a%2Eb%2Fc" {
			t.Fatalf("RequestURI=%q", got)
		}
	})

	t.Run("lost writes make one attempt", func(t *testing.T) {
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
					return client.ArticleRedirects.Create(ctx, gist.ArticleRedirectParams{
						FromURL:    "/article/42-old",
						Locale:     "en",
						TargetType: "help_center",
					})
				},
			},
			{
				name: "update",
				call: func() (map[string]any, error) {
					return client.ArticleRedirects.Update(ctx, 8, gist.ArticleRedirectParams{TargetType: "help_center"})
				},
			},
			{
				name: "delete",
				call: func() (map[string]any, error) {
					return client.ArticleRedirects.Delete(ctx, 8)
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
}
