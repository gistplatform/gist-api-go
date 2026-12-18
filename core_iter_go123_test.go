//go:build go1.23

package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestGo123PagerAll(t *testing.T) {
	server := newCaptureServer(t, func(index int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1},{"id":2}],"pages":{"next":"/contacts?page=2"}}`)
		case "page=2":
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":3}],"pages":{}}`)
		default:
			writeJSONBody(w, http.StatusOK, `{"contacts":[],"pages":{}}`)
		}
	})
	client := mustListClient(t, server.URL())
	page, err := client.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var ids []any
	for record, err := range page.All(context.Background()) {
		if err != nil {
			t.Fatalf("page.All error: %v", err)
		}
		ids = append(ids, record["id"])
	}
	assertEqual(t, ids, []any{jsonNumber("1"), jsonNumber("2"), jsonNumber("3")})

	server2 := newCaptureServer(t, func(index int, w http.ResponseWriter, _ *http.Request) {
		if index == 0 {
			writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":1}],"pages":{"next":"/contacts?page=2"}}`)
			return
		}
		writeJSONBody(w, http.StatusOK, sharedHTTP200Failure)
	})
	client2 := mustListClient(t, server2.URL())
	page2, err := client2.Contacts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var records []any
	var gotErr error
	errorCount := 0
	for record, err := range page2.Pager().All(context.Background()) {
		if err != nil {
			gotErr = err
			errorCount++
			continue
		}
		records = append(records, record["id"])
	}
	assertEqual(t, records, []any{jsonNumber("1")})
	if errorCount != 1 {
		t.Fatalf("error yields=%d, want 1", errorCount)
	}
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(gotErr, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", gotErr, gotErr)
	}
}
