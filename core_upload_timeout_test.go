package gist_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const uploadTestBodySize = 8 << 20

func largeUploadBody() map[string]any {
	return map[string]any{"data": strings.Repeat("x", uploadTestBodySize)}
}

func rawJSONResponse(body string) string {
	return fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
}

func TestUploadExceedingReadTimeoutSucceeds(t *testing.T) {
	const (
		readTimeout = 150 * time.Millisecond
		serverDelay = 450 * time.Millisecond
		response    = `{"ok":true}`
	)
	serverErr := make(chan error, 1)
	serverURL, count := startRawServer(t, func(conn net.Conn, _ int) {
		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.SetReadBuffer(4096)
		}
		time.Sleep(serverDelay)
		if _, err := readHTTPRequest(conn); err != nil {
			serverErr <- fmt.Errorf("read request: %w", err)
			return
		}
		if _, err := conn.Write([]byte(rawJSONResponse(response))); err != nil {
			serverErr <- fmt.Errorf("write response: %w", err)
			return
		}
	})
	transport := mustTransport(t, serverURL,
		gist.WithReadTimeout(readTimeout),
		gist.WithMaxRetries(2),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := time.Now()
	result, err := transport.Request(ctx, http.MethodPost, "/contacts", gist.RequestOptions{Body: largeUploadBody()})
	if err != nil {
		select {
		case serverErr := <-serverErr:
			t.Fatalf("Request: %v (server: %v)", err, serverErr)
		default:
			t.Fatalf("Request: %v", err)
		}
	}
	elapsed := time.Since(started)
	assertMapJSON(t, result, response)
	if elapsed <= readTimeout {
		t.Fatalf("request completed in %v, want upload longer than read timeout %v", elapsed, readTimeout)
	}
	if count() != 1 {
		t.Fatalf("connections=%d, want 1", count())
	}
}

func TestStalledResponseTimesOutWithoutRetry(t *testing.T) {
	const readTimeout = 60 * time.Millisecond
	release := make(chan struct{})
	defer close(release)
	serverURL, count := startRawServer(t, func(conn net.Conn, _ int) {
		_, _ = readHTTPRequest(conn)
		<-release
	})
	pause := &pauseRecorder{}
	transport := mustTransport(t, serverURL,
		gist.WithReadTimeout(readTimeout),
		gist.WithMaxRetries(2),
		gist.WithPause(pause.record),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := transport.Request(ctx, http.MethodPost, "/contacts", gist.RequestOptions{Body: map[string]any{}})
	if err == nil {
		t.Fatal("Request succeeded, want a response read timeout")
	}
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
	if ctx.Err() != nil {
		t.Fatalf("context ended before read timeout: %v", ctx.Err())
	}
	if count() != 1 {
		t.Fatalf("connections=%d, want 1", count())
	}
	if pauses := pause.durations(); len(pauses) != 0 {
		t.Fatalf("pauses=%v, want none", pauses)
	}
}

func TestResponseReadDeadlineResetsPerRead(t *testing.T) {
	const (
		readTimeout = 250 * time.Millisecond
		chunkGap    = 80 * time.Millisecond
		chunks      = 5
	)
	response := `{"ok":"` + strings.Repeat("x", 90) + `"}`
	release := make(chan struct{})
	defer close(release)
	serverURL, count := startRawServer(t, func(conn net.Conn, _ int) {
		if _, err := readHTTPRequest(conn); err != nil {
			return
		}
		chunkSize := (len(response) + chunks - 1) / chunks
		head := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", len(response))
		firstEnd := chunkSize
		if firstEnd > len(response) {
			firstEnd = len(response)
		}
		if _, err := conn.Write([]byte(head + response[:firstEnd])); err != nil {
			return
		}
		for start := firstEnd; start < len(response); start += chunkSize {
			select {
			case <-release:
				return
			case <-time.After(chunkGap):
			}
			end := start + chunkSize
			if end > len(response) {
				end = len(response)
			}
			if _, err := conn.Write([]byte(response[start:end])); err != nil {
				return
			}
		}
	})
	transport := mustTransport(t, serverURL,
		gist.WithReadTimeout(readTimeout),
		gist.WithMaxRetries(0),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	started := time.Now()
	result, err := transport.Request(ctx, http.MethodGet, "/teams")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	elapsed := time.Since(started)
	assertMapJSON(t, result, response)
	if elapsed <= readTimeout {
		t.Fatalf("response completed in %v, want total response time beyond read timeout %v", elapsed, readTimeout)
	}
	if count() != 1 {
		t.Fatalf("connections=%d, want 1", count())
	}
}

func TestBlockedUploadHonorsContextCancellation(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	serverURL, count := startRawServer(t, func(conn net.Conn, _ int) {
		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.SetReadBuffer(4096)
		}
		<-release
	})
	pause := &pauseRecorder{}
	transport := mustTransport(t, serverURL,
		gist.WithReadTimeout(5*time.Second),
		gist.WithMaxRetries(2),
		gist.WithPause(pause.record),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err := transport.Request(ctx, http.MethodPost, "/contacts", gist.RequestOptions{Body: largeUploadBody()})
	if err == nil {
		t.Fatal("Request succeeded, want context deadline exceeded")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %T: %v, want context.DeadlineExceeded", err, err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("cancellation took %v, want prompt return", elapsed)
	}
	if count() != 1 {
		t.Fatalf("connections=%d, want 1", count())
	}
	if pauses := pause.durations(); len(pauses) != 0 {
		t.Fatalf("pauses=%v, want none", pauses)
	}
}
