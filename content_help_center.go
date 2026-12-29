package gist

import "context"

// HelpCenterContentsListParams are query options for HelpCenter.Contents.
// Explicit typed fields override Extra entries; nil Extra values are omitted.
type HelpCenterContentsListParams struct {
	Language string
	Page     int
	PerPage  int
	Extra    Extra
}

// HelpCenterContentsParams are the update attributes for
// HelpCenter.UpdateContents. Order, Move and Remove accept mixed string and
// object entries and are passed through unchanged; Position is sent only when
// non-nil. Extra is merged first, typed fields override it, and no business
// validation is performed locally.
type HelpCenterContentsParams struct {
	Order    []any
	Move     []any
	Remove   []any
	Position *int
	Extra    Extra
}

// Contents calls GET /help_center/contents and returns one Page of home items
// with metadata from page.
func (h *HelpCenter) Contents(ctx context.Context, params ...HelpCenterContentsListParams) (*Page, error) {
	var options HelpCenterContentsListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   "/help_center/contents",
		query:  contentsListQuery(options.Language, options.Page, options.PerPage, options.Extra),
	}
	return h.transport.listRequest(ctx, spec, "items")
}

// UpdateContents calls PATCH /help_center/contents and returns the whole
// response body when the success marker is present.
func (h *HelpCenter) UpdateContents(ctx context.Context, params HelpCenterContentsParams) (map[string]any, error) {
	body := contentsUpdateBody(params.Extra, params.Order, params.Move, params.Remove, params.Position)
	return h.writeObject(ctx, "PATCH", "/help_center/contents", body, "success", false)
}
