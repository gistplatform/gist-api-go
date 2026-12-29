package gist

import "context"

// CollectionListParams are query options for Collections.List.
type CollectionListParams struct {
	Page    int
	PerPage int
	Order   string
	OrderBy string
	Extra   Extra
}

// CollectionParams are the open collection attributes for Collections.Create
// and Collections.Update. Extra is merged first, typed fields override it, and
// nested values are passed through literally. Use Extra to send explicit JSON
// null.
type CollectionParams struct {
	Translations       map[string]any
	ParentCollectionID *string
	Extra              Extra
}

func collectionBody(params CollectionParams) map[string]any {
	typed := make(map[string]any)
	if params.Translations != nil {
		typed["translations"] = params.Translations
	}
	contentSetString(typed, "parent_collection_id", params.ParentCollectionID)
	return mergeExtra(params.Extra, typed, nil)
}

// CollectionContentsListParams are query options for Collections.Contents.
// Explicit typed fields override Extra entries; nil Extra values are omitted.
type CollectionContentsListParams struct {
	Language string
	Page     int
	PerPage  int
	Extra    Extra
}

// CollectionContentsParams are the update attributes for
// Collections.UpdateContents. Order, Move and Remove accept mixed string and
// object entries and are passed through unchanged; Position is sent only when
// non-nil. Extra is merged first, typed fields override it, and no business
// validation is performed locally.
type CollectionContentsParams struct {
	Order    []any
	Move     []any
	Remove   []any
	Position *int
	Extra    Extra
}

// List calls GET /collections and returns one Page of collections.
func (c *Collections) List(ctx context.Context, params ...CollectionListParams) (*Page, error) {
	var options CollectionListParams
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
	spec := requestSpec{method: "GET", path: "/collections", query: mergeExtra(options.Extra, typed, nil)}
	return c.transport.listRequest(ctx, spec, "collections")
}

// Find calls GET /collections/:id and returns the unwrapped collection object.
func (c *Collections) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/collections", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "collection", true)
}

// Create calls POST /collections and returns the unwrapped collection object.
func (c *Collections) Create(ctx context.Context, params CollectionParams) (map[string]any, error) {
	return c.writeObject(ctx, "POST", "/collections", collectionBody(params), "collection", true)
}

// Update calls PATCH /collections/:id and returns the unwrapped collection
// object.
func (c *Collections) Update(ctx context.Context, id any, params CollectionParams) (map[string]any, error) {
	path, err := requirePath("/collections", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path, collectionBody(params), "collection", true)
}

// Delete calls DELETE /collections/:id and returns the whole response body.
func (c *Collections) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/collections", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return c.transport.objectRequest(ctx, spec, "message", false)
}

// Contents calls GET /collections/:collection_id/contents and returns one Page
// of items with metadata from page.
func (c *Collections) Contents(ctx context.Context, collectionID any, params ...CollectionContentsListParams) (*Page, error) {
	base, err := requirePath("/collections", pathID{name: "collection_id", value: collectionID})
	if err != nil {
		return nil, err
	}
	var options CollectionContentsListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   base + "/contents",
		query:  contentsListQuery(options.Language, options.Page, options.PerPage, options.Extra),
	}
	return c.transport.listRequest(ctx, spec, "items")
}

// UpdateContents calls PATCH /collections/:collection_id/contents and returns
// the whole response body when the success marker is present.
func (c *Collections) UpdateContents(ctx context.Context, collectionID any, params CollectionContentsParams) (map[string]any, error) {
	base, err := requirePath("/collections", pathID{name: "collection_id", value: collectionID})
	if err != nil {
		return nil, err
	}
	body := contentsUpdateBody(params.Extra, params.Order, params.Move, params.Remove, params.Position)
	return c.writeObject(ctx, "PATCH", base+"/contents", body, "success", false)
}
