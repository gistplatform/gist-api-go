package gist

import (
	"context"
	"encoding/json"
	"reflect"
)

// ContactLookup selects one contact by email or user_id. Nil fields are
// omitted; non-nil blank strings are rejected locally.
type ContactLookup struct {
	Email  any
	UserID any
}

// ContactParams are write attributes for Contacts.Create. Extra entries are
// sent first, explicitly supplied typed fields override them, and explicit
// values (including zero, false and null via Extra) are preserved.
type ContactParams struct {
	ID                     any
	UserID                 any
	Email                  string
	Name                   string
	FullName               string
	FirstName              string
	LastName               string
	Salutation             string
	JobTitle               string
	CompanyName            string
	WebsiteURL             string
	Phone                  string
	PhoneNumber            string
	MobilePhoneNumber      string
	StreetAddress          string
	City                   string
	State                  string
	Country                string
	PostalCode             string
	FaxNumber              string
	Industry               string
	PreferredLanguage      string
	DateOfBirth            string
	Gender                 string
	CompanySize            string
	OwnerID                any
	SignedUpAt             any
	LastSeenAt             any
	UnsubscribedFromEmails any
	LastSeenIP             string
	LastSeenUserAgent      string
	CustomProperties       map[string]any
	Tags                   []string
	CompanyID              any
	CompanyExternalID      any
	Extra                  Extra
}

// ContactCompanyParams are attributes for Contacts.AddCompany.
type ContactCompanyParams struct {
	ID         any
	ExternalID string
	Extra      Extra
}

// MarshalJSON applies the same field names and Extra precedence to batch items as Create.
func (params ContactParams) MarshalJSON() ([]byte, error) {
	return json.Marshal(crmContactBody(params))
}

func crmContactBody(params ContactParams) map[string]any {
	typed := make(map[string]any)
	crmAddValue(typed, "id", params.ID)
	crmAddValue(typed, "user_id", params.UserID)
	crmAddString(typed, "email", params.Email)
	crmAddString(typed, "name", params.Name)
	crmAddString(typed, "full_name", params.FullName)
	crmAddString(typed, "first_name", params.FirstName)
	crmAddString(typed, "last_name", params.LastName)
	crmAddString(typed, "salutation", params.Salutation)
	crmAddString(typed, "job_title", params.JobTitle)
	crmAddString(typed, "company_name", params.CompanyName)
	crmAddString(typed, "website_url", params.WebsiteURL)
	crmAddString(typed, "phone", params.Phone)
	crmAddString(typed, "phone_number", params.PhoneNumber)
	crmAddString(typed, "mobile_phone_number", params.MobilePhoneNumber)
	crmAddString(typed, "street_address", params.StreetAddress)
	crmAddString(typed, "city", params.City)
	crmAddString(typed, "state", params.State)
	crmAddString(typed, "country", params.Country)
	crmAddString(typed, "postal_code", params.PostalCode)
	crmAddString(typed, "fax_number", params.FaxNumber)
	crmAddString(typed, "industry", params.Industry)
	crmAddString(typed, "preferred_language", params.PreferredLanguage)
	crmAddString(typed, "date_of_birth", params.DateOfBirth)
	crmAddString(typed, "gender", params.Gender)
	crmAddString(typed, "company_size", params.CompanySize)
	crmAddValue(typed, "owner_id", params.OwnerID)
	crmAddValue(typed, "signed_up_at", params.SignedUpAt)
	crmAddValue(typed, "last_seen_at", params.LastSeenAt)
	crmAddValue(typed, "unsubscribed_from_emails", params.UnsubscribedFromEmails)
	crmAddString(typed, "last_seen_ip", params.LastSeenIP)
	crmAddString(typed, "last_seen_user_agent", params.LastSeenUserAgent)
	if params.CustomProperties != nil {
		typed["custom_properties"] = params.CustomProperties
	}
	if params.Tags != nil {
		typed["tags"] = params.Tags
	}
	crmAddValue(typed, "company_id", params.CompanyID)
	crmAddValue(typed, "company_external_id", params.CompanyExternalID)
	return mergeExtra(params.Extra, typed, nil)
}

func crmContactCompanyBody(params ContactCompanyParams) map[string]any {
	typed := make(map[string]any)
	crmAddValue(typed, "id", params.ID)
	crmAddString(typed, "external_id", params.ExternalID)
	return mergeExtra(params.Extra, typed, nil)
}

func crmContactIdentifierQuery(lookup ContactLookup) (map[string]any, error) {
	if lookup.Email != nil {
		if _, ok := lookup.Email.(string); !ok {
			return nil, &ArgumentError{Message: "email must be a string"}
		}
	}
	if _, text := lookup.UserID.(string); !text && lookup.UserID != nil {
		if _, err := validateID(lookup.UserID, "user_id"); err != nil {
			return nil, err
		}
	}
	return requireExactlyOne([]string{"email", "user_id"}, map[string]any{
		"email":   lookup.Email,
		"user_id": lookup.UserID,
	})
}

// FindBy calls GET /contacts with an email or user_id query lookup.
func (c *Contacts) FindBy(ctx context.Context, lookup ContactLookup) (map[string]any, error) {
	query, err := crmContactIdentifierQuery(lookup)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: "/contacts", query: query}
	return c.transport.objectRequest(ctx, spec, "contact", true)
}

// Create calls POST /contacts and returns the unwrapped contact object.
func (c *Contacts) Create(ctx context.Context, params ContactParams) (map[string]any, error) {
	return c.writeObject(ctx, "POST", "/contacts", crmContactBody(params), "contact", true)
}

// Delete calls DELETE /contacts/:id and returns the unwrapped contact object.
func (c *Contacts) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/contacts", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return c.transport.objectRequest(ctx, spec, "contact", true)
}

// DeleteBy calls DELETE /contacts with an email or user_id query lookup.
func (c *Contacts) DeleteBy(ctx context.Context, lookup ContactLookup) (map[string]any, error) {
	query, err := crmContactIdentifierQuery(lookup)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: "/contacts", query: query}
	return c.transport.objectRequest(ctx, spec, "contact", true)
}

// BatchCreate calls POST /contacts/batch and returns the whole response body.
func (c *Contacts) BatchCreate(ctx context.Context, contacts any) (map[string]any, error) {
	if contacts == nil {
		return nil, &ArgumentError{Message: "contacts must be an array"}
	}
	value := reflect.ValueOf(contacts)
	if (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) ||
		(value.Kind() == reflect.Slice && (value.IsNil() || value.Type().Elem().Kind() == reflect.Uint8)) {
		return nil, &ArgumentError{Message: "contacts must be an array"}
	}
	body := map[string]any{"contacts": contacts}
	return c.writeObject(ctx, "POST", "/contacts/batch", body, "batch_id", false)
}

// BatchStatus calls GET /contacts/batch/:batch_id and returns the whole body.
func (c *Contacts) BatchStatus(ctx context.Context, batchID any) (map[string]any, error) {
	path, err := requirePath("/contacts/batch", pathID{name: "batch_id", value: batchID})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "", false)
}

// Companies calls GET /contacts/:contact_id/companies and returns a Page.
func (c *Contacts) Companies(ctx context.Context, contactID any) (*Page, error) {
	path, err := requirePath("/contacts", pathID{name: "contact_id", value: contactID})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path + "/companies"}
	return c.transport.listRequest(ctx, spec, "companies")
}

// AddCompany calls POST /contacts/:contact_id/companies and returns the
// unwrapped company object.
func (c *Contacts) AddCompany(ctx context.Context, contactID any, params ContactCompanyParams) (map[string]any, error) {
	path, err := requirePath("/contacts", pathID{name: "contact_id", value: contactID})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", path+"/companies", crmContactCompanyBody(params), "company", true)
}

// RemoveCompany calls DELETE /contacts/:contact_id/companies/:company_id and
// returns the unwrapped company object.
func (c *Contacts) RemoveCompany(ctx context.Context, contactID, companyID any) (map[string]any, error) {
	path, err := requirePath("/contacts", pathID{name: "contact_id", value: contactID})
	if err != nil {
		return nil, err
	}
	path, err = requirePath(path+"/companies", pathID{name: "company_id", value: companyID})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return c.transport.objectRequest(ctx, spec, "company", true)
}
