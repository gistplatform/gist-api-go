package gist_test

import (
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func crmAssertRequest(t *testing.T, req recordedRequest, method, requestURI string) {
	t.Helper()
	if req.Method != method || req.RequestURI != requestURI {
		t.Fatalf("request = %s %s, want %s %s", req.Method, req.RequestURI, method, requestURI)
	}
}

func crmAssertJSONBody(t *testing.T, req recordedRequest, want any) {
	t.Helper()
	if contentType := req.Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type=%q, want application/json", contentType)
	}
	assertEqual(t, decodeBodyJSON(t, req.Body), want)
}

func crmAssertNoBody(t *testing.T, req recordedRequest) {
	t.Helper()
	if len(req.Body) != 0 {
		t.Fatalf("body=%q, want empty", req.Body)
	}
	if contentType := req.Header.Get("Content-Type"); contentType != "" {
		t.Fatalf("Content-Type=%q, want empty", contentType)
	}
}

func crmRequireNotFound(t *testing.T, err error, message string) {
	t.Helper()
	var notFound *gist.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %T: %v, want NotFoundError", err, err)
	}
	if notFound.Message != message {
		t.Fatalf("message=%q, want %q", notFound.Message, message)
	}
}

func crmRequireUnprocessable(t *testing.T, err error) {
	t.Helper()
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Status != http.StatusOK {
		t.Fatalf("status=%d, want 200", unprocessable.Status)
	}
}
