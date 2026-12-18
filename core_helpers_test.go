package gist_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

type recordedRequest struct {
	Method        string
	Host          string
	Path          string
	RawQuery      string
	RequestURI    string
	Header        http.Header
	Body          []byte
	ContentLength int64
}

type captureServer struct {
	server   *httptest.Server
	mu       sync.Mutex
	requests []recordedRequest
}

func newCaptureServer(t *testing.T, respond func(index int, w http.ResponseWriter, r *http.Request)) *captureServer {
	t.Helper()
	cs := &captureServer{}
	cs.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		cs.mu.Lock()
		index := len(cs.requests)
		cs.requests = append(cs.requests, recordedRequest{
			Method:        r.Method,
			Host:          r.Host,
			Path:          r.URL.Path,
			RawQuery:      r.URL.RawQuery,
			RequestURI:    r.RequestURI,
			Header:        r.Header.Clone(),
			Body:          bodyBytes,
			ContentLength: r.ContentLength,
		})
		cs.mu.Unlock()
		respond(index, w, r)
	}))
	t.Cleanup(cs.server.Close)
	return cs
}

func (s *captureServer) URL() string { return s.server.URL }

func (s *captureServer) Requests() []recordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]recordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

func (s *captureServer) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

func writeJSONBody(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func asAPIError(t *testing.T, err error) *gist.APIError {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var apiErr *gist.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected errors.As to APIError, got %T: %v", err, err)
	}
	return apiErr
}

func requireArgError(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected argument error containing %q, got nil", contains)
	}
	if contains != "" && !strings.Contains(err.Error(), contains) {
		t.Fatalf("expected argument error containing %q, got %q", contains, err.Error())
	}
	var argErr *gist.ArgumentError
	if !errors.As(err, &argErr) {
		t.Fatalf("expected ArgumentError, got %T: %v", err, err)
	}
	var apiErr *gist.APIError
	if errors.As(err, &apiErr) {
		t.Fatalf("argument error must not be an APIError: %T", err)
	}
	var connErr *gist.ConnectionError
	if errors.As(err, &connErr) {
		t.Fatalf("argument error must not be a ConnectionError: %T", err)
	}
}

func assertEqual(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v (%T), want %#v (%T)", got, got, want, want)
	}
}

func jsonNumber(s string) json.Number { return json.Number(s) }

type pauseRecorder struct {
	mu   sync.Mutex
	list []time.Duration
}

func (p *pauseRecorder) record(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.list = append(p.list, d)
}

func (p *pauseRecorder) durations() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]time.Duration, len(p.list))
	copy(out, p.list)
	return out
}

func seconds(durations []time.Duration) []float64 {
	out := make([]float64, len(durations))
	for i, d := range durations {
		out[i] = d.Seconds()
	}
	return out
}
