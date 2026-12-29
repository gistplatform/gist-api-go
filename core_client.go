package gist

import (
	"context"
	"fmt"
)

// Client is a reusable, goroutine-safe client for one Gist credential.
type Client struct {
	transport *Transport
	baseURL   string

	Contacts          *Contacts
	Conversations     *Conversations
	Events            *Events
	Tags              *Tags
	SubscriptionTypes *SubscriptionTypes
	Segments          *Segments
	Forms             *Forms
	Campaigns         *Campaigns
	Teams             *Teams
	Teammates         *Teammates
	Companies         *Companies
	CompanyProperties *CompanyProperties
	ContactNotes      *Notes
	CompanyNotes      *Notes
	Pipelines         *Pipelines
	Stages            *Stages
	Deals             *Deals
	Articles          *Articles
	Collections       *Collections
	HelpCenter        *HelpCenter
	ArticleRedirects  *ArticleRedirects
	TicketTypes       *TicketTypes
	TicketStates      *TicketStates
	Tickets           *Tickets
	Ideas             *Ideas
	IdeaIssues        *IdeaIssues
	Insights          *Insights
	Boards            *Boards
	Roadmap           *Roadmap
	Posts             *Posts
	Assets            *Assets
	NewsCenters       *NewsCenters
	NewsItems         *NewsItems
	Ecommerce         *Ecommerce
}

// NewClient constructs a Client for accessToken with optional configuration.
func NewClient(accessToken string, opts ...Option) (*Client, error) {
	transport, err := NewTransport(accessToken, opts...)
	if err != nil {
		return nil, err
	}
	resource := coreResource{transport: transport}
	client := &Client{
		transport:         transport,
		baseURL:           transport.BaseURL(),
		Contacts:          &Contacts{coreResource: resource},
		Conversations:     &Conversations{coreResource: resource},
		Events:            &Events{coreResource: resource},
		Tags:              &Tags{coreResource: resource},
		SubscriptionTypes: &SubscriptionTypes{coreResource: resource},
		Segments:          &Segments{coreResource: resource},
		Forms:             &Forms{coreResource: resource},
		Campaigns:         &Campaigns{coreResource: resource},
		Teams:             &Teams{coreResource: resource},
		Teammates:         &Teammates{coreResource: resource},
		Companies:         &Companies{coreResource: resource},
		CompanyProperties: &CompanyProperties{coreResource: resource},
		ContactNotes:      &Notes{coreResource: resource, parent: "contacts"},
		CompanyNotes:      &Notes{coreResource: resource, parent: "companies"},
		Pipelines:         &Pipelines{coreResource: resource},
		Stages:            &Stages{coreResource: resource},
		Deals:             &Deals{coreResource: resource},
		Articles:          &Articles{coreResource: resource},
		Collections:       &Collections{coreResource: resource},
		HelpCenter:        &HelpCenter{coreResource: resource},
		ArticleRedirects:  &ArticleRedirects{coreResource: resource},
		TicketTypes:       &TicketTypes{coreResource: resource},
		TicketStates:      &TicketStates{coreResource: resource},
		Tickets:           &Tickets{coreResource: resource},
		Ideas:             &Ideas{coreResource: resource},
		IdeaIssues:        &IdeaIssues{coreResource: resource},
		Insights:          &Insights{coreResource: resource},
		Boards:            &Boards{coreResource: resource},
		Roadmap:           &Roadmap{coreResource: resource},
		Posts:             &Posts{coreResource: resource},
		Assets:            &Assets{coreResource: resource},
		NewsCenters:       &NewsCenters{coreResource: resource},
		NewsItems:         &NewsItems{coreResource: resource},
		Ecommerce: &Ecommerce{
			Stores:     &Stores{coreResource: resource},
			Customers:  &Customers{coreResource: resource},
			Orders:     &Orders{coreResource: resource},
			Products:   &Products{coreResource: resource},
			Variants:   &Variants{coreResource: resource},
			Categories: &Categories{coreResource: resource},
			Carts:      &Carts{coreResource: resource},
		},
	}
	return client, nil
}

// BaseURL returns the normalized base URL without credentials.
func (c *Client) BaseURL() string { return c.baseURL }

func (c *Client) String() string {
	return fmt.Sprintf("gist.Client{base_url=%q}", c.baseURL)
}

func (c *Client) GoString() string { return c.String() }

// TokenInfo calls GET /token/info and returns the whole response body.
func (c *Client) TokenInfo(ctx context.Context) (map[string]any, error) {
	spec := requestSpec{method: "GET", path: "/token/info"}
	return c.transport.objectRequest(ctx, spec, "workspace_id", false)
}
