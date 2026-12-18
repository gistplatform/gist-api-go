package gist_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

func mustTransport(t *testing.T, baseURL string, opts ...gist.Option) *gist.Transport {
	t.Helper()
	options := []gist.Option{
		gist.WithBaseURL(baseURL),
		gist.WithPause(func(time.Duration) {}),
	}
	options = append(options, opts...)
	transport, err := gist.NewTransport("tok", options...)
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	return transport
}

func startRawServer(t *testing.T, handler func(conn net.Conn, index int)) (string, func() int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	var accepted atomic.Int64
	var mu sync.Mutex
	active := make(map[net.Conn]struct{})
	var wg sync.WaitGroup
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			index := int(accepted.Add(1))
			mu.Lock()
			active[conn] = struct{}{}
			mu.Unlock()
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					mu.Lock()
					delete(active, conn)
					mu.Unlock()
					_ = conn.Close()
				}()
				handler(conn, index)
			}()
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-done
		mu.Lock()
		for conn := range active {
			_ = conn.Close()
		}
		mu.Unlock()
		wg.Wait()
	})
	return "http://" + listener.Addr().String(), func() int { return int(accepted.Load()) }
}

func readHTTPRequest(conn net.Conn) ([]byte, error) {
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	reader := bufio.NewReader(conn)
	var raw bytes.Buffer
	contentLength := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return raw.Bytes(), err
		}
		raw.WriteString(line)
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			value := strings.TrimSpace(line[len("content-length:"):])
			if parsed, parseErr := strconv.Atoi(value); parseErr == nil {
				contentLength = parsed
			}
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	if contentLength > 0 {
		body := make([]byte, contentLength)
		if _, err := io.ReadFull(reader, body); err != nil {
			return raw.Bytes(), err
		}
		raw.Write(body)
	}
	return raw.Bytes(), nil
}

func startClosingServer(t *testing.T) (string, func() int) {
	t.Helper()
	return startRawServer(t, func(conn net.Conn, _ int) {
		_, _ = readHTTPRequest(conn)
	})
}

func startMalformedServer(t *testing.T) (string, func() int) {
	t.Helper()
	return startRawServer(t, func(conn net.Conn, _ int) {
		_, _ = readHTTPRequest(conn)
		_, _ = conn.Write([]byte("not an http response\r\n\r\n"))
	})
}

func startFlakyRawServer(t *testing.T, successBody string) (string, func() int) {
	t.Helper()
	return startRawServer(t, func(conn net.Conn, index int) {
		_, _ = readHTTPRequest(conn)
		if index == 1 {
			return
		}
		response := "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: " +
			strconv.Itoa(len(successBody)) + "\r\nConnection: close\r\n\r\n" + successBody
		_, _ = conn.Write([]byte(response))
	})
}

func reserveClosedAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	return addr
}

func startServerAtAddr(t *testing.T, addr string, status int, body string) (*httptest.Server, *atomic.Int64, error) {
	t.Helper()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	var requests atomic.Int64
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		writeJSONBody(w, status, body)
	}))
	server.Listener = listener
	server.Start()
	return server, &requests, nil
}

func mustNewClient(t *testing.T, baseURL string, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{
		gist.WithBaseURL(baseURL),
		gist.WithPause(func(time.Duration) {}),
	}
	options = append(options, opts...)
	client, err := gist.NewClient("tok", options...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func decodeResultMap(t *testing.T, value any) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("result type=%T (%#v), want map[string]any", value, value)
	}
	return object
}

func decodeBodyJSON(t *testing.T, body []byte) any {
	t.Helper()
	var value any
	if err := decodeJSONInto(body, &value); err != nil {
		t.Fatalf("decode body %q: %v", string(body), err)
	}
	return value
}

func containsErrorText(err error, substring string) bool {
	for current := err; current != nil; current = errors.Unwrap(current) {
		if strings.Contains(current.Error(), substring) {
			return true
		}
	}
	return strings.Contains(err.Error(), substring)
}

func isTimeoutChain(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

func startSlowServer(t *testing.T, firstDelay bool, finalBody string) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var count atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := count.Add(1)
		if !firstDelay || index == 1 {
			select {
			case <-time.After(500 * time.Millisecond):
				writeJSONBody(w, http.StatusOK, finalBody)
			case <-r.Context().Done():
				return
			}
			return
		}
		writeJSONBody(w, http.StatusOK, finalBody)
	}))
	t.Cleanup(server.Close)
	return server, &count
}

func assertMapJSON(t *testing.T, got any, wantJSON string) {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(wantJSON))
	decoder.UseNumber()
	var want any
	if err := decoder.Decode(&want); err != nil {
		t.Fatalf("decode want JSON: %v", err)
	}
	assertEqual(t, got, want)
}

func assertRecordsJSON(t *testing.T, got []map[string]any, wantJSON string) {
	t.Helper()
	var want []map[string]any
	if err := decodeJSONInto([]byte(wantJSON), &want); err != nil {
		t.Fatalf("decode want records JSON: %v", err)
	}
	assertEqual(t, got, want)
}
