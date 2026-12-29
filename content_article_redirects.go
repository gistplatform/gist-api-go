package gist

import "context"

// ArticleRedirectListParams are query options for ArticleRedirects.List.
// Explicit typed fields override Extra entries; nil Extra values are omitted.
type ArticleRedirectListParams struct {
	Locale  string
	Q       string
	Page    int
	PerPage int
	Extra   Extra
}

// ArticleRedirectParams are the open redirect attributes for
// ArticleRedirects.Create and ArticleRedirects.Update. Extra is merged first,
// typed fields override it, and nested values are passed through literally.
// Use Extra to send explicit JSON null.
type ArticleRedirectParams struct {
	FromURL    string
	Locale     string
	TargetType string
	TargetID   any
	Anchor     *string
	Extra      Extra
}

func articleRedirectBody(params ArticleRedirectParams) map[string]any {
	typed := make(map[string]any)
	if params.FromURL != "" {
		typed["from_url"] = params.FromURL
	}
	if params.Locale != "" {
		typed["locale"] = params.Locale
	}
	if params.TargetType != "" {
		typed["target_type"] = params.TargetType
	}
	contentSetAny(typed, "target_id", params.TargetID)
	contentSetString(typed, "anchor", params.Anchor)
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /article_redirects and returns one Page of redirects.
func (a *ArticleRedirects) List(ctx context.Context, params ...ArticleRedirectListParams) (*Page, error) {
	var options ArticleRedirectListParams
	if len(params) > 0 {
		options = params[0]
	}
	typed := make(map[string]any)
	if options.Locale != "" {
		typed["locale"] = options.Locale
	}
	if options.Q != "" {
		typed["q"] = options.Q
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	spec := requestSpec{method: "GET", path: "/article_redirects", query: mergeExtra(options.Extra, typed, nil)}
	return a.transport.listRequest(ctx, spec, "redirects")
}

// Find calls GET /article_redirects/:id and returns the unwrapped redirect.
func (a *ArticleRedirects) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/article_redirects", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return a.transport.objectRequest(ctx, spec, "redirect", true)
}

// Create calls POST /article_redirects and returns the unwrapped redirect.
func (a *ArticleRedirects) Create(ctx context.Context, params ArticleRedirectParams) (map[string]any, error) {
	return a.writeObject(ctx, "POST", "/article_redirects", articleRedirectBody(params), "redirect", true)
}

// Update calls PATCH /article_redirects/:id and returns the unwrapped redirect.
func (a *ArticleRedirects) Update(ctx context.Context, id any, params ArticleRedirectParams) (map[string]any, error) {
	path, err := requirePath("/article_redirects", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return a.writeObject(ctx, "PATCH", path, articleRedirectBody(params), "redirect", true)
}

// Delete calls DELETE /article_redirects/:id and returns the whole response
// body.
func (a *ArticleRedirects) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/article_redirects", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return a.transport.objectRequest(ctx, spec, "deleted", false)
}
