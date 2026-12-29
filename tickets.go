package gist

import (
	"context"
	"encoding/json"
)

// TicketTypeListParams are query options for TicketTypes.List. Explicit typed
// fields override Extra entries; nil Extra values are omitted.
type TicketTypeListParams struct {
	Archived bool
	Extra    Extra
}

// TicketTypeFindParams are query options for TicketTypes.Find. Explicit typed
// fields override Extra entries; nil Extra values are omitted.
type TicketTypeFindParams struct {
	Archived bool
	Extra    Extra
}

// TicketListParams are query options for Tickets.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted. Sort is sent as `sort`
// and OrderBy as `order_by`; passing both lets the server apply `sort` first.
type TicketListParams struct {
	Kind          string
	Page          int
	PerPage       int
	Sort          string
	OrderBy       string
	Order         string
	StartingAfter string
	Extra         Extra
}

// TicketSearchParams are query options for Tickets.Search. Explicit typed
// fields override Extra entries; nil Extra values are omitted. CreatedSince
// and UpdatedSince are Unix timestamps in integer seconds.
type TicketSearchParams struct {
	Page          int
	PerPage       int
	Sort          string
	OrderBy       string
	Order         string
	StartingAfter string
	CreatedSince  int64
	UpdatedSince  int64
	Extra         Extra
}

func ticketTypeQuery(archived bool, extra Extra) map[string]any {
	typed := make(map[string]any)
	if archived {
		typed["archived"] = true
	}
	return mergeExtra(extra, typed, nil)
}

// List calls GET /ticket_types and returns one single-page list of active
// ticket types, or archived types when Archived is true. The response carries
// no pagination metadata and never has a next page.
func (t *TicketTypes) List(ctx context.Context, params ...TicketTypeListParams) (*Page, error) {
	var options TicketTypeListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   "/ticket_types",
		query:  ticketTypeQuery(options.Archived, options.Extra),
	}
	return t.transport.listRequest(ctx, spec, "ticket_types")
}

// Find calls GET /ticket_types/:id and returns the unwrapped ticket_type
// object. Archived types require Archived true; otherwise the server treats
// them as not found.
func (t *TicketTypes) Find(ctx context.Context, id any, params ...TicketTypeFindParams) (map[string]any, error) {
	path, err := requirePath("/ticket_types", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	var options TicketTypeFindParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   path,
		query:  ticketTypeQuery(options.Archived, options.Extra),
	}
	return t.transport.objectRequest(ctx, spec, "ticket_type", true)
}

// List calls GET /ticket_states and returns one single-page list of ticket
// states, including archived states. The response carries no pagination
// metadata and never has a next page.
func (s *TicketStates) List(ctx context.Context) (*Page, error) {
	spec := requestSpec{method: "GET", path: "/ticket_states"}
	return s.transport.listRequest(ctx, spec, "ticket_states")
}

func ticketListQuery(options TicketListParams) map[string]any {
	typed := make(map[string]any)
	if options.Kind != "" {
		typed["kind"] = options.Kind
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Sort != "" {
		typed["sort"] = options.Sort
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.StartingAfter != "" {
		typed["starting_after"] = options.StartingAfter
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /tickets and returns one Page of tickets. The server uses
// numbered pages or opaque starting_after cursors and returns
// {"tickets":{}} for an empty result; NextPage follows pages.next unchanged.
func (t *Tickets) List(ctx context.Context, params ...TicketListParams) (*Page, error) {
	var options TicketListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   "/tickets",
		query:  ticketListQuery(options),
	}
	return t.transport.listRequest(ctx, spec, "tickets")
}

func ticketSearchQuery(options TicketSearchParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Sort != "" {
		typed["sort"] = options.Sort
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.StartingAfter != "" {
		typed["starting_after"] = options.StartingAfter
	}
	if options.CreatedSince != 0 {
		typed["created_since"] = options.CreatedSince
	}
	if options.UpdatedSince != 0 {
		typed["updated_since"] = options.UpdatedSince
	}
	return mergeExtra(options.Extra, typed, nil)
}

// Search calls POST /tickets/search and returns one Page of tickets. The JSON
// body always contains filter_query, with a nil filter query sent as an empty
// array. The original body snapshot is re-POSTed to pages.next links by
// NextPage and Pager, preserving query filters and opaque cursor suffixes.
func (t *Tickets) Search(ctx context.Context, filterQuery any, params ...TicketSearchParams) (*Page, error) {
	var options TicketSearchParams
	if len(params) > 0 {
		options = params[0]
	}
	if isNilValue(filterQuery) {
		filterQuery = []any{}
	}
	bodyJSON, err := json.Marshal(map[string]any{"filter_query": filterQuery})
	if err != nil {
		return nil, &ArgumentError{Message: "filter_query must be JSON serializable"}
	}
	spec := requestSpec{
		method:   "POST",
		path:     "/tickets/search",
		query:    ticketSearchQuery(options),
		bodyJSON: bodyJSON,
		hasBody:  true,
	}
	return t.transport.listRequest(ctx, spec, "tickets")
}

// Find calls GET /tickets/:id and returns the unwrapped ticket object.
func (t *Tickets) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return t.transport.objectRequest(ctx, spec, "ticket", true)
}
