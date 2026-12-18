package gist

import "context"

// NoteListParams are query options for ContactNotes.List and
// CompanyNotes.List.
type NoteListParams struct {
	Page    int
	PerPage int
	Order   string
	Extra   Extra
}

// NoteParams are write attributes for note Create and Update.
type NoteParams struct {
	Content     string
	AuthorID    any
	UpdatedByID any
	Extra       Extra
}

func crmNoteListQuery(options NoteListParams) map[string]any {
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
	return mergeExtra(options.Extra, typed, nil)
}

func crmNoteBody(params NoteParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "content", params.Content)
	crmAddValue(typed, "author_id", params.AuthorID)
	crmAddValue(typed, "updated_by_id", params.UpdatedByID)
	return mergeExtra(params.Extra, typed, nil)
}

func (n *Notes) parentName() string {
	if n.parent == "contacts" {
		return "contact_id"
	}
	return "company_id"
}

func (n *Notes) parentPath(parentID any) (string, error) {
	return requirePath("/"+n.parent, pathID{name: n.parentName(), value: parentID})
}

func (n *Notes) notePath(parentID, id any) (string, error) {
	parentPath, err := n.parentPath(parentID)
	if err != nil {
		return "", err
	}
	return requirePath(parentPath+"/notes", pathID{name: "id", value: id})
}

// List calls GET /{contacts|companies}/:parent_id/notes and returns a Page.
func (n *Notes) List(ctx context.Context, parentID any, params ...NoteListParams) (*Page, error) {
	path, err := n.parentPath(parentID)
	if err != nil {
		return nil, err
	}
	var options NoteListParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   path + "/notes",
		query:  crmNoteListQuery(options),
	}
	return n.transport.listRequest(ctx, spec, "notes")
}

// Find calls GET /{contacts|companies}/:parent_id/notes/:id and unwraps note.
func (n *Notes) Find(ctx context.Context, parentID, id any) (map[string]any, error) {
	path, err := n.notePath(parentID, id)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return n.transport.objectRequest(ctx, spec, "note", true)
}

// Create calls POST /{contacts|companies}/:parent_id/notes and unwraps note.
func (n *Notes) Create(ctx context.Context, parentID any, params NoteParams) (map[string]any, error) {
	path, err := n.parentPath(parentID)
	if err != nil {
		return nil, err
	}
	return n.writeObject(ctx, "POST", path+"/notes", crmNoteBody(params), "note", true)
}

// Update calls PATCH /{contacts|companies}/:parent_id/notes/:id.
func (n *Notes) Update(ctx context.Context, parentID, id any, params NoteParams) (map[string]any, error) {
	path, err := n.notePath(parentID, id)
	if err != nil {
		return nil, err
	}
	return n.writeObject(ctx, "PATCH", path, crmNoteBody(params), "note", true)
}

// Delete calls DELETE /{contacts|companies}/:parent_id/notes/:id.
func (n *Notes) Delete(ctx context.Context, parentID, id any) (map[string]any, error) {
	path, err := n.notePath(parentID, id)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return n.transport.objectRequest(ctx, spec, "note", true)
}
