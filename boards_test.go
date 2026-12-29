package gist_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const boardsBoard3JSON = `{"id":3,"name":"Feature requests"}`
const boardsBoard4JSON = `{"id":4,"name":"Integrations"}`

func newBoardsRoadmapClient(t *testing.T, token, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{gist.WithBaseURL(baseURL), gist.WithPause(func(time.Duration) {})}
	options = append(options, opts...)
	client, err := gist.NewClient(token, options...)
	if err != nil {
		t.Fatalf("NewClient(%q): %v", token, err)
	}
	return client
}

func assertBoardsRoadmapPageHasNoTotalCountReader(t *testing.T, page *gist.Page) {
	t.Helper()
	pageType := reflect.TypeOf(page).Elem()
	if _, exists := pageType.FieldByName("TotalCount"); exists {
		t.Fatalf("Page has a TotalCount field")
	}
	if _, exists := pageType.MethodByName("TotalCount"); exists {
		t.Fatalf("Page has a TotalCount method")
	}
	if _, exists := reflect.TypeOf(page).MethodByName("TotalCount"); exists {
		t.Fatalf("*Page has a TotalCount method")
	}
	if _, exists := page.Pages["total_count"]; exists {
		t.Fatalf("total_count leaked into page metadata: %#v", page.Pages)
	}
}

func TestRES401(t *testing.T) {
	base := "https://api.getgist.com"
	page := map[string]any{
		"first": base + "/boards?page=1&per_page=20",
		"last":  base + "/boards?page=2&per_page=20",
	}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard3JSON+`],"total_count":1,"pages":{"first":"`+page["first"].(string)+`","last":"`+page["last"].(string)+`"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Boards.List(context.Background(), gist.BoardListParams{Page: 2, PerPage: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, got.Records(), `[`+boardsBoard3JSON+`]`)
	assertEqual(t, got.Pages, page)
	if got.HasNextPage() {
		t.Fatal("page must not have a next page")
	}
	assertBoardsRoadmapPageHasNoTotalCountReader(t, got)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/boards?page=2&per_page=20" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Accept") != "application/json" {
		t.Fatalf("Accept=%q", request.Header.Get("Accept"))
	}
	if !strings.HasPrefix(request.Header.Get("User-Agent"), "gist-api-go/"+gist.Version+" go/") {
		t.Fatalf("User-Agent=%q", request.Header.Get("User-Agent"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES402(t *testing.T) {
	firstPath := "/boards?page=1&per_page=1"
	nextPath := "/boards?page=2&per_page=1"
	filterPath := "/boards?board_id=3&q=Feature+requests"
	pagingPath := "/boards?page=02"
	readonlyPath := "/boards?per_page=1"
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	var server *captureServer
	server = newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard3JSON+`],"total_count":2,"pages":{"first":"`+server.URL()+firstPath+`","next":"`+server.URL()+nextPath+`","last":"`+server.URL()+nextPath+`"}}`)
		case 1:
			writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard4JSON+`],"total_count":2,"pages":{}}`)
		case 2, 3:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 4:
			writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard3JSON+`],"total_count":1,"pages":{}}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newBoardsRoadmapClient(t, "sk-gist-read-only", server.URL())
	ctx := context.Background()

	first, err := client.Boards.List(ctx, gist.BoardListParams{Page: 1, PerPage: 1})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, first.Records(), `[`+boardsBoard3JSON+`]`)
	assertEqual(t, first.Pages, map[string]any{
		"first": server.URL() + firstPath,
		"next":  server.URL() + nextPath,
		"last":  server.URL() + nextPath,
	})
	if !first.HasNextPage() {
		t.Fatal("first page must have a next page")
	}
	assertBoardsRoadmapPageHasNoTotalCountReader(t, first)
	if server.Count() != 1 {
		t.Fatalf("prefetched next page: requests=%d, want 1", server.Count())
	}
	last, err := first.NextPage(ctx)
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if last == nil {
		t.Fatal("NextPage returned nil page")
	}
	assertRecordsJSON(t, last.Records(), `[`+boardsBoard4JSON+`]`)
	assertEqual(t, last.Pages, map[string]any{})
	if last.HasNextPage() {
		t.Fatal("last page must not have a next page")
	}
	if tail, err := last.NextPage(ctx); err != nil || tail != nil {
		t.Fatalf("last NextPage=%#v, %v; want nil, nil", tail, err)
	}

	for _, params := range []gist.BoardListParams{
		{Extra: gist.Extra{"q": "Feature requests", "board_id": 3}},
		{Extra: gist.Extra{"page": "02"}},
	} {
		_, err := client.Boards.List(ctx, params)
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
			t.Fatalf("list %#v err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", params, err)
		}
	}

	readonlyPage, err := readonly.Boards.List(ctx, gist.BoardListParams{PerPage: 1})
	if err != nil {
		t.Fatalf("read-only List: %v", err)
	}
	assertRecordsJSON(t, readonlyPage.Records(), `[`+boardsBoard3JSON+`]`)
	assertEqual(t, readonlyPage.Pages, map[string]any{})
	if readonlyPage.HasNextPage() {
		t.Fatal("read-only page must not have a next page")
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{firstPath, "Bearer tok"},
		{nextPath, "Bearer tok"},
		{filterPath, "Bearer tok"},
		{pagingPath, "Bearer tok"},
		{readonlyPath, "Bearer sk-gist-read-only"},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want GET %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
	}
}

func TestRES403(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"board":`+boardsBoard3JSON+`,"extra":"ignored"}`)
			return
		}
		t.Errorf("unexpected request %d", index)
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Boards.Find(context.Background(), 3)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, boardsBoard3JSON)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/boards/3" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("Authorization=%q", request.Header.Get("Authorization"))
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("GET sent content type or body: %#v", request)
	}
}

func TestRES404(t *testing.T) {
	forbidden := `{"errors":[{"code":"action_forbidden","message":"Feedback access denied"}]}`
	missing := `{"errors":[{"code":"not_found","field":null,"value":null,"message":"Couldn't find Public_roadmap"}]}`
	invalid := `{"errors":[{"code":"invalid_record","message":"Invalid Feedback parameters"}]}`
	unavailable := `{"status":"error","errors":"Unavailable"}`
	board5 := `{"id":5,"name":"Feature requests"}`
	encodedPath := "/boards/b%2F1%20%2B%40%2Ev1"
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		switch index {
		case 0:
			writeJSONBody(w, http.StatusOK, `{"board":`+boardsBoard3JSON+`}`)
		case 1:
			writeJSONBody(w, http.StatusForbidden, forbidden)
		case 2:
			writeJSONBody(w, http.StatusNotFound, missing)
		case 3:
			writeJSONBody(w, http.StatusUnprocessableEntity, invalid)
		case 4:
			writeJSONBody(w, http.StatusServiceUnavailable, unavailable)
		case 5:
			writeJSONBody(w, http.StatusOK, `{"board":`+board5+`}`)
		default:
			t.Errorf("unexpected request %d", index)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	client := mustNewClient(t, server.URL())
	readonly := newBoardsRoadmapClient(t, "sk-gist-read-only", server.URL())
	oauth := newBoardsRoadmapClient(t, "oauth-no-ideas", server.URL())
	pause := &pauseRecorder{}
	retrying := newBoardsRoadmapClient(t, "tok", server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	ctx := context.Background()

	for _, invalidID := range []any{nil, "", " ", ".", ".."} {
		message := "id is required"
		if invalidID == "." || invalidID == ".." {
			message = "id is invalid"
		}
		_, err := client.Boards.Find(ctx, invalidID)
		requireArgError(t, err, message)
	}
	if server.Count() != 0 {
		t.Fatalf("invalid IDs dispatched %d requests", server.Count())
	}

	found, err := readonly.Boards.Find(ctx, 3)
	if err != nil {
		t.Fatalf("read-only Find: %v", err)
	}
	assertMapJSON(t, found, boardsBoard3JSON)

	_, err = oauth.Boards.Find(ctx, 4)
	permission, ok := err.(*gist.PermissionError)
	if !ok || permission.Status != http.StatusForbidden || permission.Code != "action_forbidden" || permission.Message != "Feedback access denied" {
		t.Fatalf("oauth Find err=%#v, want PermissionError 403 action_forbidden Feedback access denied", err)
	}
	assertDiagnosticSafe(t, err, "oauth-no-ideas")

	_, err = client.Boards.Find(ctx, 99)
	notFound, ok := err.(*gist.NotFoundError)
	if !ok || notFound.Status != http.StatusNotFound || notFound.Code != "not_found" || notFound.Message != "Couldn't find Public_roadmap" {
		t.Fatalf("missing Find err=%#v, want NotFoundError 404 not_found Couldn't find Public_roadmap", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	_, err = client.Boards.Find(ctx, "b/1 +@.v1")
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok || unprocessable.Status != http.StatusUnprocessableEntity || unprocessable.Code != "invalid_record" || unprocessable.Message != "Invalid Feedback parameters" {
		t.Fatalf("encoded Find err=%#v, want UnprocessableEntityError 422 invalid_record Invalid Feedback parameters", err)
	}
	assertDiagnosticSafe(t, err, "tok")

	retried, err := retrying.Boards.Find(ctx, 5)
	if err != nil {
		t.Fatalf("retrying Find: %v", err)
	}
	assertMapJSON(t, retried, board5)
	if len(pause.durations()) != 1 {
		t.Fatalf("pauses=%v, want 1 retry pause", pause.durations())
	}

	for _, formatted := range []string{
		client.String(), client.GoString(), client.Boards.String(), client.Boards.GoString(),
		readonly.String(), readonly.GoString(), readonly.Boards.String(), readonly.Boards.GoString(),
		oauth.String(), oauth.GoString(), oauth.Boards.String(), oauth.Boards.GoString(),
		retrying.String(), retrying.GoString(), retrying.Boards.String(), retrying.Boards.GoString(),
	} {
		for _, secret := range []string{"tok", "sk-gist-read-only", "oauth-no-ideas"} {
			if strings.Contains(formatted, secret) {
				t.Fatalf("formatted value %q leaked %q", formatted, secret)
			}
		}
	}

	wantRequests := []struct {
		uri  string
		auth string
	}{
		{"/boards/3", "Bearer sk-gist-read-only"},
		{"/boards/4", "Bearer oauth-no-ideas"},
		{"/boards/99", "Bearer tok"},
		{encodedPath, "Bearer tok"},
		{"/boards/5", "Bearer tok"},
		{"/boards/5", "Bearer tok"},
	}
	requests := server.Requests()
	if len(requests) != len(wantRequests) {
		t.Fatalf("requests=%d, want %d", len(requests), len(wantRequests))
	}
	for i, expected := range wantRequests {
		request := requests[i]
		if request.Method != http.MethodGet || request.RequestURI != expected.uri {
			t.Fatalf("request %d=%#v, want GET %s", i, request, expected.uri)
		}
		if request.Header.Get("Authorization") != expected.auth {
			t.Fatalf("request %d Authorization=%q, want %q", i, request.Header.Get("Authorization"), expected.auth)
		}
		if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
			t.Fatalf("request %d sent content type or body: %#v", i, request)
		}
		if strings.Contains(request.RequestURI, "?") || strings.HasPrefix(request.Path, "/posts") || strings.HasPrefix(request.Path, "/ideas") {
			t.Fatalf("request %d unexpected query or draft lookup: %#v", i, request)
		}
	}
}

func TestBoardsRoadmapResourceIdentityAndCredentialSafety(t *testing.T) {
	client, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.Boards == nil || client.Roadmap == nil {
		t.Fatal("client.Boards or client.Roadmap is nil")
	}
	if client.Boards != client.Boards || client.Roadmap != client.Roadmap {
		t.Fatal("resource readers must be stable instances on one client")
	}
	other, err := gist.NewClient("secret-token")
	if err != nil {
		t.Fatalf("NewClient other: %v", err)
	}
	if client.Boards == other.Boards || client.Roadmap == other.Roadmap {
		t.Fatal("clients must not share resource readers")
	}
	for _, formatted := range []string{
		client.String(), client.GoString(), client.Boards.String(), client.Boards.GoString(),
		client.Roadmap.String(), client.Roadmap.GoString(),
	} {
		if formatted == "" || strings.Contains(formatted, "secret-token") {
			t.Fatalf("formatted value leaked credential or is empty: %q", formatted)
		}
	}
}

func TestBoardsRoadmapPagingSafetyLoopProtectionAndCancellation(t *testing.T) {
	t.Run("boards list follows links on configured host and stops on repeated link", func(t *testing.T) {
		link := "https://evil.example/boards?page=2"
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard3JSON+`],"pages":{"next":"`+link+`"}}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard4JSON+`],"pages":{"next":"`+link+`"}}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Boards.List(context.Background())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		pager := page.Pager()
		var ids []any
		for {
			record, err := pager.Next(context.Background())
			if err != nil {
				t.Fatalf("Next: %v", err)
			}
			if record == nil {
				break
			}
			ids = append(ids, record["id"])
		}
		assertEqual(t, ids, []any{jsonNumber("3"), jsonNumber("4")})
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		assertEqual(t, []string{requests[0].RequestURI, requests[1].RequestURI}, []string{"/boards", "/boards?page=2"})
		for i, request := range requests {
			if request.Host == "evil.example" || strings.Contains(request.Host, "evil.example") {
				t.Fatalf("request %d followed foreign host %q", i, request.Host)
			}
		}
	})

	t.Run("roadmap list follows links on configured host and stops on repeated link", func(t *testing.T) {
		link := "https://evil.example/roadmap?page=2"
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			if index == 0 {
				writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost7JSON+`],"pages":{"next":"`+link+`"}}`)
				return
			}
			writeJSONBody(w, http.StatusOK, `{"roadmap":[`+roadmapPost8JSON+`],"pages":{"next":"`+link+`"}}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Roadmap.List(context.Background())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		pager := page.Pager()
		var ids []any
		for {
			record, err := pager.Next(context.Background())
			if err != nil {
				t.Fatalf("Next: %v", err)
			}
			if record == nil {
				break
			}
			ids = append(ids, record["id"])
		}
		assertEqual(t, ids, []any{jsonNumber("7"), jsonNumber("8")})
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		assertEqual(t, []string{requests[0].RequestURI, requests[1].RequestURI}, []string{"/roadmap", "/roadmap?page=2"})
		for i, request := range requests {
			if request.Host == "evil.example" || strings.Contains(request.Host, "evil.example") {
				t.Fatalf("request %d followed foreign host %q", i, request.Host)
			}
		}
	})

	t.Run("cancellation stops next page and finds without extra requests", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"boards":[`+boardsBoard3JSON+`],"pages":{"next":"/boards?page=2"},"post":`+roadmapPost7JSON+`}`)
		})
		client := mustNewClient(t, server.URL())
		page, err := client.Boards.List(context.Background())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := page.NextPage(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("NextPage err=%T %v, want context.Canceled", err, err)
		}
		if _, err := client.Roadmap.Find(canceled, 7); !errors.Is(err, context.Canceled) {
			t.Fatalf("Roadmap.Find err=%T %v, want context.Canceled", err, err)
		}
		if server.Count() != 1 {
			t.Fatalf("requests=%d, want initial list only", server.Count())
		}
	})

	t.Run("HTTP 200 errors raise missing marker errors", func(t *testing.T) {
		server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong. Please try again later."]}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Boards.List(context.Background())
		unprocessable, ok := err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
			t.Fatalf("Boards.List err=%#v, want UnprocessableEntityError status 200", err)
		}
		_, err = client.Roadmap.Find(context.Background(), 7)
		unprocessable, ok = err.(*gist.UnprocessableEntityError)
		if !ok || unprocessable.Status != http.StatusOK || unprocessable.Message != "Something went wrong. Please try again later." {
			t.Fatalf("Roadmap.Find err=%#v, want UnprocessableEntityError status 200", err)
		}
		if server.Count() != 2 {
			t.Fatalf("requests=%d, want 2", server.Count())
		}
	})
}

func assertDiagnosticSafe(t *testing.T, err error, forbidden ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, text := range []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%#v", err)} {
		for _, secret := range forbidden {
			if strings.Contains(text, secret) {
				t.Fatalf("diagnostic %q leaked %q", text, secret)
			}
		}
	}
}
