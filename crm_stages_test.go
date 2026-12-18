package gist_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES261(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"stages":[{"id":1,"name":"Qualified"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Stages.List(context.Background(), 3)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Qualified"}]`)
	if len(page.Pages) != 0 {
		t.Fatalf("Pages=%#v, want empty", page.Pages)
	}
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/pipelines/3/stages")
	crmAssertNoBody(t, requests[0])
}

func TestRES262(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Stages.List(context.Background(), nil)
	requireArgError(t, err, "pipeline_id is required")
	_, err = client.Stages.List(context.Background(), ".")
	requireArgError(t, err, "pipeline_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES263(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"stage":{"id":7,"name":"Qualified"}}`)
	})
	client := mustNewClient(t, server.URL())
	stage, err := client.Stages.Find(context.Background(), 3, 7)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, stage, `{"id":7,"name":"Qualified"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodGet, "/pipelines/3/stages/7")
	crmAssertNoBody(t, requests[0])
}

func TestRES264(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		pipelineID, id any
		msg            string
	}{
		{nil, 7, "pipeline_id is required"},
		{".", 7, "pipeline_id is invalid"},
		{3, nil, "id is required"},
		{3, ".", "id is invalid"},
		{nil, ".", "pipeline_id is required"},
	}
	for _, tc := range cases {
		_, err := client.Stages.Find(context.Background(), tc.pipelineID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES265(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"stage":{"id":7,"name":"Qualified"}}`)
	})
	client := mustNewClient(t, server.URL())
	stage, err := client.Stages.Create(context.Background(), 3, gist.StageParams{Name: "Qualified"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, stage, `{"id":7,"name":"Qualified"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPost, "/pipelines/3/stages")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Qualified"})

	t.Run("typed fields override extra and preserve zero", func(t *testing.T) {
		extra := gist.Extra{"name": "Old", "probability": 50, "position": 5, "unknown": true}
		if _, err := client.Stages.Create(context.Background(), 3, gist.StageParams{
			Name:        "Qualified",
			Probability: 0,
			Position:    0,
			Extra:       extra,
		}); err != nil {
			t.Fatalf("Create typed: %v", err)
		}
		requests := server.Requests()
		if len(requests) != 2 {
			t.Fatalf("requests=%d, want 2", len(requests))
		}
		crmAssertJSONBody(t, requests[1], map[string]any{
			"name":        "Qualified",
			"probability": jsonNumber("0"),
			"position":    jsonNumber("0"),
			"unknown":     true,
		})
		if extra["probability"] != 50 || extra["position"] != 5 || len(extra) != 4 {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})
}

func TestRES266(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Stages.Create(context.Background(), nil, gist.StageParams{Name: "Qualified"})
	requireArgError(t, err, "pipeline_id is required")
	_, err = client.Stages.Create(context.Background(), ".", gist.StageParams{Name: "Qualified"})
	requireArgError(t, err, "pipeline_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES267(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"stage":{"id":7,"name":"Won"}}`)
	})
	client := mustNewClient(t, server.URL())
	stage, err := client.Stages.Update(context.Background(), 3, 7, gist.StageParams{Name: "Won"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, stage, `{"id":7,"name":"Won"}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodPatch, "/pipelines/3/stages/7")
	crmAssertJSONBody(t, requests[0], map[string]any{"name": "Won"})

	t.Run("HTTP 200 errors", func(t *testing.T) {
		failureServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
		})
		failureClient := mustNewClient(t, failureServer.URL())
		_, err := failureClient.Stages.Update(context.Background(), 3, 7, gist.StageParams{Name: "Won"})
		crmRequireUnprocessable(t, err)
	})
}

func TestRES268(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		pipelineID, id any
		msg            string
	}{
		{nil, 7, "pipeline_id is required"},
		{".", 7, "pipeline_id is invalid"},
		{3, nil, "id is required"},
		{3, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.Stages.Update(context.Background(), tc.pipelineID, tc.id, gist.StageParams{Name: "Won"})
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES269(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"stage":{"id":7,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	stage, err := client.Stages.Delete(context.Background(), 3, 7)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, stage, `{"id":7,"deleted":true}`)
	requests := server.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests=%d, want 1", len(requests))
	}
	crmAssertRequest(t, requests[0], http.MethodDelete, "/pipelines/3/stages/7")
	crmAssertNoBody(t, requests[0])

	t.Run("409 conflict is plain APIError", func(t *testing.T) {
		conflictBody := `{"errors":[{"code":"not_empty","message":"Move or delete its 2 deals first"}]}`
		conflictServer := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusConflict, conflictBody)
		})
		conflictClient := mustNewClient(t, conflictServer.URL())
		_, err := conflictClient.Stages.Delete(context.Background(), 3, 7)
		apiErr := asAPIError(t, err)
		if reflect.TypeOf(err) != reflect.TypeOf(&gist.APIError{}) {
			t.Fatalf("got %T, want exact *gist.APIError", err)
		}
		if apiErr.Status != http.StatusConflict || apiErr.Message != "Move or delete its 2 deals first" || apiErr.Code != "not_empty" {
			t.Fatalf("apiErr=%#v", apiErr)
		}
		if conflictServer.Count() != 1 {
			t.Fatalf("requests=%d, want 1", conflictServer.Count())
		}
	})
}

func TestRES270(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		t.Error("server must not receive a request")
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := mustNewClient(t, server.URL())
	cases := []struct {
		pipelineID, id any
		msg            string
	}{
		{nil, 7, "pipeline_id is required"},
		{".", 7, "pipeline_id is invalid"},
		{3, nil, "id is required"},
		{3, ".", "id is invalid"},
	}
	for _, tc := range cases {
		_, err := client.Stages.Delete(context.Background(), tc.pipelineID, tc.id)
		requireArgError(t, err, tc.msg)
	}
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES271(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Stages.Create(context.Background(), 3, gist.StageParams{Name: "Qualified"})
	crmRequireUnprocessable(t, err)
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
