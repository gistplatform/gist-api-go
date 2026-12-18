package gist_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCORE092(t *testing.T) {
	transport, err := gist.NewTransport("tok")
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	for _, text := range []string{fmt.Sprint(transport), fmt.Sprintf("%v", transport), fmt.Sprintf("%#v", transport)} {
		if !strings.Contains(text, "https://api.getgist.com") {
			t.Fatalf("representation %q lacks base URL", text)
		}
		if strings.Contains(text, "tok") || strings.Contains(text, "Bearer") {
			t.Fatalf("representation leaks token: %q", text)
		}
	}
}

func TestCORE093(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teams":[]}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[]}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != http.MethodGet || request.RequestURI != "/teams" {
		t.Fatalf("request=%#v", request)
	}
	assertEqual(t, request.Header.Values("Authorization"), []string{"Bearer tok"})
	if request.Header.Get("Accept") != "application/json" {
		t.Fatalf("Accept=%q", request.Header.Get("Accept"))
	}
	if !strings.HasPrefix(request.Header.Get("User-Agent"), "gist-api-go/1.0.0 go/") {
		t.Fatalf("User-Agent=%q", request.Header.Get("User-Agent"))
	}
	if len(request.Header.Values("Content-Type")) != 0 {
		t.Fatalf("Content-Type=%q, want absent", request.Header.Values("Content-Type"))
	}
}

func TestCORE094(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodGet, "/contacts", gist.RequestOptions{
		Query: map[string]any{"page": 2, "per_page": 10, "skip": nil},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, decodeResultMap(t, result), map[string]any{})
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/contacts?page=2&per_page=10" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE095(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodGet, "/contacts", gist.RequestOptions{
		Query: map[string]any{"email": "a+b@example.com"},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, decodeResultMap(t, result), map[string]any{})
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/contacts?email=a%2Bb%40example.com" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE096(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodGet, "/contacts?status=active", gist.RequestOptions{
		Query: map[string]any{"page": 2, "q": nil},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, decodeResultMap(t, result), map[string]any{})
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/contacts?status=active&page=2" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE097(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"contact":{"id":7}}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{
		Body: map[string]any{"email": "a@example.com"},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"contact":{"id":7}}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != http.MethodPost || request.RequestURI != "/contacts" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type=%q", request.Header.Get("Content-Type"))
	}
	assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{"email": "a@example.com"})
}

func TestCORE098(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":7}}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodPatch, "/contacts/7", gist.RequestOptions{
		Body: map[string]any{"name": "Ada"},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"contact":{"id":7}}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPatch || requests[0].Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request=%#v", requests[0])
	}
	assertEqual(t, decodeBodyJSON(t, requests[0].Body), map[string]any{"name": "Ada"})
}

func TestCORE099(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodDelete, "/contacts", gist.RequestOptions{
		Body: map[string]any{"ids": []int{1, 2}},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if result != nil {
		t.Fatalf("result=%#v, want nil", result)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if requests[0].Method != http.MethodDelete || requests[0].Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request=%#v", requests[0])
	}
	assertEqual(t, decodeBodyJSON(t, requests[0].Body), map[string]any{"ids": []any{jsonNumber("1"), jsonNumber("2")}})
}

func TestCORE100(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, " \n ")
	})
	transport := mustTransport(t, server.URL())
	for _, path := range []string{"/empty", "/blank"} {
		result, err := transport.Request(context.Background(), http.MethodGet, path)
		if err != nil {
			t.Fatalf("Request %s: %v", path, err)
		}
		if result != nil {
			t.Fatalf("Request %s result=%#v, want nil", path, result)
		}
	}
}

func TestCORE101(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Trace", "abc")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "<html>")
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/html")
	if err == nil {
		t.Fatal("expected error")
	}
	if reflect.TypeOf(err) != reflect.TypeOf(&gist.APIError{}) {
		t.Fatalf("got %T, want exact *gist.APIError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "Invalid JSON in response (HTTP 200)" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if apiErr.Status != 200 {
		t.Fatalf("status=%d", apiErr.Status)
	}
	assertEqual(t, apiErr.Headers["x-trace"], []string{"abc"})
	if apiErr.Body != "<html>" {
		t.Fatalf("body=%q", apiErr.Body)
	}
	if apiErr.Errors == nil || len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty non-nil", apiErr.Errors)
	}
	if apiErr.Code != nil {
		t.Fatalf("code=%#v, want nil", apiErr.Code)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestCORE102(t *testing.T) {
	pause := &pauseRecorder{}
	body := `{"errors":[{"code":"not_found","message":"Team not found","field":null,"value":null}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, body)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams/9")
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Status != 404 || apiErr.Code != "not_found" || apiErr.Message != "Team not found" {
		t.Fatalf("status=%d code=%#v message=%q", apiErr.Status, apiErr.Code, apiErr.Message)
	}
	want := []map[string]any{{"code": "not_found", "message": "Team not found", "field": nil, "value": nil}}
	assertEqual(t, apiErr.Errors, want)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestCORE103(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teams":[{"id":2}]}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.GetLink(context.Background(), "https://evil.example/teams?page=2")
	if err != nil {
		t.Fatalf("GetLink: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[{"id":2}]}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/teams?page=2" {
		t.Fatalf("requests=%#v", requests)
	}
	if requests[0].Host == "evil.example" {
		t.Fatalf("request hit foreign host: %#v", requests[0])
	}
}

func TestCORE104(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teams":[{"id":2}]}`)
	})
	transport := mustTransport(t, server.URL()+"/api")
	result, err := transport.GetLink(context.Background(), server.URL()+"/api/teams?page=2")
	if err != nil {
		t.Fatalf("GetLink: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[{"id":2}]}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].RequestURI != "/api/teams?page=2" {
		t.Fatalf("requests=%#v", requests)
	}
}

func TestCORE105(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"conversations":[]}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.FollowLink(context.Background(), server.URL()+"/conversations/search?page=2", gist.FollowOptions{
		Method: http.MethodPost,
		Body:   map[string]any{"filter_query": []any{}},
		Expect: "conversations",
	})
	if err != nil {
		t.Fatalf("FollowLink: %v", err)
	}
	assertMapJSON(t, result, `{"conversations":[]}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	request := requests[0]
	if request.Method != http.MethodPost || request.RequestURI != "/conversations/search?page=2" || request.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request=%#v", request)
	}
	assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{"filter_query": []any{}})
}

func TestCORE106(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"ok":true}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{
		Body: map[string]any{"email": "a@example.com"},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"ok":true}`)
	assertEqual(t, pause.durations(), []time.Duration{time.Second})
	requests := server.Requests()
	if len(requests) != 2 {
		t.Fatalf("requests=%d, want 2", len(requests))
	}
	for _, request := range requests {
		if request.Method != http.MethodPost {
			t.Fatalf("method=%q", request.Method)
		}
		assertEqual(t, decodeBodyJSON(t, request.Body), map[string]any{"email": "a@example.com"})
	}
}

func TestCORE107(t *testing.T) {
	pause := &pauseRecorder{}
	reset := time.Now().Add(5 * time.Second).Unix()
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if _, err := transport.Request(context.Background(), http.MethodGet, "/contacts"); err != nil {
		t.Fatalf("Request: %v", err)
	}
	durations := pause.durations()
	if len(durations) != 1 {
		t.Fatalf("pauses=%v, want 1", durations)
	}
	delay := durations[0].Seconds()
	if math.Abs(delay-5.0) > 1.0 {
		t.Fatalf("pause=%v seconds, want within 1.0 of 5.0", delay)
	}
}

func TestCORE108(t *testing.T) {
	pause := &pauseRecorder{}
	reset := time.Now().Add(60 * time.Second).Unix()
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if _, err := transport.Request(context.Background(), http.MethodGet, "/contacts"); err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, pause.durations(), []time.Duration{10 * time.Second})
}

func TestCORE109(t *testing.T) {
	pause := &pauseRecorder{}
	reset := time.Now().Add(-30 * time.Second).Unix()
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if _, err := transport.Request(context.Background(), http.MethodGet, "/contacts"); err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, pause.durations(), []time.Duration{time.Second})
}

func TestCORE110(t *testing.T) {
	pause := &pauseRecorder{}
	addr := reserveClosedAddr(t)
	transport := mustTransport(t, "http://"+addr, gist.WithMaxRetries(6), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	durations := pause.durations()
	if len(durations) != 6 {
		t.Fatalf("pauses=%v, want 6", durations)
	}
	for _, duration := range durations {
		if duration > 10*time.Second {
			t.Fatalf("pause %v exceeds 10s", duration)
		}
	}
	if durations[len(durations)-1] != 10*time.Second {
		t.Fatalf("last pause=%v, want 10s", durations[len(durations)-1])
	}
}

func TestCORE111(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index < 2 {
			writeJSONBody(w, http.StatusTooManyRequests, `{"message":"Slow down"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if _, err := transport.Request(context.Background(), http.MethodGet, "/contacts"); err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertEqual(t, pause.durations(), []time.Duration{time.Second, 2 * time.Second})
	if server.Count() != 3 {
		t.Fatalf("requests=%d, want 3", server.Count())
	}
}

func TestCORE112(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
			return
		}
		writeJSONBody(w, http.StatusOK, `{"teams":[]}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[]}`)
	durations := pause.durations()
	if len(durations) != 1 {
		t.Fatalf("pauses=%v, want 1", durations)
	}
	delay := durations[0].Seconds()
	if delay < 0.5 || delay > 0.625 {
		t.Fatalf("pause=%v seconds, want between 0.5 and 0.625", delay)
	}
	if server.Count() != 2 {
		t.Fatalf("requests=%d, want 2", server.Count())
	}
}

func TestCORE113(t *testing.T) {
	pause := &pauseRecorder{}
	var mu sync.Mutex
	counts := map[string]int{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		counts[r.URL.Path]++
		count := counts[r.URL.Path]
		mu.Unlock()
		if count == 1 {
			w.WriteHeader(statusFromPath(r.URL.Path))
			return
		}
		writeJSONBody(w, http.StatusOK, `{}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	for _, status := range []int{502, 503, 504} {
		result, err := transport.Request(context.Background(), http.MethodGet, fmt.Sprintf("/retry-%d", status))
		if err != nil {
			t.Fatalf("status %d: %v", status, err)
		}
		assertMapJSON(t, result, `{}`)
	}
	durations := pause.durations()
	if len(durations) != 3 {
		t.Fatalf("pauses=%v, want 3", durations)
	}
	for _, duration := range durations {
		delay := duration.Seconds()
		if delay < 0.5 || delay > 0.625 {
			t.Fatalf("pause=%v seconds, want between 0.5 and 0.625", delay)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	for _, status := range []int{502, 503, 504} {
		if counts[fmt.Sprintf("/retry-%d", status)] != 2 {
			t.Fatalf("counts=%#v, want 2 per path", counts)
		}
	}
}

func statusFromPath(path string) int {
	status, _ := strconv.Atoi(strings.TrimPrefix(path, "/retry-"))
	return status
}

func TestCORE114(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if serverErr.Status != 503 || serverErr.Message != "Unavailable" {
		t.Fatalf("status=%d message=%q", serverErr.Status, serverErr.Message)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE115(t *testing.T) {
	pause := &pauseRecorder{}
	server, count := startSlowServer(t, true, `{"teams":[]}`)
	transport := mustTransport(t, server.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[]}`)
	durations := pause.durations()
	if len(durations) != 1 {
		t.Fatalf("pauses=%v, want 1", durations)
	}
	delay := durations[0].Seconds()
	if delay < 0.5 || delay > 0.625 {
		t.Fatalf("pause=%v seconds, want between 0.5 and 0.625", delay)
	}
	if count.Load() != 2 {
		t.Fatalf("requests=%d, want 2", count.Load())
	}
}

func TestCORE116(t *testing.T) {
	pause := &pauseRecorder{}
	server, count := startSlowServer(t, true, `{}`)
	transport := mustTransport(t, server.URL, gist.WithReadTimeout(40*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
	}
	if !strings.HasPrefix(connErr.Error(), "read timeout: ") {
		t.Fatalf("message=%q, want read timeout prefix", connErr.Error())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if count.Load() != 1 {
		t.Fatalf("requests=%d, want 1", count.Load())
	}
}

func runPreConnectRetryPOST(t *testing.T) {
	t.Helper()
	pause := &pauseRecorder{}
	addr := reserveClosedAddr(t)
	var started *httptest.Server
	var requestCount *atomic.Int64
	defer func() {
		if started != nil {
			started.Close()
		}
	}()
	baseURL := "http://" + addr
	options := []gist.Option{
		gist.WithBaseURL(baseURL),
		gist.WithMaxRetries(2),
		gist.WithPause(func(duration time.Duration) {
			pause.record(duration)
			if started != nil {
				return
			}
			server, count, err := startServerAtAddr(t, addr, http.StatusOK, `{"ok":true}`)
			if err != nil {
				t.Errorf("start server during pause: %v", err)
				return
			}
			started = server
			requestCount = count
		}),
	}
	transport, err := gist.NewTransport("tok", options...)
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"ok":true}`)
	durations := pause.durations()
	if len(durations) != 1 {
		t.Fatalf("pauses=%v, want 1", durations)
	}
	delay := durations[0].Seconds()
	if delay < 0.5 || delay > 0.625 {
		t.Fatalf("pause=%v seconds, want between 0.5 and 0.625", delay)
	}
	if requestCount == nil || requestCount.Load() != 1 {
		t.Fatalf("served requests=%v, want 1", requestCount)
	}
}

func TestCORE117(t *testing.T) { runPreConnectRetryPOST(t) }
func TestCORE119(t *testing.T) { runPreConnectRetryPOST(t) }

func TestCORE118(t *testing.T) {
	pause := &pauseRecorder{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"teams":[]}`)
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()
	transport := mustTransport(t, server.URL, gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if connErr.Cause == nil {
		t.Fatal("ConnectionError.Cause is nil")
	}
	if !strings.HasPrefix(connErr.Error(), "TLS error: ") {
		t.Fatalf("message=%q, want TLS error prefix", connErr.Error())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestCORE120(t *testing.T) {
	pause := &pauseRecorder{}
	baseURL, accepts := startClosingServer(t)
	transport := mustTransport(t, baseURL, gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if connErr.Cause == nil {
		t.Fatal("ConnectionError.Cause is nil")
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if accepts() != 1 {
		t.Fatalf("connections=%d, want 1", accepts())
	}
}

func TestCORE121(t *testing.T) {
	pause := &pauseRecorder{}
	baseURL, accepts := startMalformedServer(t)
	transport := mustTransport(t, baseURL, gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !containsErrorText(connErr.Cause, "malformed HTTP") {
		t.Fatalf("cause=%v, want malformed HTTP response", connErr.Cause)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if accepts() != 1 {
		t.Fatalf("connections=%d, want 1", accepts())
	}
}

func TestCORE122(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "not gzip data")
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !containsErrorText(connErr.Cause, "gzip") {
		t.Fatalf("cause=%v, want gzip decompression error", connErr.Cause)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE123(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{\"teams\":[{\"name\":\"a\xffb\"}]}"))
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	object := decodeResultMap(t, result)
	teams := object["teams"].([]any)
	name := teams[0].(map[string]any)["name"].(string)
	if !utf8.ValidString(name) {
		t.Fatalf("name is not valid UTF-8: %q", name)
	}
	if !strings.Contains(name, "\uFFFD") {
		t.Fatalf("name=%q, want replacement character", name)
	}
}

func TestCORE124(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"contact":{"id":1}}`)
	})
	transport := mustTransport(t, server.URL())
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"contact":{"id":1}}`)
}

func TestCORE125(t *testing.T) {
	pause := &pauseRecorder{}
	baseURL, accepts := startFlakyRawServer(t, `{"teams":[]}`)
	transport := mustTransport(t, baseURL, gist.WithMaxRetries(2), gist.WithPause(pause.record))
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertMapJSON(t, result, `{"teams":[]}`)
	durations := pause.durations()
	if len(durations) != 1 {
		t.Fatalf("pauses=%v, want 1", durations)
	}
	delay := durations[0].Seconds()
	if delay < 0.5 || delay > 0.625 {
		t.Fatalf("pause=%v seconds, want between 0.5 and 0.625", delay)
	}
	if accepts() != 2 {
		t.Fatalf("connections=%d, want 2", accepts())
	}
}

func TestCORE126(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(0), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE127(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Still unavailable"}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if serverErr.Message != "Still unavailable" {
		t.Fatalf("message=%q", serverErr.Message)
	}
	if len(pause.durations()) != 2 {
		t.Fatalf("pauses=%v, want 2", pause.durations())
	}
	if server.Count() != 3 {
		t.Fatalf("requests=%d, want 3", server.Count())
	}
}

func TestCORE128(t *testing.T) {
	pause := &pauseRecorder{}
	server, count := startSlowServer(t, false, `{}`)
	transport := mustTransport(t, server.URL, gist.WithReadTimeout(30*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%v, want timeout", connErr.Cause)
	}
	if len(pause.durations()) != 2 {
		t.Fatalf("pauses=%v, want 2", pause.durations())
	}
	if count.Load() != 3 {
		t.Fatalf("requests=%d, want 3", count.Load())
	}
}

func TestCORE129(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusInternalServerError, `{"error":"Something went wrong"}`)
	})
	transport := mustTransport(t, server.URL(), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if serverErr.Message != "Something went wrong" {
		t.Fatalf("message=%q", serverErr.Message)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE130(t *testing.T) {
	pause := &pauseRecorder{}
	server, count := startSlowServer(t, false, `{}`)
	transport := mustTransport(t, server.URL, gist.WithReadTimeout(30*time.Millisecond), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if !isTimeoutChain(connErr.Cause) {
		t.Fatalf("cause=%v, want timeout", connErr.Cause)
	}
	if len(pause.durations()) != 2 {
		t.Fatalf("pauses=%v, want 2", pause.durations())
	}
	if count.Load() != 3 {
		t.Fatalf("requests=%d, want 3", count.Load())
	}
}

func TestCORE131(t *testing.T) {
	baseURL, accepts := startClosingServer(t)
	client, createErr := gist.NewClient("tok", gist.WithBaseURL(baseURL), gist.WithMaxRetries(0))
	if createErr != nil {
		t.Fatal(createErr)
	}
	_, err := client.Contacts.Delete(context.Background(), 1)
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if accepts() != 1 {
		t.Fatalf("connections=%d, want 1", accepts())
	}
}

func TestCORE132(t *testing.T) {
	pause := &pauseRecorder{}
	baseURL, accepts := startClosingServer(t)
	client, err := gist.NewClient("t", gist.WithBaseURL(baseURL), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.List(context.Background())
	var connErr *gist.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if len(pause.durations()) != 2 {
		t.Fatalf("pauses=%v, want 2", pause.durations())
	}
	if accepts() != 3 {
		t.Fatalf("connections=%d, want 3", accepts())
	}
}
