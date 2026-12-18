package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES135(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.List(context.Background(), gist.DealListParams{
		Status: "open",
		Extra:  gist.Extra{"external_id": "ext-1"},
	})
	requireArgError(t, err, "external_id looks up one record; use deals.find_by")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES136(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"deals":[{"id":1,"name":"Acme"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Deals.List(context.Background(), gist.DealListParams{
		PipelineID: 3,
		StageID:    7,
		Status:     "open",
		ContactID:  5,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Acme"}]`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/deals?contact_id=5&pipeline_id=3&stage_id=7&status=open")
	crmAssertNoBody(t, requests[0])

	t.Run("extra precedence and zero values", func(t *testing.T) {
		extra := gist.Extra{"page": 1, "order": "asc", "flag": false, "zero": 0, "drop": nil}
		if _, err := client.Deals.List(context.Background(), gist.DealListParams{Page: 2, Extra: extra}); err != nil {
			t.Fatalf("List extra: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertRequest(t, requests[1], http.MethodGet, "/deals?flag=false&order=asc&page=2&zero=0")
		if extra["page"] != 1 || len(extra) != 5 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES137(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"deal":{"id":11,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	deal, err := client.Deals.Find(context.Background(), 11)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, deal, `{"id":11,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/deals/11")
	crmAssertNoBody(t, requests[0])
}

func TestRES138(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Deals.Find(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES139(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusNotFound, `{"errors":[{"code":"not_found","message":"Couldn't find Deal"}]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.FindBy(context.Background(), gist.DealLookup{ExternalID: "missing"})
	crmRequireNotFound(t, err, "Couldn't find Deal")
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/deals?external_id=missing")
}

func TestRES140(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"deal":{"id":11,"external_id":"ext-1"}}`)
	})
	client := mustNewClient(t, server.URL())
	deal, err := client.Deals.FindBy(context.Background(), gist.DealLookup{ExternalID: "ext-1"})
	if err != nil {
		t.Fatalf("FindBy: %v", err)
	}
	assertMapJSON(t, deal, `{"id":11,"external_id":"ext-1"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/deals?external_id=ext-1")
	crmAssertNoBody(t, requests[0])
}

func TestRES141(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	for _, lookup := range []gist.DealLookup{
		{},
		{ExternalID: ""},
		{ExternalID: " "},
	} {
		_, err := client.Deals.FindBy(context.Background(), lookup)
		requireArgError(t, err, "external_id must not be blank")
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES142(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"deal":{"id":11,"name":"Acme"}}`)
	})
	client := mustNewClient(t, server.URL())
	deal, err := client.Deals.Create(context.Background(), gist.DealParams{
		Name:  "Acme",
		Extra: gist.Extra{"pipeline_id": 3},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, deal, `{"id":11,"name":"Acme"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/deals")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Acme", "pipeline_id": jsonNumber("3")})

	t.Run("typed fields override extra and preserve values", func(t *testing.T) {
		extra := gist.Extra{"amount": 99, "owner_id": 7, "close_at": nil, "unknown": "keep"}
		params := gist.DealParams{
			ExternalID:       "ext-9",
			Name:             "Big Deal",
			StageID:          7,
			Description:      "desc",
			ClosedWonReason:  "won",
			ClosedLostReason: "lost",
			Amount:           0,
			CloseAt:          0,
			OwnerID:          0,
			CompanyID:        5,
			ContactIDs:       []any{1, "2", int64(9007199254740993)},
			CustomProperties: map[string]any{"flag": false},
			Extra:            extra,
		}
		if _, err := client.Deals.Create(context.Background(), params); err != nil {
			t.Fatalf("Create full: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"external_id":        "ext-9",
			"name":               "Big Deal",
			"stage_id":           jsonNumber("7"),
			"description":        "desc",
			"closed_won_reason":  "won",
			"closed_lost_reason": "lost",
			"amount":             jsonNumber("0"),
			"close_at":           jsonNumber("0"),
			"owner_id":           jsonNumber("0"),
			"company_id":         jsonNumber("5"),
			"contact_ids":        []any{jsonNumber("1"), "2", jsonNumber("9007199254740993")},
			"custom_properties":  map[string]any{"flag": false},
			"unknown":            "keep",
		})
		if extra["amount"] != 99 || extra["owner_id"] != 7 || len(extra) != 4 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}

		if _, err := client.Deals.Create(context.Background(), gist.DealParams{
			Name:  "Null Deal",
			Extra: gist.Extra{"close_at": nil, "company_id": nil},
		}); err != nil {
			t.Fatalf("Create explicit null: %v", err)
		}
		requests = server.Requests()
		if len(requests) != 3 {
			t.Fatalf("requests=%d, want 3", len(requests))
		}
		decoded := decodeBodyJSON(t, requests[2].Body).(map[string]any)
		for _, key := range []string{"close_at", "company_id"} {
			if value, exists := decoded[key]; !exists || value != nil {
				t.Fatalf("%s=%#v exists=%t, want explicit null", key, value, exists)
			}
		}
	})
}

func TestRES143(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"deal":{"id":11,"status":"won"}}`)
	})
	client := mustNewClient(t, server.URL())
	deal, err := client.Deals.Update(context.Background(), 11, gist.DealParams{
		Extra: gist.Extra{"status": "won"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, deal, `{"id":11,"status":"won"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/deals/11")
	crmAssertJSONBody(t, requests[0], map[string]any{"status": "won"})

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Deals.Update(context.Background(), 11, gist.DealParams{Name: "Acme"})
		crmRequireUnprocessable(t, err)
	})
}

func TestRES144(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.Update(context.Background(), nil, gist.DealParams{Name: "Acme"})
	requireArgError(t, err, "id is required")
	_, err = client.Deals.Update(context.Background(), ".", gist.DealParams{Name: "Acme"})
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES145(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"deal":{"id":11,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	deal, err := client.Deals.Delete(context.Background(), 11)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, deal, `{"id":11,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/deals/11")
	crmAssertNoBody(t, requests[0])

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Deals.Delete(context.Background(), 11)
		crmRequireUnprocessable(t, err)
	})
}

func TestRES146(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Deals.Delete(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES147(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Deals.Create(context.Background(), gist.DealParams{Name: "Acme"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
