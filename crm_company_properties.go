package gist

import "context"

// CompanyPropertyParams are write attributes for CompanyProperties.Create.
type CompanyPropertyParams struct {
	Name        string
	DataType    string
	Description string
	Extra       Extra
}

func crmCompanyPropertyBody(params CompanyPropertyParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "name", params.Name)
	crmAddString(typed, "data_type", params.DataType)
	crmAddString(typed, "description", params.Description)
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /company_properties and returns one Page of properties.
func (c *CompanyProperties) List(ctx context.Context) (*Page, error) {
	spec := requestSpec{method: "GET", path: "/company_properties"}
	return c.transport.listRequest(ctx, spec, "company_properties")
}

// Create calls POST /company_properties and returns the unwrapped property.
func (c *CompanyProperties) Create(ctx context.Context, params CompanyPropertyParams) (map[string]any, error) {
	return c.writeObject(ctx, "POST", "/company_properties", crmCompanyPropertyBody(params), "company_property", true)
}
