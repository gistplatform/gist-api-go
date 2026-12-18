package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES074(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":7,"email":"a+b@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.FindBy(context.Background(), gist.ContactLookup{Email: "a+b@example.com"})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, contact, `{"id":7,"email":"a+b@example.com"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts?email=a%2Bb%40example.com")
	crmAssertNoBody(t, requests[0])

	t.Run("not found", func(t *testing.T) {
		notFoundServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Contact not found"}]}`)
		})
		notFoundClient := mustNewClient(t, notFoundServer.URL())
		_, err := notFoundClient.Contacts.FindBy(context.Background(), gist.ContactLookup{Email: "missing@example.com"})
		crmRequireNotFound(t, err, "Contact not found")
	})
}

func TestRES075(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":7,"user_id":"42"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.FindBy(context.Background(), gist.ContactLookup{UserID: 42})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, contact, `{"id":7,"user_id":"42"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts?user_id=42")
	crmAssertNoBody(t, requests[0])
}

func TestRES076(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.ContactLookup{
		{},
		{Email: "a@example.com", UserID: 42},
	} {
		_, err := client.Contacts.FindBy(context.Background(), lookup)
		requireArgError(t, err, "pass exactly one of email or user_id")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES077(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		lookup gist.ContactLookup
		msg    string
	}{
		{gist.ContactLookup{Email: ""}, "email must not be blank"},
		{gist.ContactLookup{Email: "", UserID: 7}, "email must not be blank"},
		{gist.ContactLookup{UserID: "  "}, "user_id must not be blank"},
	}
	for _, tc := range cases {
		_, err := client.Contacts.FindBy(context.Background(), tc.lookup)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES078(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"contact":{"id":9,"email":"x@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.Create(context.Background(), gist.ContactParams{Email: "x@example.com"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, contact, `{"id":9,"email":"x@example.com"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts")
	crmAssertJSONBody(t, requests[0], map[string]any{"email": "x@example.com"})

	t.Run("typed fields override extra and preserve values", func(t *testing.T) {
		extra := gist.Extra{
			"email":      "old@example.com",
			"name":       "Old",
			"unknown":    "keep",
			"company_id": nil,
			"owner_id":   9,
		}
		params := gist.ContactParams{
			ID:                     int(9007199254740993),
			UserID:                 42,
			Email:                  "x@example.com",
			Name:                   "New",
			FullName:               "X New",
			FirstName:              "X",
			LastName:               "New",
			Salutation:             "Mx",
			JobTitle:               "CTO",
			CompanyName:            "Acme",
			WebsiteURL:             "https://acme.example",
			Phone:                  "1",
			PhoneNumber:            "2",
			MobilePhoneNumber:      "3",
			StreetAddress:          "1 Main St",
			City:                   "Springfield",
			State:                  "IL",
			Country:                "US",
			PostalCode:             "62701",
			FaxNumber:              "4",
			Industry:               "Software",
			PreferredLanguage:      "en",
			DateOfBirth:            "2000-01-01",
			Gender:                 "nonbinary",
			CompanySize:            "50",
			OwnerID:                0,
			SignedUpAt:             0,
			LastSeenAt:             1700000000,
			UnsubscribedFromEmails: false,
			LastSeenIP:             "127.0.0.1",
			LastSeenUserAgent:      "agent",
			CustomProperties:       map[string]any{"tier": "gold"},
			Tags:                   []string{"vip"},
			CompanyID:              5,
			CompanyExternalID:      "ext-5",
			Extra:                  extra,
		}
		got, err := client.Contacts.Create(context.Background(), params)
		if err != nil {
			t.Fatalf("Create full: %v", err)
		}
		assertMapJSON(t, got, `{"id":9,"email":"x@example.com"}`)
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		wantBody := map[string]any{
			"id":                       jsonNumber("9007199254740993"),
			"user_id":                  jsonNumber("42"),
			"email":                    "x@example.com",
			"name":                     "New",
			"full_name":                "X New",
			"first_name":               "X",
			"last_name":                "New",
			"salutation":               "Mx",
			"job_title":                "CTO",
			"company_name":             "Acme",
			"website_url":              "https://acme.example",
			"phone":                    "1",
			"phone_number":             "2",
			"mobile_phone_number":      "3",
			"street_address":           "1 Main St",
			"city":                     "Springfield",
			"state":                    "IL",
			"country":                  "US",
			"postal_code":              "62701",
			"fax_number":               "4",
			"industry":                 "Software",
			"preferred_language":       "en",
			"date_of_birth":            "2000-01-01",
			"gender":                   "nonbinary",
			"company_size":             "50",
			"owner_id":                 jsonNumber("0"),
			"signed_up_at":             jsonNumber("0"),
			"last_seen_at":             jsonNumber("1700000000"),
			"unsubscribed_from_emails": false,
			"last_seen_ip":             "127.0.0.1",
			"last_seen_user_agent":     "agent",
			"custom_properties":        map[string]any{"tier": "gold"},
			"tags":                     []any{"vip"},
			"company_id":               jsonNumber("5"),
			"company_external_id":      "ext-5",
			"unknown":                  "keep",
		}
		crmAssertJSONBody(t, requests[1], wantBody)
		if len(extra) != 5 || extra["email"] != "old@example.com" || extra["company_id"] != nil {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("explicit extra null zero and false preserved", func(t *testing.T) {
		extra := gist.Extra{
			"company_id":        nil,
			"unknown_flag":      false,
			"unknown_zero":      0,
			"custom_properties": map[string]any{"nested": nil},
		}
		_, err := client.Contacts.Create(context.Background(), gist.ContactParams{Extra: extra})
		if err != nil {
			t.Fatalf("Create explicit extra: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 3 {
			t.Fatalf("requests=%d, want 3", len(requests))
		}
		decoded := decodeBodyJSON(t, requests[2].Body).(map[string]any)
		if value, exists := decoded["company_id"]; !exists || value != nil {
			t.Fatalf("company_id=%#v exists=%t, want explicit null", value, exists)
		}
		assertEqual(t, decoded["unknown_flag"], false)
		assertEqual(t, decoded["unknown_zero"], jsonNumber("0"))
		assertEqual(t, decoded["custom_properties"], map[string]any{"nested": nil})
	})
}

func TestRES079(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"contact":{"id":9,"email":"x@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"email": "x@example.com"}
	contact, err := client.Contacts.Create(context.Background(), gist.ContactParams{Extra: extra})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, contact, `{"id":9,"email":"x@example.com"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts")
	crmAssertJSONBody(t, requests[0], map[string]any{"email": "x@example.com"})
	if len(extra) != 1 || extra["email"] != "x@example.com" {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES080(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"contact":{"id":9,"name":"B"}}`)
	})
	client := mustNewClient(t, server.URL())
	extra := gist.Extra{"name": "A", "keep": true}
	contact, err := client.Contacts.Create(context.Background(), gist.ContactParams{Name: "B", Extra: extra})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, contact, `{"id":9,"name":"B"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "B", "keep": true})
	if extra["name"] != "A" || len(extra) != 2 {
		t.Fatalf("caller Extra mutated: %#v", extra)
	}
}

func TestRES081(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":5,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.Delete(context.Background(), 5)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, contact, `{"id":5,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/contacts/5")
	crmAssertNoBody(t, requests[0])

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Contacts.Delete(context.Background(), 5)
		crmRequireUnprocessable(t, err)
		if failureServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", failureServer.Count())
		}
	})
}

func TestRES082(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Contacts.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES083(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{"..", "."} {
		_, err := client.Contacts.Delete(context.Background(), id)
		requireArgError(t, err, "id is invalid")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES084(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":7,"email":"a+b@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.DeleteBy(context.Background(), gist.ContactLookup{Email: "a+b@example.com"})
	if err != nil {
		t.Fatalf("DeleteBy: %v", err)
	}
	assertMapJSON(t, contact, `{"id":7,"email":"a+b@example.com"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/contacts?email=a%2Bb%40example.com")
	crmAssertNoBody(t, requests[0])
}

func TestRES085(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contact":{"id":7,"user_id":"42"}}`)
	})
	client := mustNewClient(t, server.URL())
	contact, err := client.Contacts.DeleteBy(context.Background(), gist.ContactLookup{UserID: 42})
	if err != nil {
		t.Fatalf("DeleteBy: %v", err)
	}
	assertMapJSON(t, contact, `{"id":7,"user_id":"42"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/contacts?user_id=42")
	crmAssertNoBody(t, requests[0])
}

func TestRES086(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.ContactLookup{
		{},
		{Email: "a@example.com", UserID: 42},
	} {
		_, err := client.Contacts.DeleteBy(context.Background(), lookup)
		requireArgError(t, err, "pass exactly one of email or user_id")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES087(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		lookup gist.ContactLookup
		msg    string
	}{
		{gist.ContactLookup{Email: ""}, "email must not be blank"},
		{gist.ContactLookup{UserID: 7, Email: " "}, "email must not be blank"},
		{gist.ContactLookup{UserID: " "}, "user_id must not be blank"},
	}
	for _, tc := range cases {
		_, err := client.Contacts.DeleteBy(context.Background(), tc.lookup)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES088(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"batch_id":"batch-1","status":"queued"}`)
	})
	client := mustNewClient(t, server.URL())
	contacts := []map[string]any{
		{"email": "a@example.com"},
		{"email": "b@example.com"},
	}
	result, err := client.Contacts.BatchCreate(context.Background(), contacts)
	if err != nil {
		t.Fatalf("BatchCreate: %v", err)
	}
	assertMapJSON(t, result, `{"batch_id":"batch-1","status":"queued"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts/batch")
	crmAssertJSONBody(t, requests[0], map[string]any{
		"contacts": []any{
			map[string]any{"email": "a@example.com"},
			map[string]any{"email": "b@example.com"},
		},
	})
	assertEqual(t, contacts, []map[string]any{
		{"email": "a@example.com"},
		{"email": "b@example.com"},
	})
}

func TestRES089(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, contacts := range []any{"x", nil} {
		_, err := client.Contacts.BatchCreate(context.Background(), contacts)
		requireArgError(t, err, "contacts must be an array")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES090(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"batch_id":"batch-1","status":"COMPLETED","imported_contacts":2}`)
	})
	client := mustNewClient(t, server.URL())
	result, err := client.Contacts.BatchStatus(context.Background(), "batch-1")
	if err != nil {
		t.Fatalf("BatchStatus: %v", err)
	}
	assertMapJSON(t, result, `{"batch_id":"batch-1","status":"COMPLETED","imported_contacts":2}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts/batch/batch-1")
	crmAssertNoBody(t, requests[0])

	t.Run("errors body returned unchanged", func(t *testing.T) {
		errorsServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"batch_id":"batch-1","status":"COMPLETED","errors":["row 1 invalid"]}`)
		})
		errorsClient := mustNewClient(t, errorsServer.URL())
		result, err := errorsClient.Contacts.BatchStatus(context.Background(), "batch-1")
		if err != nil {
			t.Fatalf("BatchStatus with errors: %v", err)
		}
		assertMapJSON(t, result, `{"batch_id":"batch-1","status":"COMPLETED","errors":["row 1 invalid"]}`)
	})
}

func TestRES091(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, batchID := range []any{nil, "", " ", ".", ".."} {
		_, err := client.Contacts.BatchStatus(context.Background(), batchID)
		if batchID == nil || batchID == "" || batchID == " " {
			requireArgError(t, err, "batch_id is required")
		} else {
			requireArgError(t, err, "batch_id is invalid")
		}
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES092(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"companies":[{"id":21,"name":"Acme"}],"total_count":1}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Contacts.Companies(context.Background(), 5)
	if err != nil {
		t.Fatalf("Companies: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":21,"name":"Acme"}]`)
	if len(page.Pages) != 0 || page.HasNextPage() {
		t.Fatalf("Pages=%#v HasNextPage=%t, want empty false", page.Pages, page.HasNextPage())
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/contacts/5/companies")
	crmAssertNoBody(t, requests[0])
}

func TestRES093(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Contacts.Companies(context.Background(), id)
		requireArgError(t, err, "contact_id is required")
	}
	_, err := client.Contacts.Companies(context.Background(), ".")
	requireArgError(t, err, "contact_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES094(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company":{"id":21,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Contacts.AddCompany(context.Background(), 5, gist.ContactCompanyParams{ID: 21})
	if err != nil {
		t.Fatalf("AddCompany: %v", err)
	}
	assertMapJSON(t, company, `{"id":21,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts/5/companies")
	crmAssertJSONBody(t, requests[0], map[string]any{"id": jsonNumber("21")})
}

func TestRES095(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company":{"id":21,"external_id":"ext-1"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Contacts.AddCompany(context.Background(), 5, gist.ContactCompanyParams{ExternalID: "ext-1"})
	if err != nil {
		t.Fatalf("AddCompany: %v", err)
	}
	assertMapJSON(t, company, `{"id":21,"external_id":"ext-1"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/contacts/5/companies")
	crmAssertJSONBody(t, requests[0], map[string]any{"external_id": "ext-1"})
}

func TestRES096(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Contacts.AddCompany(context.Background(), id, gist.ContactCompanyParams{ID: 21})
		requireArgError(t, err, "contact_id is required")
	}
	_, err := client.Contacts.AddCompany(context.Background(), ".", gist.ContactCompanyParams{ID: 21})
	requireArgError(t, err, "contact_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES097(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Contacts.AddCompany(context.Background(), 5, gist.ContactCompanyParams{ID: 21})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES098(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":21,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Contacts.RemoveCompany(context.Background(), 5, 21)
	if err != nil {
		t.Fatalf("RemoveCompany: %v", err)
	}
	assertMapJSON(t, company, `{"id":21,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/contacts/5/companies/21")
	crmAssertNoBody(t, requests[0])

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Contacts.RemoveCompany(context.Background(), 5, 21)
		crmRequireUnprocessable(t, err)
	})
}

func TestRES099(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Contacts.RemoveCompany(context.Background(), id, 21)
		requireArgError(t, err, "contact_id is required")
	}
	_, err := client.Contacts.RemoveCompany(context.Background(), ".", 21)
	requireArgError(t, err, "contact_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES100(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Contacts.RemoveCompany(context.Background(), 5, id)
		requireArgError(t, err, "company_id is required")
	}
	_, err := client.Contacts.RemoveCompany(context.Background(), 5, ".")
	requireArgError(t, err, "company_id is invalid")
	_, err = client.Contacts.RemoveCompany(context.Background(), nil, ".")
	requireArgError(t, err, "contact_id is required")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestBatchContactParamsUseContactWireKeys(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"batch_id":"batch-1"}`)
	})
	client := mustNewClient(t, server.URL())
	contacts := []gist.ContactParams{{
		Email: "a@example.com", UnsubscribedFromEmails: false,
		Extra: gist.Extra{"email": "old@example.com", "company_id": nil},
	}}
	_, err := client.Contacts.BatchCreate(context.Background(), contacts)
	if err != nil {
		t.Fatal(err)
	}
	crmAssertJSONBody(t, server.Requests()[0], map[string]any{"contacts": []any{
		map[string]any{"email": "a@example.com", "unsubscribed_from_emails": false, "company_id": nil},
	}})
}

func TestBatchRejectsBinaryInput(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Contacts.BatchCreate(context.Background(), []byte("not an array"))
	requireArgError(t, err, "contacts must be an array")
	if server.Count() != 0 {
		t.Fatal("unexpected request")
	}
}

func TestInvalidContactSelectorsNeverDispatch(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.ContactLookup{
		{Email: []string{"a@example.com", "b@example.com"}},
		{Email: true}, {UserID: []int{}}, {UserID: false}, {UserID: 1.2},
	} {
		_, err := client.Contacts.DeleteBy(context.Background(), lookup)
		requireArgError(t, err, "must be")
	}
	if server.Count() != 0 {
		t.Fatal("invalid selector sent a deletion request")
	}
}
