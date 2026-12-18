package gist_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCancellationDuringRetryWait(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			w.Header().Set("X-RateLimit-Reset", "4102444800")
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport, err := gist.NewTransport("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2))
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err = transport.Request(ctx, http.MethodGet, "/contacts")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %T: %v, want context.DeadlineExceeded", err, err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("cancellation took %v, want prompt return", elapsed)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1 (no retry after canceled wait)", server.Count())
	}
}

func TestCancellationStopsInFlightRequest(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
			writeJSONBody(w, http.StatusOK, `{"contact":{"id":1}}`)
		case <-r.Context().Done():
		}
	})
	client := mustNewClient(t, server.URL())
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err := client.Contacts.Find(ctx, 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %T: %v, want context.DeadlineExceeded", err, err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("cancellation took %v, want prompt return", elapsed)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestConcurrentCredentialIsolation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		var email, workspace string
		switch token {
		case "tok-a":
			email = "a@example.com"
			workspace = "ws-a"
		case "tok-b":
			email = "b@example.com"
			workspace = "ws-b"
		default:
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/token/info" {
			_, _ = io.WriteString(w, `{"workspace_id":"`+workspace+`"}`)
			return
		}
		_, _ = io.WriteString(w, `{"contacts":[{"id":1,"email":"`+email+`"}]}`)
	}))
	defer server.Close()
	clientA, err := gist.NewClient("tok-a", gist.WithBaseURL(server.URL), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient A: %v", err)
	}
	clientB, err := gist.NewClient("tok-b", gist.WithBaseURL(server.URL), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient B: %v", err)
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 12; worker++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				page, err := clientA.Contacts.List(context.Background())
				if err != nil {
					t.Errorf("client A List: %v", err)
					return
				}
				if page.At(0)["email"] != "a@example.com" {
					t.Errorf("client A got %#v", page.At(0))
					return
				}
				info, err := clientA.TokenInfo(context.Background())
				if err != nil || info["workspace_id"] != "ws-a" {
					t.Errorf("client A TokenInfo=%#v err=%v", info, err)
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				page, err := clientB.Contacts.List(context.Background())
				if err != nil {
					t.Errorf("client B List: %v", err)
					return
				}
				if page.At(0)["email"] != "b@example.com" {
					t.Errorf("client B got %#v", page.At(0))
					return
				}
				info, err := clientB.TokenInfo(context.Background())
				if err != nil || info["workspace_id"] != "ws-b" {
					t.Errorf("client B TokenInfo=%#v err=%v", info, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	target := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("redirect target must not be called")
		w.WriteHeader(http.StatusOK)
	})
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target.URL()+"/steal")
		w.WriteHeader(http.StatusFound)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Contacts.Find(context.Background(), 1)
	apiErr := asAPIError(t, err)
	if apiErr.Status != 302 {
		t.Fatalf("status=%d, want 302", apiErr.Status)
	}
	if server.Count() != 1 || target.Count() != 0 {
		t.Fatalf("requests: source=%d target=%d, want 1 0", server.Count(), target.Count())
	}
	if strings.Contains(err.Error(), "tok") {
		t.Fatalf("error leaks token: %q", err.Error())
	}
}

func TestLargeIntegerIDAndExtraPrecedence(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/contacts/9007199254740993" {
			writeJSONBody(w, http.StatusOK, `{"contact":{"id":9007199254740993}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Contacts.Find(context.Background(), json.Number("9007199254740993"))
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if got["id"] != jsonNumber("9007199254740993") {
		t.Fatalf("id=%#v, want lossless json.Number", got["id"])
	}
	extra := gist.Extra{"page": 1, "status": "active", "flag": false, "zero": 0, "drop": nil}
	if _, err := client.Contacts.List(context.Background(), gist.ContactListParams{Page: 2, Extra: extra}); err != nil {
		t.Fatalf("List: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%#v, want 2", requests)
	}
	if requests[0].RequestURI != "/contacts/9007199254740993" {
		t.Fatalf("find URI=%q", requests[0].RequestURI)
	}
	if requests[1].RequestURI != "/contacts?flag=false&page=2&status=active&zero=0" {
		t.Fatalf("list URI=%q, want merged sorted query", requests[1].RequestURI)
	}
	if extra["page"] != 1 || len(extra) != 5 {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestCredentialSafetyInFormattingAndServerErrors(t *testing.T) {
	const token = "fixture-secret-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "rejected " + r.Header.Get("Authorization")})
	}))
	defer server.Close()
	tr, err := gist.NewTransport(token, gist.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%#v", *tr), token) {
		t.Error("transport value exposed credential")
	}
	_, err = tr.Request(context.Background(), http.MethodGet, "/token/info")
	var api *gist.APIError
	if !errors.As(err, &api) || strings.Contains(err.Error(), token) || strings.Contains(api.Message, token) || strings.Contains(fmt.Sprintf("%#v", api), token) {
		t.Error("expected API error with redacted message")
	}
}

func TestDialClassificationIgnoresURLAndKeepsQueriesPrivate(t *testing.T) {
	pause := &pauseRecorder{}
	client, err := gist.NewClient("key", gist.WithBaseURL("http://"+reserveClosedAddr(t)), gist.WithPause(pause.record))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Contacts.FindBy(context.Background(), gist.ContactLookup{Email: "certificate@example.com"})
	var conn *gist.ConnectionError
	if !errors.As(err, &conn) {
		t.Fatal("expected connection error")
	}
	if strings.Contains(conn.Error(), "certificate") || strings.Contains(conn.Error(), "email=") {
		t.Error("error text includes private lookup parameters")
	}
	if strings.Contains(conn.Error(), "TLS error") || len(pause.durations()) != 2 {
		t.Error("lookup value changed dial error classification or retries")
	}
}

func TestQueryDereferencesOptionalValues(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) { writeJSONBody(w, 200, `{"segments":[]}`) })
	client := mustNewClient(t, server.URL())
	no, zero := false, 0
	_, err := client.Segments.List(context.Background(), gist.SegmentListParams{
		IncludeCount: &no,
		Extra:        gist.Extra{"omit": (*string)(nil), "ids": []*int{nil, &zero}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := server.Requests()[0].RequestURI; got != "/segments?ids=0&include_count=false" {
		t.Errorf("query %s", got)
	}
}

func TestPageRetainsUnexpectedRecordValues(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, 200, `{"contacts":[null,5,{"id":9},"unknown"]}`)
	})
	page, err := mustNewClient(t, server.URL()).Contacts.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw := page.RawRecords()
	if len(raw) != 4 || raw[0] != nil || raw[1] != json.Number("5") || raw[3] != "unknown" || page.Len() != 1 || page.At(0)["id"] != json.Number("9") {
		t.Fatalf("unexpected records %v", raw)
	}
	raw[1] = nil
	if page.RawRecords()[1] == nil {
		t.Fatal("raw slice aliases page")
	}
}

func TestEchoedCredentialsInErrorResponses(t *testing.T) {
	const token = "fake-key-123456"
	for _, status := range []int{401, 200, 502} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Echo", "Bearer "+token)
				body := `{"errors":[{"message":"denied","code":"fake-key-123456","details":["Bearer fake-key-123456","fake-key-\u003123456"]}]}`
				if status == 200 {
					body = `["fake-key-123456"]`
				}
				if status == 502 {
					body = "proxy echoed " + token
				}
				writeJSONBody(w, status, body)
			})
			client, err := gist.NewClient(token, gist.WithBaseURL(server.URL()), gist.WithMaxRetries(0))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.TokenInfo(context.Background())
			var api *gist.APIError
			if !errors.As(err, &api) || api.Status != status {
				t.Fatal("missing API error")
			}
			data, err := json.Marshal(api)
			if err != nil || strings.Contains(string(data), token) {
				t.Fatal("structured API error exposed credentials")
			}
		})
	}
}

func TestOverflowingTimeoutSeconds(t *testing.T) {
	for _, value := range []any{int64(1<<62 + 1), int64(-(1 << 62) + 1), float32(1e12), 1e12, json.Number("1e12")} {
		if _, err := gist.NewClient("key", gist.WithReadTimeout(value)); err == nil {
			t.Error("overflowing seconds accepted")
		}
	}
}

func TestUploadIOFailuresPreserveCause(t *testing.T) {
	server := newCaptureServer(t, func(_ int, _ http.ResponseWriter, _ *http.Request) { t.Error("unexpected request") })
	client := mustNewClient(t, server.URL())
	_, err := client.Assets.Upload(context.Background(), t.TempDir()+"/missing.png")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing path: %v", err)
	}
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	if err := writer.CloseWithError(io.ErrUnexpectedEOF); err != nil {
		t.Fatal(err)
	}
	_, err = client.Assets.Upload(context.Background(), reader)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("failed reader: %v", err)
	}
}
