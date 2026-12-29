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

// TicketMessagesParams are query options for Tickets.Messages. Explicit typed
// fields override Extra entries; nil Extra values are omitted. Sort is sent as
// `sort` and OrderBy as `order_by`; passing both lets the server apply `sort`
// first.
type TicketMessagesParams struct {
	Page          int
	PerPage       int
	Sort          string
	OrderBy       string
	Order         string
	StartingAfter string
	Extra         Extra
}

// TicketParams are the open attributes for Tickets.Create, Tickets.Update,
// Conversations.ConvertToTicket, Tickets.AddNote, Tickets.Assign,
// Tickets.ChangeStatus, Tickets.Link, Tickets.Unlink, Tickets.Share and
// Tickets.Delete. Extra is merged first, typed fields override it, and nested
// values are passed through literally. SkipNotifications is a pointer so false
// is sent explicitly. Use Extra to send explicit JSON null, such as
// {"team_assigned_id": nil} for an internal ticket with no team,
// {"description": nil} to clear a description on update or
// {"assignee_id": nil} to clear a ticket assignment.
type TicketParams struct {
	TicketTypeID       any
	TicketStateID      any
	CompanyID          any
	Title              string
	Description        *string
	Fields             map[string]any
	SkipNotifications  *bool
	Contact            map[string]any
	Message            map[string]any
	Body               string
	MessageType        string
	ConversationID     any
	TeamAssignedID     any
	TeammateAssignedID any
	AssigneeID         any
	AssigneeType       string
	State              string
	SnoozeUntil        int64
	TeammateID         any
	Email              string
	From               map[string]any
	Extra              Extra
}

func ticketBody(params TicketParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "ticket_type_id", params.TicketTypeID)
	contentSetAny(typed, "ticket_state_id", params.TicketStateID)
	contentSetAny(typed, "company_id", params.CompanyID)
	crmAddString(typed, "title", params.Title)
	contentSetString(typed, "description", params.Description)
	contentSetMap(typed, "fields", params.Fields)
	contentSetBool(typed, "skip_notifications", params.SkipNotifications)
	contentSetMap(typed, "contact", params.Contact)
	contentSetMap(typed, "message", params.Message)
	crmAddString(typed, "body", params.Body)
	crmAddString(typed, "message_type", params.MessageType)
	contentSetAny(typed, "conversation_id", params.ConversationID)
	contentSetAny(typed, "team_assigned_id", params.TeamAssignedID)
	contentSetAny(typed, "teammate_assigned_id", params.TeammateAssignedID)
	contentSetAny(typed, "assignee_id", params.AssigneeID)
	crmAddString(typed, "assignee_type", params.AssigneeType)
	crmAddString(typed, "state", params.State)
	if params.SnoozeUntil != 0 {
		typed["snooze_until"] = params.SnoozeUntil
	}
	contentSetAny(typed, "teammate_id", params.TeammateID)
	crmAddString(typed, "email", params.Email)
	contentSetMap(typed, "from", params.From)
	return mergeExtra(params.Extra, typed, nil)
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

// Create calls POST /tickets and returns the unwrapped ticket object created
// with HTTP 201. Customer tickets take Contact and Message; internal tickets
// take ConversationID, TeamAssignedID and TeammateAssignedID. Writes are never
// retried after an uncertain delivery.
func (t *Tickets) Create(ctx context.Context, params TicketParams) (map[string]any, error) {
	return t.writeObject(ctx, "POST", "/tickets", ticketBody(params), "ticket", true)
}

// Update calls PATCH /tickets/:id and returns the unwrapped updated ticket.
// Use Extra with a nil value for explicit null clears such as description.
func (t *Tickets) Update(ctx context.Context, id any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "PATCH", path, ticketBody(params), "ticket", true)
}

func ticketMessagesQuery(options TicketMessagesParams) map[string]any {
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
	return mergeExtra(options.Extra, typed, nil)
}

// Messages calls GET /tickets/:ticket_id/messages and returns one Page of
// private notes. The server uses numbered pages or opaque starting_after
// cursors and returns {"messages":[],"pages":{}} for an empty result; NextPage
// follows pages.next unchanged. Customer tickets return HTTP 422
// use_conversation from the server.
func (t *Tickets) Messages(ctx context.Context, ticketID any, params ...TicketMessagesParams) (*Page, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	var options TicketMessagesParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   path + "/messages",
		query:  ticketMessagesQuery(options),
	}
	return t.transport.listRequest(ctx, spec, "messages")
}

// AddNote calls POST /tickets/:ticket_id/messages and returns the unwrapped
// message envelope. Body, optional MessageType (note) and an actor via From,
// TeammateID or Email are sent as JSON. It never posts to the customer
// conversation and is never retried after an uncertain delivery.
func (t *Tickets) AddNote(ctx context.Context, ticketID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "POST", path+"/messages", ticketBody(params), "message", true)
}

// Assign calls PATCH /tickets/:ticket_id/assign and returns the unwrapped
// ticket envelope. AssigneeType "team" assigns a team; use Extra with a nil
// assignee_id for explicit null unassignment. Writes are never retried after
// an uncertain delivery.
func (t *Tickets) Assign(ctx context.Context, ticketID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "PATCH", path+"/assign", ticketBody(params), "ticket", true)
}

// ChangeStatus calls PATCH /tickets/:ticket_id/status and returns the unwrapped
// ticket envelope. State is open, closed or snoozed and SnoozeUntil is a Unix
// timestamp required with snoozed. Writes are never retried after an uncertain
// delivery.
func (t *Tickets) ChangeStatus(ctx context.Context, ticketID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "PATCH", path+"/status", ticketBody(params), "ticket", true)
}

// Link calls POST /tickets/:ticket_id/link and returns the unwrapped ticket
// envelope. ConversationID and optional actor fields such as TeammateID, Email
// or From are sent in the JSON body. Writes are never retried after an
// uncertain delivery.
func (t *Tickets) Link(ctx context.Context, ticketID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "POST", path+"/link", ticketBody(params), "ticket", true)
}

// Unlink calls DELETE /tickets/:ticket_id/link and returns the unwrapped ticket
// envelope. ConversationID is sent in the JSON body, never the query string,
// along with optional actor fields. Writes are never retried after an uncertain
// delivery.
func (t *Tickets) Unlink(ctx context.Context, ticketID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "DELETE", path+"/link", ticketBody(params), "ticket", true)
}

// Share calls POST /tickets/:ticket_id/share and returns the unwrapped ticket
// envelope. When optional actor attrs are omitted an empty JSON object is sent.
// Writes are never retried after an uncertain delivery.
func (t *Tickets) Share(ctx context.Context, ticketID any, params ...TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "ticket_id", value: ticketID})
	if err != nil {
		return nil, err
	}
	var options TicketParams
	if len(params) > 0 {
		options = params[0]
	}
	return t.writeObject(ctx, "POST", path+"/share", ticketBody(options), "ticket", true)
}

// Delete calls DELETE /tickets/:id and returns the unwrapped deleted ticket
// returned with HTTP 200. When optional actor attrs are omitted the request has
// no body and no Content-Type; actor attrs are sent as JSON. Writes are never
// retried after an uncertain delivery.
func (t *Tickets) Delete(ctx context.Context, id any, params ...TicketParams) (map[string]any, error) {
	path, err := requirePath("/tickets", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	var options TicketParams
	if len(params) > 0 {
		options = params[0]
	}
	body := ticketBody(options)
	if len(body) == 0 {
		return t.transport.objectRequest(ctx, requestSpec{method: "DELETE", path: path}, "ticket", true)
	}
	return t.writeObject(ctx, "DELETE", path, body, "ticket", true)
}

// ConvertToTicket calls POST /conversations/:conversation_id/convert and
// returns the unwrapped ticket object created with HTTP 201. A duplicate
// conversion returns a plain *APIError with status 409 and the existing ticket
// in its Body; it is never replayed automatically.
func (c *Conversations) ConvertToTicket(ctx context.Context, conversationID any, params TicketParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "conversation_id", value: conversationID})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", path+"/convert", ticketBody(params), "ticket", true)
}
