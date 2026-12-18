package gist_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES247(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"pipelines":[{"id":1,"name":"Sales"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Pipelines.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Sales"}]`)
	if len(page.Pages) != 0 {
		t.Fatalf("Pages=%#v, want empty", page.Pages)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/pipelines")
	crmAssertNoBody(t, requests[0])
}

func TestRES248(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"pipeline":{"id":3,"name":"Sales"}}`)
	})
	client := mustNewClient(t, server.URL())
	pipeline, err := client.Pipelines.Find(context.Background(), 3)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, pipeline, `{"id":3,"name":"Sales"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/pipelines/3")
	crmAssertNoBody(t, requests[0])
}

func TestRES249(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Pipelines.Find(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Pipelines.Find(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES250(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"pipeline":{"id":3,"name":"Sales"}}`)
	})
	client := mustNewClient(t, server.URL())
	pipeline, err := client.Pipelines.Create(context.Background(), gist.PipelineParams{Name: "Sales"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, pipeline, `{"id":3,"name":"Sales"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/pipelines")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Sales"})

	t.Run("typed fields override extra and preserve false and zero", func(t *testing.T) {
		extra := gist.Extra{
			"name":       "Old",
			"stages":     []any{},
			"is_default": true,
			"unknown":    true,
			"extra_null": nil,
		}
		if _, err := client.Pipelines.Create(context.Background(), gist.PipelineParams{
			Name:      "Sales",
			Stages:    []map[string]any{{"name": "Qualified", "probability": 0}},
			IsDefault: false,
			Extra:     extra,
		}); err != nil {
			t.Fatalf("Create full: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"name":       "Sales",
			"stages":     []any{map[string]any{"name": "Qualified", "probability": jsonNumber("0")}},
			"is_default": false,
			"unknown":    true,
			"extra_null": nil,
		})
		if extra["name"] != "Old" || len(extra) != 5 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES251(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"pipeline":{"id":3,"name":"Renamed"}}`)
	})
	client := mustNewClient(t, server.URL())
	pipeline, err := client.Pipelines.Update(context.Background(), 3, gist.PipelineParams{Name: "Renamed"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, pipeline, `{"id":3,"name":"Renamed"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/pipelines/3")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Renamed"})

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Pipelines.Update(context.Background(), 3, gist.PipelineParams{Name: "Renamed"})
		crmRequireUnprocessable(t, err)
	})
}

func TestRES252(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Pipelines.Update(context.Background(), nil, gist.PipelineParams{Name: "Renamed"})
	requireArgError(t, err, "id is required")
	_, err = client.Pipelines.Update(context.Background(), ".", gist.PipelineParams{Name: "Renamed"})
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES253(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"pipeline":{"id":3,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	pipeline, err := client.Pipelines.Delete(context.Background(), 3)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, pipeline, `{"id":3,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/pipelines/3")
	crmAssertNoBody(t, requests[0])
}

func TestRES254(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Pipelines.Delete(context.Background(), nil)
	requireArgError(t, err, "id is required")
	_, err = client.Pipelines.Delete(context.Background(), ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES255(t *testing.T) {
	body := `{"errors":[{"code":"conflict","message":"Pipeline has deals"}]}`
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusConflict, body)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Pipelines.Delete(context.Background(), 3)
	apiErr := asAPIError(t, err)
	if reflect.TypeOf(err) != reflect.TypeOf(&gist.APIError{}) {
		t.Fatalf("got %T, want exact *gist.APIError", err)
	}
	if apiErr.Status != http.StatusConflict {
		t.Fatalf("status=%d, want 409", apiErr.Status)
	}
	if apiErr.Message != "Pipeline has deals" {
		t.Fatalf("message=%q, want Pipeline has deals", apiErr.Message)
	}
	if apiErr.Code != "conflict" {
		t.Fatalf("code=%#v, want conflict", apiErr.Code)
	}
	if apiErr.Body != body {
		t.Fatalf("body=%q, want %q", apiErr.Body, body)
	}
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES256(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Pipelines.Create(context.Background(), gist.PipelineParams{Name: "Sales"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
