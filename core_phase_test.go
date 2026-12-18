package gist

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type phasePauseRecorder struct {
	mu     sync.Mutex
	pauses []time.Duration
}

func (p *phasePauseRecorder) record(duration time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pauses = append(p.pauses, duration)
}

func (p *phasePauseRecorder) durations() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]time.Duration, len(p.pauses))
	copy(out, p.pauses)
	return out
}

type phaseRoundTripFunc func(*http.Request) (*http.Response, error)

func (f phaseRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type phaseRecordedRequest struct {
	Method string
	Path   string
	Body   string
}

type phaseRequestLog struct {
	mu       sync.Mutex
	requests []phaseRecordedRequest
}

func (l *phaseRequestLog) add(method, path, body string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, phaseRecordedRequest{Method: method, Path: path, Body: body})
}

func (l *phaseRequestLog) snapshot() []phaseRecordedRequest {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]phaseRecordedRequest, len(l.requests))
	copy(out, l.requests)
	return out
}

type phaseServer struct {
	server *httptest.Server
	log    *phaseRequestLog
}

func newPhaseServer(t *testing.T, status int, body string) *phaseServer {
	t.Helper()
	log := &phaseRequestLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, _ := io.ReadAll(r.Body)
		log.add(r.Method, r.URL.Path, string(rawBody))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return &phaseServer{server: server, log: log}
}

func (s *phaseServer) URL() string { return s.server.URL }

func assertPhaseRequests(t *testing.T, log *phaseRequestLog, want ...phaseRecordedRequest) {
	t.Helper()
	got := log.snapshot()
	if len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
		t.Fatalf("requests=%#v, want %#v", got, want)
	}
}

func newPhaseTransport(t *testing.T, baseURL string, pause *phasePauseRecorder, opts ...Option) *Transport {
	t.Helper()
	options := []Option{WithBaseURL(baseURL), WithPause(pause.record)}
	options = append(options, opts...)
	transport, err := NewTransport("tok", options...)
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	return transport
}

func phaseHTTPTransport(t *testing.T, transport *Transport) *http.Transport {
	t.Helper()
	httpTransport, ok := transport.httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", transport.httpClient.Transport)
	}
	return httpTransport
}

func assertPhaseJSON(t *testing.T, got any, wantJSON string) {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(wantJSON))
	decoder.UseNumber()
	var want any
	if err := decoder.Decode(&want); err != nil {
		t.Fatalf("decode want JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v (%T), want %#v (%T)", got, got, want, want)
	}
}

func assertPhasePauseRange(t *testing.T, got, minDelay, maxDelay time.Duration) {
	t.Helper()
	if got < minDelay || got > maxDelay {
		t.Fatalf("pause=%v, want between %v and %v", got, minDelay, maxDelay)
	}
}

type phaseFailingCloseBody struct {
	io.ReadCloser
	closeErr error
	closes   *atomic.Int64
}

func (b *phaseFailingCloseBody) Close() error {
	b.closes.Add(1)
	_ = b.ReadCloser.Close()
	return b.closeErr
}

type phaseTLSReadConn struct {
	err   error
	reads atomic.Int64
}

func (c *phaseTLSReadConn) Read([]byte) (int, error) {
	c.reads.Add(1)
	return 0, c.err
}

func (c *phaseTLSReadConn) Write(p []byte) (int, error) { return len(p), nil }

func (c *phaseTLSReadConn) Close() error { return nil }

func (c *phaseTLSReadConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}
}

func (c *phaseTLSReadConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2}
}

func (c *phaseTLSReadConn) SetDeadline(time.Time) error      { return nil }
func (c *phaseTLSReadConn) SetReadDeadline(time.Time) error  { return nil }
func (c *phaseTLSReadConn) SetWriteDeadline(time.Time) error { return nil }

func TestCORE117(t *testing.T) {
	server := newPhaseServer(t, http.StatusOK, `{"ok":true}`)
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, server.URL(), pause, WithMaxRetries(2))
	httpTransport := phaseHTTPTransport(t, transport)
	originalDial := httpTransport.DialContext
	connectTimeout := &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}
	var netErr net.Error
	if !errors.As(connectTimeout, &netErr) || !netErr.Timeout() {
		t.Fatal("simulated connection timeout is not a timeout")
	}
	var dialAttempts atomic.Int64
	httpTransport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if dialAttempts.Add(1) == 1 {
			return nil, connectTimeout
		}
		return originalDial(ctx, network, addr)
	}
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", RequestOptions{Body: map[string]any{}})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertPhaseJSON(t, result, `{"ok":true}`)
	if got := dialAttempts.Load(); got != 2 {
		t.Fatalf("connection attempts=%d, want 2", got)
	}
	assertPhaseRequests(t, server.log, phaseRecordedRequest{Method: http.MethodPost, Path: "/contacts", Body: "{}"})
	pauses := pause.durations()
	if len(pauses) != 1 {
		t.Fatalf("pauses=%v, want 1", pauses)
	}
	assertPhasePauseRange(t, pauses[0], 500*time.Millisecond, 625*time.Millisecond)
}

func TestCORE119(t *testing.T) {
	server := newPhaseServer(t, http.StatusOK, `{"ok":true}`)
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, server.URL(), pause, WithMaxRetries(2))
	httpTransport := phaseHTTPTransport(t, transport)
	originalDial := httpTransport.DialContext
	hostUnreachable := &net.OpError{Op: "dial", Net: "tcp", Err: syscall.EHOSTUNREACH}
	if !errors.Is(hostUnreachable, syscall.EHOSTUNREACH) {
		t.Fatal("simulated connect error is not host unreachable")
	}
	var dialAttempts atomic.Int64
	httpTransport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if dialAttempts.Add(1) == 1 {
			return nil, hostUnreachable
		}
		return originalDial(ctx, network, addr)
	}
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", RequestOptions{Body: map[string]any{}})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertPhaseJSON(t, result, `{"ok":true}`)
	if got := dialAttempts.Load(); got != 2 {
		t.Fatalf("connection attempts=%d, want 2", got)
	}
	assertPhaseRequests(t, server.log, phaseRecordedRequest{Method: http.MethodPost, Path: "/contacts", Body: "{}"})
	pauses := pause.durations()
	if len(pauses) != 1 {
		t.Fatalf("pauses=%v, want 1", pauses)
	}
	assertPhasePauseRange(t, pauses[0], 500*time.Millisecond, 625*time.Millisecond)
}

func TestCORE120(t *testing.T) {
	server := newPhaseServer(t, http.StatusOK, `{"ok":true}`)
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, server.URL(), pause, WithMaxRetries(2))
	hostUnreachable := &net.OpError{Op: "read", Net: "tcp", Err: syscall.EHOSTUNREACH}
	var attempts atomic.Int64
	var attemptLog phaseRequestLog
	transport.httpClient.Transport = phaseRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(request.Body)
		attempts.Add(1)
		attemptLog.add(request.Method, request.URL.Path, string(body))
		return nil, hostUnreachable
	})
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", RequestOptions{Body: map[string]any{}})
	if result != nil {
		t.Fatalf("result=%#v, want nil", result)
	}
	var connErr *ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if connErr.Cause == nil {
		t.Fatal("ConnectionError.Cause is nil")
	}
	if !errors.Is(connErr.Cause, syscall.EHOSTUNREACH) {
		t.Fatalf("cause=%T %v, want host unreachable error", connErr.Cause, connErr.Cause)
	}
	wantMessage := "host unreachable error: " + hostUnreachable.Error()
	if connErr.Error() != wantMessage {
		t.Fatalf("message=%q, want %q", connErr.Error(), wantMessage)
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("POST attempts=%d, want 1", got)
	}
	assertPhaseRequests(t, &attemptLog, phaseRecordedRequest{Method: http.MethodPost, Path: "/contacts", Body: "{}"})
	assertPhaseRequests(t, server.log)
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestCORE124(t *testing.T) {
	server := newPhaseServer(t, http.StatusCreated, `{"contact":{"id":1}}`)
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, server.URL(), pause, WithMaxRetries(2))
	original := transport.httpClient.Transport
	var attempts atomic.Int64
	var closes atomic.Int64
	closeErr := errors.New("closed stream")
	transport.httpClient.Transport = phaseRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempts.Add(1)
		response, err := original.RoundTrip(request)
		if err != nil {
			return nil, err
		}
		response.Body = &phaseFailingCloseBody{ReadCloser: response.Body, closeErr: closeErr, closes: &closes}
		return response, nil
	})
	result, err := transport.Request(context.Background(), http.MethodPost, "/contacts", RequestOptions{Body: map[string]any{}})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertPhaseJSON(t, result, `{"contact":{"id":1}}`)
	if got := attempts.Load(); got != 1 {
		t.Fatalf("attempts=%d, want 1", got)
	}
	if got := closes.Load(); got != 1 {
		t.Fatalf("response body closes=%d, want 1 (simulated close error %q)", got, closeErr)
	}
	assertPhaseRequests(t, server.log, phaseRecordedRequest{Method: http.MethodPost, Path: "/contacts", Body: "{}"})
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestCORE125(t *testing.T) {
	server := newPhaseServer(t, http.StatusOK, `{"teams":[]}`)
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, server.URL(), pause, WithMaxRetries(2))
	original := transport.httpClient.Transport
	httpTransport, ok := original.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", original)
	}
	originalDial := httpTransport.DialContext
	fakeConn := &phaseTLSReadConn{err: tls.RecordHeaderError{Msg: "unexpected eof"}}
	var dialAttempts atomic.Int64
	httpTransport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if dialAttempts.Add(1) == 1 {
			return fakeConn, nil
		}
		return originalDial(ctx, network, addr)
	}
	var attempts atomic.Int64
	var attemptLog phaseRequestLog
	transport.httpClient.Transport = phaseRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempts.Add(1)
		attemptLog.add(request.Method, request.URL.Path, "")
		return original.RoundTrip(request)
	})
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	assertPhaseJSON(t, result, `{"teams":[]}`)
	if got := attempts.Load(); got != 2 {
		t.Fatalf("GET attempts=%d, want 2", got)
	}
	if got := dialAttempts.Load(); got != 2 {
		t.Fatalf("connection attempts=%d, want 2", got)
	}
	if fakeConn.reads.Load() == 0 {
		t.Fatal("first attempt did not read from the established connection")
	}
	assertPhaseRequests(t, &attemptLog,
		phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"},
		phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"},
	)
	assertPhaseRequests(t, server.log, phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"})
	pauses := pause.durations()
	if len(pauses) != 1 {
		t.Fatalf("pauses=%v, want 1", pauses)
	}
	assertPhasePauseRange(t, pauses[0], 500*time.Millisecond, 625*time.Millisecond)
}

func TestCORE130(t *testing.T) {
	pause := &phasePauseRecorder{}
	transport := newPhaseTransport(t, "http://127.0.0.1:1", pause, WithMaxRetries(2))
	original := transport.httpClient.Transport
	httpTransport, ok := original.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", original)
	}
	connectTimeout := &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}
	var dialAttempts atomic.Int64
	httpTransport.DialContext = func(context.Context, string, string) (net.Conn, error) {
		dialAttempts.Add(1)
		return nil, connectTimeout
	}
	var attempts atomic.Int64
	var attemptLog phaseRequestLog
	transport.httpClient.Transport = phaseRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempts.Add(1)
		attemptLog.add(request.Method, request.URL.Path, "")
		return original.RoundTrip(request)
	})
	result, err := transport.Request(context.Background(), http.MethodGet, "/teams")
	if result != nil {
		t.Fatalf("result=%#v, want nil", result)
	}
	var connErr *ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T: %v, want ConnectionError", err, err)
	}
	if connErr.Cause == nil {
		t.Fatal("ConnectionError.Cause is nil")
	}
	var netErr net.Error
	if !errors.As(connErr.Cause, &netErr) || !netErr.Timeout() {
		t.Fatalf("cause=%T %v, want timeout cause", connErr.Cause, connErr.Cause)
	}
	var opErr *net.OpError
	if !errors.As(connErr.Cause, &opErr) || opErr.Op != "dial" {
		t.Fatalf("cause=%T %v, want connect-phase dial timeout", connErr.Cause, connErr.Cause)
	}
	if !errors.Is(connErr.Cause, context.DeadlineExceeded) {
		t.Fatalf("cause=%v, want context deadline exceeded", connErr.Cause)
	}
	if strings.HasPrefix(connErr.Error(), "read timeout: ") {
		t.Fatalf("message=%q, want connect-phase classification", connErr.Error())
	}
	if got := attempts.Load(); got != 3 {
		t.Fatalf("GET attempts=%d, want 3", got)
	}
	if got := dialAttempts.Load(); got != 3 {
		t.Fatalf("connection attempts=%d, want 3", got)
	}
	assertPhaseRequests(t, &attemptLog,
		phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"},
		phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"},
		phaseRecordedRequest{Method: http.MethodGet, Path: "/teams"},
	)
	pauses := pause.durations()
	if len(pauses) != 2 {
		t.Fatalf("pauses=%v, want 2", pauses)
	}
	assertPhasePauseRange(t, pauses[0], 500*time.Millisecond, 625*time.Millisecond)
	assertPhasePauseRange(t, pauses[1], time.Second, 1250*time.Millisecond)
}
