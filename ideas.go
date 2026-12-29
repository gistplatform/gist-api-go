package gist

import "context"

// IdeaListParams are query options for Ideas.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted. Q searches titles and
// descriptions, Status filters by idea status, Page defaults to 1 and PerPage
// defaults to 50 with a maximum of 60.
type IdeaListParams struct {
	Q       string
	Status  string
	Page    int
	PerPage int
	Extra   Extra
}

// IdeaParams are the flat attributes for Ideas.Create and Ideas.Update. Extra
// is merged first, typed fields override it, and values are passed through
// literally. Description is a pointer so explicit empty strings are sent; use
// Extra to send explicit JSON null, such as {"description": nil} to clear a
// description on update. Omitting Description preserves it on update.
type IdeaParams struct {
	Title       string
	Description *string
	Extra       Extra
}

// IdeaStatusParams are the attributes for Ideas.StatusPreview and
// Ideas.ChangeStatus. Status is the target idea status. UpdateBoth is a
// pointer so explicit false is sent and preserved. Review is the caller-approved
// review string returned by StatusPreview and required by ChangeStatus; the
// SDK never injects a post version, applies a preview, refreshes a review or
// resubmits a conflicting change.
type IdeaStatusParams struct {
	Status     string
	UpdateBoth *bool
	Review     string
	Extra      Extra
}

func ideaBody(params IdeaParams) map[string]any {
	typed := make(map[string]any)
	if params.Title != "" {
		typed["title"] = params.Title
	}
	contentSetString(typed, "description", params.Description)
	return mergeExtra(params.Extra, typed, nil)
}

func ideaStatusBody(params IdeaStatusParams) map[string]any {
	typed := make(map[string]any)
	if params.Status != "" {
		typed["status"] = params.Status
	}
	contentSetBool(typed, "update_both", params.UpdateBoth)
	if params.Review != "" {
		typed["review"] = params.Review
	}
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /ideas and returns one Page of ideas. Server next links
// preserve the query filters; an empty or blank ideas page ends iteration.
func (i *Ideas) List(ctx context.Context, params ...IdeaListParams) (*Page, error) {
	var options IdeaListParams
	if len(params) > 0 {
		options = params[0]
	}
	typed := make(map[string]any)
	if options.Q != "" {
		typed["q"] = options.Q
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	spec := requestSpec{method: "GET", path: "/ideas", query: mergeExtra(options.Extra, typed, nil)}
	return i.transport.listRequest(ctx, spec, "ideas")
}

// Find calls GET /ideas/:id and returns the unwrapped idea. The id is an idea
// ID, not a linked post ID.
func (i *Ideas) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/ideas", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return i.transport.objectRequest(ctx, spec, "idea", true)
}

// Create calls POST /ideas and returns the unwrapped idea. It never publishes a
// post.
func (i *Ideas) Create(ctx context.Context, params IdeaParams) (map[string]any, error) {
	return i.writeObject(ctx, "POST", "/ideas", ideaBody(params), "idea", true)
}

// Update calls PATCH /ideas/:id and returns the unwrapped idea. Omitted fields
// are preserved; explicit null in Extra clears a description where permitted.
func (i *Ideas) Update(ctx context.Context, id any, params IdeaParams) (map[string]any, error) {
	path, err := requirePath("/ideas", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "PATCH", path, ideaBody(params), "idea", true)
}

// StatusPreview calls POST /ideas/:id/status_preview and returns the unwrapped
// preview without writing. The preview includes a review token for a later
// explicit Ideas.ChangeStatus call; callers must present the preview and obtain
// approval before submitting it.
func (i *Ideas) StatusPreview(ctx context.Context, id any, params IdeaStatusParams) (map[string]any, error) {
	base, err := requirePath("/ideas", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "POST", base+"/status_preview", ideaStatusBody(params), "preview", true)
}

// ChangeStatus calls POST /ideas/:id/change_status with a caller-supplied
// review from the prior preview and returns the unwrapped updated idea. A
// stale or mismatched review returns a 409 APIError; the SDK never refreshes
// the preview or resubmits the change.
func (i *Ideas) ChangeStatus(ctx context.Context, id any, params IdeaStatusParams) (map[string]any, error) {
	base, err := requirePath("/ideas", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return i.writeObject(ctx, "POST", base+"/change_status", ideaStatusBody(params), "idea", true)
}
