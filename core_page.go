package gist

import (
	"context"
	"fmt"
)

// Page represents one response page of a list operation. Items and Pages are
// local snapshots; accessing them never performs I/O.
type Page struct {
	Items []map[string]any
	Pages map[string]any

	rawRecords []any
	transport  *Transport
	recordsKey string
	method     string
	bodyJSON   []byte
	hasBody    bool
}

func buildPage(transport *Transport, body any, recordsKey, method string, bodyJSON []byte, hasBody bool) *Page {
	if method == "" {
		method = "GET"
	}
	object, _ := body.(map[string]any)
	raw, _ := object[recordsKey].([]any)
	return &Page{
		rawRecords: raw,
		Items:      extractRecords(raw),
		Pages:      extractPages(body),
		transport:  transport,
		recordsKey: recordsKey,
		method:     method,
		bodyJSON:   bodyJSON,
		hasBody:    hasBody,
	}
}

// RawRecords returns a shallow copy of the complete records array, including
// unexpected non-object entries that Items and the typed pager cannot represent.
func (p *Page) RawRecords() []any {
	if p == nil {
		return []any{}
	}
	return append([]any{}, p.rawRecords...)
}

func extractRecords(rawRecords []any) []map[string]any {
	records := make([]map[string]any, 0, len(rawRecords))
	for _, raw := range rawRecords {
		if record, ok := raw.(map[string]any); ok {
			records = append(records, record)
		}
	}
	return records
}

func extractPages(body any) map[string]any {
	object, ok := body.(map[string]any)
	if !ok {
		return map[string]any{}
	}
	if pages, ok := object["pages"].(map[string]any); ok {
		return pages
	}
	if page, ok := object["page"].(map[string]any); ok {
		return page
	}
	return map[string]any{}
}

// Len returns the number of records on this page without I/O.
func (p *Page) Len() int {
	if p == nil {
		return 0
	}
	return len(p.Items)
}

// Empty reports whether this page has no records.
func (p *Page) Empty() bool { return p.Len() == 0 }

// At returns the record at index or nil when out of range.
func (p *Page) At(index int) map[string]any {
	if p == nil || index < 0 || index >= len(p.Items) {
		return nil
	}
	return p.Items[index]
}

// Records returns a copy of the record slice; appending to it does not alter
// the page.
func (p *Page) Records() []map[string]any {
	if p == nil {
		return []map[string]any{}
	}
	out := make([]map[string]any, len(p.Items))
	copy(out, p.Items)
	return out
}

// HasNextPage reports whether the metadata carries a non-empty string next link.
func (p *Page) HasNextPage() bool {
	if p == nil {
		return false
	}
	link, ok := p.Pages["next"].(string)
	return ok && link != ""
}

// NextPage fetches exactly one successor page, or returns nil at the end.
func (p *Page) NextPage(ctx context.Context) (*Page, error) {
	if p == nil || !p.HasNextPage() {
		return nil, nil
	}
	link := p.Pages["next"].(string)
	return p.fetchLink(ctx, link)
}

func (p *Page) fetchLink(ctx context.Context, link string) (*Page, error) {
	if p == nil || p.transport == nil {
		return nil, &Error{Message: "Invalid pagination link"}
	}
	response, err := p.transport.followLink(ctx, link, p.method, p.bodyJSON, p.hasBody, p.recordsKey)
	if err != nil {
		return nil, err
	}
	return buildPage(p.transport, response.data, p.recordsKey, p.method, p.bodyJSON, p.hasBody), nil
}

// Pager lazily walks records across the current page and following pages.
type Pager struct {
	page  *Page
	index int
	seen  map[string]struct{}
	done  bool
}

// Pager returns a lazy pager starting with this page.
func (p *Page) Pager() *Pager {
	return &Pager{page: p, seen: make(map[string]struct{})}
}

// Next returns the next record, or nil, nil at the end. After a page-fetch
// error it returns that error once and then stops.
func (g *Pager) Next(ctx context.Context) (map[string]any, error) {
	if g == nil || g.done || g.page == nil {
		return nil, nil
	}
	for {
		if g.index < len(g.page.Items) {
			record := g.page.Items[g.index]
			g.index++
			return record, nil
		}
		if !g.page.HasNextPage() {
			g.done = true
			return nil, nil
		}
		link := g.page.Pages["next"].(string)
		if _, exists := g.seen[link]; exists {
			g.done = true
			return nil, nil
		}
		g.seen[link] = struct{}{}
		next, err := g.page.fetchLink(ctx, link)
		if err != nil {
			g.done = true
			return nil, err
		}
		g.page = next
		g.index = 0
	}
}

func (p *Page) String() string {
	return fmt.Sprintf("gist.Page{size=%d next_page=%t}", p.Len(), p.HasNextPage())
}

func (p *Page) GoString() string { return p.String() }
