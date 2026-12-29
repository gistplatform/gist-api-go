package gist

// coreResource is the shared state held by every resource reader.
type coreResource struct {
	transport *Transport
}

func (r coreResource) String() string   { return "gist.Resource" }
func (r coreResource) GoString() string { return "gist.Resource" }

// Contacts is the contacts resource.
type Contacts struct{ coreResource }

// Conversations is the conversations resource.
type Conversations struct{ coreResource }

// Events is the events resource.
type Events struct{ coreResource }

// Tags is the tags resource.
type Tags struct{ coreResource }

// SubscriptionTypes is the subscription types resource.
type SubscriptionTypes struct{ coreResource }

// Segments is the segments resource.
type Segments struct{ coreResource }

// Forms is the forms resource.
type Forms struct{ coreResource }

// Campaigns is the campaigns resource.
type Campaigns struct{ coreResource }

// Teams is the teams resource.
type Teams struct{ coreResource }

// Teammates is the teammates resource.
type Teammates struct{ coreResource }

// Companies is the companies resource.
type Companies struct{ coreResource }

// CompanyProperties is the company properties resource.
type CompanyProperties struct{ coreResource }

// Notes is the shared contact/company notes resource bound to a parent path.
type Notes struct {
	coreResource
	parent string
}

// Pipelines is the pipelines resource.
type Pipelines struct{ coreResource }

// Stages is the stages resource.
type Stages struct{ coreResource }

// Deals is the deals resource.
type Deals struct{ coreResource }

// Articles is the articles resource.
type Articles struct{ coreResource }

// Collections is the collections resource.
type Collections struct{ coreResource }

// HelpCenter is the help center contents resource.
type HelpCenter struct{ coreResource }

// ArticleRedirects is the article redirects resource.
type ArticleRedirects struct{ coreResource }

// TicketTypes is the ticket types resource.
type TicketTypes struct{ coreResource }

// TicketStates is the ticket states resource.
type TicketStates struct{ coreResource }

// Tickets is the tickets resource.
type Tickets struct{ coreResource }

// Ideas is the ideas resource.
type Ideas struct{ coreResource }

// IdeaIssues is the idea issue links resource.
type IdeaIssues struct{ coreResource }

// Insights is the insights resource.
type Insights struct{ coreResource }

// Boards is the boards resource.
type Boards struct{ coreResource }

// Roadmap is the public roadmap resource.
type Roadmap struct{ coreResource }

// Posts is the private Feedback posts resource.
type Posts struct{ coreResource }

// Assets is the assets resource.
type Assets struct{ coreResource }

// NewsCenters is the news centers resource.
type NewsCenters struct{ coreResource }

// NewsItems is the news items resource.
type NewsItems struct{ coreResource }

// Ecommerce namespaces the seven ecommerce resources.
type Ecommerce struct {
	Stores     *Stores
	Customers  *Customers
	Orders     *Orders
	Products   *Products
	Variants   *Variants
	Categories *Categories
	Carts      *Carts
}

func (e *Ecommerce) String() string   { return "gist.Ecommerce" }
func (e *Ecommerce) GoString() string { return "gist.Ecommerce" }

// Stores is the ecommerce stores resource.
type Stores struct{ coreResource }

// Customers is the ecommerce customers resource.
type Customers struct{ coreResource }

// Orders is the ecommerce orders resource.
type Orders struct{ coreResource }

// Products is the ecommerce products resource.
type Products struct{ coreResource }

// Variants is the ecommerce variants resource.
type Variants struct{ coreResource }

// Categories is the ecommerce categories resource.
type Categories struct{ coreResource }

// Carts is the ecommerce carts resource.
type Carts struct{ coreResource }
