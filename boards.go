package gist

import "context"

// BoardListParams are query options for Boards.List. Page defaults to 1 and
// PerPage defaults to 50 with a maximum of 60. Boards are paging only; use
// Extra for additional or malformed query values, which are sent unchanged for
// the server to validate.
type BoardListParams struct {
	Page    int
	PerPage int
	Extra   Extra
}

// List calls GET /boards and returns one Page of boards with metadata from
// pages. total_count stays on the wire. Server next links preserve paging,
// omit credentials and are followed lazily by NextPage and Pager without
// prefetching.
func (b *Boards) List(ctx context.Context, params ...BoardListParams) (*Page, error) {
	var options BoardListParams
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
	spec := requestSpec{method: "GET", path: "/boards", query: mergeExtra(options.Extra, typed, nil)}
	return b.transport.listRequest(ctx, spec, "boards")
}

// Find calls GET /boards/:id and returns the unwrapped board. The id is
// validated and percent-encoded locally before any request.
func (b *Boards) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/boards", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return b.transport.objectRequest(ctx, spec, "board", true)
}
