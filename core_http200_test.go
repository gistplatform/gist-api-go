package gist_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const sharedHTTP200Failure = `{"errors":["Something went wrong. Please try again later."]}`

func TestCORE023(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Create(context.Background(), gist.ContactParams{Email: "a@example.com"})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	apiErr := asAPIError(t, err)
	if apiErr.Status != 200 {
		t.Fatalf("status=%d", apiErr.Status)
	}
	if apiErr.Message != "Something went wrong. Please try again later." {
		t.Fatalf("message=%q", apiErr.Message)
	}
	if len(apiErr.Errors) != 0 {
		t.Fatalf("errors=%#v, want empty", apiErr.Errors)
	}
	if apiErr.Body != sharedHTTP200Failure {
		t.Fatalf("body=%q", apiErr.Body)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 || server.Requests()[0].Method != http.MethodPost || server.Requests()[0].Path != "/contacts" {
		t.Fatalf("requests=%#v", server.Requests())
	}
}

func TestCORE024(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.BatchCreate(context.Background(), []gist.ContactParams{{Email: "a@example.com"}})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "Something went wrong. Please try again later." {
		t.Fatalf("message=%q", unprocessable.Message)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE025(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":[422]}`)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Conversations.Search(context.Background(), nil)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "The API returned errors with HTTP 200" {
		t.Fatalf("message=%q", unprocessable.Message)
	}
}

func TestCORE026(t *testing.T) {
	body := `{"errors":[{"code":"invalid","message":"Name is invalid"}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Conversations.Search(context.Background(), nil)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "Name is invalid" {
		t.Fatalf("message=%q", unprocessable.Message)
	}
	if unprocessable.Code != "invalid" {
		t.Fatalf("code=%#v", unprocessable.Code)
	}
	want := []map[string]any{{"code": "invalid", "message": "Name is invalid"}}
	assertEqual(t, unprocessable.Errors, want)
}

func TestCORE027(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":5},"errors":["ignored"]}`)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := client.Contacts.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertEqual(t, got, map[string]any{"id": jsonNumber("5")})
}

func TestCORE028(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":[]}`)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := client.Contacts.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertEqual(t, got, map[string]any{"errors": []any{}})
}

func TestCORE029(t *testing.T) {
	body := `{"status":"completed","errors":[{"email":"bad","message":"Invalid email"}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	result, err := client.Contacts.BatchStatus(context.Background(), "b1")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	decoded, err := decodeJSONText(body)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	assertEqual(t, result, decoded)
}

func TestCORE030(t *testing.T) {
	body := `{"errors":["x"]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, body)
	})
	transport, err := gist.NewTransport("tok", gist.WithBaseURL(server.URL()))
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	result, err := transport.Request(context.Background(), http.MethodPost, "/campaigns")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	decoded, err := decodeJSONText(body)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	assertEqual(t, result, decoded)
}

func TestCORE031(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.List(context.Background())
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
}

func TestCORE033(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Find(context.Background(), 5)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCORE034(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	transport, err := gist.NewTransport("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewTransport: %v", err)
	}
	_, patchErr := transport.Request(context.Background(), http.MethodPatch, "/conversations/7", gist.RequestOptions{
		Body:   map[string]any{"state": "closed"},
		Expect: "conversation",
	})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(patchErr, &unprocessable) {
		t.Fatalf("PATCH got %T: %v, want UnprocessableEntityError", patchErr, patchErr)
	}
	_, deleteErr := transport.Request(context.Background(), http.MethodDelete, "/tags/3", gist.RequestOptions{Expect: "tag"})
	if !errors.As(deleteErr, &unprocessable) {
		t.Fatalf("DELETE got %T: %v, want UnprocessableEntityError", deleteErr, deleteErr)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 2 {
		t.Fatalf("requests=%d, want 2", server.Count())
	}
}

func TestCORE035(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":"Invalid email"}`)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Find(context.Background(), 5)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "Invalid email" {
		t.Fatalf("message=%q", unprocessable.Message)
	}
}

func TestCORE036(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":{"email":["is invalid"]}}`)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Find(context.Background(), 5)
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if unprocessable.Message != "The API returned errors with HTTP 200" {
		t.Fatalf("message=%q", unprocessable.Message)
	}
}

func TestCORE037(t *testing.T) {
	values := []any{jsonNumber("0"), true, " "}
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		body, _ := json.Marshal(map[string]any{"errors": values[index]})
		writeJSONBody(w, http.StatusOK, string(body))
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	for _, value := range values {
		got, err := client.Contacts.Find(context.Background(), 5)
		if err != nil {
			t.Fatalf("Find: %v", err)
		}
		want := map[string]any{"errors": value}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestCORE038(t *testing.T) {
	// Approved Go difference: object calls reject unexpected arrays and non-null
	// scalars with a typed APIError instead of returning the raw value.
	for _, body := range []string{`[1]`, `1`, `"scalar"`, `true`} {
		t.Run(body, func(t *testing.T) {
			server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Trace", "abc")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(body))
			})
			client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			got, err := client.Contacts.Find(context.Background(), 5)
			if err == nil {
				t.Fatalf("got result %#v, want APIError", got)
			}
			if got != nil {
				t.Fatalf("got result %#v, want nil", got)
			}
			if reflect.TypeOf(err) != reflect.TypeOf(&gist.APIError{}) {
				t.Fatalf("got %T, want exact *gist.APIError", err)
			}
			apiErr := asAPIError(t, err)
			if apiErr.Status != 200 {
				t.Fatalf("status=%d", apiErr.Status)
			}
			if apiErr.Body != body {
				t.Fatalf("body=%q, want %q", apiErr.Body, body)
			}
			assertEqual(t, apiErr.Headers["x-trace"], []string{"abc"})
		})
	}
}

func TestCORE039(t *testing.T) {
	pause := &pauseRecorder{}
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithMaxRetries(2), gist.WithPause(pause.record))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Create(context.Background(), gist.ContactParams{Email: "a@example.com"})
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	if len(pause.durations()) != 0 {
		t.Fatalf("pauses=%v, want none", pause.durations())
	}
	if server.Count() != 1 || server.Requests()[0].Method != http.MethodPost {
		t.Fatalf("requests=%#v, want one POST", server.Requests())
	}
}

func TestCORE040(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL()), gist.WithPause(func(time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Contacts.Find(context.Background(), 5)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *gist.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %T, want errors.As APIError", err)
	}
	var base *gist.Error
	if !errors.As(err, &base) {
		t.Fatalf("got %T, want errors.As Error", err)
	}
	if strings.TrimSpace(apiErr.Message) == "" {
		t.Fatal("empty error message")
	}
}

func decodeJSONText(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	err := decoder.Decode(&value)
	return value, err
}
