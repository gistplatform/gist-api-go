package gist_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	gist "github.com/gistplatform/gist-api-go"
)

func TestReleaseMetadata(t *testing.T) {
	version := gist.Version
	if os.Getenv("GITHUB_REF_TYPE") == "tag" {
		want := "v" + version
		if got := os.Getenv("GITHUB_REF_NAME"); got != want {
			t.Fatalf("tag %q does not match gist.Version %q (want %q)", got, version, want)
		}
	}

	changelogBytes, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	changelog := string(changelogBytes)
	lines := strings.Split(changelog, "\n")
	datedHeading := regexp.MustCompile(`^## \d+\.\d+\.\d+ \(\d{4}-\d{2}-\d{2}\)$`)
	foundHeading := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") && !datedHeading.MatchString(trimmed) {
			t.Fatalf("CHANGELOG.md section is not dated as '## X.Y.Z (YYYY-MM-DD)': %q", trimmed)
		}
		if !strings.HasPrefix(trimmed, "## "+version+" (") {
			continue
		}
		foundHeading = true
		hasBody := false
		for _, next := range lines[i+1:] {
			if strings.HasPrefix(next, "## ") {
				break
			}
			if strings.TrimSpace(next) != "" {
				hasBody = true
				break
			}
		}
		if !hasBody {
			t.Fatalf("CHANGELOG.md section %q is empty", trimmed)
		}
	}
	if !foundHeading {
		t.Fatalf("CHANGELOG.md is missing dated heading %q", "## "+version+" (YYYY-MM-DD)")
	}
	if count := strings.Count(changelog, "## "+version+" "); count != 1 {
		t.Fatalf("CHANGELOG.md has %d sections for %s, want 1", count, version)
	}

	licenseBytes, err := os.ReadFile("LICENSE")
	if err != nil {
		t.Fatalf("read LICENSE: %v", err)
	}
	license := string(licenseBytes)
	for _, want := range []string{
		"MIT License",
		"Copyright (c) 2022 Gist",
		"Permission is hereby granted, free of charge",
	} {
		if !strings.Contains(license, want) {
			t.Fatalf("LICENSE is missing %q", want)
		}
	}

	readmeBytes, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	readme := string(readmeBytes)
	for _, section := range []string{
		"Installation", "Quick start", "Configuration", "Authentication",
		"Contacts", "Conversations", "Events", "Tags", "Subscription types",
		"Segments", "Forms", "Campaigns", "Teams", "Teammates", "Companies",
		"Notes", "Pipelines and stages", "Deals", "Articles and collections",
		"Collection and Help Center contents", "Article redirects", "Tickets", "Ideas", "Idea issues", "Insights", "Boards and roadmap", "Posts and drafts", "Assets", "News", "Ecommerce", "Workspace", "Pagination", "Errors",
		"Retries", "Thread safety", "Supported Go versions", "Development",
		"Releasing", "License",
	} {
		if !strings.Contains(readme, "\n## "+section+"\n") {
			t.Errorf("README.md is missing section %q", section)
		}
	}
	for _, want := range []string{
		"go get github.com/gistplatform/gist-api-go@v" + version,
		"client.Contacts", "client.Conversations", "client.Events", "client.Tags",
		"client.SubscriptionTypes", "client.Segments", "client.Forms",
		"client.Campaigns", "client.Teams", "client.Teammates", "client.Companies",
		"client.CompanyProperties", "client.ContactNotes", "client.CompanyNotes",
		"client.Pipelines", "client.Stages", "client.Deals", "client.Articles",
		"client.Collections", "client.HelpCenter", "client.ArticleRedirects", "client.TicketTypes", "client.TicketStates", "client.Tickets", "client.Ideas", "client.IdeaIssues", "client.Insights", "client.Boards", "client.Roadmap", "client.Posts", "client.Assets", "client.NewsCenters",
		"client.NewsItems", "client.Ecommerce",
		"Collections.Contents", "Collections.UpdateContents", "HelpCenter.Contents", "HelpCenter.UpdateContents",
		"TicketTypes.List", "TicketTypes.Find", "TicketStates.List", "Tickets.List", "Tickets.Find", "Tickets.Search",
		"Tickets.Create", "Tickets.Update", "Conversations.ConvertToTicket", "TicketParams",
		"Tickets.Messages", "Tickets.AddNote", "Tickets.Assign", "Tickets.ChangeStatus", "TicketMessagesParams",
		"Tickets.Link", "Tickets.Unlink", "Tickets.Share", "Tickets.Delete",
		"Ideas.List", "Ideas.Find", "Ideas.Create", "Ideas.Update", "Ideas.StatusPreview", "Ideas.ChangeStatus",
		"IdeaListParams", "IdeaParams", "IdeaStatusParams", "read_ideas", "write_ideas", "publish_feedback",
		"IdeaIssues.List", "IdeaIssues.Search", "IdeaIssues.Create", "IdeaIssueSearchParams", "IdeaIssueParams",
		"IdeaIssues.Update", "IdeaIssues.Refresh", "IdeaIssues.StatusEvent", "IdeaIssues.Unlink",
		"Sync", "DeliveryID", "Timestamp", "ExternalID", "StateType", "delivery_id", "state_type", "accepted",
		"Couldn't find Idea_issue",
		"Insights.List", "Insights.Find", "Insights.Create", "Insights.Update", "InsightListParams", "InsightParams",
		"Insights.Extract", "Insights.Extraction", "InsightExtractionParams", "extraction",
		"read_insights", "write_insights", "quote_start", "source_url", "idea_id", "request_id",
		"found_by_ai", "total_count", "not_unique", "Couldn't find Insight", "Couldn't find Insight_extraction",
		"Boards.List", "Boards.Find", "BoardListParams", "Roadmap.List", "Roadmap.Find", "RoadmapListParams",
		"Posts.List", "Posts.Find", "Posts.Create", "Posts.Update", "PostListParams", "PostParams",
		"Posts.Preview", "Posts.Publish", "Posts.Unpublish", "Posts.StatusPreview", "Posts.ChangeStatus",
		"PostPreviewParams", "PostPublishParams", "PostUnpublishParams", "PostStatusParams", "update_both",
		"Couldn't find Post", "Feedback changed or already exists", "assignee_id", "news_items.shipping_preview",
		"NewsItems.ShippingPreview", "NewsItemShippingPreviewParams", "IdeaIDs", "ShipPostsOnPublish",
		"shipping_review is not accepted", "Invalid News shipping parameters", "189 operations and 560 contract case IDs",
		"board_id", "body_html", "published_at", "Couldn't find Public_roadmap",
		"request_id", "confirm", "github_destination", "jira_destination", "providers",
		"json.Number", "Extra", "CORE-038", "APIError", "raw response body",
		"NextPage", "Pager", "page.All(ctx)", "Go 1.23",
		"4uowcpnl", "GIST_API_KEY", "collections.update", "Articles.Search",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing required documentation %q", want)
		}
	}
	for _, forbidden := range []string{"/Volumes/", "/Users/", "local-docs", "docs/production", ".env"} {
		if strings.Contains(readme, forbidden) {
			t.Errorf("README.md contains private path or file reference %q", forbidden)
		}
	}

	docBytes, err := os.ReadFile("doc.go")
	if err != nil {
		t.Fatalf("read doc.go: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(docBytes)), "// Package gist ") {
		t.Fatal("doc.go must begin with a '// Package gist ' package comment")
	}
}

func TestModuleUsesOnlyStandardLibrary(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	mod := string(data)
	if !strings.Contains(mod, "module github.com/gistplatform/gist-api-go") {
		t.Fatalf("go.mod has unexpected module path:\n%s", mod)
	}
	for _, line := range strings.Split(mod, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, "module ") || strings.HasPrefix(trimmed, "go ") {
			continue
		}
		t.Errorf("go.mod directive %q is not allowed; the SDK must use only the standard library", trimmed)
	}
}

func TestCIWorkflow(t *testing.T) {
	data, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatalf("read CI workflow: %v", err)
	}
	workflow := string(data)
	for _, want := range []string{
		"permissions:",
		"contents: read",
		"ubuntu-latest",
		`"1.22.x"`, `"1.23.x"`, `"stable"`,
		"gofmt", "go build ./...", "go vet ./...",
		"go test -count=1 ./...", "go test -race -count=1 ./...",
		"go run ./cmd/parity",
		"golangci/golangci-lint-action@v8",
		"v2.16.0",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("CI workflow is missing %q", want)
		}
	}
	for _, forbidden := range []string{
		"contents: write", "git push", "git tag", "publish", "gh release",
		"goreleaser", "docs/", "local-docs", "contract.md", "GIST_API_KEY",
	} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("CI workflow must not contain %q", forbidden)
		}
	}
}
