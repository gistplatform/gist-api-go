package gist

import "context"

// ContactListParams are query options for Contacts.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted by query encoding.
type ContactListParams struct {
	Page         int
	PerPage      int
	Order        string
	OrderBy      string
	Status       string
	CreatedSince int
	TagID        int
	SegmentID    int
	FormID       int
	CampaignID   int
	EmailLike    string
	SearchUserID string
	SearchEmail  string
	Email        string
	UserID       any
	Extra        Extra
}

// Find calls GET /contacts/:id and returns the unwrapped contact object.
func (c *Contacts) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/contacts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "contact", true)
}

// List calls GET /contacts and returns one Page of contacts.
func (c *Contacts) List(ctx context.Context, params ...ContactListParams) (*Page, error) {
	var options ContactListParams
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
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.CreatedSince != 0 {
		typed["created_since"] = options.CreatedSince
	}
	if options.TagID != 0 {
		typed["tag_id"] = options.TagID
	}
	if options.SegmentID != 0 {
		typed["segment_id"] = options.SegmentID
	}
	if options.FormID != 0 {
		typed["form_id"] = options.FormID
	}
	if options.CampaignID != 0 {
		typed["campaign_id"] = options.CampaignID
	}
	if options.EmailLike != "" {
		typed["email_like"] = options.EmailLike
	}
	if options.SearchUserID != "" {
		typed["search_user_id"] = options.SearchUserID
	}
	if options.SearchEmail != "" {
		typed["search_email"] = options.SearchEmail
	}
	if options.Email != "" {
		typed["email"] = options.Email
	}
	if options.UserID != nil {
		typed["user_id"] = options.UserID
	}
	query := mergeExtra(options.Extra, typed, nil)
	spec := requestSpec{method: "GET", path: "/contacts", query: query}
	return c.transport.listRequest(ctx, spec, "contacts")
}
