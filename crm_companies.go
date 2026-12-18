package gist

import "context"

// CompanyLookup selects one company by external_id or domain. Nil fields are
// omitted; non-nil blank strings are rejected locally.
type CompanyLookup struct {
	ExternalID any
	Domain     any
}

// CompanyListParams are query options for Companies.List. Explicit typed
// fields override Extra entries.
type CompanyListParams struct {
	Page    int
	PerPage int
	Order   string
	Extra   Extra
}

// CompanyContactsParams are query options for Companies.Contacts.
type CompanyContactsParams struct {
	Page    int
	PerPage int
	Order   string
	Extra   Extra
}

// CompanyParams are write attributes for Companies.Create and Update.
type CompanyParams struct {
	ExternalID          string
	Domain              string
	Name                string
	OwnerID             any
	WebsiteURL          string
	Industry            string
	PhoneNumber         string
	Address             string
	Address2            string
	City                string
	State               string
	Zip                 string
	Country             string
	Timezone            string
	IsPublic            any
	ProfileImageURL     string
	FacebookCompanyPage string
	LinkedinCompanyPage string
	LinkedinBio         string
	TwitterHandle       string
	AboutUs             string
	NumberOfEmployees   any
	FoundedYear         any
	AnnualRevenue       any
	CustomProperties    map[string]any
	Extra               Extra
}

func crmCompanyLookupQuery(lookup CompanyLookup) (map[string]any, error) {
	if _, ok := lookup.ExternalID.(string); lookup.ExternalID != nil && !ok {
		return nil, &ArgumentError{Message: "external_id must be a string"}
	}
	if _, ok := lookup.Domain.(string); lookup.Domain != nil && !ok {
		return nil, &ArgumentError{Message: "domain must be a string"}
	}
	return requireExactlyOne([]string{"external_id", "domain"}, map[string]any{
		"external_id": lookup.ExternalID,
		"domain":      lookup.Domain,
	})
}

func crmCompanyListQuery(options CompanyListParams) map[string]any {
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

func crmCompanyContactsQuery(options CompanyContactsParams) map[string]any {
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

func crmCompanyBody(params CompanyParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "external_id", params.ExternalID)
	crmAddString(typed, "domain", params.Domain)
	crmAddString(typed, "name", params.Name)
	crmAddValue(typed, "owner_id", params.OwnerID)
	crmAddString(typed, "website_url", params.WebsiteURL)
	crmAddString(typed, "industry", params.Industry)
	crmAddString(typed, "phone_number", params.PhoneNumber)
	crmAddString(typed, "address", params.Address)
	crmAddString(typed, "address2", params.Address2)
	crmAddString(typed, "city", params.City)
	crmAddString(typed, "state", params.State)
	crmAddString(typed, "zip", params.Zip)
	crmAddString(typed, "country", params.Country)
	crmAddString(typed, "timezone", params.Timezone)
	crmAddValue(typed, "is_public", params.IsPublic)
	crmAddString(typed, "profile_image_url", params.ProfileImageURL)
	crmAddString(typed, "facebook_company_page", params.FacebookCompanyPage)
	crmAddString(typed, "linkedin_company_page", params.LinkedinCompanyPage)
	crmAddString(typed, "linkedin_bio", params.LinkedinBio)
	crmAddString(typed, "twitter_handle", params.TwitterHandle)
	crmAddString(typed, "about_us", params.AboutUs)
	crmAddValue(typed, "number_of_employees", params.NumberOfEmployees)
	crmAddValue(typed, "founded_year", params.FoundedYear)
	crmAddValue(typed, "annual_revenue", params.AnnualRevenue)
	if params.CustomProperties != nil {
		typed["custom_properties"] = params.CustomProperties
	}
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /companies and returns one Page of companies.
func (c *Companies) List(ctx context.Context, params ...CompanyListParams) (*Page, error) {
	var options CompanyListParams
	if len(params) > 0 {
		options = params[0]
	}
	query := crmCompanyListQuery(options)
	if err := rejectLookupParams(query, []string{"external_id", "domain"}, "companies.find_by"); err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: "/companies", query: query}
	return c.transport.listRequest(ctx, spec, "companies")
}

// Find calls GET /companies/:id and returns the unwrapped company object.
func (c *Companies) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/companies", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "company", true)
}

// FindBy calls GET /companies with an external_id or domain query lookup.
func (c *Companies) FindBy(ctx context.Context, lookup CompanyLookup) (map[string]any, error) {
	query, err := crmCompanyLookupQuery(lookup)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: "/companies", query: query}
	return c.transport.objectRequest(ctx, spec, "company", true)
}

// Create calls POST /companies and returns the unwrapped company object.
func (c *Companies) Create(ctx context.Context, params CompanyParams) (map[string]any, error) {
	return c.writeObject(ctx, "POST", "/companies", crmCompanyBody(params), "company", true)
}

// Update calls PATCH /companies/:id and returns the unwrapped company object.
func (c *Companies) Update(ctx context.Context, id any, params CompanyParams) (map[string]any, error) {
	path, err := requirePath("/companies", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path, crmCompanyBody(params), "company", true)
}

// Delete calls DELETE /companies/:id and returns the unwrapped company object.
func (c *Companies) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/companies", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return c.transport.objectRequest(ctx, spec, "company", true)
}

// Contacts calls GET /companies/:id/contacts and returns one Page of contacts.
func (c *Companies) Contacts(ctx context.Context, id any, params ...CompanyContactsParams) (*Page, error) {
	path, err := requirePath("/companies", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	var options CompanyContactsParams
	if len(params) > 0 {
		options = params[0]
	}
	spec := requestSpec{
		method: "GET",
		path:   path + "/contacts",
		query:  crmCompanyContactsQuery(options),
	}
	return c.transport.listRequest(ctx, spec, "contacts")
}
