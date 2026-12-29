package gist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestContentHTTP200ErrorsEveryOperation(t *testing.T) {
	server := newCaptureServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		writeJSONBody(w, http.StatusOK, `{"errors":["Something went wrong."]}`)
	})
	client := mustNewClient(t, server.URL())
	ctx := context.Background()
	cases := []struct {
		name string
		call func() error
	}{
		{"articles.list", func() error { _, err := client.Articles.List(ctx); return err }},
		{"articles.find", func() error { _, err := client.Articles.Find(ctx, "how-to"); return err }},
		{"articles.create", func() error { _, err := client.Articles.Create(ctx, gist.ArticleParams{}); return err }},
		{"articles.update", func() error { _, err := client.Articles.Update(ctx, "how-to", gist.ArticleParams{}); return err }},
		{"articles.delete", func() error { _, err := client.Articles.Delete(ctx, "how-to"); return err }},
		{"articles.search", func() error { _, err := client.Articles.Search(ctx); return err }},
		{"articles.settings", func() error { _, err := client.Articles.Settings(ctx); return err }},
		{"collections.list", func() error { _, err := client.Collections.List(ctx); return err }},
		{"collections.find", func() error { _, err := client.Collections.Find(ctx, "getting-started"); return err }},
		{"collections.create", func() error { _, err := client.Collections.Create(ctx, gist.CollectionParams{}); return err }},
		{"collections.update", func() error {
			_, err := client.Collections.Update(ctx, "getting-started", gist.CollectionParams{})
			return err
		}},
		{"collections.delete", func() error { _, err := client.Collections.Delete(ctx, "getting-started"); return err }},
		{"collections.contents", func() error { _, err := client.Collections.Contents(ctx, "42"); return err }},
		{"collections.update_contents", func() error {
			_, err := client.Collections.UpdateContents(ctx, "42", gist.CollectionContentsParams{Order: []any{"article_7"}})
			return err
		}},
		{"help_center.contents", func() error { _, err := client.HelpCenter.Contents(ctx); return err }},
		{"help_center.update_contents", func() error {
			_, err := client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{Order: []any{"collection_42"}})
			return err
		}},
		{"ticket_types.list", func() error { _, err := client.TicketTypes.List(ctx); return err }},
		{"ticket_types.find", func() error { _, err := client.TicketTypes.Find(ctx, 7); return err }},
		{"ticket_states.list", func() error { _, err := client.TicketStates.List(ctx); return err }},
		{"tickets.list", func() error { _, err := client.Tickets.List(ctx); return err }},
		{"tickets.find", func() error { _, err := client.Tickets.Find(ctx, 7); return err }},
		{"tickets.search", func() error { _, err := client.Tickets.Search(ctx, nil); return err }},
		{"tickets.create", func() error {
			_, err := client.Tickets.Create(ctx, gist.TicketParams{
				TicketTypeID: 9, Title: "Refund", Contact: map[string]any{"id": 42},
			})
			return err
		}},
		{"conversations.convert_to_ticket", func() error {
			_, err := client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{TicketTypeID: 9})
			return err
		}},
		{"tickets.update", func() error {
			_, err := client.Tickets.Update(ctx, 7, gist.TicketParams{Title: "Recount"})
			return err
		}},
		{"tickets.messages", func() error { _, err := client.Tickets.Messages(ctx, 7); return err }},
		{"tickets.add_note", func() error {
			_, err := client.Tickets.AddNote(ctx, 7, gist.TicketParams{TeammateID: 5, Body: "Note"})
			return err
		}},
		{"tickets.assign", func() error {
			_, err := client.Tickets.Assign(ctx, 7, gist.TicketParams{AssigneeID: 5})
			return err
		}},
		{"tickets.change_status", func() error {
			_, err := client.Tickets.ChangeStatus(ctx, 7, gist.TicketParams{State: "closed"})
			return err
		}},
		{"tickets.link", func() error {
			_, err := client.Tickets.Link(ctx, 7, gist.TicketParams{ConversationID: 42})
			return err
		}},
		{"tickets.unlink", func() error {
			_, err := client.Tickets.Unlink(ctx, 7, gist.TicketParams{ConversationID: 42})
			return err
		}},
		{"tickets.share", func() error { _, err := client.Tickets.Share(ctx, 7); return err }},
		{"tickets.delete", func() error { _, err := client.Tickets.Delete(ctx, 7); return err }},
		{"ideas.list", func() error { _, err := client.Ideas.List(ctx); return err }},
		{"ideas.find", func() error { _, err := client.Ideas.Find(ctx, 42); return err }},
		{"ideas.create", func() error {
			_, err := client.Ideas.Create(ctx, gist.IdeaParams{Title: "Roadmap"})
			return err
		}},
		{"ideas.update", func() error {
			_, err := client.Ideas.Update(ctx, 42, gist.IdeaParams{Title: "Roadmap"})
			return err
		}},
		{"ideas.status_preview", func() error {
			_, err := client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{Status: "planned"})
			return err
		}},
		{"ideas.change_status", func() error {
			_, err := client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{Status: "planned", Review: "review"})
			return err
		}},
		{"idea_issues.list", func() error { _, err := client.IdeaIssues.List(ctx, 42); return err }},
		{"idea_issues.search", func() error {
			_, err := client.IdeaIssues.Search(ctx, 42, gist.IdeaIssueSearchParams{Provider: "app-27", Query: "Export"})
			return err
		}},
		{"idea_issues.create", func() error {
			_, err := client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-7"})
			return err
		}},
		{"idea_issues.update", func() error {
			_, err := client.IdeaIssues.Update(ctx, 42, 7, gist.IdeaIssueParams{Sync: contentBool(false), Confirm: contentBool(true)})
			return err
		}},
		{"idea_issues.refresh", func() error { _, err := client.IdeaIssues.Refresh(ctx, 42, 7); return err }},
		{"idea_issues.status_event", func() error {
			_, err := client.IdeaIssues.StatusEvent(ctx, 42, 7, gist.IdeaIssueParams{
				DeliveryID: "123e4567-e89b-12d3-a456-426614174000",
				Timestamp:  1800000000,
				ExternalID: "ext-7",
				StateType:  "completed",
			})
			return err
		}},
		{"idea_issues.unlink", func() error {
			_, err := client.IdeaIssues.Unlink(ctx, 42, 7, gist.IdeaIssueParams{Confirm: contentBool(true)})
			return err
		}},
		{"insights.list", func() error { _, err := client.Insights.List(ctx); return err }},
		{"insights.find", func() error { _, err := client.Insights.Find(ctx, 42); return err }},
		{"insights.create", func() error {
			_, err := client.Insights.Create(ctx, gist.InsightParams{Origin: "external", Kind: "asked", Quote: "Export"})
			return err
		}},
		{"insights.update", func() error {
			_, err := client.Insights.Update(ctx, 42, gist.InsightParams{Kind: "struggled"})
			return err
		}},
		{"insights.extract", func() error {
			_, err := client.Insights.Extract(ctx, gist.InsightExtractionParams{
				RequestID: "interview-42",
				Confirm:   contentBool(true),
				Messages:  []map[string]any{{"from": "customer", "text": "Need a calendar"}},
			})
			return err
		}},
		{"insights.extraction", func() error { _, err := client.Insights.Extraction(ctx, "interview-42"); return err }},
		{"article_redirects.list", func() error { _, err := client.ArticleRedirects.List(ctx); return err }},
		{"article_redirects.find", func() error { _, err := client.ArticleRedirects.Find(ctx, 8); return err }},
		{"article_redirects.create", func() error {
			_, err := client.ArticleRedirects.Create(ctx, gist.ArticleRedirectParams{})
			return err
		}},
		{"article_redirects.update", func() error {
			_, err := client.ArticleRedirects.Update(ctx, 8, gist.ArticleRedirectParams{})
			return err
		}},
		{"article_redirects.delete", func() error { _, err := client.ArticleRedirects.Delete(ctx, 8); return err }},
		{"news_centers.list", func() error { _, err := client.NewsCenters.List(ctx); return err }},
		{"news_centers.find", func() error { _, err := client.NewsCenters.Find(ctx, 1); return err }},
		{"news_items.list", func() error { _, err := client.NewsItems.List(ctx, 7); return err }},
		{"news_items.find", func() error { _, err := client.NewsItems.Find(ctx, 7, 11); return err }},
		{"news_items.create", func() error { _, err := client.NewsItems.Create(ctx, 7, gist.NewsItemParams{}); return err }},
		{"news_items.update", func() error {
			_, err := client.NewsItems.Update(ctx, 7, 11, gist.NewsItemParams{})
			return err
		}},
		{"news_items.delete", func() error { _, err := client.NewsItems.Delete(ctx, 7, 11); return err }},
		{"news_items.shipping_preview", func() error {
			_, err := client.NewsItems.ShippingPreview(ctx, 7, gist.NewsItemShippingPreviewParams{IdeaIDs: []any{42}})
			return err
		}},
		{"ecommerce.stores.list", func() error { _, err := client.Ecommerce.Stores.List(ctx); return err }},
		{"ecommerce.stores.find", func() error { _, err := client.Ecommerce.Stores.Find(ctx, 1); return err }},
		{"ecommerce.stores.create", func() error {
			_, err := client.Ecommerce.Stores.Create(ctx, gist.StoreParams{})
			return err
		}},
		{"ecommerce.stores.update", func() error {
			_, err := client.Ecommerce.Stores.Update(ctx, 1, gist.StoreParams{})
			return err
		}},
		{"ecommerce.customers.find", func() error { _, err := client.Ecommerce.Customers.Find(ctx, 1, 2); return err }},
		{"ecommerce.customers.create", func() error {
			_, err := client.Ecommerce.Customers.Create(ctx, 1, gist.CustomerParams{})
			return err
		}},
		{"ecommerce.customers.update", func() error {
			_, err := client.Ecommerce.Customers.Update(ctx, 1, 2, gist.CustomerParams{})
			return err
		}},
		{"ecommerce.orders.create", func() error {
			_, err := client.Ecommerce.Orders.Create(ctx, 1, gist.OrderParams{})
			return err
		}},
		{"ecommerce.orders.update", func() error {
			_, err := client.Ecommerce.Orders.Update(ctx, 1, 10, gist.OrderParams{})
			return err
		}},
		{"ecommerce.products.find", func() error { _, err := client.Ecommerce.Products.Find(ctx, 1, 3); return err }},
		{"ecommerce.products.create", func() error {
			_, err := client.Ecommerce.Products.Create(ctx, 1, gist.ProductParams{})
			return err
		}},
		{"ecommerce.products.update", func() error {
			_, err := client.Ecommerce.Products.Update(ctx, 1, 3, gist.ProductParams{})
			return err
		}},
		{"ecommerce.variants.find", func() error { _, err := client.Ecommerce.Variants.Find(ctx, 1, 2, 3); return err }},
		{"ecommerce.variants.create", func() error {
			_, err := client.Ecommerce.Variants.Create(ctx, 1, 2, gist.VariantParams{})
			return err
		}},
		{"ecommerce.variants.update", func() error {
			_, err := client.Ecommerce.Variants.Update(ctx, 1, 2, 3, gist.VariantParams{})
			return err
		}},
		{"ecommerce.categories.find", func() error {
			_, err := client.Ecommerce.Categories.Find(ctx, 1, 2)
			return err
		}},
		{"ecommerce.categories.create", func() error {
			_, err := client.Ecommerce.Categories.Create(ctx, 1, gist.CategoryParams{})
			return err
		}},
		{"ecommerce.categories.update", func() error {
			_, err := client.Ecommerce.Categories.Update(ctx, 1, 2, gist.CategoryParams{})
			return err
		}},
		{"ecommerce.carts.create", func() error {
			_, err := client.Ecommerce.Carts.Create(ctx, 1, 2, gist.CartParams{})
			return err
		}},
		{"ecommerce.carts.delete", func() error { _, err := client.Ecommerce.Carts.Delete(ctx, 1, 2); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := server.Count()
			err := tc.call()
			var unprocessable *gist.UnprocessableEntityError
			if !errors.As(err, &unprocessable) {
				t.Fatalf("got %T: %v, want *gist.UnprocessableEntityError", err, err)
			}
			if unprocessable.Message != "Something went wrong." {
				t.Fatalf("message=%q, want Something went wrong.", unprocessable.Message)
			}
			if unprocessable.Status != http.StatusOK {
				t.Fatalf("status=%d, want 200", unprocessable.Status)
			}
			if server.Count() != before+1 {
				t.Fatalf("requests=%d, want %d", server.Count(), before+1)
			}
		})
	}
}
