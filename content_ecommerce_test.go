package gist_test

import (
	"context"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestRES148(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_stores":[{"id":1,"name":"Shop"}],"pages":{}}`)
	})
	client := mustNewClient(t, server.URL())
	page, err := client.Ecommerce.Stores.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRecordsJSON(t, page.Records(), `[{"id":1,"name":"Shop"}]`)
	if page.HasNextPage() {
		t.Fatal("stores are not paginated")
	}
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES149(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_store":{"id":1,"name":"Shop"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Stores.Find(context.Background(), 1)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Shop"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/1" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES150(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Stores.Find(context.Background(), nil)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Stores.Find(context.Background(), ".")
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES151(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_store":{"id":"s/1"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Stores.Find(context.Background(), "s/1")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"s/1"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/s%2F1" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES152(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_store":{"id":1,"name":"Shop"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Stores.Create(context.Background(), gist.StoreParams{Name: contentString("Shop")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Shop"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"name":"Shop"}`)
}

func TestRES153(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Stores.Create(context.Background(), gist.StoreParams{Name: contentString("Shop")})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES154(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_store":{"id":1,"name":"Renamed"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Stores.Update(context.Background(), 1, gist.StoreParams{Name: contentString("Renamed")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":1,"name":"Renamed"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"name":"Renamed"}`)
}

func TestRES155(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.StoreParams{Name: contentString("x")}
	_, err := client.Ecommerce.Stores.Update(context.Background(), nil, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Stores.Update(context.Background(), ".", params)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES156(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"id":2,"email_address":"a@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Find(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"email_address":"a@example.com"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/1/customers/2" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES157(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"customer_id":"a.b@shop.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Find(context.Background(), 1, "a.b@shop.com")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"customer_id":"a.b@shop.com"}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/1/customers/a%2Eb%40shop%2Ecom" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES158(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Customers.Find(context.Background(), nil, 2)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Customers.Find(context.Background(), ".", 2)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES159(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Customers.Find(context.Background(), 1, nil)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Customers.Find(context.Background(), 1, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES160(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"id":2}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Find(context.Background(), "s/1", 2)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":2}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/s%2F1/customers/2" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES161(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"id":"c/2"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Find(context.Background(), 1, "c/2")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"c/2"}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/1/customers/c%2F2" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES162(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_customer":{"id":2,"email_address":"a@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Create(context.Background(), 1, gist.CustomerParams{
		EmailAddress: contentString("a@example.com"),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"email_address":"a@example.com"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/customers" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"email_address":"a@example.com"}`)
}

func TestRES163(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CustomerParams{EmailAddress: contentString("a@example.com")}
	_, err := client.Ecommerce.Customers.Create(context.Background(), nil, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Customers.Create(context.Background(), ".", params)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES164(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Customers.Create(context.Background(), 1, gist.CustomerParams{
		EmailAddress: contentString("a@example.com"),
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES165(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_customer":{"id":2,"email_address":"b@example.com"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Customers.Update(context.Background(), 1, 2, gist.CustomerParams{
		EmailAddress: contentString("b@example.com"),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"email_address":"b@example.com"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1/customers/2" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"email_address":"b@example.com"}`)
}

func TestRES166(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CustomerParams{EmailAddress: contentString("b@example.com")}
	_, err := client.Ecommerce.Customers.Update(context.Background(), nil, 2, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Customers.Update(context.Background(), ".", 2, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Customers.Update(context.Background(), 1, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Customers.Update(context.Background(), 1, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES167(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_order":{"id":10,"number":"1001"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Orders.Create(context.Background(), 1, gist.OrderParams{
		Extra: gist.Extra{"number": "1001"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":10,"number":"1001"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/orders" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"number":"1001"}`)
}

func TestRES168(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.OrderParams{Extra: gist.Extra{"number": "1001"}}
	_, err := client.Ecommerce.Orders.Create(context.Background(), nil, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Orders.Create(context.Background(), ".", params)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES169(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Orders.Create(context.Background(), 1, gist.OrderParams{
		Extra: gist.Extra{"number": "1001"},
	})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES170(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_order":{"id":10,"status":"shipped"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Orders.Update(context.Background(), 1, 10, gist.OrderParams{
		Extra: gist.Extra{"status": "shipped"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":10,"status":"shipped"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1/orders/10" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"status":"shipped"}`)
}

func TestRES171(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.OrderParams{Extra: gist.Extra{"status": "shipped"}}
	_, err := client.Ecommerce.Orders.Update(context.Background(), nil, 10, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Orders.Update(context.Background(), ".", 10, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Orders.Update(context.Background(), 1, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Orders.Update(context.Background(), 1, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES172(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_order":{"id":"o/2","status":"shipped"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Orders.Update(context.Background(), "s/1", "o/2", gist.OrderParams{
		Extra: gist.Extra{"status": "shipped"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":"o/2","status":"shipped"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/s%2F1/orders/o%2F2" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"status":"shipped"}`)
}

func TestRES173(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product":{"id":3,"title":"Widget"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Products.Find(context.Background(), 1, 3)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"title":"Widget"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/1/products/3" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES174(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Products.Find(context.Background(), nil, 3)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Products.Find(context.Background(), ".", 3)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Products.Find(context.Background(), 1, nil)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Products.Find(context.Background(), 1, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES175(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product":{"id":"p/2"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Products.Find(context.Background(), "s/1", "p/2")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"p/2"}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/s%2F1/products/p%2F2" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES176(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_product":{"id":3,"title":"Widget"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Products.Create(context.Background(), 1, gist.ProductParams{Title: contentString("Widget")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"title":"Widget"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/products" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"title":"Widget"}`)
}

func TestRES177(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.ProductParams{Title: contentString("Widget")}
	_, err := client.Ecommerce.Products.Create(context.Background(), nil, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Products.Create(context.Background(), ".", params)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES178(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Products.Create(context.Background(), 1, gist.ProductParams{Title: contentString("Widget")})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES179(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product":{"id":3,"title":"Gadget"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Products.Update(context.Background(), 1, 3, gist.ProductParams{Title: contentString("Gadget")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"title":"Gadget"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1/products/3" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"title":"Gadget"}`)
}

func TestRES180(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.ProductParams{Title: contentString("Gadget")}
	_, err := client.Ecommerce.Products.Update(context.Background(), nil, 3, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Products.Update(context.Background(), ".", 3, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Products.Update(context.Background(), 1, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Products.Update(context.Background(), 1, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES181(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product_variant":{"id":3,"sku":"SKU-1"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Variants.Find(context.Background(), 1, 2, 3)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"sku":"SKU-1"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/1/products/2/variants/3" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES182(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Variants.Find(context.Background(), nil, 2, 3)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Variants.Find(context.Background(), ".", 2, 3)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Variants.Find(context.Background(), 1, nil, 3)
	requireArgError(t, err, "product_id is required")
	_, err = client.Ecommerce.Variants.Find(context.Background(), 1, ".", 3)
	requireArgError(t, err, "product_id is invalid")
	_, err = client.Ecommerce.Variants.Find(context.Background(), 1, 2, nil)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Variants.Find(context.Background(), 1, 2, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES183(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product_variant":{"id":"v/3"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Variants.Find(context.Background(), "s/1", "p/2", "v/3")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"v/3"}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/s%2F1/products/p%2F2/variants/v%2F3" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES184(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_product_variant":{"id":3,"sku":"SKU-1"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Variants.Create(context.Background(), 1, 2, gist.VariantParams{SKU: contentString("SKU-1")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"sku":"SKU-1"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/products/2/variants" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"sku":"SKU-1"}`)
}

func TestRES185(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.VariantParams{SKU: contentString("SKU-1")}
	_, err := client.Ecommerce.Variants.Create(context.Background(), nil, 2, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Variants.Create(context.Background(), ".", 2, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Variants.Create(context.Background(), 1, nil, params)
	requireArgError(t, err, "product_id is required")
	_, err = client.Ecommerce.Variants.Create(context.Background(), 1, ".", params)
	requireArgError(t, err, "product_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES186(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Variants.Create(context.Background(), 1, 2, gist.VariantParams{SKU: contentString("SKU-1")})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES187(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_product_variant":{"id":3,"price":"19.99"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Variants.Update(context.Background(), 1, 2, 3, gist.VariantParams{Price: "19.99"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":3,"price":"19.99"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1/products/2/variants/3" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"price":"19.99"}`)
}

func TestRES188(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.VariantParams{Price: "19.99"}
	_, err := client.Ecommerce.Variants.Update(context.Background(), nil, 2, 3, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Variants.Update(context.Background(), ".", 2, 3, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Variants.Update(context.Background(), 1, nil, 3, params)
	requireArgError(t, err, "product_id is required")
	_, err = client.Ecommerce.Variants.Update(context.Background(), 1, ".", 3, params)
	requireArgError(t, err, "product_id is invalid")
	_, err = client.Ecommerce.Variants.Update(context.Background(), 1, 2, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Variants.Update(context.Background(), 1, 2, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES189(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_category":{"id":2,"name":"Sale"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Categories.Find(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"name":"Sale"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodGet || request.RequestURI != "/ecommerce/stores/1/categories/2" {
		t.Fatalf("request=%#v", request)
	}
}

func TestRES190(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Categories.Find(context.Background(), nil, 2)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Categories.Find(context.Background(), ".", 2)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Categories.Find(context.Background(), 1, nil)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Categories.Find(context.Background(), 1, ".")
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES191(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_category":{"id":"c/2"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Categories.Find(context.Background(), 1, "c/2")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	assertMapJSON(t, got, `{"id":"c/2"}`)
	request := contentSingleRequest(t, server)
	if request.RequestURI != "/ecommerce/stores/1/categories/c%2F2" {
		t.Fatalf("RequestURI=%q", request.RequestURI)
	}
}

func TestRES192(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_category":{"id":2,"name":"Sale"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Categories.Create(context.Background(), 1, gist.CategoryParams{Name: contentString("Sale")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"name":"Sale"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/categories" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"name":"Sale"}`)
}

func TestRES193(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CategoryParams{Name: contentString("Sale")}
	_, err := client.Ecommerce.Categories.Create(context.Background(), nil, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Categories.Create(context.Background(), ".", params)
	requireArgError(t, err, "store_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES194(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Categories.Create(context.Background(), 1, gist.CategoryParams{Name: contentString("Sale")})
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}

func TestRES195(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_category":{"id":2,"name":"Clearance"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Categories.Update(context.Background(), 1, 2, gist.CategoryParams{Name: contentString("Clearance")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertMapJSON(t, got, `{"id":2,"name":"Clearance"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPatch || request.RequestURI != "/ecommerce/stores/1/categories/2" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"name":"Clearance"}`)
}

func TestRES196(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CategoryParams{Name: contentString("Clearance")}
	_, err := client.Ecommerce.Categories.Update(context.Background(), nil, 2, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Categories.Update(context.Background(), ".", 2, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Categories.Update(context.Background(), 1, nil, params)
	requireArgError(t, err, "id is required")
	_, err = client.Ecommerce.Categories.Update(context.Background(), 1, ".", params)
	requireArgError(t, err, "id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES197(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_cart":{"customer_id":2,"line_items":[{"sku":"SKU-1","quantity":1}]}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Carts.Create(context.Background(), 1, 2, gist.CartParams{
		LineItems: []map[string]any{{"sku": "SKU-1", "quantity": 1}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"customer_id":2,"line_items":[{"sku":"SKU-1","quantity":1}]}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/1/customers/2/cart" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"line_items":[{"sku":"SKU-1","quantity":1}]}`)
}

func TestRES198(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	params := gist.CartParams{LineItems: []map[string]any{}}
	_, err := client.Ecommerce.Carts.Create(context.Background(), nil, 2, params)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Carts.Create(context.Background(), ".", 2, params)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Carts.Create(context.Background(), 1, nil, params)
	requireArgError(t, err, "customer_id is required")
	_, err = client.Ecommerce.Carts.Create(context.Background(), 1, ".", params)
	requireArgError(t, err, "customer_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES199(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusCreated, `{"ecommerce_cart":{"customer_id":"c/2"}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Carts.Create(context.Background(), "s/1", "c/2", gist.CartParams{
		LineItems: []map[string]any{},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertMapJSON(t, got, `{"customer_id":"c/2"}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodPost || request.RequestURI != "/ecommerce/stores/s%2F1/customers/c%2F2/cart" {
		t.Fatalf("request=%#v", request)
	}
	contentAssertJSONBody(t, request, `{"line_items":[]}`)
}

func TestRES200(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"ecommerce_cart":{"customer_id":2,"deleted":true}}`)
	})
	client := mustNewClient(t, server.URL())
	got, err := client.Ecommerce.Carts.Delete(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertMapJSON(t, got, `{"customer_id":2,"deleted":true}`)
	request := contentSingleRequest(t, server)
	if request.Method != http.MethodDelete || request.RequestURI != "/ecommerce/stores/1/customers/2/cart" {
		t.Fatalf("request=%#v", request)
	}
	if request.Header.Get("Content-Type") != "" || len(request.Body) != 0 {
		t.Fatalf("bodyless DELETE sent body or content type: %#v", request)
	}
}

func TestRES201(t *testing.T) {
	server := contentNoRequestServer(t)
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Carts.Delete(context.Background(), nil, 2)
	requireArgError(t, err, "store_id is required")
	_, err = client.Ecommerce.Carts.Delete(context.Background(), ".", 2)
	requireArgError(t, err, "store_id is invalid")
	_, err = client.Ecommerce.Carts.Delete(context.Background(), 1, nil)
	requireArgError(t, err, "customer_id is required")
	_, err = client.Ecommerce.Carts.Delete(context.Background(), 1, ".")
	requireArgError(t, err, "customer_id is invalid")
	if server.Count() != 0 {
		t.Fatalf("requests=%d, want 0", server.Count())
	}
}

func TestRES202(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["x"]}`)
	})
	client := mustNewClient(t, server.URL())
	_, err := client.Ecommerce.Carts.Delete(context.Background(), 1, 2)
	contentRequireUnprocessable(t, err, "x")
	if server.Count() != 1 {
		t.Fatalf("requests=%d, want 1", server.Count())
	}
}
