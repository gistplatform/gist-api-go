package gist

import "context"

// StoreParams are the open ecommerce store attributes for Stores.Create and
// Stores.Update. Extra is merged first, typed fields override it, and nested
// values are passed through literally. Use Extra to send explicit JSON null.
type StoreParams struct {
	Domain              *string
	Name                *string
	CurrencyCode        *string
	Status              *string
	AbandonCartInterval any
	ContactTags         *string
	Extra               Extra
}

func storeBody(params StoreParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "domain", params.Domain)
	contentSetString(typed, "name", params.Name)
	contentSetString(typed, "currency_code", params.CurrencyCode)
	contentSetString(typed, "status", params.Status)
	contentSetAny(typed, "abandon_cart_interval", params.AbandonCartInterval)
	contentSetString(typed, "contact_tags", params.ContactTags)
	return mergeExtra(params.Extra, typed, nil)
}

// CustomerParams are the open ecommerce customer attributes for
// Customers.Create and Customers.Update. Extra is merged first, typed fields
// override it, and nested values are passed through literally.
type CustomerParams struct {
	CustomerID      *string
	EmailAddress    *string
	FirstName       *string
	LastName        *string
	BillingAddress  map[string]any
	ShippingAddress map[string]any
	Extra           Extra
}

func customerBody(params CustomerParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "customer_id", params.CustomerID)
	contentSetString(typed, "email_address", params.EmailAddress)
	contentSetString(typed, "first_name", params.FirstName)
	contentSetString(typed, "last_name", params.LastName)
	contentSetMap(typed, "billing_address", params.BillingAddress)
	contentSetMap(typed, "shipping_address", params.ShippingAddress)
	return mergeExtra(params.Extra, typed, nil)
}

// OrderParams are the open ecommerce order attributes for Orders.Create and
// Orders.Update. Extra is merged first, typed fields override it, and nested
// values are passed through literally.
type OrderParams struct {
	OrderID           *string
	CustomerID        *string
	CurrencyCode      *string
	OrderTotal        any
	ProcessedAt       *string
	LineItems         []map[string]any
	FinancialStatus   *string
	FulfillmentStatus *string
	DiscountTotal     any
	TaxTotal          any
	ShippingTotal     any
	RefundTotal       any
	OrderURL          *string
	TrackingNumber    *string
	TrackingCarrier   *string
	TrackingURL       *string
	LandingSite       *string
	PaymentMethod     *string
	UpdatedAt         *string
	CancelledAt       *string
	BillingAddress    map[string]any
	ShippingAddress   map[string]any
	Extra             Extra
}

func orderBody(params OrderParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "order_id", params.OrderID)
	contentSetString(typed, "customer_id", params.CustomerID)
	contentSetString(typed, "currency_code", params.CurrencyCode)
	contentSetAny(typed, "order_total", params.OrderTotal)
	contentSetString(typed, "processed_at", params.ProcessedAt)
	contentSetLineItems(typed, "line_items", params.LineItems)
	contentSetString(typed, "financial_status", params.FinancialStatus)
	contentSetString(typed, "fulfillment_status", params.FulfillmentStatus)
	contentSetAny(typed, "discount_total", params.DiscountTotal)
	contentSetAny(typed, "tax_total", params.TaxTotal)
	contentSetAny(typed, "shipping_total", params.ShippingTotal)
	contentSetAny(typed, "refund_total", params.RefundTotal)
	contentSetString(typed, "order_url", params.OrderURL)
	contentSetString(typed, "tracking_number", params.TrackingNumber)
	contentSetString(typed, "tracking_carrier", params.TrackingCarrier)
	contentSetString(typed, "tracking_url", params.TrackingURL)
	contentSetString(typed, "landing_site", params.LandingSite)
	contentSetString(typed, "payment_method", params.PaymentMethod)
	contentSetString(typed, "updated_at", params.UpdatedAt)
	contentSetString(typed, "cancelled_at", params.CancelledAt)
	contentSetMap(typed, "billing_address", params.BillingAddress)
	contentSetMap(typed, "shipping_address", params.ShippingAddress)
	return mergeExtra(params.Extra, typed, nil)
}

// ProductParams are the open ecommerce product attributes for
// Products.Create and Products.Update. Extra is merged first, typed fields
// override it, and nested values are passed through literally.
type ProductParams struct {
	ProductID          *string
	Title              *string
	Description        *string
	ProductURL         *string
	Vendor             *string
	ImageURL           *string
	SKU                *string
	Backorders         *string
	Price              any
	InventoryQuantity  *int
	ProductPublishedAt any
	Categories         []string
	Extra              Extra
}

func productBody(params ProductParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "product_id", params.ProductID)
	contentSetString(typed, "title", params.Title)
	contentSetString(typed, "description", params.Description)
	contentSetString(typed, "product_url", params.ProductURL)
	contentSetString(typed, "vendor", params.Vendor)
	contentSetString(typed, "image_url", params.ImageURL)
	contentSetString(typed, "sku", params.SKU)
	contentSetString(typed, "backorders", params.Backorders)
	contentSetAny(typed, "price", params.Price)
	contentSetInt(typed, "inventory_quantity", params.InventoryQuantity)
	contentSetAny(typed, "product_published_at", params.ProductPublishedAt)
	contentSetStrings(typed, "categories", params.Categories)
	return mergeExtra(params.Extra, typed, nil)
}

// VariantParams are the open ecommerce variant attributes for
// Variants.Create and Variants.Update. Extra is merged first, typed fields
// override it, and nested values are passed through literally.
type VariantParams struct {
	ProductVariantID  *string
	Title             *string
	ProductID         *string
	Description       *string
	Vendor            *string
	SKU               *string
	ProductURL        *string
	ImageURL          *string
	Backorders        *string
	Price             any
	InventoryQuantity *int
	Extra             Extra
}

func variantBody(params VariantParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "product_variant_id", params.ProductVariantID)
	contentSetString(typed, "title", params.Title)
	contentSetString(typed, "product_id", params.ProductID)
	contentSetString(typed, "description", params.Description)
	contentSetString(typed, "vendor", params.Vendor)
	contentSetString(typed, "sku", params.SKU)
	contentSetString(typed, "product_url", params.ProductURL)
	contentSetString(typed, "image_url", params.ImageURL)
	contentSetString(typed, "backorders", params.Backorders)
	contentSetAny(typed, "price", params.Price)
	contentSetInt(typed, "inventory_quantity", params.InventoryQuantity)
	return mergeExtra(params.Extra, typed, nil)
}

// CategoryParams are the open ecommerce category attributes for
// Categories.Create and Categories.Update. Extra is merged first, typed fields
// override it, and nested values are passed through literally.
type CategoryParams struct {
	CategoryID *string
	Name       *string
	Extra      Extra
}

func categoryBody(params CategoryParams) map[string]any {
	typed := make(map[string]any)
	contentSetString(typed, "category_id", params.CategoryID)
	contentSetString(typed, "name", params.Name)
	return mergeExtra(params.Extra, typed, nil)
}

// CartParams are the open ecommerce cart attributes for Carts.Create. Extra
// is merged first, typed fields override it, and nested values are passed
// through literally.
type CartParams struct {
	LineItems     []map[string]any
	OrderTotal    any
	CurrencyCode  *string
	DiscountTotal any
	TaxTotal      any
	CheckoutURL   *string
	CreatedAt     *string
	UpdatedAt     *string
	Extra         Extra
}

func cartBody(params CartParams) map[string]any {
	typed := make(map[string]any)
	contentSetLineItems(typed, "line_items", params.LineItems)
	contentSetAny(typed, "order_total", params.OrderTotal)
	contentSetString(typed, "currency_code", params.CurrencyCode)
	contentSetAny(typed, "discount_total", params.DiscountTotal)
	contentSetAny(typed, "tax_total", params.TaxTotal)
	contentSetString(typed, "checkout_url", params.CheckoutURL)
	contentSetString(typed, "created_at", params.CreatedAt)
	contentSetString(typed, "updated_at", params.UpdatedAt)
	return mergeExtra(params.Extra, typed, nil)
}

func ecommerceStorePath(storeID any) (string, error) {
	return requirePath("/ecommerce/stores", pathID{name: "store_id", value: storeID})
}

// List calls GET /ecommerce/stores and returns one Page of stores.
func (s *Stores) List(ctx context.Context) (*Page, error) {
	spec := requestSpec{method: "GET", path: "/ecommerce/stores"}
	return s.transport.listRequest(ctx, spec, "ecommerce_stores")
}

// Find calls GET /ecommerce/stores/:store_id and returns the unwrapped store.
func (s *Stores) Find(ctx context.Context, storeID any) (map[string]any, error) {
	path, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return s.transport.objectRequest(ctx, spec, "ecommerce_store", true)
}

// Create calls POST /ecommerce/stores and returns the unwrapped store.
func (s *Stores) Create(ctx context.Context, params StoreParams) (map[string]any, error) {
	return s.writeObject(ctx, "POST", "/ecommerce/stores", storeBody(params), "ecommerce_store", true)
}

// Update calls PATCH /ecommerce/stores/:store_id and returns the unwrapped
// store.
func (s *Stores) Update(ctx context.Context, storeID any, params StoreParams) (map[string]any, error) {
	path, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	return s.writeObject(ctx, "PATCH", path, storeBody(params), "ecommerce_store", true)
}

// Find calls GET /ecommerce/stores/:store_id/customers/:id and returns the
// unwrapped customer.
func (c *Customers) Find(ctx context.Context, storeID, id any) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/customers", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "ecommerce_customer", true)
}

// Create calls POST /ecommerce/stores/:store_id/customers and returns the
// unwrapped customer.
func (c *Customers) Create(ctx context.Context, storeID any, params CustomerParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", base+"/customers", customerBody(params), "ecommerce_customer", true)
}

// Update calls PATCH /ecommerce/stores/:store_id/customers/:id and returns the
// unwrapped customer.
func (c *Customers) Update(ctx context.Context, storeID, id any, params CustomerParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/customers", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path, customerBody(params), "ecommerce_customer", true)
}

// Create calls POST /ecommerce/stores/:store_id/orders and returns the
// unwrapped order.
func (o *Orders) Create(ctx context.Context, storeID any, params OrderParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	return o.writeObject(ctx, "POST", base+"/orders", orderBody(params), "ecommerce_order", true)
}

// Update calls PATCH /ecommerce/stores/:store_id/orders/:id and returns the
// unwrapped order.
func (o *Orders) Update(ctx context.Context, storeID, id any, params OrderParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/orders", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return o.writeObject(ctx, "PATCH", path, orderBody(params), "ecommerce_order", true)
}

// Find calls GET /ecommerce/stores/:store_id/products/:id and returns the
// unwrapped product.
func (p *Products) Find(ctx context.Context, storeID, id any) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/products", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return p.transport.objectRequest(ctx, spec, "ecommerce_product", true)
}

// Create calls POST /ecommerce/stores/:store_id/products and returns the
// unwrapped product.
func (p *Products) Create(ctx context.Context, storeID any, params ProductParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "POST", base+"/products", productBody(params), "ecommerce_product", true)
}

// Update calls PATCH /ecommerce/stores/:store_id/products/:id and returns the
// unwrapped product.
func (p *Products) Update(ctx context.Context, storeID, id any, params ProductParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/products", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "PATCH", path, productBody(params), "ecommerce_product", true)
}

func ecommerceVariantBase(storeID, productID any) (string, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return "", err
	}
	return requirePath(base+"/products", pathID{name: "product_id", value: productID})
}

// Find calls GET /ecommerce/stores/:store_id/products/:product_id/variants/:id
// and returns the unwrapped variant.
func (v *Variants) Find(ctx context.Context, storeID, productID, id any) (map[string]any, error) {
	base, err := ecommerceVariantBase(storeID, productID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/variants", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return v.transport.objectRequest(ctx, spec, "ecommerce_product_variant", true)
}

// Create calls POST
// /ecommerce/stores/:store_id/products/:product_id/variants and returns the
// unwrapped variant.
func (v *Variants) Create(ctx context.Context, storeID, productID any, params VariantParams) (map[string]any, error) {
	base, err := ecommerceVariantBase(storeID, productID)
	if err != nil {
		return nil, err
	}
	return v.writeObject(ctx, "POST", base+"/variants", variantBody(params), "ecommerce_product_variant", true)
}

// Update calls PATCH
// /ecommerce/stores/:store_id/products/:product_id/variants/:id and returns
// the unwrapped variant.
func (v *Variants) Update(ctx context.Context, storeID, productID, id any, params VariantParams) (map[string]any, error) {
	base, err := ecommerceVariantBase(storeID, productID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/variants", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return v.writeObject(ctx, "PATCH", path, variantBody(params), "ecommerce_product_variant", true)
}

// Find calls GET /ecommerce/stores/:store_id/categories/:id and returns the
// unwrapped category.
func (c *Categories) Find(ctx context.Context, storeID, id any) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/categories", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return c.transport.objectRequest(ctx, spec, "ecommerce_category", true)
}

// Create calls POST /ecommerce/stores/:store_id/categories and returns the
// unwrapped category.
func (c *Categories) Create(ctx context.Context, storeID any, params CategoryParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", base+"/categories", categoryBody(params), "ecommerce_category", true)
}

// Update calls PATCH /ecommerce/stores/:store_id/categories/:id and returns
// the unwrapped category.
func (c *Categories) Update(ctx context.Context, storeID, id any, params CategoryParams) (map[string]any, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return nil, err
	}
	path, err := requirePath(base+"/categories", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path, categoryBody(params), "ecommerce_category", true)
}

func ecommerceCartPath(storeID, customerID any) (string, error) {
	base, err := ecommerceStorePath(storeID)
	if err != nil {
		return "", err
	}
	customer, err := requirePath(base+"/customers", pathID{name: "customer_id", value: customerID})
	if err != nil {
		return "", err
	}
	return customer + "/cart", nil
}

// Create calls POST /ecommerce/stores/:store_id/customers/:customer_id/cart
// and returns the unwrapped cart.
func (c *Carts) Create(ctx context.Context, storeID, customerID any, params CartParams) (map[string]any, error) {
	path, err := ecommerceCartPath(storeID, customerID)
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", path, cartBody(params), "ecommerce_cart", true)
}

// Delete calls DELETE
// /ecommerce/stores/:store_id/customers/:customer_id/cart and returns the
// unwrapped cart.
func (c *Carts) Delete(ctx context.Context, storeID, customerID any) (map[string]any, error) {
	path, err := ecommerceCartPath(storeID, customerID)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return c.transport.objectRequest(ctx, spec, "ecommerce_cart", true)
}
