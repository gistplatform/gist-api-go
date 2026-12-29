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

const newsShippingPreviewJSON = `{"review":"shipping-review-token-3","changes":[{"topic_id":42,"idea":"open","next_idea":"shipped","post":"planned","next_post":"planned","state":"published","live_title":"Export reports","can_update_both":true,"notification":"followers","stops_release":false,"shared_release":false,"server_note":"kept"},{"topic_id":57,"idea":"planned","next_idea":"shipped","post":null,"next_post":null,"state":null,"live_title":null,"can_update_both":false,"notification":"none","stops_release":false,"shared_release":false,"server_note":"kept-57"}],"server_extra":"kept"}`

const newsShippingShortPreviewJSON = `{"review":"shipping-review-token-3","changes":[{"topic_id":42,"next_idea":"shipped"}]}`

const newsShippingInvalidJSON = `{"errors":[{"code":"invalid_record","message":"Invalid News shipping parameters"}]}`

const newsShippingReadonlyJSON = `{"errors":[{"code":"action_forbidden","message":"This API key is read only"}]}`

const newsShippingOAuthJSON = `{"errors":[{"code":"authentication_failed","message":"Invalid access token"}]}`

const newsShippingUnavailableJSON = `{"status":"error","errors":"Unavailable"}`

type newsShippingWantRequest struct {
	uri  string
	auth string
	body string
}

func newNewsClient(t *testing.T, token, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{gist.WithBaseURL(baseURL), gist.WithPause(func(time.Duration) {})}
	options = append(options, opts...)
	client, err := gist.NewClient(token, options...)
	if err != nil {
		t.Fatalf("NewClient(%q): %v", token, err)
	}
	return client
}

func assertNewsShippingRequests(t *testing.T, server *captureServer, want []newsShippingWantRequest) {
	t.Helper()
	requests := server.Requests()
	if len(requests) != len(want) {
		t.Fatalf("requests=%d, want %d", len(requests), len(want))
	}
	for i, expected := range want {
		request := requests[i]
		if request.Method != http.MethodPost || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want POST %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Accept") != "application/json" {
			t.Fatalf("request %d Accept=%q", i, request.Header.Get("Accept"))
		}
		if !strings.HasPrefix(request.Header.Get("User-Agent"), "gist-api-go/"+gist.Version+" go/") {
			t.Fatalf("request %d User-Agent=%q", i, request.Header.Get("User-Agent"))
		}
		if strings.Contains(request.RequestURI, "?") || strings.Contains(request.RequestURI, "/publish") {
			t.Fatalf("request %d URI=%q must not use query or publication endpoint", i, request.RequestURI)
		}
		if strings.Contains(string(request.Body), "shipping_review") {
			t.Fatalf("request %d body=%s sent shipping_review", i, request.Body)
		}
		contentAssertJSONBody(t, request, expected.body)
	}
}

func assertNewsNoTokenFormatting(t *testing.T, clients ...*gist.Client) {
	t.Helper()
	for _, client := range clients {
		for _, formatted := range []string{
			client.String(), client.GoString(), client.NewsItems.String(), client.NewsItems.GoString(),
		} {
			for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-news"} {
				if strings.Contains(formatted, secret) {
					t.Fatalf("formatted value %q leaked %q", formatted, secret)
				}
			}
		}
	}
}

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

func TestRES427(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingPreviewJSON+`,"outer_extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	attrs := gist.NewsItemShippingPreviewParams{
		IdeaIDs:            []any{42, 57},
		ShipPostsOnPublish: contentBool(false),
	}
	result, err := client.NewsItems.ShippingPreview(context.Background(), 3, attrs)
	if err != nil {
		t.Fatalf("ShippingPreview: %v", err)
	}
	assertMapJSON(t, result, newsShippingPreviewJSON)
	if result["review"] != "shipping-review-token-3" || result["server_extra"] != "kept" {
		t.Fatalf("preview=%#v", result)
	}
	if _, exists := result["outer_extra"]; exists {
		t.Fatalf("preview retained outer envelope key: %#v", result)
	}
	changes, ok := result["changes"].([]any)
	if !ok || len(changes) != 2 {
		t.Fatalf("changes=%#v, want 2 ordered entries", result["changes"])
	}
	first, _ := changes[0].(map[string]any)
	second, _ := changes[1].(map[string]any)
	if first["topic_id"] != jsonNumber("42") || second["topic_id"] != jsonNumber("57") ||
		first["server_note"] != "kept" || second["server_note"] != "kept-57" {
		t.Fatalf("changes order or unknown fields changed: %#v", changes)
	}
	assertEqual(t, attrs, gist.NewsItemShippingPreviewParams{
		IdeaIDs:            []any{42, 57},
		ShipPostsOnPublish: contentBool(false),
	})
	assertNewsShippingRequests(t, server, []newsShippingWantRequest{
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[42,57],"ship_posts_on_publish":false}`},
	})
	body := decodeBodyJSON(t, server.Requests()[0].Body).(map[string]any)
	shipPosts, exists := body["ship_posts_on_publish"]
	if len(body) != 2 || !exists || shipPosts != false {
		t.Fatalf("body must preserve explicit false ship_posts_on_publish with ordered idea_ids: %#v", body)
	}
	assertNewsNoTokenFormatting(t, client)
}

func TestRES428(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingShortPreviewJSON+`}`)
		case 1:
			writeJSONBody(w, http.StatusUnprocessableEntity, newsShippingInvalidJSON)
		case 2:
			writeJSONBody(w, http.StatusForbidden, newsShippingReadonlyJSON)
		case 3:
			writeJSONBody(w, http.StatusUnauthorized, newsShippingOAuthJSON)
		case 4:
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Too many requests"}`)
		case 5:
			writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingShortPreviewJSON+`}`)
		case 6:
			writeJSONBody(w, http.StatusServiceUnavailable, newsShippingUnavailableJSON)
		case 7:
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingShortPreviewJSON+`}`)
			case <-r.Context().Done():
			}
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newNewsClient(t, "sk-gist-read-only", server.URL())
	oauth := newNewsClient(t, "oauth-no-news", server.URL())
	pause := &pauseRecorder{}
	retrying := newNewsClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record), gist.WithReadTimeout(40*time.Millisecond))
	ctx := context.Background()

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "news_center_id is required"
		if invalidID == "." || invalidID == ".." {
			message = "news_center_id is invalid"
		}
		_, err := client.NewsItems.ShippingPreview(ctx, invalidID, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
		requireArgError(t, err, message)
	}

	withExtraReview := gist.Extra{"idea_ids": []any{42}, "shipping_review": "never-send"}
	_, err := client.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{Extra: withExtraReview})
	requireArgError(t, err, "shipping_review is not accepted")
	assertEqual(t, withExtraReview, gist.Extra{"idea_ids": []any{42}, "shipping_review": "never-send"})

	withTypedReview := gist.NewsItemShippingPreviewParams{
		IdeaIDs: []any{42},
		Extra:   gist.Extra{"shipping_review": "never-send"},
	}
	_, err = client.NewsItems.ShippingPreview(ctx, 3, withTypedReview)
	requireArgError(t, err, "shipping_review is not accepted")
	assertEqual(t, withTypedReview, gist.NewsItemShippingPreviewParams{
		IdeaIDs: []any{42},
		Extra:   gist.Extra{"shipping_review": "never-send"},
	})

	withNilReview := gist.Extra{"idea_ids": []any{42}, "shipping_review": nil}
	_, err = client.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{Extra: withNilReview})
	requireArgError(t, err, "shipping_review is not accepted")
	assertEqual(t, withNilReview, gist.Extra{"idea_ids": []any{42}, "shipping_review": nil})
	if server.Count() != 0 {
		t.Fatalf("local rejections dispatched %d requests", server.Count())
	}

	omittedAttrs := gist.NewsItemShippingPreviewParams{IdeaIDs: []any{57, 42}}
	preview, err := client.NewsItems.ShippingPreview(ctx, 3, omittedAttrs)
	if err != nil {
		t.Fatalf("omitted ShippingPreview: %v", err)
	}
	assertMapJSON(t, preview, newsShippingShortPreviewJSON)
	assertEqual(t, omittedAttrs, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{57, 42}})

	_, err = client.NewsItems.ShippingPreview(ctx, "launch/3 +@.v1", gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42, 42}})
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid News shipping parameters" {
		t.Fatalf("duplicate err=%#v, want UnprocessableEntityError 422 invalid_record Invalid News shipping parameters", err)
	}
	assertEqual(t, unprocessable.Errors, []map[string]any{{"code": "invalid_record", "message": "Invalid News shipping parameters"}})
	assertDiagnosticSafe(t, err, "tok")

	_, err = readonly.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{
		IdeaIDs:            []any{7},
		ShipPostsOnPublish: contentBool(false),
	})
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "This API key is read only" {
		t.Fatalf("read-only err=%#v, want PermissionError 403 action_forbidden This API key is read only", err)
	}
	assertDiagnosticSafe(t, err, "sk-gist-read-only")

	_, err = oauth.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{8}})
	authentication, ok := err.(*gist.AuthenticationError)
	if !ok || authentication.Status != http.StatusUnauthorized || authentication.Code != "authentication_failed" || authentication.Message != "Invalid access token" {
		t.Fatalf("OAuth err=%#v, want AuthenticationError 401 authentication_failed Invalid access token", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-news")

	retried, err := retrying.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{
		IdeaIDs:            []any{101, 102},
		ShipPostsOnPublish: contentBool(false),
	})
	if err != nil {
		t.Fatalf("retrying ShippingPreview: %v", err)
	}
	assertMapJSON(t, retried, newsShippingShortPreviewJSON)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	_, err = retrying.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{201}})
	serverError, ok := err.(*gist.ServerError)
	if !ok || serverError.Status != http.StatusServiceUnavailable || serverError.Message != "Unavailable" {
		t.Fatalf("503 err=%#v, want ServerError 503 Unavailable", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = retrying.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{202}})
	connection, ok := err.(*gist.ConnectionError)
	if !ok || !isTimeoutChain(connection.Cause) {
		t.Fatalf("timeout err=%#v, want ConnectionError with timeout cause", err)
	}
	assertDiagnosticSafe(t, err, "tok")
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want only the 429 retry pause", pause.durations())
	}

	assertNewsNoTokenFormatting(t, client, readonly, oauth, retrying)
	assertNewsShippingRequests(t, server, []newsShippingWantRequest{
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[57,42]}`},
		{"/news_centers/launch%2F3%20%2B%40%2Ev1/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[42,42]}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer sk-gist-read-only", `{"idea_ids":[7],"ship_posts_on_publish":false}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer oauth-no-news", `{"idea_ids":[8]}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[101,102],"ship_posts_on_publish":false}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[101,102],"ship_posts_on_publish":false}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[201]}`},
		{"/news_centers/3/news_items/shipping_preview", "Bearer tok", `{"idea_ids":[202]}`},
	})
}

func TestNewsShippingPreviewResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.NewsItems == nil || client.NewsItems != client.NewsItems {
		t.Fatal("client.NewsItems must be a stable non-nil instance")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.NewsItems == other.NewsItems {
		t.Fatal("clients must not share a NewsItems instance")
	}
	for _, formatted := range []string{
		client.String(), client.GoString(), client.NewsItems.String(), client.NewsItems.GoString(),
	} {
		if formatted == "" || strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential or is empty: %q", formatted)
		}
	}
}

func TestNewsShippingPreviewWriteSafetyAndCancellation(t *testing.T) {
	t.Run("lost write responses make one attempt with retries", func(t *testing.T) {
		baseURL, accepts := startClosingServer(t)
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = client.NewsItems.ShippingPreview(context.Background(), 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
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
		assertDiagnosticSafe(t, err, "tok")
	})

	t.Run("pre-connection failures retry writes", func(t *testing.T) {
		pause := &pauseRecorder{}
		client, err := gist.NewClient("tok", gist.WithBaseURL("http://"+reserveClosedAddr(t)), gist.WithMaxRetries(2), gist.WithPause(pause.record))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = client.NewsItems.ShippingPreview(context.Background(), 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
		var connErr *gist.ConnectionError
		if !errors.As(err, &connErr) {
			t.Fatalf("got %T: %v, want ConnectionError", err, err)
		}
		if len(pause.durations()) != 2 {
			t.Fatalf("pauses=%v, want 2 retry pauses", pause.durations())
		}
	})

	t.Run("cancellation stops in-flight request without replay", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingShortPreviewJSON+`}`)
			case <-r.Context().Done():
			}
		})
		client := mustNewClient(t, server.URL())
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		started := time.Now()
		_, err := client.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %T: %v, want context.DeadlineExceeded", err, err)
		}
		if elapsed := time.Since(started); elapsed > time.Second {
			t.Fatalf("cancellation took %v, want prompt return", elapsed)
		}
		if server.Count() != 1 {
			t.Fatalf("requests=%d, want 1", server.Count())
		}
		assertDiagnosticSafe(t, err, "tok")
	})

	t.Run("pre-canceled context sends no request", func(t *testing.T) {
		server := contentNoRequestServer(t)
		client := mustNewClient(t, server.URL())
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := client.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %T: %v, want context.Canceled", err, err)
		}
		if server.Count() != 0 {
			t.Fatalf("requests=%d, want 0", server.Count())
		}
	})

	t.Run("leaves business validation to the server and preserves values", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusUnprocessableEntity, newsShippingInvalidJSON)
		})
		client := mustNewClient(t, server.URL())
		ctx := context.Background()
		many := make([]any, 21)
		for i := range many {
			many[i] = i + 1
		}
		cases := []struct {
			params gist.NewsItemShippingPreviewParams
			body   string
		}{
			{gist.NewsItemShippingPreviewParams{IdeaIDs: []any{}}, `{"idea_ids":[]}`},
			{gist.NewsItemShippingPreviewParams{IdeaIDs: []any{"42", 57}}, `{"idea_ids":["42",57]}`},
			{gist.NewsItemShippingPreviewParams{IdeaIDs: many}, `{"idea_ids":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21]}`},
			{gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}, Extra: gist.Extra{"ship_posts_on_publish": "no"}}, `{"idea_ids":[42],"ship_posts_on_publish":"no"}`},
		}
		want := make([]newsShippingWantRequest, 0, len(cases))
		for _, tc := range cases {
			_, err := client.NewsItems.ShippingPreview(ctx, 3, tc.params)
			unprocessable, ok := err.(*gist.UnprocessableEntityError)
			if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid News shipping parameters" {
				t.Fatalf("params=%#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid News shipping parameters", tc.params, err)
			}
			want = append(want, newsShippingWantRequest{"/news_centers/3/news_items/shipping_preview", "Bearer tok", tc.body})
		}
		assertNewsShippingRequests(t, server, want)
	})

	t.Run("accepts map extra input without mutation", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"preview":`+newsShippingShortPreviewJSON+`}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{"idea_ids": []any{57, 42}, "note": "kept"}
		params := gist.NewsItemShippingPreviewParams{Extra: extra}
		preview, err := client.NewsItems.ShippingPreview(context.Background(), 3, params)
		if err != nil {
			t.Fatalf("ShippingPreview: %v", err)
		}
		assertMapJSON(t, preview, newsShippingShortPreviewJSON)
		assertEqual(t, params, gist.NewsItemShippingPreviewParams{Extra: gist.Extra{"idea_ids": []any{57, 42}, "note": "kept"}})
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{"idea_ids":[57,42],"note":"kept"}`)
	})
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
