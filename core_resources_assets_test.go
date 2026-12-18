package gist_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const assetResponseJSON = `{"asset":{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3}}`

func assetClient(t *testing.T, server *captureServer, opts ...gist.Option) *gist.Client {
	t.Helper()
	options := []gist.Option{
		gist.WithBaseURL(server.URL()),
		gist.WithPause(func(time.Duration) {}),
	}
	options = append(options, opts...)
	client, err := gist.NewClient("tok", options...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func multipartBoundary(t *testing.T, contentType string) string {
	t.Helper()
	const prefix = "multipart/form-data; boundary="
	if !strings.HasPrefix(contentType, prefix) {
		t.Fatalf("Content-Type=%q, want multipart/form-data with boundary", contentType)
	}
	boundary := strings.TrimPrefix(contentType, prefix)
	if !regexp.MustCompile(`^GistAPI-[0-9a-f]{32}$`).MatchString(boundary) {
		t.Fatalf("boundary=%q, want GistAPI-<32 hex>", boundary)
	}
	return boundary
}

type trackingReadCloser struct {
	reader *strings.Reader
	closed bool
	read   int
}

func (r *trackingReadCloser) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += n
	return n, err
}

func (r *trackingReadCloser) Close() error {
	r.closed = true
	return nil
}

func TestRES015(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "avatar123.png")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	got, err := client.Assets.Upload(context.Background(), path)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertMapJSON(t, got, `{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3}`)
	requests := server.Requests()
	if len(requests) != 1 || requests[0].Method != http.MethodPost || requests[0].Path != "/assets" {
		t.Fatalf("requests=%#v, want one POST /assets", requests)
	}
	multipartBoundary(t, requests[0].Header.Get("Content-Type"))
	if !bytes.Contains(requests[0].Body, []byte(`filename="avatar123.png"`)) {
		t.Fatalf("body missing basename filename: %q", requests[0].Body)
	}
	if !bytes.Contains(requests[0].Body, []byte("\r\n\r\nabc\r\n")) {
		t.Fatalf("body missing CRLFCRLF abc CRLF: %q", requests[0].Body)
	}
}

func TestRES016(t *testing.T) {
	// Go has no Pathname type; a string path is the equivalent path value.
	dir := t.TempDir()
	path := filepath.Join(dir, "avatar456.png")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	got, err := client.Assets.Upload(context.Background(), path)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertMapJSON(t, got, `{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if !bytes.Contains(requests[0].Body, []byte(`filename="avatar456.png"`)) {
		t.Fatalf("body missing basename filename: %q", requests[0].Body)
	}
}

func TestRES017(t *testing.T) {
	stream := &trackingReadCloser{reader: strings.NewReader("hello")}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	got, err := client.Assets.Upload(context.Background(), stream)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertMapJSON(t, got, `{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	body := string(requests[0].Body)
	if !strings.Contains(body, `Content-Disposition: form-data; name="file"; filename="upload"`) {
		t.Fatalf("body=%q, want default filename upload", body)
	}
	if !strings.Contains(body, "Content-Type: application/octet-stream\r\n\r\nhello\r\n") {
		t.Fatalf("body=%q, want octet-stream and hello payload", body)
	}
	if stream.closed {
		t.Fatal("SDK must not close caller stream")
	}
	if stream.read != 5 || stream.reader.Len() != 0 {
		t.Fatalf("stream read=%d remaining=%d, want position 5", stream.read, stream.reader.Len())
	}
}

func TestRES018(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report123.txt")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = file.Close() }()
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	if _, err := client.Assets.Upload(context.Background(), file); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if _, err := file.Stat(); err != nil {
		t.Fatalf("file closed by SDK: %v", err)
	}
	position, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		t.Fatalf("Seek: %v", err)
	}
	if position != 3 {
		t.Fatalf("file position=%d, want 3", position)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if !bytes.Contains(requests[0].Body, []byte(`filename="report123.txt"`)) {
		t.Fatalf("body missing temp basename: %q", requests[0].Body)
	}
	boundary := multipartBoundary(t, requests[0].Header.Get("Content-Type"))
	if !bytes.Contains(requests[0].Body, []byte("--"+boundary+"\r\nContent-Disposition: form-data; name=\"file\"; filename=\"report123.txt\"\r\nContent-Type: application/octet-stream\r\n\r\nabc\r\n--"+boundary+"--\r\n")) {
		t.Fatalf("unexpected multipart body: %q", requests[0].Body)
	}
}

func TestRES019(t *testing.T) {
	stream := strings.NewReader("pdf-bytes")
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	if _, err := client.Assets.Upload(context.Background(), stream, gist.UploadOptions{
		Filename:    "report.pdf",
		ContentType: "application/pdf",
	}); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	body := string(requests[0].Body)
	if !strings.Contains(body, `filename="report.pdf"`) || !strings.Contains(body, "Content-Type: application/pdf\r\n\r\npdf-bytes\r\n") {
		t.Fatalf("body=%q, want explicit filename/content type", body)
	}
}

func TestRES020(t *testing.T) {
	stream := strings.NewReader("x")
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	if _, err := client.Assets.Upload(context.Background(), stream, gist.UploadOptions{
		Filename:    "a.png",
		ContentType: "image/png\r\nX-Injected: 1",
	}); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	body := string(requests[0].Body)
	if !strings.Contains(body, "Content-Type: image/pngX-Injected: 1\r\n\r\n") {
		t.Fatalf("body=%q, want line breaks removed from content type", body)
	}
	if strings.Contains(body, "\r\nX-Injected: 1\r\n") {
		t.Fatalf("body contains CRLF header injection: %q", body)
	}
	if strings.Contains(requests[0].Header.Get("Content-Type"), "X-Injected") {
		t.Fatalf("request Content-Type injected: %q", requests[0].Header.Get("Content-Type"))
	}
}

func TestRES021(t *testing.T) {
	payload := []byte{0xff, 0x00, 0x01}
	stream := bytes.NewReader(payload)
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	if _, err := client.Assets.Upload(context.Background(), stream, gist.UploadOptions{Filename: "bin.dat"}); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	request := requests[0]
	contentType := request.Header.Get("Content-Type")
	boundary := multipartBoundary(t, contentType)
	expected := append([]byte("--"+boundary+"\r\nContent-Disposition: form-data; name=\"file\"; filename=\"bin.dat\"\r\nContent-Type: application/octet-stream\r\n\r\n"), payload...)
	expected = append(expected, []byte("\r\n--"+boundary+"--\r\n")...)
	if !bytes.Equal(request.Body, expected) {
		t.Fatalf("body=%x\nwant %x", request.Body, expected)
	}
	if request.ContentLength != int64(len(expected)) {
		t.Fatalf("ContentLength=%d, want %d", request.ContentLength, len(expected))
	}
	if headerLength := request.Header.Get("Content-Length"); headerLength != "" && headerLength != strconv.Itoa(len(expected)) {
		t.Fatalf("Content-Length header=%q, want %d", headerLength, len(expected))
	}
}

func TestRES022(t *testing.T) {
	stream := strings.NewReader("data")
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, assetResponseJSON)
	})
	client := assetClient(t, server)
	if _, err := client.Assets.Upload(context.Background(), stream, gist.UploadOptions{
		Filename: "a\"b\nc\\d\r",
	}); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	if !bytes.Contains(requests[0].Body, []byte("filename=\"a%22bc%5Cd\"\r\n")) {
		t.Fatalf("body=%q, want sanitised filename", requests[0].Body)
	}
}

func TestRES023(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := assetClient(t, server)
	_, err := client.Assets.Upload(context.Background(), 42)
	requireArgError(t, err, "file must be an IO or a path")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES024(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusServiceUnavailable, `{"status":"error","errors":"Unavailable"}`)
	})
	client := assetClient(t, server, gist.WithMaxRetries(2), gist.WithPause(pause.record))
	_, err := client.Assets.Upload(context.Background(), strings.NewReader("abc"))
	var serverErr *gist.ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("got %T: %v, want ServerError", err, err)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
}

func TestRES025(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := assetClient(t, server)
	_, err := client.Assets.Upload(context.Background(), strings.NewReader("abc"))
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "x" {
		t.Fatalf("message=%q, want x", unprocessable.Message)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES026(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"asset":{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3},"extra":"ignored"}`)
	})
	client := assetClient(t, server)
	got, err := client.Assets.Upload(context.Background(), strings.NewReader("abc"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertMapJSON(t, got, `{"url":"https://cdn.getgist.com/a.png","content_type":"image/png","size":3}`)
	if _, exists := got["extra"]; exists {
		t.Fatalf("result includes extra key: %#v", got)
	}
}
