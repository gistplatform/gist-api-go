package gist

import "context"

// DealLookup selects one deal by external_id.
type DealLookup struct {
	ExternalID any
}

// DealListParams are query options for Deals.List.
type DealListParams struct {
	Page       int
	PerPage    int
	Order      string
	PipelineID int
	StageID    int
	OwnerID    int
	ContactID  int
	CompanyID  int
	Status     string
	Extra      Extra
}

// DealParams are write attributes for Deals.Create and Deals.Update.
type DealParams struct {
	ExternalID       string
	Name             string
	StageID          any
	Description      string
	ClosedWonReason  string
	ClosedLostReason string
	Amount           any
	CloseAt          any
	OwnerID          any
	CompanyID        any
	ContactIDs       []any
	CustomProperties map[string]any
	Extra            Extra
}

func crmDealListQuery(options DealListParams) map[string]any {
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
	if options.PipelineID != 0 {
		typed["pipeline_id"] = options.PipelineID
	}
	if options.StageID != 0 {
		typed["stage_id"] = options.StageID
	}
	if options.OwnerID != 0 {
		typed["owner_id"] = options.OwnerID
	}
	if options.ContactID != 0 {
		typed["contact_id"] = options.ContactID
	}
	if options.CompanyID != 0 {
		typed["company_id"] = options.CompanyID
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	return mergeExtra(options.Extra, typed, nil)
}

func crmDealBody(params DealParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "external_id", params.ExternalID)
	crmAddString(typed, "name", params.Name)
	crmAddValue(typed, "stage_id", params.StageID)
	crmAddString(typed, "description", params.Description)
	crmAddString(typed, "closed_won_reason", params.ClosedWonReason)
	crmAddString(typed, "closed_lost_reason", params.ClosedLostReason)
	crmAddValue(typed, "amount", params.Amount)
	crmAddValue(typed, "close_at", params.CloseAt)
	crmAddValue(typed, "owner_id", params.OwnerID)
	crmAddValue(typed, "company_id", params.CompanyID)
	if params.ContactIDs != nil {
		typed["contact_ids"] = params.ContactIDs
	}
	if params.CustomProperties != nil {
		typed["custom_properties"] = params.CustomProperties
	}
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /deals and returns one Page of deals.
func (d *Deals) List(ctx context.Context, params ...DealListParams) (*Page, error) {
	var options DealListParams
	if len(params) > 0 {
		options = params[0]
	}
	query := crmDealListQuery(options)
	if err := rejectLookupParams(query, []string{"external_id"}, "deals.find_by"); err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: "/deals", query: query}
	return d.transport.listRequest(ctx, spec, "deals")
}

// Find calls GET /deals/:id and returns the unwrapped deal object.
func (d *Deals) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/deals", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return d.transport.objectRequest(ctx, spec, "deal", true)
}

// FindBy calls GET /deals with an external_id query lookup.
func (d *Deals) FindBy(ctx context.Context, lookup DealLookup) (map[string]any, error) {
	if err := requireNotBlank("external_id", lookup.ExternalID); err != nil {
		return nil, err
	}
	if _, text := lookup.ExternalID.(string); !text {
		if _, err := validateID(lookup.ExternalID, "external_id"); err != nil {
			return nil, err
		}
	}
	query := map[string]any{"external_id": lookup.ExternalID}
	spec := requestSpec{method: "GET", path: "/deals", query: query}
	return d.transport.objectRequest(ctx, spec, "deal", true)
}

// Create calls POST /deals and returns the unwrapped deal object.
func (d *Deals) Create(ctx context.Context, params DealParams) (map[string]any, error) {
	return d.writeObject(ctx, "POST", "/deals", crmDealBody(params), "deal", true)
}

// Update calls PATCH /deals/:id and returns the unwrapped deal object.
func (d *Deals) Update(ctx context.Context, id any, params DealParams) (map[string]any, error) {
	path, err := requirePath("/deals", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return d.writeObject(ctx, "PATCH", path, crmDealBody(params), "deal", true)
}

// Delete calls DELETE /deals/:id and returns the unwrapped deal object.
func (d *Deals) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/deals", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return d.transport.objectRequest(ctx, spec, "deal", true)
}
