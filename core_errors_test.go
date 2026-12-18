package gist_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCORE041(t *testing.T) {
	var _ error = &gist.Error{Message: "base"}
	root := errors.New("root cause")
	conn := &gist.ConnectionError{Message: "failed: root cause", Cause: root}
	var base *gist.Error
	if !errors.As(conn, &base) || base == nil {
		t.Fatal("ConnectionError must satisfy errors.As to *Error")
	}
	if !errors.Is(conn, root) {
		t.Fatal("ConnectionError must unwrap its cause")
	}
	arg := &gist.ArgumentError{Message: "bad argument"}
	if errors.As(arg, &base) {
		t.Fatal("ArgumentError must not be an SDK Error")
	}
}

func TestCORE042(t *testing.T) {
	cases := []struct {
		status int
		want   any
		name   string
	}{
		{400, &gist.BadRequestError{}, "BadRequestError"},
		{401, &gist.AuthenticationError{}, "AuthenticationError"},
		{403, &gist.PermissionError{}, "PermissionError"},
		{404, &gist.NotFoundError{}, "NotFoundError"},
		{422, &gist.UnprocessableEntityError{}, "UnprocessableEntityError"},
		{429, &gist.RateLimitError{}, "RateLimitError"},
		{500, &gist.ServerError{}, "ServerError"},
		{502, &gist.ServerError{}, "ServerError"},
		{503, &gist.ServerError{}, "ServerError"},
	}
	for _, tc := range cases {
		err := gist.NewAPIErrorFromResponse(tc.status, nil, []byte(""))
		if err == nil {
			t.Fatalf("status %d: got nil error", tc.status)
		}
		if reflect.TypeOf(err) != reflect.TypeOf(tc.want) {
			t.Fatalf("status %d: got %T, want %T", tc.status, err, tc.want)
		}
		var apiErr *gist.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("status %d: not an APIError: %T", tc.status, err)
		}
		if apiErr.Status != tc.status {
			t.Fatalf("status %d: APIError.Status=%d", tc.status, apiErr.Status)
		}
	}
}

func TestCORE043(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(409, nil, []byte(""))
	if reflect.TypeOf(err) != reflect.TypeOf(&gist.APIError{}) {
		t.Fatalf("got %T, want exact *gist.APIError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Status != 409 {
		t.Fatalf("status=%d, want 409", apiErr.Status)
	}
}

func TestCORE044(t *testing.T) {
	body := `{"errors":[{"code":"validation_error","message":"Email is invalid","field":"email","value":"bad"}]}`
	headers := map[string][]string{"X-Request-Id": {"req-123"}}
	err := gist.NewAPIErrorFromResponse(400, headers, []byte(body))
	var bad *gist.BadRequestError
	if !errors.As(err, &bad) {
		t.Fatalf("got %T, want BadRequestError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Status != 400 {
		t.Fatalf("status=%d", apiErr.Status)
	}
	assertEqual(t, apiErr.Headers, map[string][]string{"x-request-id": {"req-123"}})
	if apiErr.Body != body {
		t.Fatalf("body=%q, want %q", apiErr.Body, body)
	}
	if apiErr.Code != "validation_error" {
		t.Fatalf("code=%#v, want validation_error", apiErr.Code)
	}
	if apiErr.Message != "Email is invalid" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	wantErrors := []map[string]any{{
		"code": "validation_error", "message": "Email is invalid", "field": "email", "value": "bad",
	}}
	assertEqual(t, apiErr.Errors, wantErrors)
}

func TestCORE045(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(429, nil, []byte(`{"message":"Too many requests. Retry later."}`))
	var rate *gist.RateLimitError
	if !errors.As(err, &rate) {
		t.Fatalf("got %T, want RateLimitError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "Too many requests. Retry later." {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
	if apiErr.Code != nil {
		t.Fatalf("code=%#v, want nil", apiErr.Code)
	}
}

func TestCORE046(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(500, nil, []byte(`{"error":"Something went wrong"}`))
	var srv *gist.ServerError
	if !errors.As(err, &srv) {
		t.Fatalf("got %T, want ServerError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "Something went wrong" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
}

func TestCORE047(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(503, nil, []byte(`{"status":"error","errors":"Service temporarily unavailable"}`))
	var srv *gist.ServerError
	if !errors.As(err, &srv) {
		t.Fatalf("got %T, want ServerError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "Service temporarily unavailable" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
}

func TestCORE048(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(401, nil, []byte(""))
	var auth *gist.AuthenticationError
	if !errors.As(err, &auth) {
		t.Fatalf("got %T, want AuthenticationError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "HTTP 401" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
	if apiErr.Code != nil {
		t.Fatalf("code=%#v, want nil", apiErr.Code)
	}
	if apiErr.Body != "" {
		t.Fatalf("body=%q, want empty", apiErr.Body)
	}
}

func TestCORE049(t *testing.T) {
	html := `<html><body>Bad gateway</body></html>`
	err := gist.NewAPIErrorFromResponse(502, nil, []byte(html))
	var srv *gist.ServerError
	if !errors.As(err, &srv) {
		t.Fatalf("got %T, want ServerError", err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Message != "HTTP 502" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
	if apiErr.Body != html {
		t.Fatalf("body=%q, want %q", apiErr.Body, html)
	}
}

func TestCORE050(t *testing.T) {
	body := `{"errors":[{"code":"bad","message":""}]}`
	err := gist.NewAPIErrorFromResponse(422, nil, []byte(body))
	apiErr := asAPIError(t, err)
	if apiErr.Message != "HTTP 422" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if apiErr.Code != "bad" {
		t.Fatalf("code=%#v", apiErr.Code)
	}
	want := []map[string]any{{"code": "bad", "message": ""}}
	assertEqual(t, apiErr.Errors, want)
}

func TestCORE051(t *testing.T) {
	body := []byte("{\"message\":\"\xff\xfe\"}")
	err := gist.NewAPIErrorFromResponse(400, nil, body)
	var bad *gist.BadRequestError
	if !errors.As(err, &bad) {
		t.Fatalf("got %T, want BadRequestError", err)
	}
	apiErr := asAPIError(t, err)
	if !utf8.ValidString(apiErr.Message) {
		t.Fatalf("message is not valid UTF-8: %q", apiErr.Message)
	}
	if !utf8.ValidString(apiErr.Body) {
		t.Fatalf("body is not valid UTF-8: %q", apiErr.Body)
	}
}

func TestCORE052(t *testing.T) {
	body := []byte("{\"errors\":[{\"code\":\"x\",\"message\":\"bad \xff\"}]}")
	err := gist.NewAPIErrorFromResponse(422, nil, body)
	apiErr := asAPIError(t, err)
	if !utf8.ValidString(apiErr.Message) {
		t.Fatalf("message is not valid UTF-8: %q", apiErr.Message)
	}
	if len(apiErr.Errors) != 1 {
		t.Fatalf("errors=%#v", apiErr.Errors)
	}
	msg, _ := apiErr.Errors[0]["message"].(string)
	if !utf8.ValidString(msg) {
		t.Fatalf("first error message is not valid UTF-8: %q", msg)
	}
}

func TestCORE053(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(503, nil, []byte("{\"errors\":\"\xff \"}"))
	var srv *gist.ServerError
	if !errors.As(err, &srv) {
		t.Fatalf("got %T, want ServerError", err)
	}
	apiErr := asAPIError(t, err)
	if !utf8.ValidString(apiErr.Message) {
		t.Fatalf("message is not valid UTF-8: %q", apiErr.Message)
	}
}

func TestCORE054(t *testing.T) {
	body := `{"errors":[null,5,{"code":"x","message":"Bad input"}]}`
	err := gist.NewAPIErrorFromResponse(400, nil, []byte(body))
	apiErr := asAPIError(t, err)
	want := []map[string]any{{"code": "x", "message": "Bad input"}}
	assertEqual(t, apiErr.Errors, want)
	if apiErr.Code != "x" {
		t.Fatalf("code=%#v", apiErr.Code)
	}
	if apiErr.Message != "Bad input" {
		t.Fatalf("message=%q", apiErr.Message)
	}
}

func TestCORE055(t *testing.T) {
	err := gist.NewAPIError("failed", 0, nil, "", []any{nil, 5, map[string]any{"code": "x"}})
	if err.Message != "failed" {
		t.Fatalf("message=%q", err.Message)
	}
	want := []map[string]any{{"code": "x"}}
	assertEqual(t, err.Errors, want)
}

func TestCORE056(t *testing.T) {
	body := []byte(`{"errors":["Failed to create article for en locale."]}`)
	headers := map[string][]string{"X-Id": {"1"}}
	err := gist.NewAPIErrorFromErrorBody(200, headers, body)
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Status != 200 {
		t.Fatalf("status=%d, want 200", err.Status)
	}
	if err.Message != "Failed to create article for en locale." {
		t.Fatalf("message=%q", err.Message)
	}
	assertEqual(t, err.Headers, map[string][]string{"x-id": {"1"}})
}

func TestCORE057(t *testing.T) {
	err := gist.NewAPIErrorFromErrorBody(200, nil, []byte(`{"errors":[422,""]}`))
	if err.Message != "The API returned errors with HTTP 200" {
		t.Fatalf("message=%q", err.Message)
	}
}

func TestCORE058(t *testing.T) {
	err := gist.NewAPIErrorFromResponse(422, nil, []byte(`{"errors":["","Invalid email"]}`))
	apiErr := asAPIError(t, err)
	if apiErr.Message != "Invalid email" {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
}

func TestCORE059(t *testing.T) {
	headers := map[string][]string{
		"x-ratelimit-limit": {"100"},
		"x-ratelimit-reset": {"1800000000"},
	}
	err := gist.NewAPIErrorFromResponse(429, headers, []byte(""))
	var rate *gist.RateLimitError
	if !errors.As(err, &rate) {
		t.Fatalf("got %T, want RateLimitError", err)
	}
	if rate.Limit == nil || *rate.Limit != 100 {
		t.Fatalf("limit=%v, want 100", rate.Limit)
	}
	if rate.ResetAt == nil || !rate.ResetAt.Equal(time.Unix(1800000000, 0)) {
		t.Fatalf("resetAt=%v, want epoch 1800000000", rate.ResetAt)
	}
}

func TestCORE060(t *testing.T) {
	headers := map[string][]string{
		"x-ratelimit-limit": {"nope"},
		"x-ratelimit-reset": {"soon"},
	}
	err := gist.NewAPIErrorFromResponse(429, headers, []byte(""))
	var rate *gist.RateLimitError
	if !errors.As(err, &rate) {
		t.Fatalf("got %T, want RateLimitError", err)
	}
	if rate.Limit != nil {
		t.Fatalf("limit=%v, want nil", *rate.Limit)
	}
	if rate.ResetAt != nil {
		t.Fatalf("resetAt=%v, want nil", *rate.ResetAt)
	}
}

func TestErrorsPackageBaseMessage(t *testing.T) {
	// Guards that the concrete base error keeps a stable string form.
	if got := (&gist.Error{Message: "boom"}).Error(); !strings.Contains(got, "boom") {
		t.Fatalf("Error()=%q", got)
	}
}
