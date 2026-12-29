package gist

import "context"

// NewsItemListParams are query options for NewsItems.List. Explicit typed
// fields override Extra entries; nil Extra values are omitted.
type NewsItemListParams struct {
	Page    int
	PerPage int
	Status  string
	Label   string
	OrderBy string
	Order   string
	Extra   Extra
}

// NewsItemParams are the open news item attributes for NewsItems.Create and
// NewsItems.Update. Extra is merged first, typed fields override it, and
// nested values are passed through literally. Use Extra to send explicit JSON
// null for nullable fields.
type NewsItemParams struct {
	AuthorID         any
	Status           *string
	Translations     map[string]any
	Labels           []string
	IsPinned         *bool
	SendAsPost       *bool
	ReactionsEnabled *bool
	DeliverSilently  *bool
	ScheduledAt      any
	ExpirationAt     any
	PublishedAt      any
	CoverImageURL    *string
	Extra            Extra
}

// NewsItemShippingPreviewParams are the flat attributes for
// NewsItems.ShippingPreview. IdeaIDs is an ordered slice passed through
// literally without business validation, so duplicates, counts and malformed
// values are left to the server. ShipPostsOnPublish is a pointer so explicit
// false is sent and preserved while nil omits the field. Extra is merged first,
// typed fields override it, and shipping_review is rejected locally before any
// request. The SDK never publishes or creates a news item.
type NewsItemShippingPreviewParams struct {
	IdeaIDs            []any
	ShipPostsOnPublish *bool
	Extra              Extra
}

func newsItemShippingPreviewBody(params NewsItemShippingPreviewParams) (map[string]any, error) {
	if _, exists := params.Extra["shipping_review"]; exists {
		return nil, &ArgumentError{Message: "shipping_review is not accepted"}
	}
	typed := make(map[string]any)
	if params.IdeaIDs != nil {
		typed["idea_ids"] = params.IdeaIDs
	}
	contentSetBool(typed, "ship_posts_on_publish", params.ShipPostsOnPublish)
	return mergeExtra(params.Extra, typed, nil), nil
}

func newsItemBody(params NewsItemParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "author_id", params.AuthorID)
	contentSetString(typed, "status", params.Status)
	if params.Translations != nil {
		typed["translations"] = params.Translations
	}
	contentSetStrings(typed, "labels", params.Labels)
	contentSetBool(typed, "is_pinned", params.IsPinned)
	contentSetBool(typed, "send_as_post", params.SendAsPost)
	contentSetBool(typed, "reactions_enabled", params.ReactionsEnabled)
	contentSetBool(typed, "deliver_silently", params.DeliverSilently)
	contentSetAny(typed, "scheduled_at", params.ScheduledAt)
	contentSetAny(typed, "expiration_at", params.ExpirationAt)
	contentSetAny(typed, "published_at", params.PublishedAt)
	contentSetString(typed, "cover_image_url", params.CoverImageURL)
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /news_centers and returns one Page of news centers.
func (n *NewsCenters) List(ctx context.Context) (*Page, error) {
	spec := requestSpec{method: "GET", path: "/news_centers"}
	return n.transport.listRequest(ctx, spec, "news_centers")
}

// Find calls GET /news_centers/:id and returns the unwrapped news center.
func (n *NewsCenters) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/news_centers", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return n.transport.objectRequest(ctx, spec, "news_center", true)
}

// List calls GET /news_centers/:news_center_id/news_items and returns one Page
// of news items.
func (n *NewsItems) List(ctx context.Context, newsCenterID any, params ...NewsItemListParams) (*Page, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	var options NewsItemListParams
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
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.Label != "" {
		typed["label"] = options.Label
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	spec := requestSpec{
		method: "GET",
		path:   base + "/news_items",
		query:  mergeExtra(options.Extra, typed, nil),
	}
	return n.transport.listRequest(ctx, spec, "news_items")
}

// Find calls GET /news_centers/:news_center_id/news_items/:id and returns the
// unwrapped news item.
func (n *NewsItems) Find(ctx context.Context, newsCenterID, id any) (map[string]any, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/news_items", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return n.transport.objectRequest(ctx, spec, "news_item", true)
}

// Create calls POST /news_centers/:news_center_id/news_items and returns the
// unwrapped news item.
func (n *NewsItems) Create(ctx context.Context, newsCenterID any, params NewsItemParams) (map[string]any, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	return n.writeObject(ctx, "POST", base+"/news_items", newsItemBody(params), "news_item", true)
}

// Update calls PATCH /news_centers/:news_center_id/news_items/:id and returns
// the unwrapped news item.
func (n *NewsItems) Update(ctx context.Context, newsCenterID, id any, params NewsItemParams) (map[string]any, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/news_items", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return n.writeObject(ctx, "PATCH", path, newsItemBody(params), "news_item", true)
}

// ShippingPreview calls
// POST /news_centers/:news_center_id/news_items/shipping_preview with ordered
// idea IDs and optional ship_posts_on_publish and returns the unwrapped preview
// without publishing or creating a news item. Only the news center slug ID is
// in the path; there is no news item ID, and shipping_review is rejected locally
// and never sent. The SDK leaves business validation to the server, makes no
// follow-up request, and retries only 429 and pre-connection failures.
func (n *NewsItems) ShippingPreview(ctx context.Context, newsCenterID any, params NewsItemShippingPreviewParams) (map[string]any, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	body, err := newsItemShippingPreviewBody(params)
	if err != nil {
		return nil, err
	}
	return n.writeObject(ctx, "POST", base+"/news_items/shipping_preview", body, "preview", true)
}

// Delete calls DELETE /news_centers/:news_center_id/news_items/:id and returns
// the whole response body.
func (n *NewsItems) Delete(ctx context.Context, newsCenterID, id any) (map[string]any, error) {
	base, err := requirePath("/news_centers", pathID{name: "news_center_id", value: newsCenterID})
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/news_items", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return n.transport.objectRequest(ctx, spec, "message", false)
}
