package gist

import "context"

// InsightListParams are query options for Insights.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted. Q searches text,
// Origin is gist or external, SourceName filters exactly, Kind is asked or
// struggled, IdeaID selects insights linked to an idea, From and To are
// YYYY-MM-DD calendar dates, and Page defaults to 1 with PerPage defaulting to
// 50 and capped at 60. Use Extra for malformed values or unknown filters.
type InsightListParams struct {
	Q          string
	Origin     string
	SourceName string
	Kind       string
	IdeaID     any
	From       string
	To         string
	Page       int
	PerPage    int
	Extra      Extra
}

// InsightParams are the flat attributes for Insights.Create and
// Insights.Update. Extra is merged first, typed fields override it, and values
// are passed through literally. SourceName, SourceURL and ExternalID are
// pointers so explicit empty strings are sent; QuoteStart and QuoteLength are
// pointers so an explicit zero offset is distinguished from omission. IdeaID,
// ContactID, ConversationID and MessageID are sent when non-nil. Use Extra to
// send explicit JSON null, such as {"idea_id": nil, "source_url": nil} to clear
// links on update. RequestID is the caller-owned idempotency key, sent verbatim
// and never generated. The SDK performs no business validation.
type InsightParams struct {
	Origin         string
	Kind           string
	Quote          string
	SaidAt         string
	SourceName     *string
	SourceURL      *string
	ExternalID     *string
	ConversationID any
	MessageID      any
	QuoteStart     *int
	QuoteLength    *int
	IdeaID         any
	ContactID      any
	RequestID      string
	Extra          Extra
}

func insightListQuery(options InsightListParams) map[string]any {
	typed := make(map[string]any)
	if options.Q != "" {
		typed["q"] = options.Q
	}
	if options.Origin != "" {
		typed["origin"] = options.Origin
	}
	if options.SourceName != "" {
		typed["source_name"] = options.SourceName
	}
	if options.Kind != "" {
		typed["kind"] = options.Kind
	}
	contentSetAny(typed, "idea_id", options.IdeaID)
	if options.From != "" {
		typed["from"] = options.From
	}
	if options.To != "" {
		typed["to"] = options.To
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	return mergeExtra(options.Extra, typed, nil)
}

func insightBody(params InsightParams) map[string]any {
	typed := make(map[string]any)
	if params.Origin != "" {
		typed["origin"] = params.Origin
	}
	if params.Kind != "" {
		typed["kind"] = params.Kind
	}
	if params.Quote != "" {
		typed["quote"] = params.Quote
	}
	if params.SaidAt != "" {
		typed["said_at"] = params.SaidAt
	}
	contentSetString(typed, "source_name", params.SourceName)
	contentSetString(typed, "source_url", params.SourceURL)
	contentSetString(typed, "external_id", params.ExternalID)
	contentSetAny(typed, "conversation_id", params.ConversationID)
	contentSetAny(typed, "message_id", params.MessageID)
	contentSetInt(typed, "quote_start", params.QuoteStart)
	contentSetInt(typed, "quote_length", params.QuoteLength)
	contentSetAny(typed, "idea_id", params.IdeaID)
	contentSetAny(typed, "contact_id", params.ContactID)
	if params.RequestID != "" {
		typed["request_id"] = params.RequestID
	}
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /insights and returns one Page of insights. Records come from
// insights and metadata from pages; total_count stays on the wire outside the
// Page. Server next links preserve filters, an empty page ends iteration, and
// lazy paging never prefetches.
func (i *Insights) List(ctx context.Context, params ...InsightListParams) (*Page, error) {
	var options InsightListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{method: "GET", path: "/insights", query: insightListQuery(options)}
	return i.transport.listRequest(ctx, spec, "insights")
}

// Find calls GET /insights/:id and returns the unwrapped insight envelope,
// preserving every server field including explicit nulls.
func (i *Insights) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/insights", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return i.transport.objectRequest(ctx, spec, "insight", true)
}

// Create calls POST /insights and returns the unwrapped insight envelope. The
// flat body captures external evidence or a Gist quote with exact message
// offsets. Callers supply request_id and decide whether external capture is
// available; the SDK never generates IDs or replays writes after uncertain
// delivery, read timeout or 5xx.
func (i *Insights) Create(ctx context.Context, params InsightParams) (map[string]any, error) {
	return i.writeObject(ctx, "POST", "/insights", insightBody(params), "insight", true)
}

// Update calls PATCH /insights/:id and returns the unwrapped insight envelope.
// Omitted fields are preserved and explicit nulls in Extra clear links and
// nullable fields. The SDK never guesses which fields to clear and never
// replays writes after uncertain delivery, read timeout or 5xx.
func (i *Insights) Update(ctx context.Context, id any, params InsightParams) (map[string]any, error) {
	path, err := requirePath("/insights", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "PATCH", path, insightBody(params), "insight", true)
}
