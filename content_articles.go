package gist

import "context"

// ArticleListParams are query options for Articles.List. Explicit typed fields
// override Extra entries; nil Extra values are omitted by query encoding.
type ArticleListParams struct {
	Page         int
	PerPage      int
	Order        string
	OrderBy      string
	Status       string
	CollectionID string
	AuthorID     int
	Extra        Extra
}

// ArticleSearchParams are query options for Articles.Search. Explicit typed
// fields override Extra entries; nil Extra values are omitted.
type ArticleSearchParams struct {
	SearchText string
	Language   string
	Page       int
	PerPage    int
	Order      string
	OrderBy    string
	Extra      Extra
}

// ArticleParams are the open article attributes for Articles.Create and
// Articles.Update. Extra is merged first, typed fields override it, and nested
// values are passed through literally. Use Extra to send explicit JSON null.
type ArticleParams struct {
	Translations map[string]any
	ParentID     *string
	SecondaryIDs []string
	Extra        Extra
}

func articleBody(params ArticleParams) map[string]any {
	typed := make(map[string]any)
	if params.Translations != nil {
		typed["translations"] = params.Translations
	}
	contentSetString(typed, "parent_id", params.ParentID)
	contentSetStrings(typed, "secondary_ids", params.SecondaryIDs)
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /articles and returns one Page of articles.
func (a *Articles) List(ctx context.Context, params ...ArticleListParams) (*Page, error) {
	var options ArticleListParams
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
	if options.CollectionID != "" {
		typed["collection_id"] = options.CollectionID
	}
	if options.AuthorID != 0 {
		typed["author_id"] = options.AuthorID
	}
	spec := requestSpec{method: "GET", path: "/articles", query: mergeExtra(options.Extra, typed, nil)}
	return a.transport.listRequest(ctx, spec, "articles")
}

// Find calls GET /articles/:id and returns the unwrapped article object.
func (a *Articles) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/articles", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return a.transport.objectRequest(ctx, spec, "article", true)
}

// Create calls POST /articles and returns the unwrapped article object.
func (a *Articles) Create(ctx context.Context, params ArticleParams) (map[string]any, error) {
	return a.writeObject(ctx, "POST", "/articles", articleBody(params), "article", true)
}

// Update calls PATCH /articles/:id and returns the unwrapped article object.
func (a *Articles) Update(ctx context.Context, id any, params ArticleParams) (map[string]any, error) {
	path, err := requirePath("/articles", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return a.writeObject(ctx, "PATCH", path, articleBody(params), "article", true)
}

// Delete calls DELETE /articles/:id and returns the whole response body.
func (a *Articles) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/articles", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return a.transport.objectRequest(ctx, spec, "message", false)
}

// Search calls GET /articles/search and returns one Page of articles.
func (a *Articles) Search(ctx context.Context, params ...ArticleSearchParams) (*Page, error) {
	var options ArticleSearchParams
	if len(params) > 0 {
		options = params[0]
	}
	typed := make(map[string]any)
	if options.SearchText != "" {
		typed["search_text"] = options.SearchText
	}
	if options.Language != "" {
		typed["language"] = options.Language
	}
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
	spec := requestSpec{method: "GET", path: "/articles/search", query: mergeExtra(options.Extra, typed, nil)}
	return a.transport.listRequest(ctx, spec, "articles")
}

// Settings calls GET /articles/settings and returns the unwrapped
// knowledgebase_setting object.
func (a *Articles) Settings(ctx context.Context) (map[string]any, error) {
	spec := requestSpec{method: "GET", path: "/articles/settings"}
	return a.transport.objectRequest(ctx, spec, "knowledgebase_setting", true)
}
