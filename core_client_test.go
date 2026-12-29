package gist_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

func TestCORE001(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if gist.DefaultBaseURL != "https://api.getgist.com" {
		t.Fatalf("DefaultBaseURL=%q", gist.DefaultBaseURL)
	}
	if client.BaseURL() != "https://api.getgist.com" {
		t.Fatalf("BaseURL()=%q", client.BaseURL())
	}
}

func TestCORE002(t *testing.T) {
	// Go has no null string; the zero value is the equivalent unavailable token.
	_, err := gist.NewClient("")
	requireArgError(t, err, "access_token is required")
}

func TestCORE003(t *testing.T) {
	for _, token := range []string{"", "   "} {
		_, err := gist.NewClient(token)
		requireArgError(t, err, "access_token is required")
	}
}

func TestCORE004(t *testing.T) {
	for _, token := range []string{"tok", "Bearer tok", "bearer  tok"} {
		t.Run(token, func(t *testing.T) {
			type seen struct {
				method string
				path   string
				auth   []string
			}
			var mu sync.Mutex
			var requests []seen
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				requests = append(requests, seen{method: r.Method, path: r.URL.Path, auth: append([]string(nil), r.Header.Values("Authorization")...)})
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"teams":[]}`)
			}))
			defer server.Close()

			client, err := gist.NewClient(token, gist.WithBaseURL(server.URL), gist.WithPause(func(_ time.Duration) {}))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			if _, err := client.Teams.List(context.Background()); err != nil {
				t.Fatalf("Teams.List: %v", err)
			}
			mu.Lock()
			defer mu.Unlock()
			if len(requests) != 1 {
				t.Fatalf("requests=%#v, want 1 GET", requests)
			}
			if requests[0].method != http.MethodGet || requests[0].path != "/teams" {
				t.Fatalf("request=%#v, want GET /teams", requests[0])
			}
			assertEqual(t, requests[0].auth, []string{"Bearer tok"})
		})
	}
}

func TestCORE005(t *testing.T) {
	_, err := gist.NewClient("secret-value\r\nX-Injected: evil")
	requireArgError(t, err, "access_token contains invalid characters")
	if strings.Contains(err.Error(), "secret-value") || strings.Contains(err.Error(), "Injected") {
		t.Fatalf("token leaked in error: %q", err.Error())
	}
}

func TestCORE006(t *testing.T) {
	client, err := gist.NewClient("tok", gist.WithBaseURL("https://example.test/"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.BaseURL() != "https://example.test" {
		t.Fatalf("BaseURL()=%q", client.BaseURL())
	}
}

func TestCORE007(t *testing.T) {
	type hit struct {
		method string
		path   string
	}
	var mu sync.Mutex
	var hits []hit
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, hit{method: r.Method, path: r.URL.Path})
		mu.Unlock()
		_, _ = io.WriteString(w, `{"teams":[]}`)
	}))
	defer server.Close()

	for _, base := range []string{server.URL + "/", server.URL} {
		client, err := gist.NewClient("tok", gist.WithBaseURL(base), gist.WithPause(func(_ time.Duration) {}))
		if err != nil {
			t.Fatalf("NewClient(%q): %v", base, err)
		}
		if _, err := client.Teams.List(context.Background()); err != nil {
			t.Fatalf("Teams.List(%q): %v", base, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(hits) != 2 {
		t.Fatalf("hits=%#v, want 2", hits)
	}
	for _, h := range hits {
		if h.method != http.MethodGet || h.path != "/teams" {
			t.Fatalf("hit=%#v, want GET /teams", h)
		}
	}
}

func TestCORE008(t *testing.T) {
	for _, base := range []string{"ftp://x", "nope"} {
		_, err := gist.NewClient("tok", gist.WithBaseURL(base))
		requireArgError(t, err, "base_url must be an http(s) URL")
	}
}

func TestCORE009(t *testing.T) {
	message := "base_url must be an http(s) URL without credentials, query or fragment"
	for _, base := range []string{"https://u:p@x.test", "https://x.test?a=1", "https://x.test#f"} {
		_, err := gist.NewClient("tok", gist.WithBaseURL(base))
		requireArgError(t, err, message)
	}
}

func TestCORE010(t *testing.T) {
	_, err := gist.NewClient("tok", gist.WithMaxRetries(-1))
	requireArgError(t, err, "max_retries must be a non-negative integer")
}

func TestCORE011(t *testing.T) {
	for _, value := range []any{"2", 1.5} {
		_, err := gist.NewClient("tok", gist.WithMaxRetries(value))
		requireArgError(t, err, "max_retries must be a non-negative integer")
	}
}

func TestCORE012(t *testing.T) {
	client, err := gist.NewClient("tok", gist.WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.BaseURL() != "https://api.getgist.com" {
		t.Fatalf("BaseURL()=%q", client.BaseURL())
	}
}

func TestCORE013(t *testing.T) {
	cases := []gist.Option{
		gist.WithOpenTimeout(0),
		gist.WithOpenTimeout(-1),
		gist.WithOpenTimeout("5"),
		gist.WithReadTimeout(0),
		gist.WithReadTimeout(-1),
		gist.WithReadTimeout("5"),
	}
	for i, option := range cases {
		_, err := gist.NewClient("tok", option)
		want := "open_timeout must be a positive duration"
		if i >= 3 {
			want = "read_timeout must be a positive duration"
		}
		requireArgError(t, err, want)
	}
}

func TestCORE014(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	for _, text := range []string{
		fmt.Sprint(client),
		fmt.Sprintf("%v", client),
		fmt.Sprintf("%+v", client),
		fmt.Sprintf("%#v", client),
	} {
		if !strings.Contains(text, "https://api.getgist.com") {
			t.Fatalf("representation %q does not contain default base URL", text)
		}
		if strings.Contains(text, "tok") || strings.Contains(text, "Bearer") {
			t.Fatalf("representation leaks credentials: %q", text)
		}
	}
}

func TestCORE015(t *testing.T) {
	client, err := gist.NewClient("tok", gist.WithBaseURL("https://example.test"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	for _, text := range []string{
		fmt.Sprint(client),
		fmt.Sprintf("%v", client),
		fmt.Sprintf("%#v", client),
	} {
		if !strings.Contains(text, "https://example.test") {
			t.Fatalf("representation %q does not contain custom base URL", text)
		}
		if strings.Contains(text, "tok") || strings.Contains(text, "Bearer") {
			t.Fatalf("representation leaks credentials: %q", text)
		}
	}
}

func TestCORE016(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	typ := reflect.TypeOf(client)
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if strings.EqualFold(name, "Token") || strings.EqualFold(name, "AccessToken") {
			t.Fatalf("Client exposes token reader method %q", name)
		}
	}
	elem := typ.Elem()
	for i := 0; i < elem.NumField(); i++ {
		field := elem.Field(i)
		if field.PkgPath == "" {
			name := field.Name
			if strings.EqualFold(name, "Token") || strings.EqualFold(name, "AccessToken") {
				t.Fatalf("Client exposes token field %q", name)
			}
		}
	}
}

func TestCORE017(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()
		_, _ = io.WriteString(w, `{"workspace_id":"abc","token_type":"api_key","expires_in":0}`)
	}))
	defer server.Close()
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL), gist.WithPause(func(_ time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := client.TokenInfo(context.Background())
	if err != nil {
		t.Fatalf("TokenInfo: %v", err)
	}
	want := map[string]any{"workspace_id": "abc", "token_type": "api_key", "expires_in": jsonNumber("0")}
	assertEqual(t, got, want)
	mu.Lock()
	defer mu.Unlock()
	assertEqual(t, requests, []string{"GET /token/info"})
}

func TestCORE018(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()
		_, _ = io.WriteString(w, `{"errors":["x"]}`)
	}))
	defer server.Close()
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL), gist.WithMaxRetries(2), gist.WithPause(func(_ time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.TokenInfo(context.Background())
	var unprocessable *gist.UnprocessableEntityError
	if !errors.As(err, &unprocessable) {
		t.Fatalf("got %T: %v, want UnprocessableEntityError", err, err)
	}
	mu.Lock()
	defer mu.Unlock()
	assertEqual(t, requests, []string{"GET /token/info"})
}

func TestCORE019(t *testing.T) {
	var mu sync.Mutex
	var header http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		header = r.Header.Clone()
		mu.Unlock()
		_, _ = io.WriteString(w, `{"teams":[]}`)
	}))
	defer server.Close()
	client, err := gist.NewClient("tok", gist.WithBaseURL(server.URL), gist.WithPause(func(_ time.Duration) {}))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Teams.List(context.Background()); err != nil {
		t.Fatalf("Teams.List: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	assertEqual(t, header.Values("Authorization"), []string{"Bearer tok"})
	if header.Get("Accept") != "application/json" {
		t.Fatalf("Accept=%q", header.Get("Accept"))
	}
	ua := header.Get("User-Agent")
	if !strings.HasPrefix(ua, "gist-api-go/"+gist.Version+" go/") {
		t.Fatalf("User-Agent=%q", ua)
	}
	if len(header.Values("Content-Type")) != 0 {
		t.Fatalf("GET Content-Type=%q, want absent", header.Values("Content-Type"))
	}
}

func TestCORE020(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	readers := []any{
		client.Contacts, client.Conversations, client.Events, client.Tags,
		client.SubscriptionTypes, client.Segments, client.Forms,
		client.Campaigns, client.Teams, client.Teammates,
	}
	for i, reader := range readers {
		if reflect.ValueOf(reader).IsNil() {
			t.Fatalf("reader %d is nil", i)
		}
	}
	other, err := gist.NewClient("other")
	if err != nil {
		t.Fatal(err)
	}
	if client.Contacts == other.Contacts || client.Conversations == other.Conversations {
		t.Fatal("clients must not share resource instances")
	}
}

func TestCORE021(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	expected := map[string]any{
		"Companies":         &gist.Companies{},
		"CompanyProperties": &gist.CompanyProperties{},
		"ContactNotes":      &gist.Notes{},
		"CompanyNotes":      &gist.Notes{},
		"Pipelines":         &gist.Pipelines{},
		"Stages":            &gist.Stages{},
		"Deals":             &gist.Deals{},
		"Articles":          &gist.Articles{},
		"Collections":       &gist.Collections{},
		"HelpCenter":        &gist.HelpCenter{},
		"ArticleRedirects":  &gist.ArticleRedirects{},
		"TicketTypes":       &gist.TicketTypes{},
		"TicketStates":      &gist.TicketStates{},
		"Tickets":           &gist.Tickets{},
		"Ideas":             &gist.Ideas{},
		"IdeaIssues":        &gist.IdeaIssues{},
		"Insights":          &gist.Insights{},
		"Boards":            &gist.Boards{},
		"Roadmap":           &gist.Roadmap{},
		"Posts":             &gist.Posts{},
		"Assets":            &gist.Assets{},
		"NewsCenters":       &gist.NewsCenters{},
		"NewsItems":         &gist.NewsItems{},
		"Ecommerce":         &gist.Ecommerce{},
	}
	got := map[string]any{
		"Companies":         client.Companies,
		"CompanyProperties": client.CompanyProperties,
		"ContactNotes":      client.ContactNotes,
		"CompanyNotes":      client.CompanyNotes,
		"Pipelines":         client.Pipelines,
		"Stages":            client.Stages,
		"Deals":             client.Deals,
		"Articles":          client.Articles,
		"Collections":       client.Collections,
		"HelpCenter":        client.HelpCenter,
		"ArticleRedirects":  client.ArticleRedirects,
		"TicketTypes":       client.TicketTypes,
		"TicketStates":      client.TicketStates,
		"Tickets":           client.Tickets,
		"Ideas":             client.Ideas,
		"IdeaIssues":        client.IdeaIssues,
		"Insights":          client.Insights,
		"Boards":            client.Boards,
		"Roadmap":           client.Roadmap,
		"Posts":             client.Posts,
		"Assets":            client.Assets,
		"NewsCenters":       client.NewsCenters,
		"NewsItems":         client.NewsItems,
		"Ecommerce":         client.Ecommerce,
	}
	for name, wantType := range expected {
		value := got[name]
		if value == nil {
			t.Fatalf("%s is nil", name)
		}
		if reflect.TypeOf(value) != reflect.TypeOf(wantType) {
			t.Fatalf("%s type=%T, want %T", name, value, wantType)
		}
	}
	if client.ContactNotes == client.CompanyNotes {
		t.Fatal("contact_notes and company_notes must be distinct Notes instances")
	}
}

func TestCORE022(t *testing.T) {
	client, err := gist.NewClient("tok")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	namespace := client.Ecommerce
	if namespace == nil {
		t.Fatal("Ecommerce is nil")
	}
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"Stores", namespace.Stores, &gist.Stores{}},
		{"Customers", namespace.Customers, &gist.Customers{}},
		{"Orders", namespace.Orders, &gist.Orders{}},
		{"Products", namespace.Products, &gist.Products{}},
		{"Variants", namespace.Variants, &gist.Variants{}},
		{"Categories", namespace.Categories, &gist.Categories{}},
		{"Carts", namespace.Carts, &gist.Carts{}},
	}
	for _, check := range checks {
		if check.got == nil {
			t.Fatalf("Ecommerce.%s is nil", check.name)
		}
		if reflect.TypeOf(check.got) != reflect.TypeOf(check.want) {
			t.Fatalf("Ecommerce.%s type=%T, want %T", check.name, check.got, check.want)
		}
	}
	for _, text := range []string{fmt.Sprint(namespace), fmt.Sprintf("%#v", namespace)} {
		if strings.Contains(text, "tok") || strings.Contains(text, "Bearer") {
			t.Fatalf("namespace representation leaks credentials: %q", text)
		}
	}
}
