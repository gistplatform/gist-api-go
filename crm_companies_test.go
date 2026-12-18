package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES045(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		params gist.CompanyListParams
		msg    string
	}{
		{gist.CompanyListParams{Extra: gist.Extra{"external_id": "ext-1"}}, "external_id looks up one record; use companies.find_by"},
		{gist.CompanyListParams{Page: 2, Extra: gist.Extra{"domain": "acme.com"}}, "domain looks up one record; use companies.find_by"},
		{gist.CompanyListParams{Extra: gist.Extra{"external_id": "ext-1", "domain": "acme.com"}}, "external_id and domain looks up one record; use companies.find_by"},
	}
	for _, tc := range cases {
		_, err := client.Companies.List(context.Background(), tc.params)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES046(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"companies":[{"id":1,"name":"Acme"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Companies.List(context.Background(), gist.CompanyListParams{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Acme"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies?page=2&per_page=10")
	crmAssertNoBody(t, requests[0])

	t.Run("extra precedence and zero values", func(t *testing.T) {
		extra := gist.Extra{"page": 1, "order": "asc", "flag": false, "zero": 0, "drop": nil}
		_, err := client.Companies.List(context.Background(), gist.CompanyListParams{Page: 3, Extra: extra})
		if err != nil {
			t.Fatalf("List extra: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertRequest(t, requests[1], http.MethodGet, "/companies?flag=false&order=asc&page=3&zero=0")
		if extra["page"] != 1 || len(extra) != 5 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES047(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":5,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.Find(context.Background(), 5)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, company, `{"id":5,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies/5")
	crmAssertNoBody(t, requests[0])
}

func TestRES048(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Companies.Find(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES049(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{".", ".."} {
		_, err := client.Companies.Find(context.Background(), id)
		requireArgError(t, err, "id is invalid")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES050(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Couldn't find Company"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Companies.FindBy(context.Background(), gist.CompanyLookup{ExternalID: "missing"})
	crmRequireNotFound(t, err, "Couldn't find Company")
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies?external_id=missing")
}

func TestRES051(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":7,"external_id":"ext-1"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.FindBy(context.Background(), gist.CompanyLookup{ExternalID: "ext-1"})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, company, `{"id":7,"external_id":"ext-1"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies?external_id=ext-1")
	crmAssertNoBody(t, requests[0])
}

func TestRES052(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":7,"domain":"acme+test.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.FindBy(context.Background(), gist.CompanyLookup{Domain: "acme+test.com"})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, company, `{"id":7,"domain":"acme+test.com"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies?domain=acme%2Btest.com")
}

func TestRES053(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.CompanyLookup{
		{},
		{ExternalID: "ext-1", Domain: "acme.com"},
	} {
		_, err := client.Companies.FindBy(context.Background(), lookup)
		requireArgError(t, err, "pass exactly one of external_id or domain")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES054(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		lookup gist.CompanyLookup
		msg    string
	}{
		{gist.CompanyLookup{ExternalID: ""}, "external_id must not be blank"},
		{gist.CompanyLookup{ExternalID: " ", Domain: "acme.com"}, "external_id must not be blank"},
		{gist.CompanyLookup{Domain: "  "}, "domain must not be blank"},
		{gist.CompanyLookup{ExternalID: "ext-1", Domain: ""}, "domain must not be blank"},
	}
	for _, tc := range cases {
		_, err := client.Companies.FindBy(context.Background(), tc.lookup)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES055(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company":{"id":9,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.Create(context.Background(), gist.CompanyParams{Name: "Acme"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, company, `{"id":9,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/companies")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Acme"})

	t.Run("typed fields override extra and preserve values", func(t *testing.T) {
		extra := gist.Extra{"name": "Old", "owner_id": 9, "unknown": "keep"}
		params := gist.CompanyParams{
			ExternalID:          "ext-9",
			Domain:              "acme.example",
			Name:                "Acme",
			OwnerID:             0,
			WebsiteURL:          "https://acme.example",
			Industry:            "Software",
			PhoneNumber:         "555",
			Address:             "1 Main St",
			Address2:            "Suite 2",
			City:                "Springfield",
			State:               "IL",
			Zip:                 "62701",
			Country:             "US",
			Timezone:            "UTC",
			IsPublic:            false,
			ProfileImageURL:     "https://acme.example/logo.png",
			FacebookCompanyPage: "https://facebook.example/acme",
			LinkedinCompanyPage: "https://linkedin.example/acme",
			LinkedinBio:         "bio",
			TwitterHandle:       "@acme",
			AboutUs:             "About Acme",
			NumberOfEmployees:   0,
			FoundedYear:         2000,
			AnnualRevenue:       0,
			CustomProperties:    map[string]any{"tier": "gold"},
			Extra:               extra,
		}
		if _, err := client.Companies.Create(context.Background(), params); err != nil {
			t.Fatalf("Create full: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"external_id":           "ext-9",
			"domain":                "acme.example",
			"name":                  "Acme",
			"owner_id":              jsonNumber("0"),
			"website_url":           "https://acme.example",
			"industry":              "Software",
			"phone_number":          "555",
			"address":               "1 Main St",
			"address2":              "Suite 2",
			"city":                  "Springfield",
			"state":                 "IL",
			"zip":                   "62701",
			"country":               "US",
			"timezone":              "UTC",
			"is_public":             false,
			"profile_image_url":     "https://acme.example/logo.png",
			"facebook_company_page": "https://facebook.example/acme",
			"linkedin_company_page": "https://linkedin.example/acme",
			"linkedin_bio":          "bio",
			"twitter_handle":        "@acme",
			"about_us":              "About Acme",
			"number_of_employees":   jsonNumber("0"),
			"founded_year":          jsonNumber("2000"),
			"annual_revenue":        jsonNumber("0"),
			"custom_properties":     map[string]any{"tier": "gold"},
			"unknown":               "keep",
		})
		if extra["name"] != "Old" || extra["owner_id"] != 9 || len(extra) != 3 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("explicit extra null preserved", func(t *testing.T) {
		_, err := client.Companies.Create(context.Background(), gist.CompanyParams{
			Name:  "Acme",
			Extra: gist.Extra{"owner_id": nil},
		})
		if err != nil {
			t.Fatalf("Create null owner: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 3 {
			t.Fatalf("requests=%d, want 3", len(requests))
		}
		decoded := decodeBodyJSON(t, requests[2].Body).(map[string]any)
		if value, exists := decoded["owner_id"]; !exists || value != nil {
			t.Fatalf("owner_id=%#v exists=%t, want explicit null", value, exists)
		}
	})
}

func TestRES056(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company":{"id":9,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.Create(context.Background(), gist.CompanyParams{Extra: gist.Extra{"name": "Acme"}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, company, `{"id":9,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/companies")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Acme"})
}

func TestRES057(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Companies.Create(context.Background(), gist.CompanyParams{Name: "Acme"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES058(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":5,"name":"Renamed"}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.Update(context.Background(), 5, gist.CompanyParams{Name: "Renamed"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, company, `{"id":5,"name":"Renamed"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/companies/5")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Renamed"})

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Companies.Update(context.Background(), 5, gist.CompanyParams{Name: "Renamed"})
		crmRequireUnprocessable(t, err)
	})
}

func TestRES059(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Companies.Update(context.Background(), id, gist.CompanyParams{Name: "A"})
		requireArgError(t, err, "id is required")
	}
	_, err := client.Companies.Update(context.Background(), ".", gist.CompanyParams{Name: "A"})
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES060(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company":{"id":5,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	company, err := client.Companies.Delete(context.Background(), 5)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, company, `{"id":5,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/companies/5")
	crmAssertNoBody(t, requests[0])

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Companies.Delete(context.Background(), 5)
		crmRequireUnprocessable(t, err)
	})
}

func TestRES061(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Companies.Delete(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	_, err := client.Companies.Delete(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES062(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"contacts":[{"id":11,"email":"a@example.com"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Companies.Contacts(context.Background(), 5, gist.CompanyContactsParams{Page: 2})
	if err != nil {
		t.Fatalf("Contacts: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":11,"email":"a@example.com"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/companies/5/contacts?page=2")
	crmAssertNoBody(t, requests[0])
}

func TestRES063(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, id := range []any{nil, ""} {
		_, err := client.Companies.Contacts(context.Background(), id)
		requireArgError(t, err, "id is required")
	}
	_, err := client.Companies.Contacts(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES064(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"company_properties":[{"id":1,"name":"Industry"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.CompanyProperties.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Industry"}]`)
	if len(page.Pages) != 0 {
		t.Fatalf("Pages=%#v, want empty", page.Pages)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/company_properties")
	crmAssertNoBody(t, requests[0])
}

func TestRES065(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company_property":{"id":9,"name":"Industry"}}`)
	})
	client := mustNewClient(t, server.URL())
	property, err := client.CompanyProperties.Create(context.Background(), gist.CompanyPropertyParams{Name: "Industry"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, property, `{"id":9,"name":"Industry"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/company_properties")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Industry"})

	t.Run("typed fields override extra", func(t *testing.T) {
		property, err := client.CompanyProperties.Create(context.Background(), gist.CompanyPropertyParams{
			Name:        "Industry",
			DataType:    "string",
			Description: "Sector",
			Extra:       gist.Extra{"name": "Old", "unknown": true},
		})
		if err != nil {
			t.Fatalf("Create typed: %v", err)
		}
		assertMapJSON(t, property, `{"id":9,"name":"Industry"}`)
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"name":        "Industry",
			"data_type":   "string",
			"description": "Sector",
			"unknown":     true,
		})
	})
}

func TestRES066(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"company_property":{"id":9,"name":"Industry"}}`)
	})
	client := mustNewClient(t, server.URL())
	property, err := client.CompanyProperties.Create(context.Background(), gist.CompanyPropertyParams{
		Extra: gist.Extra{"name": "Industry"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, property, `{"id":9,"name":"Industry"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/company_properties")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Industry"})
}

func TestRES067(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.CompanyProperties.Create(context.Background(), gist.CompanyPropertyParams{Name: "Industry"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
