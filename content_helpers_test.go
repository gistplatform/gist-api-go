package gist_test

import (
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func contentString(value string) *string { return &value }
func contentInt(value int) *int          { return &value }
func contentBool(value bool) *bool       { return &value }

func contentNoRequestServer(t *testing.T) *captureServer {
	t.Helper()
	return newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
}

func contentSingleRequest(t *testing.T, server *captureServer) recordedRequest {
	t.Helper()
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1: %#v", len(requests), requests)
	}
	return requests[0]
}

func contentAssertJSONBody(t *testing.T, request recordedRequest, wantJSON string) {
	t.Helper()
	if request.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type=%q, want application/json", request.Header.Get("Content-Type"))
	}
	assertMapJSON(t, decodeBodyJSON(t, request.Body), wantJSON)
}

func contentRequireUnprocessable(t *testing.T, err error, message string) {
	t.Helper()
	unprocessable, ok := err.(*gist.UnprocessableEntityError)
	if !ok {
		t.Fatalf("got %T: %v, want *gist.UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != message {
		t.Fatalf("message=%q, want %q", unprocessable.Message, message)
	}
}
