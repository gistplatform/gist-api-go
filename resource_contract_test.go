package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCRMExplicitEmptyValues(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) { writeJSONBody(w, 200, `{}`) })
	c := mustNewClient(t, server.URL())
	ctx := context.Background()
	_, err := c.Contacts.Create(ctx, gist.ContactParams{
		ID: 5, Extra: gist.Extra{"company_id": nil, "phone": ""}, UnsubscribedFromEmails: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Deals.Update(ctx, 7, gist.DealParams{Amount: 0, Extra: gist.Extra{"description": "", "amount": 5}})
	if err != nil {
		t.Fatal(err)
	}
	requests := server.Requests()
	messagingJSONBody(t, requests[0], `{"id":5,"company_id":null,"phone":"","unsubscribed_from_emails":false}`)
	messagingJSONBody(t, requests[1], `{"amount":0,"description":""}`)
}

func TestInvalidCompanyNoteParentDoesNotDispatch(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) { w.WriteHeader(400) })
	c := mustNewClient(t, server.URL())
	_, err := c.CompanyNotes.Create(context.Background(), nil, gist.NoteParams{Content: "note"})
	requireArgError(t, err, "company_id is required")
	if server.Count() != 0 {
		t.Fatal("invalid parent dispatched")
	}
}

func TestHelpCenterMessageOnlyResponses(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			writeJSONBody(w, 200, `{"message":"Unsupported locale"}`)
			return
		}
		if r.URL.Path == "/articles/missing" {
			writeJSONBody(w, 404, `{"message":"Article does not exist"}`)
			return
		}
		writeJSONBody(w, 404, `{"message":"Category does not exist"}`)
	})
	c := mustNewClient(t, server.URL())
	ctx := context.Background()
	translations := map[string]any{"xx": map[string]any{"title": "Draft", "name": "Draft"}}
	article, err := c.Articles.Create(ctx, gist.ArticleParams{Translations: translations})
	if err != nil || article["message"] != "Unsupported locale" {
		t.Fatalf("article %v, %v", article, err)
	}
	collection, err := c.Collections.Create(ctx, gist.CollectionParams{Translations: translations})
	if err != nil || collection["message"] != "Unsupported locale" {
		t.Fatalf("collection %v, %v", collection, err)
	}
	for message, find := range map[string]func(context.Context, any) (map[string]any, error){
		"Article does not exist":  c.Articles.Find,
		"Category does not exist": c.Collections.Find,
	} {
		_, err := find(ctx, "missing")
		var missing *gist.NotFoundError
		if !errors.As(err, &missing) || missing.Message != message {
			t.Fatalf("want %s, got %v", message, err)
		}
	}
}
