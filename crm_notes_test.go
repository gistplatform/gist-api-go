package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES233(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"notes":[{"id":1,"body":"Called"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.ContactNotes.List(context.Background(), 5, gist.NoteListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"body":"Called"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts/5/notes?page=2&per_page=10")
	crmAssertNoBody(t, requests[0])

	t.Run("order and extra precedence", func(t *testing.T) {
		extra := gist.Extra{"page": 1, "zero": 0, "drop": nil}
		if _, err := client.ContactNotes.List(context.Background(), 5, gist.NoteListParams{
			Page:  2,
			Order: "asc",
			Extra: extra,
		}); err != nil {
			t.Fatalf("List extra: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertRequest(t, requests[1], http.MethodGet, "/contacts/5/notes?order=asc&page=2&zero=0")
		if extra["page"] != 1 || len(extra) != 3 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES234(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.ContactNotes.List(context.Background(), nil)
	requireArgError(t, err, "contact_id is required")
	_, err = client.ContactNotes.List(context.Background(), ".")
	requireArgError(t, err, "contact_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES235(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"body":"Called"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.ContactNotes.Find(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"body":"Called"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts/5/notes/9")
	crmAssertNoBody(t, requests[0])
}

func TestRES236(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "contact_id is required"},
		{".", 9, "contact_id is invalid"},
		{5, nil, "id is required"},
		{5, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.ContactNotes.Find(context.Background(), tc.parentID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES237(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"note":{"id":9,"body":"Called"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.ContactNotes.Create(context.Background(), 5, gist.NoteParams{
		Extra: gist.Extra{"body": "Called"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"body":"Called"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts/5/notes")
	crmAssertJSONBody(t, requests[0], map[string]any{"body": "Called"})

	t.Run("typed fields override extra and preserve zero", func(t *testing.T) {
		extra := gist.Extra{"content": "old", "body": "keep", "unknown": true}
		if _, err := client.ContactNotes.Create(context.Background(), 5, gist.NoteParams{
			Content:  "Called",
			AuthorID: 0,
			Extra:    extra,
		}); err != nil {
			t.Fatalf("Create typed: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"content":   "Called",
			"author_id": jsonNumber("0"),
			"body":      "keep",
			"unknown":   true,
		})
		if extra["content"] != "old" || extra["body"] != "keep" || len(extra) != 3 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES238(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.ContactNotes.Create(context.Background(), nil, gist.NoteParams{Content: "Called"})
	requireArgError(t, err, "contact_id is required")
	_, err = client.ContactNotes.Create(context.Background(), ".", gist.NoteParams{Content: "Called"})
	requireArgError(t, err, "contact_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES239(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"body":"Updated"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.ContactNotes.Update(context.Background(), 5, 9, gist.NoteParams{
		Extra: gist.Extra{"body": "Updated"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"body":"Updated"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/contacts/5/notes/9")
	crmAssertJSONBody(t, requests[0], map[string]any{"body": "Updated"})

	t.Run("typed update fields", func(t *testing.T) {
		if _, err := client.ContactNotes.Update(context.Background(), 5, 9, gist.NoteParams{
			Content:     "Updated",
			UpdatedByID: 0,
		}); err != nil {
			t.Fatalf("Update typed: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"content":       "Updated",
			"updated_by_id": jsonNumber("0"),
		})
	})
}

func TestRES240(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "contact_id is required"},
		{".", 9, "contact_id is invalid"},
		{5, nil, "id is required"},
		{5, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.ContactNotes.Update(context.Background(), tc.parentID, tc.id, gist.NoteParams{Content: "Updated"})
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES241(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.ContactNotes.Delete(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/contacts/5/notes/9")
	crmAssertNoBody(t, requests[0])

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.ContactNotes.Delete(context.Background(), 5, 9)
		crmRequireUnprocessable(t, err)
	})
}

func TestRES242(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "contact_id is required"},
		{".", 9, "contact_id is invalid"},
		{5, nil, "id is required"},
		{5, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.ContactNotes.Delete(context.Background(), tc.parentID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES243(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"notes":[{"id":2,"body":"Renewal"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.CompanyNotes.List(context.Background(), 7, gist.NoteListParams{Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":2,"body":"Renewal"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies/7/notes?page=2")
	crmAssertNoBody(t, requests[0])
}

func TestRES244(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"note":{"id":2,"body":"Renewal"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.CompanyNotes.Create(context.Background(), 7, gist.NoteParams{
		Extra: gist.Extra{"body": "Renewal"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, note, `{"id":2,"body":"Renewal"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/companies/7/notes")
	crmAssertJSONBody(t, requests[0], map[string]any{"body": "Renewal"})
}

func TestRES245(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.CompanyNotes.List(context.Background(), nil)
	requireArgError(t, err, "company_id is required")
	_, err = client.CompanyNotes.List(context.Background(), ".")
	requireArgError(t, err, "company_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES246(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.ContactNotes.Create(context.Background(), 5, gist.NoteParams{Content: "Called"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestCompanyNotesFind(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"body":"Renewal"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.CompanyNotes.Find(context.Background(), 7, 9)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"body":"Renewal"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies/7/notes/9")
	crmAssertNoBody(t, requests[0])

	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "company_id is required"},
		{".", 9, "company_id is invalid"},
		{7, nil, "id is required"},
		{7, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.CompanyNotes.Find(context.Background(), tc.parentID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d after validation failures, want 1", server.Count())
	}

	t.Run("not found", func(t *testing.T) {
		notFoundServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Note not found"}]}`)
		})
		notFoundClient := mustNewClient(t, notFoundServer.URL())
		_, err := notFoundClient.CompanyNotes.Find(context.Background(), 7, 99)
		crmRequireNotFound(t, err, "Note not found")
	})
}

func TestCompanyNotesUpdate(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"body":"Updated"}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.CompanyNotes.Update(context.Background(), 7, 9, gist.NoteParams{
		Content:     "Updated",
		UpdatedByID: 0,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"body":"Updated"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/companies/7/notes/9")
	crmAssertJSONBody(t, requests[0], map[string]any{
		"content":       "Updated",
		"updated_by_id": jsonNumber("0"),
	})

	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "company_id is required"},
		{".", 9, "company_id is invalid"},
		{7, nil, "id is required"},
		{7, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.CompanyNotes.Update(context.Background(), tc.parentID, tc.id, gist.NoteParams{Content: "Updated"})
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d after validation failures, want 1", server.Count())
	}

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.CompanyNotes.Update(context.Background(), 7, 9, gist.NoteParams{Content: "Updated"})
		crmRequireUnprocessable(t, err)
	})
}

func TestCompanyNotesDelete(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"note":{"id":9,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	note, err := client.CompanyNotes.Delete(context.Background(), 7, 9)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, note, `{"id":9,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/companies/7/notes/9")
	crmAssertNoBody(t, requests[0])

	cases := []struct {
		parentID, id any
		msg          string
	}{
		{nil, 9, "company_id is required"},
		{".", 9, "company_id is invalid"},
		{7, nil, "id is required"},
		{7, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.CompanyNotes.Delete(context.Background(), tc.parentID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d after validation failures, want 1", server.Count())
	}

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.CompanyNotes.Delete(context.Background(), 7, 9)
		crmRequireUnprocessable(t, err)
	})
}
