package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestContentEcommerceStoreParamsWire(t *testing.T) {
	t.Run("create sends all fields and overrides extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_store":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{"name": "Old", "custom": map[string]any{"keep": true}}
		_, err := client.Ecommerce.Stores.Create(context.Background(), gist.StoreParams{
			Domain:              contentString("shop.example.com"),
			Name:                contentString("Shop"),
			CurrencyCode:        contentString("USD"),
			Status:              contentString("connected"),
			AbandonCartInterval: 2,
			ContactTags:         contentString("vip, return"),
			Extra:               extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"domain":"shop.example.com",
			"name":"Shop",
			"currency_code":"USD",
			"status":"connected",
			"abandon_cart_interval":2,
			"contact_tags":"vip, return",
			"custom":{"keep":true}
		}`)
		if extra["name"] != "Old" {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("update sends explicit empty and zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_store":{"id":1}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Stores.Update(context.Background(), "s.1", gist.StoreParams{
			Domain:              contentString(""),
			Name:                contentString(""),
			CurrencyCode:        contentString(""),
			Status:              contentString(""),
			AbandonCartInterval: 0,
			ContactTags:         contentString(""),
			Extra:               gist.Extra{"status": "ignored", "unknown": false},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.RequestURI != "/ecommerce/stores/s%2E1" {
			t.Fatalf("RequestURI=%q", request.RequestURI)
		}
		contentAssertJSONBody(t, request, `{
			"domain":"",
			"name":"",
			"currency_code":"",
			"status":"",
			"abandon_cart_interval":0,
			"contact_tags":"",
			"unknown":false
		}`)
	})
}

func TestContentEcommerceCustomerParamsWire(t *testing.T) {
	t.Run("create sends all fields and preserves open address maps", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_customer":{"id":2}}`)
		})
		client := mustNewClient(t, server.URL())
		billing := map[string]any{"address1": "1 Main", "custom": "x", "nested": map[string]any{"n": 1}}
		shipping := map[string]any{"city": "NY", "postcode": "10001"}
		extra := gist.Extra{"first_name": "Old", "custom": "keep"}
		_, err := client.Ecommerce.Customers.Create(context.Background(), 1, gist.CustomerParams{
			CustomerID:      contentString("cust-1"),
			EmailAddress:    contentString("a@example.com"),
			FirstName:       contentString("Ada"),
			LastName:        contentString("Lovelace"),
			BillingAddress:  billing,
			ShippingAddress: shipping,
			Extra:           extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.RequestURI != "/ecommerce/stores/1/customers" {
			t.Fatalf("RequestURI=%q", request.RequestURI)
		}
		contentAssertJSONBody(t, request, `{
			"customer_id":"cust-1",
			"email_address":"a@example.com",
			"first_name":"Ada",
			"last_name":"Lovelace",
			"billing_address":{"address1":"1 Main","custom":"x","nested":{"n":1}},
			"shipping_address":{"city":"NY","postcode":"10001"},
			"custom":"keep"
		}`)
		if extra["first_name"] != "Old" || billing["address1"] != "1 Main" {
			t.Fatal("caller input mutated")
		}
	})

	t.Run("update sends explicit empty and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"id":2}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Customers.Update(context.Background(), 1, 2, gist.CustomerParams{
			CustomerID:     contentString(""),
			EmailAddress:   contentString(""),
			FirstName:      contentString(""),
			BillingAddress: map[string]any{},
			Extra:          gist.Extra{"last_name": nil, "unknown": false},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"customer_id":"",
			"email_address":"",
			"first_name":"",
			"billing_address":{},
			"last_name":null,
			"unknown":false
		}`)
	})
}

func TestContentEcommerceOrderParamsWire(t *testing.T) {
	t.Run("create sends all fields and preserves zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_order":{"id":10}}`)
		})
		client := mustNewClient(t, server.URL())
		lineItems := []map[string]any{{
			"product_id":         123,
			"product_variant_id": "v-1",
			"quantity":           2,
			"price":              jsonNumber("9.99"),
			"extra_item":         true,
		}}
		billing := map[string]any{"first_name": "Ada", "company_name": "Acme", "custom_key": map[string]any{"a": 1}}
		shipping := map[string]any{"city": "NY", "postcode": "10001"}
		extra := gist.Extra{"order_id": "old", "order_total": 999, "custom": "keep"}
		_, err := client.Ecommerce.Orders.Create(context.Background(), 1, gist.OrderParams{
			OrderID:           contentString("o-1"),
			CustomerID:        contentString("c-1"),
			CurrencyCode:      contentString("USD"),
			OrderTotal:        0,
			ProcessedAt:       contentString("2026-01-02T03:04:05Z"),
			LineItems:         lineItems,
			FinancialStatus:   contentString("paid"),
			FulfillmentStatus: contentString("fulfilled"),
			DiscountTotal:     0,
			TaxTotal:          jsonNumber("1.25"),
			ShippingTotal:     2.5,
			RefundTotal:       0,
			OrderURL:          contentString("https://shop.example/orders/o-1"),
			TrackingNumber:    contentString("TRACK1"),
			TrackingCarrier:   contentString("UPS"),
			TrackingURL:       contentString("https://track.example/TRACK1"),
			LandingSite:       contentString("https://shop.example"),
			PaymentMethod:     contentString("card"),
			UpdatedAt:         contentString("2026-01-03T00:00:00Z"),
			CancelledAt:       contentString(""),
			BillingAddress:    billing,
			ShippingAddress:   shipping,
			Extra:             extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.RequestURI != "/ecommerce/stores/1/orders" {
			t.Fatalf("RequestURI=%q", request.RequestURI)
		}
		contentAssertJSONBody(t, request, `{
			"order_id":"o-1",
			"customer_id":"c-1",
			"currency_code":"USD",
			"order_total":0,
			"processed_at":"2026-01-02T03:04:05Z",
			"line_items":[{"product_id":123,"product_variant_id":"v-1","quantity":2,"price":9.99,"extra_item":true}],
			"financial_status":"paid",
			"fulfillment_status":"fulfilled",
			"discount_total":0,
			"tax_total":1.25,
			"shipping_total":2.5,
			"refund_total":0,
			"order_url":"https://shop.example/orders/o-1",
			"tracking_number":"TRACK1",
			"tracking_carrier":"UPS",
			"tracking_url":"https://track.example/TRACK1",
			"landing_site":"https://shop.example",
			"payment_method":"card",
			"updated_at":"2026-01-03T00:00:00Z",
			"cancelled_at":"",
			"billing_address":{"first_name":"Ada","company_name":"Acme","custom_key":{"a":1}},
			"shipping_address":{"city":"NY","postcode":"10001"},
			"custom":"keep"
		}`)
		if extra["order_id"] != "old" || lineItems[0]["product_id"] != 123 || billing["first_name"] != "Ada" {
			t.Fatal("caller input mutated")
		}
	})

	t.Run("update sends explicit empty, zero and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_order":{"id":10}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Orders.Update(context.Background(), 1, 10, gist.OrderParams{
			OrderID:        contentString(""),
			OrderTotal:     0,
			LineItems:      []map[string]any{},
			BillingAddress: map[string]any{},
			Extra:          gist.Extra{"order_id": "old", "unknown": nil},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"order_id":"",
			"order_total":0,
			"line_items":[],
			"billing_address":{},
			"unknown":null
		}`)
	})
}

func TestContentEcommerceProductParamsWire(t *testing.T) {
	t.Run("create sends all fields and preserves zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_product":{"id":3}}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{"title": "Old", "custom": true}
		_, err := client.Ecommerce.Products.Create(context.Background(), 1, gist.ProductParams{
			ProductID:          contentString("p-1"),
			Title:              contentString("Widget"),
			Description:        contentString("Nice"),
			ProductURL:         contentString("https://shop.example/p-1"),
			Vendor:             contentString("Acme"),
			ImageURL:           contentString("https://cdn.example/p.png"),
			SKU:                contentString("SKU-1"),
			Backorders:         contentString("allow"),
			Price:              0,
			InventoryQuantity:  contentInt(0),
			ProductPublishedAt: 1800000000,
			Categories:         []string{"sale", "new"},
			Extra:              extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"product_id":"p-1",
			"title":"Widget",
			"description":"Nice",
			"product_url":"https://shop.example/p-1",
			"vendor":"Acme",
			"image_url":"https://cdn.example/p.png",
			"sku":"SKU-1",
			"backorders":"allow",
			"price":0,
			"inventory_quantity":0,
			"product_published_at":1800000000,
			"categories":["sale","new"],
			"custom":true
		}`)
		if extra["title"] != "Old" {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("update sends explicit empty and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_product":{"id":3}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Products.Update(context.Background(), 1, 3, gist.ProductParams{
			Description:       contentString(""),
			Price:             "0",
			InventoryQuantity: contentInt(0),
			Categories:        []string{},
			Extra:             gist.Extra{"categories": []string{"old"}, "custom": nil},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"description":"",
			"price":"0",
			"inventory_quantity":0,
			"categories":[],
			"custom":null
		}`)
	})
}

func TestContentEcommerceVariantParamsWire(t *testing.T) {
	t.Run("create sends all fields and preserves zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_product_variant":{"id":3}}`)
		})
		client := mustNewClient(t, server.URL())
		extra := gist.Extra{"sku": "old", "custom": "keep"}
		_, err := client.Ecommerce.Variants.Create(context.Background(), 1, 2, gist.VariantParams{
			ProductVariantID:  contentString("v-1"),
			Title:             contentString("Large"),
			ProductID:         contentString("p-1"),
			Description:       contentString("Desc"),
			Vendor:            contentString("Acme"),
			SKU:               contentString("SKU-1"),
			ProductURL:        contentString("https://shop.example/v-1"),
			ImageURL:          contentString("https://cdn.example/v.png"),
			Backorders:        contentString("deny"),
			Price:             0,
			InventoryQuantity: contentInt(0),
			Extra:             extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		request := contentSingleRequest(t, server)
		if request.RequestURI != "/ecommerce/stores/1/products/2/variants" {
			t.Fatalf("RequestURI=%q", request.RequestURI)
		}
		contentAssertJSONBody(t, request, `{
			"product_variant_id":"v-1",
			"title":"Large",
			"product_id":"p-1",
			"description":"Desc",
			"vendor":"Acme",
			"sku":"SKU-1",
			"product_url":"https://shop.example/v-1",
			"image_url":"https://cdn.example/v.png",
			"backorders":"deny",
			"price":0,
			"inventory_quantity":0,
			"custom":"keep"
		}`)
		if extra["sku"] != "old" {
			t.Fatalf("caller Extra mutated: %#v", extra)
		}
	})

	t.Run("update sends explicit empty and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_product_variant":{"id":3}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Variants.Update(context.Background(), 1, 2, 3, gist.VariantParams{
			Title:             contentString(""),
			SKU:               contentString(""),
			Price:             "",
			InventoryQuantity: contentInt(0),
			Extra:             gist.Extra{"custom": nil},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"title":"",
			"sku":"",
			"price":"",
			"inventory_quantity":0,
			"custom":null
		}`)
	})
}

func TestContentEcommerceCategoryParamsWire(t *testing.T) {
	t.Run("create sends fields and extra", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_category":{"id":2}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Categories.Create(context.Background(), 1, gist.CategoryParams{
			CategoryID: contentString("c-1"),
			Name:       contentString("Sale"),
			Extra:      gist.Extra{"category_id": "old", "custom": false},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"category_id":"c-1",
			"name":"Sale",
			"custom":false
		}`)
	})

	t.Run("update sends explicit empty strings", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusOK, `{"ecommerce_category":{"id":2}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Categories.Update(context.Background(), 1, 2, gist.CategoryParams{
			CategoryID: contentString(""),
			Name:       contentString(""),
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{"category_id":"","name":""}`)
	})
}

func TestContentEcommerceCartParamsWire(t *testing.T) {
	t.Run("create sends all fields and preserves zero", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_cart":{"customer_id":"c-1"}}`)
		})
		client := mustNewClient(t, server.URL())
		lineItems := []map[string]any{{
			"product_id":         jsonNumber("9007199254740993"),
			"product_variant_id": "v-1",
			"quantity":           1,
			"price":              0,
			"custom_item":        true,
		}}
		extra := gist.Extra{"order_total": 999, "custom": true}
		_, err := client.Ecommerce.Carts.Create(context.Background(), 1, 2, gist.CartParams{
			LineItems:     lineItems,
			OrderTotal:    0,
			CurrencyCode:  contentString("USD"),
			DiscountTotal: 0,
			TaxTotal:      jsonNumber("1.50"),
			CheckoutURL:   contentString("https://shop.example/checkout"),
			CreatedAt:     contentString("2026-01-01T00:00:00Z"),
			UpdatedAt:     contentString("2026-01-02T00:00:00Z"),
			Extra:         extra,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"line_items":[{"product_id":9007199254740993,"product_variant_id":"v-1","quantity":1,"price":0,"custom_item":true}],
			"order_total":0,
			"currency_code":"USD",
			"discount_total":0,
			"tax_total":1.50,
			"checkout_url":"https://shop.example/checkout",
			"created_at":"2026-01-01T00:00:00Z",
			"updated_at":"2026-01-02T00:00:00Z",
			"custom":true
		}`)
		if extra["order_total"] != 999 || lineItems[0]["quantity"] != 1 {
			t.Fatal("caller input mutated")
		}
	})

	t.Run("create sends explicit empty and null", func(t *testing.T) {
		server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			writeJSONBody(w, http.StatusCreated, `{"ecommerce_cart":{"customer_id":"c-1"}}`)
		})
		client := mustNewClient(t, server.URL())
		_, err := client.Ecommerce.Carts.Create(context.Background(), 1, 2, gist.CartParams{
			LineItems:    []map[string]any{},
			CurrencyCode: contentString(""),
			CheckoutURL:  contentString(""),
			CreatedAt:    contentString(""),
			UpdatedAt:    contentString(""),
			Extra:        gist.Extra{"order_total": nil},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		contentAssertJSONBody(t, contentSingleRequest(t, server), `{
			"line_items":[],
			"currency_code":"",
			"checkout_url":"",
			"created_at":"",
			"updated_at":"",
			"order_total":null
		}`)
	})
}
