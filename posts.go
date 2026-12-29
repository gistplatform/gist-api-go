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
// Create sends only IdeaID (the server rejects extra keys). Update sends the
// complete draft with Title, BodyHTML, BoardID, AssigneeID and Version; use
// Extra for explicit JSON null, such as {"board_id": nil, "assignee_id": nil}
// to clear the board or assignee while preserving both keys. The SDK performs
// no business validation, never turns a duplicate conflict into an update and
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
// unwrapped updated post envelope. Explicit nulls supplied in Extra for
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
