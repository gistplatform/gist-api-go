package gist

import "context"

// PostListParams are query options for Posts.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted. State filters by
// draft, published or unpublished, IdeaID filters by idea ID, Page defaults to
// 1 and PerPage defaults to 50 with a maximum of 60. Use Extra for malformed
// values or unknown filters, which are sent unchanged for the server to
// validate.
type PostListParams struct {
	State   string
	IdeaID  any
	Page    int
	PerPage int
	Extra   Extra
}

// PostParams are the flat attributes for Posts.Create and Posts.Update. Extra
// is merged first, typed fields override it, and values pass through literally.
// Non-pointer empty strings are omitted, so pass Extra{"body_html": ""} to
// send an explicit empty body_html in the complete draft on Update. Create
// sends only IdeaID (the server rejects extra keys). Update sends the complete
// draft with Title, BodyHTML, BoardID, AssigneeID and Version; use Extra for
// explicit JSON null, such as {"board_id": nil, "assignee_id": nil} to clear
// the board or assignee while preserving both keys. The SDK performs no
// business validation, never turns a duplicate conflict into an update and
// never publishes, previews or polls.
type PostParams struct {
	IdeaID     any
	Title      string
	BodyHTML   string
	BoardID    any
	AssigneeID any
	Version    any
	Extra      Extra
}

// PostPreviewParams are the flat attributes for Posts.Preview: Version is the
// current post version and Status is the target idea/publication status. Extra
// is merged first, typed fields override it and values pass through literally.
// The SDK performs no business validation and never infers a version, status or
// approval.
type PostPreviewParams struct {
	Version any
	Status  string
	Extra   Extra
}

// PostPublishParams are the flat attributes for Posts.Publish: Version, Status
// and the caller-approved Review returned by Posts.Preview. The SDK never
// infers, previews, refreshes or resubmits a review.
type PostPublishParams struct {
	Version any
	Status  string
	Review  string
	Extra   Extra
}

// PostUnpublishParams are the flat attributes for Posts.Unpublish: only
// Version is sent. Extra merges arbitrary keys for the server to validate.
type PostUnpublishParams struct {
	Version any
	Extra   Extra
}

// PostStatusParams are the flat attributes for Posts.StatusPreview and
// Posts.ChangeStatus. Version is the current post version, Status the target
// idea status and UpdateBoth is a pointer so explicit false is sent and
// preserved while nil omits the field. Review is the caller-approved review
// returned by StatusPreview and required by ChangeStatus; the SDK never
// infers, refreshes or resubmits it.
type PostStatusParams struct {
	Version    any
	Status     string
	UpdateBoth *bool
	Review     string
	Extra      Extra
}

func postListQuery(options PostListParams) map[string]any {
	typed := make(map[string]any)
	if options.State != "" {
		typed["state"] = options.State
	}
	contentSetAny(typed, "idea_id", options.IdeaID)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	return mergeExtra(options.Extra, typed, nil)
}

func postBody(params PostParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "idea_id", params.IdeaID)
	crmAddString(typed, "title", params.Title)
	crmAddString(typed, "body_html", params.BodyHTML)
	contentSetAny(typed, "board_id", params.BoardID)
	contentSetAny(typed, "assignee_id", params.AssigneeID)
	contentSetAny(typed, "version", params.Version)
	return mergeExtra(params.Extra, typed, nil)
}

func postPreviewBody(params PostPreviewParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "version", params.Version)
	if params.Status != "" {
		typed["status"] = params.Status
	}
	return mergeExtra(params.Extra, typed, nil)
}

func postPublishBody(params PostPublishParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "version", params.Version)
	if params.Status != "" {
		typed["status"] = params.Status
	}
	if params.Review != "" {
		typed["review"] = params.Review
	}
	return mergeExtra(params.Extra, typed, nil)
}

func postUnpublishBody(params PostUnpublishParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "version", params.Version)
	return mergeExtra(params.Extra, typed, nil)
}

func postStatusBody(params PostStatusParams) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "version", params.Version)
	if params.Status != "" {
		typed["status"] = params.Status
	}
	contentSetBool(typed, "update_both", params.UpdateBoth)
	if params.Review != "" {
		typed["review"] = params.Review
	}
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /posts and returns one Page of private posts with metadata
// from pages. Records come from posts and metadata from pages; total_count
// stays on the wire outside the Page. Server next links preserve state and
// idea_id filters, omit credentials and are followed lazily by NextPage and
// Pager without prefetching. Every call requires publish_feedback or a full
// workspace API key; read-only keys get HTTP 403 PermissionError even on GET.
func (p *Posts) List(ctx context.Context, params ...PostListParams) (*Page, error) {
	var options PostListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{method: "GET", path: "/posts", query: postListQuery(options)}
	return p.transport.listRequest(ctx, spec, "posts")
}

// Find calls GET /posts/:id and returns the unwrapped post envelope preserving
// draft and live payloads, version and unknown fields. The id is validated and
// percent-encoded locally before any request. Every call requires
// publish_feedback or a full workspace API key; read-only keys get HTTP 403
// PermissionError even on GET.
func (p *Posts) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return p.transport.objectRequest(ctx, spec, "post", true)
}

// Create calls POST /posts with flat attributes and returns the unwrapped
// draft post envelope. A duplicate current post for the idea returns plain
// *APIError with status 409 and is never retried or turned into an update.
// The SDK never publishes or chains another request.
func (p *Posts) Create(ctx context.Context, params PostParams) (map[string]any, error) {
	return p.writeObject(ctx, "POST", "/posts", postBody(params), "post", true)
}

// Update calls PATCH /posts/:id with the complete flat draft and returns the
// unwrapped updated post envelope. Because BodyHTML is a non-pointer string,
// an empty value is omitted; supply Extra{"body_html": ""} to send an explicit
// empty body_html in the full draft. Explicit nulls supplied in Extra for
// board_id and assignee_id are preserved in the JSON body. A stale or
// mismatched version returns plain *APIError with status 409; writes are never
// retried after uncertain delivery, read timeout, reset or 5xx.
func (p *Posts) Update(ctx context.Context, id any, params PostParams) (map[string]any, error) {
	path, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "PATCH", path, postBody(params), "post", true)
}

// Preview calls POST /posts/:id/preview with the flat version and status
// attributes and returns the unwrapped preview without writing. The preview
// includes the post snapshot and caller-owned review; callers must inspect it
// and obtain explicit human approval before calling Publish with the same
// version and status. The SDK never publishes, chains requests or infers
// approval.
func (p *Posts) Preview(ctx context.Context, id any, params PostPreviewParams) (map[string]any, error) {
	base, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/preview", postPreviewBody(params), "preview", true)
}

// Publish calls POST /posts/:id/publish with the flat version, status and
// caller-approved review from Preview and returns the unwrapped published post
// envelope. A stale or mismatched review or version returns plain *APIError
// with status 409; writes are never retried after uncertain delivery, read
// timeout, reset or 5xx and the SDK never refreshes the preview.
func (p *Posts) Publish(ctx context.Context, id any, params PostPublishParams) (map[string]any, error) {
	base, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/publish", postPublishBody(params), "post", true)
}

// Unpublish calls POST /posts/:id/unpublish with only the flat version and
// returns the unwrapped post envelope. Status, review or extra keys are sent
// only through Extra and rejected by the server; writes are never retried after
// uncertain delivery, read timeout, reset or 5xx.
func (p *Posts) Unpublish(ctx context.Context, id any, params PostUnpublishParams) (map[string]any, error) {
	base, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/unpublish", postUnpublishBody(params), "post", true)
}

// StatusPreview calls POST /posts/:id/status_preview with the flat version,
// status and optional strict boolean update_both and returns the unwrapped
// preview without writing. Explicit false update_both is preserved and never
// omitted or defaulted. Callers must inspect the preview and obtain explicit
// human approval before calling ChangeStatus with the same version, status and
// update_both and the returned review.
func (p *Posts) StatusPreview(ctx context.Context, id any, params PostStatusParams) (map[string]any, error) {
	base, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/status_preview", postStatusBody(params), "preview", true)
}

// ChangeStatus calls POST /posts/:id/change_status with the flat version,
// status, optional strict boolean update_both and caller-approved review from
// StatusPreview and returns the unwrapped updated post envelope. A stale or
// mismatched review or version returns plain *APIError with status 409; the
// SDK never infers a review or version, refreshes the preview or resubmits the
// change.
func (p *Posts) ChangeStatus(ctx context.Context, id any, params PostStatusParams) (map[string]any, error) {
	base, err := requirePath("/posts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/change_status", postStatusBody(params), "post", true)
}
