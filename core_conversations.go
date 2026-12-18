package gist

import (
	"context"
	"encoding/json"
)

// ConversationSearchParams are query options for Conversations.Search.
type ConversationSearchParams struct {
	Page          int
	PerPage       int
	Order         string
	OrderBy       string
	Sort          string
	Status        string
	UpdatedSince  int64
	CreatedSince  int64
	StartingAfter string
	Extra         Extra
}

// Search calls POST /conversations/search and returns one Page of conversations.
func (c *Conversations) Search(ctx context.Context, filterQuery any, params ...ConversationSearchParams) (*Page, error) {
	var options ConversationSearchParams
	if len(params) > 0 {
		options = params[0]
	}
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Sort != "" {
		typed["sort"] = options.Sort
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.UpdatedSince != 0 {
		typed["updated_since"] = options.UpdatedSince
	}
	if options.CreatedSince != 0 {
		typed["created_since"] = options.CreatedSince
	}
	if options.StartingAfter != "" {
		typed["starting_after"] = options.StartingAfter
	}
	query := mergeExtra(options.Extra, typed, nil)
	if isNilValue(filterQuery) {
		filterQuery = []any{}
	}
	bodyJSON, err := json.Marshal(map[string]any{"filter_query": filterQuery})
	if err != nil {
		return nil, &ArgumentError{Message: "filter_query must be JSON serializable"}
	}
	spec := requestSpec{
		method:   "POST",
		path:     "/conversations/search",
		query:    query,
		bodyJSON: bodyJSON,
		hasBody:  true,
	}
	return c.transport.listRequest(ctx, spec, "conversations")
}
