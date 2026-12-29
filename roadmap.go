package gist

import "context"

// RoadmapListParams are query options for Roadmap.List. BoardID filters live
// roadmap rows by board, Status filters by roadmap status, Page defaults to 1
// and PerPage defaults to 50 with a maximum of 60. Use Extra for malformed
// values or unknown filters, which are sent unchanged for the server to
// validate.
type RoadmapListParams struct {
	BoardID any
	Status  string
	Page    int
	PerPage int
	Extra   Extra
}

// List calls GET /roadmap and returns one Page of live roadmap posts with
// metadata from pages. total_count stays on the wire. Server next links
// preserve filters, omit credentials and are followed lazily by NextPage and
// Pager without prefetching.
func (r *Roadmap) List(ctx context.Context, params ...RoadmapListParams) (*Page, error) {
	var options RoadmapListParams
	if len(params) > 0 {
		options = params[0]
	}
	typed := make(map[string]any)
	contentSetAny(typed, "board_id", options.BoardID)
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	spec := requestSpec{method: "GET", path: "/roadmap", query: mergeExtra(options.Extra, typed, nil)}
	return r.transport.listRequest(ctx, spec, "roadmap")
}

// Find calls GET /roadmap/:post_id with the public post ID (not the idea ID)
// and returns the unwrapped live post. The post ID is validated and
// percent-encoded locally before any request. Missing, draft or unpublished
// posts return the server's 404 without a draft lookup or fallback.
func (r *Roadmap) Find(ctx context.Context, postID any) (map[string]any, error) {
	path, err := requirePath("/roadmap", pathID{name: "post_id", value: postID})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return r.transport.objectRequest(ctx, spec, "post", true)
}
