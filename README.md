# gist-api-go

A dependency-free Go client for the [Gist API](https://developers.getgist.com/): contacts, conversations, companies, notes, deals and pipelines, events, tags, subscription types, segments, forms, campaigns, teams and teammates, help center articles, collections, help center contents and article redirects, ticket types, ticket states and tickets, ideas, idea issues, insights, boards, roadmap, posts, news, file uploads and ecommerce.

The module is `github.com/gistplatform/gist-api-go`, imported as package `gist`. It uses only the Go standard library, exposes all 189 public operations, and returns plain maps instead of model objects.

## Installation

```sh
go get github.com/gistplatform/gist-api-go@v1.1.0
```

```go
import gist "github.com/gistplatform/gist-api-go"
```

Requires Go 1.22 or later. There are no third-party runtime dependencies.

## Quick start

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	gist "github.com/gistplatform/gist-api-go"
)

func main() {
	ctx := context.Background()
	client, err := gist.NewClient(os.Getenv("GIST_API_KEY"))
	if err != nil {
		panic(err)
	}

	contact, err := client.Contacts.Create(ctx, gist.ContactParams{
		Email: "ada@example.com",
		Name:  "Ada Lovelace",
	})
	if err != nil {
		panic(err)
	}
	id, err := contact["id"].(json.Number).Int64()
	if err != nil {
		panic(err)
	}
	fmt.Println(id) // 42

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 50})
	if err != nil {
		panic(err)
	}
	for _, record := range page.Items {
		fmt.Println(record["email"])
	}
}
```

Resource methods return plain `map[string]any` values with string keys: the API's JSON with its outer envelope removed only where the operation documents one. List methods return a `*gist.Page`; see [Pagination](#pagination). Every operation takes a `context.Context` first and returns a result and an `error`. `Client.String()` and `GoString()` show only the base URL, never the access token.

The snippets below assume `client` is a `*gist.Client`, `ctx := context.Background()`, and this documentation helper is available (handle errors explicitly in production code):

```go
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
```

## Configuration

`gist.NewClient(accessToken, opts...)` accepts:

| Option | Default | Description |
| --- | --- | --- |
| `accessToken` | required | API key or OAuth access token. Surrounding whitespace is trimmed and one leading case-insensitive `Bearer` prefix is removed. The normalised token must be nonempty printable ASCII without spaces. It is never echoed in errors or formatting. |
| `gist.WithBaseURL(url)` | `"https://api.getgist.com"` | Absolute `http` or `https` URL. Trailing slashes are stripped; an optional path prefix is preserved exactly once. Credentials, query strings, fragments and malformed URLs are rejected. Redirects are not followed, so a 3xx response becomes an `APIError`. |
| `gist.WithOpenTimeout(value)` | `5s` | Connection open timeout. Accepts a `time.Duration` or a positive numeric number of seconds. |
| `gist.WithReadTimeout(value)` | `30s` | Response read timeout. Accepts a `time.Duration` or a positive numeric number of seconds. |
| `gist.WithMaxRetries(value)` | `2` | Extra attempts after the first attempt. Accepts a non-negative integer; set `0` to disable retries. |
| `gist.WithPause(func(time.Duration))` | real sleep | Replaces retry sleeping, primarily for deterministic tests. |

```go
client, err := gist.NewClient(
	os.Getenv("GIST_API_KEY"),
	gist.WithBaseURL("https://api.getgist.com"),
	gist.WithOpenTimeout(5*time.Second),
	gist.WithReadTimeout(30*time.Second),
	gist.WithMaxRetries(2),
)
if err != nil {
    return err
}
fmt.Println(client.BaseURL())
```

The transport connects directly and ignores proxy environment variables. Invalid options return a `*gist.ArgumentError` locally before any request. `client.BaseURL()` returns the normalised base URL. Requests send exactly one `Authorization: Bearer <token>` header, `Accept: application/json`, and `User-Agent: gist-api-go/<Version> go/<runtime version>`. JSON bodies set `Content-Type: application/json`; bodyless `GET` and `DELETE` requests omit it. Tokens are never sent in query parameters. A lower-level `gist.Transport` with the same options is available through `gist.NewTransport` for raw `Request`, `GetLink` and `FollowLink` calls.

## Values, JSON numbers and request inputs

- **Maps and envelopes.** Results are directly indexable `map[string]any` values. Unknown response keys are preserved. Whole-body methods return the complete decoded object. An empty or whitespace-only 2xx response returns a nil map without error for object methods, and an empty page for list methods.
- **Numbers use `json.Number`.** Every decoded number is a `json.Number`, preserving precision for identifiers beyond 2^53. Use `Int64()`, `Float64()` or `String()` to convert. Positional IDs and lookup fields accept strings or integers, including integral `json.Number` values returned by the SDK.
- **IDs and paths.** Positional IDs are positional in parent-first order. They are required, non-blank after trimming, and must not be `.` or `..`; local validation fails with `*gist.ArgumentError` before any I/O. Each path segment is encoded independently, including `.` as `%2E`, `/` as `%2F` and space as `%20`. Query values use form encoding; nil query entries are dropped while `false` and `0` are preserved.
- **Contexts.** Pass a `context.Context` first to every network operation. Cancellation and deadlines stop requests and retry waits. `errors.Is(err, context.Canceled)` and `errors.Is(err, context.DeadlineExceeded)` work through `ConnectionError`'s cause.
- **Open input maps.** Write methods take typed input structs with an optional `Extra gist.Extra` (`map[string]any`). Merge order is `Extra` first, explicitly supplied typed fields next, then SDK-forced values. Typed fields override same-key `Extra` entries; forced fields win last. Nested maps and slices pass through literally, unknown keys are preserved, and caller inputs are never mutated.
- **Omission versus explicit values.** Non-pointer typed string, integer and boolean fields omit their zero value (`""`, `0`, `false`). Pointer fields (`*string`, `*int`, `*int64`, `*bool`) are sent whenever non-nil, so point them at zero or empty values to send them explicitly. `any` fields send non-nil values including `0`, `""` and `false`. To send an explicit JSON `null`, an empty array where a typed slice would be omitted, or an explicit empty value on a non-pointer field, use `Extra`. For example, `gist.Extra{"company_id": nil}` detaches a contact from its company, and `[]string{}` clears a typed slice field:

```go
func ptr[T any](value T) *T { return &value }

_, err := client.Contacts.Create(ctx, gist.ContactParams{
	ID:    42,
	Extra: gist.Extra{"company_id": nil, "tags": []string{}},
})

if err != nil {
    return err
}

// Pointer fields send explicit empty strings; Extra can carry explicit null.
empty := ""
_, err = client.Ecommerce.Stores.Update(ctx, "store-1", gist.StoreParams{
	Name:  &empty,
	Extra: gist.Extra{"status": nil},
})
if err != nil {
    return err
}
```

## Authentication

Use an API key from the Gist dashboard: [Settings → API key](https://app.getgist.com/projects/_/settings/api-key). `IdeaIssues.StatusEvent` requires OAuth from the linked provider application. Workspace API keys receive HTTP 403 for that operation.

OAuth access tokens work only on the resources an app's scopes cover; elsewhere the API returns `401` (`*gist.AuthenticationError`).

| Resource | OAuth token |
| --- | --- |
| `contacts` (except `batch_status`, `companies`, `add_company`, `remove_company`) | Yes |
| `conversations` (including `search`; `ConvertToTicket` also needs `write_tickets`) | Yes |
| `events.list` | Yes |
| `tags` | Yes |
| `teams`, `teammates` | Yes |
| `ticket_types`, `ticket_states`, `tickets` (reads including `Tickets.Messages` with `read_tickets`; writes including `Tickets.AddNote`, `Tickets.Assign`, `Tickets.ChangeStatus`, `Tickets.Link`, `Tickets.Unlink`, `Tickets.Share` and `Tickets.Delete` with `write_tickets`, and customer `Tickets.Create` also needs `write_conversations`) | Yes |
| `ideas` (`Ideas.List` and `Ideas.Find` need `read_ideas`; `Ideas.Create` and `Ideas.Update` need `write_ideas`; `Ideas.StatusPreview` and `Ideas.ChangeStatus` need `publish_feedback`; read-only keys can list and find only) | Yes |
| `idea_issues` (`IdeaIssues.List` and `IdeaIssues.Search` need `read_ideas`; `IdeaIssues.Create`, `IdeaIssues.Refresh` and `IdeaIssues.Unlink` need `write_ideas`, with `publish_feedback` also required for `Refresh`, `StatusEvent` and `Unlink` when the link controls sync; `IdeaIssues.Update` needs `publish_feedback`; `IdeaIssues.StatusEvent` requires a token from the linked provider application's Gist OAuth grant with `write_ideas`; read-only keys can list and search) | Yes |
| `insights` (`Insights.List` and `Insights.Find` need `read_insights`; `Insights.Create` and `Insights.Update` need `write_insights`; read-only keys can list and find only; `Insights.Extract` and `Insights.Extraction` require a full workspace API key and are API-key only with no OAuth scope, so OAuth tokens get 401 and read-only keys get 403 even on `Extraction` GET) | Yes |
| `boards`, `roadmap` (`Boards.List`, `Boards.Find`, `Roadmap.List` and `Roadmap.Find` need `read_ideas`; read-only keys can read) | Yes |
| `posts` (`Posts.List`, `Posts.Find`, `Posts.Create`, `Posts.Update`, `Posts.Preview`, `Posts.Publish`, `Posts.Unpublish`, `Posts.StatusPreview` and `Posts.ChangeStatus` need `publish_feedback`; API keys must be full workspace keys because read-only keys get 403 even on GET) | Yes |
| `client.TokenInfo` | Yes, with any valid token |
| Everything else: `contacts.batch_status`, `contacts.companies`, `contacts.add_company`, `contacts.remove_company`, `events.track`, subscription types, segments, forms, campaigns, companies, company properties, contact and company notes, pipelines, stages, deals, articles, collections, help center contents, article redirects, assets, news, ecommerce | No: API key only |

For the operations in this client, read-only API keys are allowed on GET requests except `Posts.List`, `Posts.Find` and `Insights.Extraction`, which return HTTP 403 `*gist.PermissionError` (`Feedback access denied`) even on GET, and on the allowlisted POST searches `Conversations.Search` (`POST /conversations/search`), `Tickets.Search` (`POST /tickets/search`) and `IdeaIssues.Search` (`POST /ideas/:idea_id/issues/search`); other POST, PATCH and DELETE calls return HTTP 403 `*gist.PermissionError` (`This API key is read only`). The workspace comes from the credential; there is no public workspace ID or secret parameter. The API rate limit is 100 requests per 10 seconds per workspace. Requests over the limit return `429` (`*gist.RateLimitError`); the client retries them as described under [Retries](#retries).

## Contacts

```go
// List contacts (query params include page, per_page, order, order_by and the
// contacts filters from the API reference)
contacts := must(client.Contacts.List(ctx, gist.ContactListParams{PerPage: 50, Page: 1}))
for _, contact := range contacts.Items {
	fmt.Println(contact["email"])
}

// Find by id, email or user_id
must(client.Contacts.Find(ctx, 42))
must(client.Contacts.FindBy(ctx, gist.ContactLookup{Email: "ada@example.com"}))
must(client.Contacts.FindBy(ctx, gist.ContactLookup{UserID: "user-123"}))

// Create or update (upsert) by id, email or user_id
must(client.Contacts.Create(ctx, gist.ContactParams{Email: "ada@example.com", Name: "Ada Lovelace"}))
must(client.Contacts.Create(ctx, gist.ContactParams{ID: 42, Name: "Ada Byron"}))
must(client.Contacts.Create(ctx, gist.ContactParams{UserID: "user-123", Email: "ada@example.com"}))

// Delete by id, email or user_id
// Deletions run in the background: Find can still return the contact for a few seconds.
must(client.Contacts.Delete(ctx, 42))
must(client.Contacts.DeleteBy(ctx, gist.ContactLookup{Email: "ada@example.com"}))
must(client.Contacts.DeleteBy(ctx, gist.ContactLookup{UserID: "user-123"}))

// Batch import and check its status
batch := must(client.Contacts.BatchCreate(ctx, []gist.ContactParams{
	{Email: "ada@example.com"},
	{Email: "grace@example.com"},
}))
must(client.Contacts.BatchStatus(ctx, batch["batch_id"]))
```

`Contacts.FindBy` and `Contacts.DeleteBy` require exactly one non-blank `Email` or `UserID`; zero, both or a blank value returns `*gist.ArgumentError` before any request. `Contacts.Create` upserts by `id`, then `user_id`, then `email`; an email-only contact creates a lead while a `user_id` creates a user. `Contacts.BatchCreate` requires a non-nil slice or array of contacts (a non-array returns `*gist.ArgumentError` before I/O) and accepts `ContactParams` items, whose `MarshalJSON` applies the same `Extra` and typed-field rules. The server queues the import and returns `batch_id`. `Contacts.BatchStatus` returns the whole body unchanged, including import `errors`, because it has no expected marker.

`Contacts.List` with `Email` or `UserID` falls into the server's single-contact branch and produces an empty page because there is no `contacts` array; use `Contacts.FindBy` instead.

Companies a contact belongs to:

```go
// List the companies a contact belongs to
must(client.Contacts.Companies(ctx, 42))
// Add a company by id or external_id
must(client.Contacts.AddCompany(ctx, 42, gist.ContactCompanyParams{ID: 7}))
must(client.Contacts.AddCompany(ctx, 42, gist.ContactCompanyParams{ExternalID: "acme-1"}))
// Remove a company from a contact
must(client.Contacts.RemoveCompany(ctx, 42, 7))
```

`Extra` with an explicit JSON `null` for `company_id` detaches the contact from its company (`gist.Extra{"company_id": nil}`); `company_id` and `company_external_id` are mutually exclusive server-side.

## Conversations

```go
// List conversations (status, order, order_by, page, per_page,
// updated_since, created_since, starting_after)
must(client.Conversations.List(ctx, gist.ConversationListParams{Status: "open", PerPage: 20, Page: 1}))
must(client.Conversations.List(ctx, gist.ConversationListParams{Order: "asc", OrderBy: "updated_at", UpdatedSince: 1_700_000_000}))
must(client.Conversations.List(ctx, gist.ConversationListParams{StartingAfter: "opaque-cursor"}))

// Find, create and delete
id := 101
must(client.Conversations.Find(ctx, id))
must(client.Conversations.Create(ctx, gist.ConversationParams{
	From: map[string]any{"email": "ada@example.com"},
	Body: "Hello",
}))
must(client.Conversations.Delete(ctx, id))

// Close, snooze and reopen a conversation
must(client.Conversations.Update(ctx, id, gist.ConversationParams{State: "closed", TeammateID: 9}))
must(client.Conversations.Update(ctx, id, gist.ConversationParams{State: "snoozed", SnoozeUntil: 1_800_000_000, TeammateID: 9}))
must(client.Conversations.Update(ctx, id, gist.ConversationParams{State: "open", TeammateID: 9}))

// Messages and replies (message_type "reply" or "note")
must(client.Conversations.Messages(ctx, id, gist.ConversationMessagesParams{PerPage: 50}))
must(client.Conversations.Messages(ctx, id, gist.ConversationMessagesParams{WithNotes: true}))
must(client.Conversations.Reply(ctx, id, gist.ConversationParams{
	MessageType: "reply",
	From:        map[string]any{"type": "teammate", "teammate_id": 9},
	Body:        "Hi Ada!",
}))
must(client.Conversations.Reply(ctx, id, gist.ConversationParams{
	MessageType: "note",
	From:        map[string]any{"type": "teammate", "teammate_id": 9},
	Body:        "Follow up next week",
}))

// Assignment and priority
must(client.Conversations.Assign(ctx, id, gist.ConversationParams{TeammateID: 9, AssigneeID: 9, AssigneeType: "teammate"}))
must(client.Conversations.Unassign(ctx, id, gist.ConversationParams{TeammateID: 9}))
must(client.Conversations.Prioritize(ctx, id, gist.ConversationParams{TeammateID: 9, Priority: "priority"}))

// Conversation counts
must(client.Conversations.Counts(ctx))
must(client.Conversations.TeamCounts(ctx))
must(client.Conversations.TeammateCounts(ctx))

// Tag and untag a message
must(client.Conversations.Tag(ctx, id, gist.ConversationParams{MessageID: 500, Tags: "vip, trial"}))
// Conversation tags are separate from contact tags: take tag_id from the
// conversation's "tags", not from Tags.List.
must(client.Conversations.Untag(ctx, id, gist.ConversationParams{MessageID: 500, TagID: 12}))
```

Use literal map key `"from"` for sender and actor maps; there is no reserved-key alias in Go. `Conversations.Unassign` forces `assignee_id` to JSON `null` even if the caller supplied a value, without mutating the caller's input. `Conversations.Untag` sends a `DELETE` with a JSON body and `Content-Type: application/json`. `Conversations.Update` accepts `State`, `Status`, `SnoozeUntil`, `Title`, `CustomProperties`, `TeammateID`, `Email`, `Type` and `Extra`; include an actor teammate or bot when changing state. `Conversations.Search` and `Tickets.Search` are POST searches allowed for read-only API keys. `Conversations.ConvertToTicket` requires `write_tickets` and `write_conversations` and returns the unwrapped ticket; see [Tickets](#tickets).

### Search

```go
filters := []map[string]any{
	{"criteria": []map[string]any{{"key": "state", "operator": "=", "value": "open"}}},
}
results := must(client.Conversations.Search(ctx, filters, gist.ConversationSearchParams{PerPage: 50}))
fmt.Println(results.At(0)["id"])
if results.HasNextPage() {
	following := must(results.NextPage(ctx))
	fmt.Println(following.At(0)["id"])
}
```

`Conversations.Search(ctx, filterQuery, params...)` sends `POST /conversations/search`. The JSON body always contains `filter_query`; a nil `filterQuery` becomes `[]`. List options (`Page`, `PerPage`, `Order`, `OrderBy`, `Sort`, `Status`, `UpdatedSince`, `CreatedSince`, `StartingAfter`, `Extra`) go in the query string. `NextPage` and `Pager` re-POST the exact original body to the link's path and query; they never switch to GET. Foreign link hosts are ignored and resolved against the configured `base_url`, so the token never goes to the link host. POST search is not retried after a 503.

The first argument is `filterQuery`; see the API reference for [`filter_query`](https://developers.getgist.com/api/#search-conversations).

## Events

```go
// List events; event_type "all" includes built-in events, otherwise custom only.
must(client.Events.List(ctx, gist.EventListParams{EventType: "all", PerPage: 50}))

// Track an event
must(client.Events.Track(ctx, gist.EventParams{
	EventName:  "Clicked Signup Button",
	Email:      "ada@example.com",
	Properties: map[string]any{"plan": "pro"},
}))
```

`EventParams.OccurredAt` is a `*int64` so a present zero timestamp is distinguished from omission. `events.track` and `events.list` are API key/OAuth scoped as shown in [Authentication](#authentication); `events.track` is API key only.

## Tags

```go
// List, create and rename tags
must(client.Tags.List(ctx, gist.TagListParams{PerPage: 50}))
tag := must(client.Tags.Create(ctx, gist.TagParams{Name: "VIP"}))
must(client.Tags.Update(ctx, tag["id"], gist.TagParams{Name: "VIP customers"}))

// Tag contacts (creates the tag if needed); pass ID to use an existing tag
must(client.Tags.TagContacts(ctx, gist.TagContactsParams{
	Name:     "VIP",
	Contacts: []map[string]any{{"email": "ada@example.com"}},
}))
must(client.Tags.TagContacts(ctx, gist.TagContactsParams{
	ID:       727,
	Name:     "VIP",
	Contacts: []map[string]any{{"id": 42}, {"user_id": "user-123"}},
}))

// Remove a tag from contacts
must(client.Tags.UntagContacts(ctx, gist.TagContactsParams{
	Name:     "VIP",
	Contacts: []map[string]any{{"email": "ada@example.com"}},
}))
must(client.Tags.UntagContacts(ctx, gist.TagContactsParams{
	ID:       727,
	Name:     "VIP",
	Contacts: []map[string]any{{"id": 42}},
}))

// Delete a tag
must(client.Tags.Delete(ctx, tag["id"]))
```

`Tags.Create` sends only the validated `Name`. `Tags.Update` sends POST with the positional `id` and `name` forced. `Tags.TagContacts` and `Tags.UntagContacts` require a non-blank `Name`, a non-empty `Contacts` array of map/object values, and an optional `ID` that is omitted when nil; `untag_contacts` forces `"untag": true` on new string-keyed copies without mutating caller inputs. Tags list metadata is read from `page` when `pages` is absent.

## Subscription types

```go
must(client.SubscriptionTypes.List(ctx))
must(client.SubscriptionTypes.Find(ctx, 43))

// Subscribe or unsubscribe a contact by email, user_id or contact_id
must(client.SubscriptionTypes.Subscribe(ctx, 43, gist.SubscriptionTypeParams{Email: "ada@example.com"}))
must(client.SubscriptionTypes.Subscribe(ctx, 43, gist.SubscriptionTypeParams{UserID: "user-123"}))
must(client.SubscriptionTypes.Subscribe(ctx, 43, gist.SubscriptionTypeParams{ContactID: 42}))
must(client.SubscriptionTypes.Unsubscribe(ctx, 43, gist.SubscriptionTypeParams{Email: "ada@example.com"}))
```

`SubscriptionTypes.Subscribe` forces `subscribed_status: true` and `Unsubscribe` forces `subscribed_status: false`. Both return the whole response body; they have no expected marker, so HTTP 200 bodies with `errors` are returned unchanged. These operations and `List`/`Find` are API key only. The list endpoint is not paginated and returns empty `Pages`.

## Segments

```go
must(client.Segments.List(ctx, gist.SegmentListParams{Page: 1, PerPage: 20, IncludeCount: true}))
must(client.Segments.Find(ctx, 7, gist.SegmentFindParams{IncludeCount: true}))
```

`IncludeCount` is an `any` query field: nil is omitted, while `false` and `0` are preserved. Segments are API key only.

## Forms

```go
must(client.Forms.List(ctx, gist.FormListParams{Page: 1, PerPage: 20}))
must(client.Forms.Find(ctx, 42161287))
must(client.Forms.Submissions(ctx, 42161287, gist.FormSubmissionListParams{
	Page:              1,
	PerPage:           50,
	SubscriptionState: "active",
}))
must(client.Forms.Subscribe(ctx, 42161287, gist.FormSubscribeParams{
	Fields: map[string]any{"name": "Ada", "email": "ada@example.com"},
}))
```

`Forms.Find` sends GET `/forms?form_id=:id`. `Forms.Subscribe` accepts `Fields` and returns the flat acknowledgement or redirect object including `confirmation_pending`; it has no expected marker, so HTTP 200 error bodies are returned unchanged. `FormSubscribeParams.SubmittedAt` is a `*int64` pointer. Forms operations are API key only.

## Campaigns

```go
must(client.Campaigns.List(ctx, gist.CampaignListParams{Page: 1, PerPage: 20}))
must(client.Campaigns.Find(ctx, 39))
must(client.Campaigns.Subscribe(ctx, 39, gist.CampaignParams{Email: "ada@example.com"}))
must(client.Campaigns.Subscribe(ctx, 39, gist.CampaignParams{UserID: "user-123"}))
must(client.Campaigns.Unsubscribe(ctx, 3, gist.CampaignParams{Email: "jane@example.com"}))
```

`Campaigns.Subscribe` forces the positional `id`; `Campaigns.Unsubscribe` forces `id` and `unsubscribed: true`. Both return the whole response body including the `campaign` wrapper. `CampaignParams.StartingEmailIndex` is a `*int` pointer. Campaigns are API key only.

## Teams

```go
must(client.Teams.List(ctx))
must(client.Teams.Find(ctx, 814865))
```

Teams are not paginated: the `Page` has `Pages == map[string]any{}` and `HasNextPage()` is false. OAuth tokens with `read_teams` and API keys can read teams.

## Teammates

```go
must(client.Teammates.List(ctx))
must(client.Teammates.Find(ctx, 9539))
must(client.Teammates.FindBy(ctx, gist.TeammateLookup{Email: "agent@example.com"}))
```

When no active teammate matches, `Teammates.Find` and `Teammates.FindBy` currently return HTTP 500 (`*gist.ServerError`) because the API answers 500 instead of 404 (known server defect #111) until the API is fixed. The client maps the actual status: a 404 returns `*gist.NotFoundError`, while the current 500 returns `*gist.ServerError`; there is no blanket exemption for teammate errors. `TeammateLookup.Email` is validated locally as non-blank. Teams and teammates are not paginated; both are readable with OAuth `read_teammates`.

## Companies

```go
// List companies (external_id and domain aren't filters: use FindBy)
must(client.Companies.List(ctx, gist.CompanyListParams{Page: 1, PerPage: 20}))

// Find by id, external_id or domain
must(client.Companies.Find(ctx, 7))
must(client.Companies.FindBy(ctx, gist.CompanyLookup{ExternalID: "acme-1"}))
must(client.Companies.FindBy(ctx, gist.CompanyLookup{Domain: "acme.com"}))

// Create or update: matches an existing company by external_id, then domain
must(client.Companies.Create(ctx, gist.CompanyParams{
	ExternalID: "acme-1",
	Name:       "Acme",
	Domain:     "acme.com",
}))

// Update and delete
must(client.Companies.Update(ctx, 7, gist.CompanyParams{Name: "Acme Inc"}))
must(client.Companies.Delete(ctx, 7))

// List a company's contacts
must(client.Companies.Contacts(ctx, 7))

// Company properties (custom fields)
must(client.CompanyProperties.List(ctx))
must(client.CompanyProperties.Create(ctx, gist.CompanyPropertyParams{
	Name:        "Monthly Spend",
	DataType:    "number",
	Description: "MRR in USD",
}))
```

`Companies.List` rejects `external_id` and `domain` locally with `*gist.ArgumentError` pointing to `Companies.FindBy`; `Companies.FindBy` requires exactly one non-blank `ExternalID` or `Domain`. `Companies.Create` upserts by `external_id` then normalised domain and returns the unwrapped company; conflicting identifiers return plain `*gist.APIError` with status 409. `Companies.Delete` returns the pre-delete company. `CompanyParams` uses non-pointer strings for profile fields and pointer-like `any` fields for nullable numeric or boolean fields; use `Extra` for explicit JSON `null` or empty strings. Company properties are not paginated. Company operations are API key only.

## Notes

```go
// Notes on a contact
must(client.ContactNotes.List(ctx, 42))

// Create a note; AuthorID is a teammate id
must(client.ContactNotes.Create(ctx, 42, gist.NoteParams{Content: "Called about renewal", AuthorID: 9}))

// Find, update and delete a note
must(client.ContactNotes.Find(ctx, 42, 5))
must(client.ContactNotes.Update(ctx, 42, 5, gist.NoteParams{Content: "Updated note"}))
must(client.ContactNotes.Delete(ctx, 42, 5))
```

`client.CompanyNotes` takes a company ID the same way:

```go
must(client.CompanyNotes.List(ctx, 7))
must(client.CompanyNotes.Create(ctx, 7, gist.NoteParams{Content: "Renewal is next month", AuthorID: 9}))
must(client.CompanyNotes.Find(ctx, 7, 3))
must(client.CompanyNotes.Update(ctx, 7, 3, gist.NoteParams{Content: "Renewal moved"}))
must(client.CompanyNotes.Delete(ctx, 7, 3))
```

Parent IDs are positional and parent-first; local validation errors name the parent (`contact_id` or `company_id`) before the note `id`. Notes are API key only.

## Pipelines and stages

```go
// Pipelines
must(client.Pipelines.List(ctx))
must(client.Pipelines.Find(ctx, 3))
must(client.Pipelines.Create(ctx, gist.PipelineParams{
	Name: "Sales",
	Stages: []map[string]any{
		{"name": "Lead", "probability": 10},
		{"name": "Won", "probability": 100},
	},
}))
must(client.Pipelines.Update(ctx, 3, gist.PipelineParams{Name: "Sales"}))
// Deleting the default pipeline returns UnprocessableEntityError; a pipeline
// with deals returns plain APIError with status 409.
must(client.Pipelines.Delete(ctx, 3))

// Stages belong to a pipeline
must(client.Stages.List(ctx, 3))
must(client.Stages.Find(ctx, 3, 11))
must(client.Stages.Create(ctx, 3, gist.StageParams{Name: "Demo", Probability: 50}))
must(client.Stages.Update(ctx, 3, 11, gist.StageParams{Name: "Demo booked"}))
must(client.Stages.Delete(ctx, 3, 11))
```

Pipelines and stages are not paginated; list pages have empty metadata. A pipeline with deals returns plain `*gist.APIError` with status 409 and code `not_empty`; deleting the default pipeline or changing won/lost stage fields returns `*gist.UnprocessableEntityError`. `StageParams.Probability` and `Position` are `any` fields so zero/empty numeric values can be sent when desired. These operations are API key only.

## Deals

```go
// List deals (external_id isn't a filter: use FindBy)
must(client.Deals.List(ctx, gist.DealListParams{PipelineID: 3, Status: "open"}))

// Find by id or external_id
must(client.Deals.Find(ctx, 21))
must(client.Deals.FindBy(ctx, gist.DealLookup{ExternalID: "crm-21"}))

// Create or update: matches an existing deal by external_id
must(client.Deals.Create(ctx, gist.DealParams{
	ExternalID: "crm-21",
	Name:       "Acme renewal",
	StageID:    11,
	Amount:     4990,
}))

// Update and delete
must(client.Deals.Update(ctx, 21, gist.DealParams{Amount: 5000}))
must(client.Deals.Delete(ctx, 21))
```

`Deals.List` rejects `external_id` locally with `*gist.ArgumentError` pointing to `Deals.FindBy`; `Deals.FindBy` requires a non-blank `ExternalID`. A new deal requires `Name` and `StageID`; `Amount` defaults to `0`. Updating `ContactIDs` replaces the deal's linked contacts, and `CustomProperties` merges with explicit `null` deleting keys. `DealParams.CloseAt` is `any` and accepts Unix seconds or `nil` omission; use `Extra` for explicit JSON `null`. Deals are API key only.

## Articles and collections

```go
// IDs are the slug_id from the API responses
must(client.Articles.List(ctx, gist.ArticleListParams{Status: "published"}))
must(client.Articles.Find(ctx, "how-to-reset"))
must(client.Articles.Search(ctx, gist.ArticleSearchParams{SearchText: "refund"}))
must(client.Articles.Settings(ctx))

// Create, update and delete articles; ParentID is a collection's slug_id
must(client.Articles.Create(ctx, gist.ArticleParams{
	ParentID: ptr("2"),
	Translations: map[string]any{
		"en": map[string]any{
			"title":       "Refunds",
			"description": "How refunds work",
			"html_text":   "<p>…</p>",
			"status":      "draft",
			"author_id":   9,
		},
	},
}))
must(client.Articles.Update(ctx, "how-to-reset", gist.ArticleParams{
	Translations: map[string]any{
		"en": map[string]any{
			"title":     "Refund policy",
			"html_text": "<p>…</p>",
			"status":    "published",
			"author_id": 9,
		},
	},
}))
must(client.Articles.Delete(ctx, "how-to-reset")) // removes every translation; returns {"message": ...}

// Collections
must(client.Collections.List(ctx))
must(client.Collections.Find(ctx, "getting-started"))
must(client.Collections.Create(ctx, gist.CollectionParams{
	Translations: map[string]any{
		"en": map[string]any{
			"name":        "Billing",
			"description": "Billing help",
			"icon":        "credit-card",
		},
	},
	ParentCollectionID: ptr("getting-started"),
}))
// Collections.Update currently returns HTTP 500 from the API (fixed server-side separately).
must(client.Collections.Update(ctx, "getting-started", gist.CollectionParams{
	Translations: map[string]any{
		"en": map[string]any{
			"name":        "Getting started",
			"description": "Start here",
			"icon":        "book",
		},
	},
}))
must(client.Collections.Delete(ctx, "getting-started")) // returns {"message": ...}
```

An unsupported locale can produce a successful response containing only a `message`. Check for the expected ID before using a newly created article or collection.

Until the API is fixed:

- The page links of `Articles.Search` drop `search_text` and other unlisted filters, so `NextPage` and `Pager` return unfiltered results. To work around this, pass `Page` explicitly on each `Articles.Search` call with the original `SearchText`:

```go
for pageNumber := 1; ; pageNumber++ {
	page := must(client.Articles.Search(ctx, gist.ArticleSearchParams{
		SearchText: "refund",
		Page:       pageNumber,
	}))
	for _, article := range page.Items {
		fmt.Println(article["slug_id"])
	}
	if !page.HasNextPage() {
		break
	}
}
```

- `Collections.Update` currently returns HTTP 500 on `PATCH /collections/:id` (external-api #97); the smoke command skips it until fixed.

Article and collection IDs are `slug_id` strings; `ArticleParams.ParentID` and `SecondaryIDs` and `CollectionParams.ParentCollectionID` are collection IDs. Article translations require `title`, `html_text` and `author_id` and default to `status: "draft"`; collection translations are locale maps with `name`, `description` and `icon`. `Articles.Search` uses `GET /articles/search` with `Language` (not `locale`) and returns only published articles. Deleting an article or collection returns the whole `{"message": ...}` body. Create/update validation failures sometimes arrive as HTTP 200 with `errors` and return `*gist.UnprocessableEntityError` retaining status 200. `ArticleParams.ParentID` and `CollectionParams.ParentCollectionID` are `*string` pointers; explicit `null` or empty values can be carried through `Extra`. Content resources are API key only.

## Collection and Help Center contents

```go
// Read a collection's ordered slots or the Help Center home collections
page := must(client.Collections.Contents(ctx, "42", gist.CollectionContentsListParams{
	Language: "en",
	Page:     1,
	PerPage:  50,
}))
for _, item := range page.Items {
	fmt.Println(item["position"], item["type"], item["id"])
}
must(client.HelpCenter.Contents(ctx, gist.HelpCenterContentsListParams{Language: "en"}))

// Updates send only a JSON object with one of Order, Move or Remove
must(client.Collections.UpdateContents(ctx, "42", gist.CollectionContentsParams{
	Move:     []any{"article_7", map[string]any{"type": "collection", "id": 8}},
	Position: ptr(1),
}))
must(client.Collections.UpdateContents(ctx, "42", gist.CollectionContentsParams{
	Order: []any{"article_7", "collection_8"},
}))
must(client.Collections.UpdateContents(ctx, "42", gist.CollectionContentsParams{
	Remove: []any{"collection_8"},
}))
must(client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{
	Order: []any{"collection_42", "collection_57"},
}))
must(client.HelpCenter.UpdateContents(ctx, gist.HelpCenterContentsParams{
	Remove: []any{"collection_57"},
}))
```

`Collections.Contents` and `HelpCenter.Contents` send `GET` with `Language`, `Page` and `PerPage` (maximum 60), return a `*gist.Page` whose records come from `items` and whose metadata comes from `page`, and preserve `language` in server next links. Updates send only a JSON object with no query parameters and return the whole `{"success": true}` body; the `success` marker makes a body containing `errors` raise `*gist.UnprocessableEntityError`. Supply exactly one of `Order`, `Move` or `Remove`; `Position` is a `*int` allowed only with `Move` (use a pointer to send an explicit zero), `Order` lists every slot, `Move` and `Remove` take 1–100 unique entries, and the Help Center home or any `Remove` accepts collections only. Entries are `article_N` or `collection_N` strings or `map[string]any{"type": "article" | "collection", "id": N}` objects and are sent unchanged. The server returns flat HTTP 422 messages for invalid combinations; the client performs no business validation. These contents endpoints are API key only: read-only keys can read, but updating returns `*gist.PermissionError`, and PATCH requests are never retried after uncertain delivery.

## Article redirects

```go
// List redirects with optional locale, literal search text, page and per_page (up to 100)
page := must(client.ArticleRedirects.List(ctx, gist.ArticleRedirectListParams{
	Locale:  "en",
	Q:       "100% old",
	Page:    1,
	PerPage: 25,
}))
for _, redirect := range page.Items {
	fmt.Println(redirect["from_url"])
}

must(client.ArticleRedirects.Find(ctx, 8))
must(client.ArticleRedirects.Create(ctx, gist.ArticleRedirectParams{
	FromURL:    "/article/42-old.md?ref=email",
	Locale:     "en",
	TargetType: "article",
	TargetID:   71,
	Anchor:     ptr("#tags"),
}))
// Update replaces the destination; omitting Anchor clears it.
must(client.ArticleRedirects.Update(ctx, 8, gist.ArticleRedirectParams{
	TargetType: "collection",
	TargetID:   99,
}))
deleted := must(client.ArticleRedirects.Delete(ctx, 8)) // {"id": 8, "deleted": true}
```

`ArticleRedirects.List` sends `GET /article_redirects` with `Locale`, `Q`, `Page` and `PerPage` (maximum 100), returns a `*gist.Page` whose records come from `redirects` and whose metadata comes from `page`, and follows server next links with the query filters preserved. `FromURL` and `Locale` select the source; `TargetType` is `article`, `collection` or `help_center`, with `TargetID` required for articles and collections and optional `Anchor` for article destinations. `Update` replaces the whole destination, so omitting `Anchor` or sending it as `nil` clears it; source edits such as `FromURL` or `Locale` are forwarded and rejected by the server with `422`. `Delete` sends a bodyless `DELETE` and returns the whole `{"id": ..., "deleted": true}` body; the `deleted` marker makes a body containing `errors` raise `*gist.UnprocessableEntityError`. Article redirects are API key only: read-only keys can list and find, but creating, updating or deleting returns `*gist.PermissionError`. Use `Extra` to send explicit JSON `null` or custom fields. `TargetID` and `Anchor` are optional, and `Anchor` is a `*string`.

## Tickets

```go
// Ticket reads are GET-only; types and states are single-page lists.
types := must(client.TicketTypes.List(ctx))
archivedTypes := must(client.TicketTypes.List(ctx, gist.TicketTypeListParams{Archived: true}))
for _, ticketType := range archivedTypes.Items {
	fmt.Println(ticketType["id"], ticketType["name"])
}
type7 := must(client.TicketTypes.Find(ctx, 7, gist.TicketTypeFindParams{Archived: true}))

states := must(client.TicketStates.List(ctx))
for _, state := range states.Items {
	fmt.Println(state["id"], state["category"], state["archived"])
}

tickets := must(client.Tickets.List(ctx, gist.TicketListParams{
	Kind:    "internal",
	Page:    1,
	PerPage: 50,
	OrderBy: "updated_at",
	Order:   "desc",
}))
for _, ticket := range tickets.Items {
	fmt.Println(ticket["id"], ticket["title"])
}
next := must(tickets.NextPage(ctx))
if next != nil {
	fmt.Println(next.Items)
}
ticket := must(client.Tickets.Find(ctx, 7))

// Search with nested criteria; paging and time filters are query options.
criteria := []map[string]any{
	{"criteria": []map[string]any{
		{"key": "kind", "operator": "=", "value": "internal"},
		{"key": "title", "operator": "~", "value": "refund"},
	}},
}
found := must(client.Tickets.Search(ctx, criteria, gist.TicketSearchParams{
	Page:         1,
	PerPage:      10,
	OrderBy:      "updated_at",
	Order:        "asc",
	CreatedSince: 1_735_000_000,
	UpdatedSince: 1_735_000_100,
}))
for _, foundTicket := range found.Items {
	fmt.Println(foundTicket["id"], foundTicket["title"])
}
if found.HasNextPage() {
	nextFound := must(found.NextPage(ctx))
	fmt.Println(len(nextFound.Items))
}
emptySearch := must(client.Tickets.Search(ctx, nil))
fmt.Println(emptySearch.Empty())

// Create customer and internal tickets. Customer creation and conversion
// need write_conversations as well as write_tickets.
customerTicket := must(client.Tickets.Create(ctx, gist.TicketParams{
	TicketTypeID:      9,
	Title:             "Refund",
	Description:       ptr("Charged twice"),
	Fields:            map[string]any{"14": "Size", "15": true},
	SkipNotifications: ptr(false),
	Contact:           map[string]any{"email": "ada@example.com"},
	Message:           map[string]any{"body": "I was charged twice", "from": map[string]any{"type": "contact"}},
	TeammateID:        5,
}))
internalTicket := must(client.Tickets.Create(ctx, gist.TicketParams{
	TicketTypeID: 10, Title: "Stock", Contact: map[string]any{"id": 42},
	ConversationID: 77, TeammateAssignedID: 5, From: map[string]any{"type": "bot"},
}))
noTeamTicket := must(client.Tickets.Create(ctx, gist.TicketParams{
	TicketTypeID: 10, Title: "Stock", Contact: map[string]any{"id": 42},
	ConversationID: 77, TeammateAssignedID: 5, From: map[string]any{"type": "bot"},
	Extra: gist.Extra{"team_assigned_id": nil},
}))

// Convert a conversation to a ticket. A duplicate returns a plain *gist.APIError
// with status 409 and the existing ticket under "ticket" in its Body.
converted := must(client.Conversations.ConvertToTicket(ctx, 42, gist.TicketParams{
	TicketTypeID: 9, SkipNotifications: ptr(false), TeammateID: 5,
}))

// Update a ticket; Extra with a nil value sends explicit null clears.
updated := must(client.Tickets.Update(ctx, 7, gist.TicketParams{
	Title:             "Recount",
	Fields:            map[string]any{"14": "Billing", "15": nil, "16": 3, "17": false},
	SkipNotifications: ptr(false),
	From:              map[string]any{"type": "teammate", "teammate_id": 5},
	Extra:             gist.Extra{"description": nil},
}))
fmt.Println(customerTicket["id"], internalTicket["id"], noTeamTicket["id"], converted["id"], updated["id"])

// Read a ticket's private notes, add a note, assign or unassign it and change
// its status. Import "time" for the snooze timestamp.
notes := must(client.Tickets.Messages(ctx, 7, gist.TicketMessagesParams{
	PerPage: 50, OrderBy: "updated_at", Order: "asc",
}))
for _, note := range notes.Items {
	fmt.Println(note["id"], note["author"], note["body"])
}
if notes.HasNextPage() {
	nextNotes := must(notes.NextPage(ctx))
	fmt.Println(len(nextNotes.Items))
}
note := must(client.Tickets.AddNote(ctx, 7, gist.TicketParams{
	TeammateID: 5, Body: "Stock checked", MessageType: "note",
}))
assigned := must(client.Tickets.Assign(ctx, 7, gist.TicketParams{
	AssigneeID: 9, AssigneeType: "team",
}))
unassigned := must(client.Tickets.Assign(ctx, 7, gist.TicketParams{
	Extra: gist.Extra{"assignee_id": nil},
}))
snoozed := must(client.Tickets.ChangeStatus(ctx, 7, gist.TicketParams{
	State: "snoozed", SnoozeUntil: time.Now().Add(time.Hour).Unix(), Email: "ada@example.com",
}))
fmt.Println(note["id"], assigned["team_assigned_id"], unassigned["team_assigned_id"], snoozed["state"], snoozed["snoozed_until"])

// Link and unlink a conversation, then share and delete distinct tickets.
// Share needs a pre-linked ticket, so it never reuses the unlinked ticket.
linked := must(client.Tickets.Link(ctx, 7, gist.TicketParams{
	ConversationID: 42, From: map[string]any{"type": "bot"},
}))
unlinked := must(client.Tickets.Unlink(ctx, 7, gist.TicketParams{
	ConversationID: 42, TeammateID: 5,
}))
shared := must(client.Tickets.Share(ctx, 8))
sharedWithActor := must(client.Tickets.Share(ctx, 9, gist.TicketParams{
	From: map[string]any{"type": "bot"},
}))
deleted := must(client.Tickets.Delete(ctx, 10))
deletedWithActor := must(client.Tickets.Delete(ctx, 11, gist.TicketParams{
	Email: "ada@example.com",
}))
fmt.Println(linked["linked_conversation_id"], unlinked["linked_conversation_id"], shared["shared"], sharedWithActor["shared"], deleted["id"], deletedWithActor["id"])
```

`TicketTypes.List` and `TicketStates.List` send `GET /ticket_types` and `GET /ticket_states` and return a `*gist.Page` whose records come from `ticket_types` or `ticket_states`, with empty `Pages` and no next page. `TicketTypeListParams.Archived: true` sends `archived=true` and selects archived types only; false or omitted selects active types. `TicketTypes.Find` needs `Archived: true` to find an archived type and otherwise returns `*gist.NotFoundError`. `TicketStates.List` always includes archived states. `Tickets.List` sends `GET /tickets` with `Kind` (`customer` or `internal`), `Page`, `PerPage` (default 50, maximum 150), `OrderBy` (`updated_at` or `created_at`), `Sort` (the `sort` alias; the server prefers it when both are sent), `Order` (`asc` or `desc`) and the opaque `StartingAfter` cursor; records come from `tickets` and metadata from `pages`. An empty result returns `{"tickets":{}}`, which becomes an empty `*gist.Page` with no next page. `NextPage` follows `pages.next` unchanged, preserving filters and opaque cursor suffixes such as `.bound` for ascending `updated_at`, and stops after an empty final page. `TicketTypes.Find` and `Tickets.Find` unwrap the `ticket_type` and `ticket` envelopes and return the complete record.

`Tickets.Search(ctx, filterQuery, params...)` sends `POST /tickets/search` with a JSON body that always contains `filter_query`; a nil `filterQuery` becomes `[]`, and the body is snapshotted so caller mutations after the call do not change later pages. Paging and time options (`Page`, `PerPage` maximum 150, `Order`, `OrderBy`, `Sort`, `StartingAfter`, `CreatedSince`, `UpdatedSince`, `Extra`) go in the query string, and `created_since` and `updated_since` are Unix timestamps in integer seconds. `NextPage` and `Pager` re-POST the exact original body to the link's path and query, never GET, preserving query filters and opaque cursor suffixes such as `.bound`; lazy paging stops when a next link repeats, and an empty `{"tickets":{}}` response ends iteration. POST search is not retried after a 503. Invalid filter_query, pagination, cursor or time filters return HTTP 400 `*gist.BadRequestError`; missing, foreign or unavailable tickets return HTTP 404 `*gist.NotFoundError`. Ticket endpoints require OAuth `read_tickets` for reads and `write_tickets` for writes, or a workspace API key; `Tickets.Search` is allowlisted for read-only API keys.

`Tickets.Create` sends `POST /tickets`, `Conversations.ConvertToTicket` sends `POST /conversations/:conversation_id/convert` and `Tickets.Update` sends `PATCH /tickets/:id`, all as JSON with no query string, returning the unwrapped `ticket` envelope (HTTP 201 for create and convert, HTTP 200 for update) and preserving unknown ticket fields. `TicketParams` carries `TicketTypeID`, `TicketStateID`, `CompanyID`, `Title`, `Description` (`*string`), `Fields`, `SkipNotifications` (`*bool`, so `false` is sent explicitly), `Contact`, `Message`, `Body`, `MessageType`, `ConversationID`, `TeamAssignedID`, `TeammateAssignedID`, `AssigneeID`, `AssigneeType`, `State`, `SnoozeUntil`, `TeammateID`, `Email`, `From` and `Extra`; nested maps and custom field values pass through unchanged and caller inputs are never mutated. Customer creation takes `Contact` with one of `id`, `user_id` or `email` and `Message` with `body` and `from`; internal creation takes `ConversationID`, `TeamAssignedID` and `TeammateAssignedID`, where omitting `TeamAssignedID` uses the ticket type's default team and `Extra: gist.Extra{"team_assigned_id": nil}` sends explicit null for no team. `Tickets.Update` forwards only the supplied keys; use `Extra` with a nil value for explicit null clears such as `description` or `company_id`. `Tickets.Update` and `Conversations.ConvertToTicket` validate their path IDs locally before any request; invalid or forbidden keys are left to the server, which rejects them with HTTP 422 `*gist.UnprocessableEntityError`. A duplicate conversion returns a plain `*gist.APIError` with status 409 and the existing ticket under `"ticket"` in its raw `Body`; every call is an explicit request, never replayed. Customer `Tickets.Create` and `Conversations.ConvertToTicket` also require `write_conversations` for OAuth tokens; read-only API keys receive HTTP 403 `*gist.PermissionError` on all writes. Writes are never retried after an uncertain delivery, read timeout, reset, 503 or other 5xx; local validation and server validation failures such as 400, 403, 404, 409 and 422 are raised with their typed error classes.

`Tickets.Messages(ctx, ticketID, params...)` sends `GET /tickets/:ticket_id/messages` with `TicketMessagesParams` (`Page`, `PerPage` maximum 150, `Order`, `OrderBy`, `Sort`, `StartingAfter`, `Extra`) and returns a `*gist.Page` whose records come from `messages` and metadata from `pages`; an empty result returns no records with empty `Pages`, and `NextPage` follows `pages.next` unchanged, preserving opaque cursor suffixes such as `.bound`. `Tickets.AddNote` sends `POST /tickets/:ticket_id/messages` and returns the unwrapped `message` envelope; `Tickets.Assign` sends `PATCH /tickets/:ticket_id/assign` and `Tickets.ChangeStatus` sends `PATCH /tickets/:ticket_id/status`, both returning the unwrapped `ticket` envelope. These methods take `TicketParams` with `Body`, `MessageType` (`note`; any other value such as `reply` is rejected by the server with HTTP 422 code `internal_ticket_notes_only`), `AssigneeID`, `AssigneeType` (`team` assigns a team), `State` (`open`, `closed` or `snoozed`), `SnoozeUntil` (Unix seconds) and the shared actor fields `TeammateID`, `Email` and `From`. Use `Extra: gist.Extra{"assignee_id": nil}` for explicit null unassignment. These routes apply to internal tickets only; customer tickets return HTTP 422 code `use_conversation` without any conversation request, and notes never post to the customer conversation. `ticket_id` is validated locally before any request. Read-only API keys can call `Tickets.Messages` but receive HTTP 403 `*gist.PermissionError` on note, assignment and status writes, which are never retried after an uncertain delivery, read timeout, reset, 503 or other 5xx.

`Tickets.Link` sends `POST /tickets/:ticket_id/link` with `ConversationID` and optional actor fields in `TicketParams` as JSON and returns the unwrapped `ticket` envelope. `Tickets.Unlink` sends `DELETE /tickets/:ticket_id/link` with `conversation_id` in the JSON body and `Content-Type: application/json`, never in the query string, and returns the unwrapped updated ticket. `Tickets.Share` sends `POST /tickets/:ticket_id/share` and returns the unwrapped ticket, sending an empty JSON object `{}` when optional actor attrs are omitted. `Tickets.Delete` sends `DELETE /tickets/:id`, returning the unwrapped deleted ticket from HTTP 200; when actor attrs are omitted it sends no body and no `Content-Type`, and when provided it sends them as JSON. All four act on internal tickets only and require `write_tickets` (read-only API keys return HTTP 403 `*gist.PermissionError`); customer tickets return HTTP 422 code `use_conversation`, and server validation surfaces `other_contact`, `shared` or `already_shared` errors as `*gist.UnprocessableEntityError`. `ticket_id` and `id` are validated locally before any request; writes are never retried after an uncertain delivery, read timeout, reset, 503 or other 5xx. Deletion soft-deletes the internal conversation, so later `Tickets.Find` calls return 404.

## Ideas

```go
// List ideas with optional search, status filter, page and per_page (maximum 60).
ideas := must(client.Ideas.List(ctx, gist.IdeaListParams{
	Q:       "export report",
	Status:  "open",
	Page:    1,
	PerPage: 20,
}))
for _, idea := range ideas.Items {
	fmt.Println(idea["title"])
}

// Use the idea ID, never the ID of the linked post.
found := must(client.Ideas.Find(ctx, 42))
created := must(client.Ideas.Create(ctx, gist.IdeaParams{
	Title:       "Export reports as CSV",
	Description: ptr("Download the filtered report."),
}))
// Omitting Description preserves it; Extra sends explicit JSON null to clear it.
renamed := must(client.Ideas.Update(ctx, 42, gist.IdeaParams{
	Title: "Export filtered reports as CSV",
}))
cleared := must(client.Ideas.Update(ctx, 42, gist.IdeaParams{
	Extra: gist.Extra{"description": nil},
}))

// Show the proposed changes and ask before submitting the review.
updateBoth := false
preview := must(client.Ideas.StatusPreview(ctx, 42, gist.IdeaStatusParams{
	Status:     "in_progress",
	UpdateBoth: &updateBoth,
}))
review, ok := preview["review"].(string)
fmt.Printf("Idea %v → %v, post %v → %v, notification %v. Apply? [y/N] ",
	preview["idea"], preview["next_idea"], preview["post"], preview["next_post"], preview["notification"])
var answer string
if _, err := fmt.Scanln(&answer); err == nil && answer == "y" && ok && review != "" {
	changed := must(client.Ideas.ChangeStatus(ctx, 42, gist.IdeaStatusParams{
		Status:     "in_progress",
		UpdateBoth: &updateBoth,
		Review:     review,
	}))
	fmt.Println(found["id"], created["id"], renamed["title"], cleared["description"], changed["status"])
}
```

`Ideas.List` sends `GET /ideas` with `IdeaListParams` (`Q`, `Status`, `Page`, `PerPage` default 50 with maximum 60, and `Extra`), returns a `*gist.Page` whose records come from `ideas` and metadata comes from `pages`, and follows server `pages.next` links unchanged, preserving `q` and `status` filters. A blank ideas page (`{"ideas":[],"pages":{}}`) ends iteration. `NextPage` and `Pager` are lazy and never prefetch. `Ideas.Find` sends `GET /ideas/:id` and returns the unwrapped `idea` envelope. IDs are idea IDs; a linked post has its own separate ID, and these calls never use a post ID or inject a post `version`. The `id` argument is validated locally before any request on `Find`, `Update`, `StatusPreview` and `ChangeStatus`.

`Ideas.Create` sends `POST /ideas` and `Ideas.Update` sends `PATCH /ideas/:id`, both flat JSON with no query string and returning the unwrapped `idea` envelope without publishing a post. `IdeaParams` carries `Title`, `Description` (`*string`) and `Extra`. Omitting `Description` preserves an existing description on update; pass `Extra: gist.Extra{"description": nil}` for explicit JSON null to clear it, or point `Description` at `""` to send an empty string. Unknown or server-validated keys such as `status` can pass through `Extra` and are rejected by the server with HTTP 422 `*gist.UnprocessableEntityError` when invalid.

`Ideas.StatusPreview` sends `POST /ideas/:id/status_preview` and returns the unwrapped `preview` envelope with the review token and proposed idea/post states without writing. `IdeaStatusParams` carries `Status`, `UpdateBoth` (`*bool`, so explicit false is sent and preserved), `Review` (required by `ChangeStatus`; omit it on preview) and `Extra`; no post version is injected. `Ideas.ChangeStatus` sends `POST /ideas/:id/change_status` and returns the unwrapped `idea` envelope. Callers must present the preview and submit the `review` returned by it only after explicit approval; the SDK never auto-applies previews, refreshes reviews or resubmits changes. Keep `UpdateBoth` consistent between preview and change. A stale or mismatched review, or `update_both: true` without a linked published post and disabled sync, returns plain `*gist.APIError` with status 409 and code `not_valid`; preview again and approve the new review explicitly. Missing, hidden or unavailable workspaces return HTTP 404 `*gist.NotFoundError` (`Couldn't find Idea`, or `Couldn't find Post` on the status routes); invalid fields return HTTP 422 `*gist.UnprocessableEntityError`.

Ideas require OAuth `read_ideas` for `List` and `Find`, `write_ideas` for `Create` and `Update`, and `publish_feedback` for `StatusPreview` and `ChangeStatus`, or a full workspace API key. Read-only API keys can list and find; their POST and PATCH writes return HTTP 403 `*gist.PermissionError`. Writes are never retried after an uncertain delivery, read timeout, reset or 5xx; 429 responses and transient GET failures follow the normal retry rules.

## Idea issues

```go
// List linked issues and the provider/destination metadata (whole response, no paging).
issues := must(client.IdeaIssues.List(ctx, 42))
fmt.Println(issues["issues"], issues["providers"], issues["github_destination"], issues["jira_destination"])

// Search a connected external provider (read-only keys allowed; one POST, no paging).
found := must(client.IdeaIssues.Search(ctx, 42, gist.IdeaIssueSearchParams{
	Provider: "app-27",
	Query:    "Export reports",
}))
fmt.Println(found["issues"])

// Alternative: link an existing Linear issue (the API's default provider).
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{Identifier: "ENG-7"}))

// Alternative: link a GitHub issue with its optional connection revision.
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Provider: "github", Identifier: "#8", GitHubRevision: "gh-revision",
}))

// Alternative: link Jira or an external issue; confirm and revision are caller inputs.
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Provider: "jira", Identifier: "ENG-7", JiraRevision: "jira-revision", Confirm: ptr(true),
}))
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Provider: "app-27", Identifier: "stable-id", ProviderRevision: "provider-revision", Confirm: ptr(true),
}))

// Alternative: create a Linear issue. Only call after the caller approves and
// only with the caller's request_id, destination and explicit confirmation.
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Title: "Export reports", RequestID: "create-1", Confirm: ptr(true),
	Destination: "linear-destination-v1", ProjectsDeveloperAppID: 9,
}))

// Alternative: create a GitHub issue using the strings from github_destination.
github, _ := issues["github_destination"].(map[string]any)
repo, hasRepo := github["repository"].(string)
repoID, hasID := github["repository_id"].(string)
visibility, hasVisibility := github["visibility"].(string)
if hasRepo && hasID && hasVisibility {
	must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
		Provider: "github", Title: "Export reports", RequestID: "gh-1", Confirm: ptr(true),
		Repository: repo, RepositoryID: repoID, Visibility: visibility,
	}))
}

// Alternative: create a Jira issue. fields maps field IDs to scalar strings or numbers.
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Provider: "jira", Title: "Export reports", RequestID: "jira-1", Confirm: ptr(true),
	JiraRevision: "jira-revision", Fields: map[string]any{"priority": "3", "customfield_1": 2.5},
}))

// Alternative: create an external provider (app-N) issue.
must(client.IdeaIssues.Create(ctx, 42, gist.IdeaIssueParams{
	Provider: "app-27", Title: "Export reports", RequestID: "app-1", Confirm: ptr(true),
	ProviderRevision: "provider-revision",
}))

// Toggle sync on linked issue 7. Confirm and Sync are explicit caller values;
// false is preserved and the SDK never toggles sync or adds confirmation.
must(client.IdeaIssues.Update(ctx, 42, 7, gist.IdeaIssueParams{
	Sync: ptr(false), Confirm: ptr(true),
}))

// Re-read issue 7 from its provider. Refresh takes no attributes and sends no body.
must(client.IdeaIssues.Refresh(ctx, 42, 7))

// Use the linked provider application's Gist OAuth grant for an external link.
// Supply a unique UUID per delivery. Send within 300 seconds and reuse the
// same event, including its timestamp, for any explicit retry.
providerClient := must(gist.NewClient(os.Getenv("GIST_PROVIDER_OAUTH_TOKEN")))
event := gist.IdeaIssueParams{
	DeliveryID: os.Getenv("GIST_DELIVERY_UUID"),
	Timestamp:  time.Now().Unix(),
	ExternalID: "ext-7",
	StateType:  "completed",
}
must(providerClient.IdeaIssues.StatusEvent(ctx, 42, 7, event))

// Unlink issue 7. Confirmation goes in the DELETE JSON body, never the query.
must(client.IdeaIssues.Unlink(ctx, 42, 7, gist.IdeaIssueParams{Confirm: ptr(true)}))
```

`IdeaIssues.List` sends `GET /ideas/:idea_id/issues` and `IdeaIssues.Search` sends `POST /ideas/:idea_id/issues/search`; both require OAuth `read_ideas` or a workspace API key, and read-only API keys can list and search. `IdeaIssues.Create` sends `POST /ideas/:idea_id/issues` to link an existing issue or create a new one and requires OAuth `write_ideas` or a full workspace API key (read-only keys get HTTP 403 `*gist.PermissionError`). `IdeaIssues.Update` sends `PATCH /ideas/:idea_id/issues/:issue_id` with `Sync` and `Confirm` and requires OAuth `publish_feedback` or a full workspace API key. `IdeaIssues.Refresh` sends bodyless `POST /ideas/:idea_id/issues/:issue_id/refresh`, requiring `write_ideas` (plus `publish_feedback` when the link controls sync), and surfaces provider HTTP 503 after exactly one attempt. `IdeaIssues.StatusEvent` sends `POST /ideas/:idea_id/issues/:issue_id/status` with the caller-owned `delivery_id`, `timestamp` (Unix seconds), `external_id` and `state_type`, returning the complete accepted object; it requires a token from the linked provider application's Gist OAuth grant with `write_ideas`, so workspace API keys and other OAuth applications get HTTP 403 `*gist.PermissionError`. `IdeaIssues.Unlink` sends `DELETE /ideas/:idea_id/issues/:issue_id` with `confirm` in the JSON body (never the query string), requiring `write_ideas` (plus `publish_feedback` when the link controls sync). All seven validate `idea_id` locally before any request, and the four issue-specific calls then validate `issue_id`. The six list-shaped methods return the complete response body as a `map[string]any` validated by the `issues` marker without unwrapping or paging: `issues`, `providers`, `github_destination`, `jira_destination` and unknown keys are preserved; `StatusEvent` validates the `accepted` marker and preserves the whole accepted body. There is no `Page` or `NextPage`. `IdeaIssueSearchParams` carries `Provider` (external `app-N`), `Query` and `Extra`; `IdeaIssueParams` carries `Provider` (the server defaults to `linear`), `ProjectsDeveloperAppID`, `Identifier`, `Title`, `RequestID`, `Confirm` (`*bool`, so explicit false is sent), `Sync` (`*bool`, so explicit false is sent), `Destination`, `GitHubRevision`, `Repository`, `RepositoryID`, `Visibility`, `JiraRevision`, `Fields`, `ProviderRevision`, `DeliveryID`, `Timestamp`, `ExternalID`, `StateType` and `Extra`, which passes other keys through literally. Caller inputs are never generated, inferred or validated as business rules: creating an issue requires the caller's `request_id` and `confirm: true`; Jira and external links require `confirm: true` and their current revision; GitHub creation uses the exact `repository`, `repository_id` and `visibility` strings returned in `github_destination`; Jira creation requires `jira_revision` and maps `fields` to scalar string or number values; update never toggles sync or adds confirmation; unlink never infers confirmation; and status events never generate delivery IDs or timestamps. Stale revisions, changed destinations or connections and reused request IDs with a different payload return plain `*gist.APIError` with status 409 and code `not_valid`; missing permission returns HTTP 403 `*gist.PermissionError`, a hidden workspace or unregistered provider returns HTTP 404 `*gist.NotFoundError` with `Couldn't find Idea_issue`, validation returns HTTP 422 `*gist.UnprocessableEntityError` (and HTTP 200 error bodies missing the `issues` or `accepted` marker raise it with status 200), and provider outages return HTTP 503 `*gist.ServerError`. The list GET follows the normal GET retry rules; writes, `Search`, `Refresh` and `StatusEvent` are never retried after an uncertain delivery, read timeout, reset or 5xx, while 429 responses remain retryable with identical request bytes.

## Insights

```go
// List insights with optional text, origin, source, kind, idea and date filters.
page := must(client.Insights.List(ctx, gist.InsightListParams{
	Q:          "Export report",
	Origin:     "external",
	SourceName: "Support call",
	Kind:       "asked",
	IdeaID:     7,
	From:       "2026-01-01",
	To:         "2026-02-01",
	Page:       1,
	PerPage:    20,
}))
for _, insight := range page.Items {
	fmt.Println(insight["id"], insight["said_at"])
}
found := must(client.Insights.Find(ctx, 42))

// Capture external evidence with the caller-owned request_id and explicit links.
external := must(client.Insights.Create(ctx, gist.InsightParams{
	Origin:     "external",
	Kind:       "asked",
	Quote:      "Export all results",
	SaidAt:     "2026-12-01T09:00:00Z",
	SourceName: ptr("Requests"),
	SourceURL:  ptr("https://example.org/cases/12"),
	ExternalID: ptr("case-12"),
	IdeaID:     7,
	ContactID:  9,
	RequestID:  "case-12",
}))

// Capture a Gist quote with exact message offsets. QuoteStart and QuoteLength
// are pointers so an explicit zero offset is sent rather than omitted.
native := must(client.Insights.Create(ctx, gist.InsightParams{
	Origin:         "gist",
	ConversationID: 42,
	MessageID:      7,
	Quote:          "Export",
	QuoteStart:     ptr(0),
	QuoteLength:    ptr(6),
	Kind:           "asked",
	IdeaID:         7,
	RequestID:      "gist-1",
}))

// Omitted update fields are preserved. Extra with nil values sends explicit
// JSON nulls to clear the idea link and source URL.
corrected := must(client.Insights.Update(ctx, 42, gist.InsightParams{
	Kind:       "struggled",
	Quote:      "Export all rows",
	SaidAt:     "2026-12-02T10:00:00Z",
	SourceName: ptr("Support call"),
	SourceURL:  ptr("https://example.org/cases/13"),
	ExternalID: ptr("case-13"),
	ContactID:  9,
	IdeaID:     8,
}))
cleared := must(client.Insights.Update(ctx, 42, gist.InsightParams{
	Extra: gist.Extra{"idea_id": nil, "source_url": nil},
}))

// Submit a confirmed transcript. Confirm is a pointer so explicit false is
// sent; the SDK never generates request_id or confirmation and never polls.
submitted := must(client.Insights.Extract(ctx, gist.InsightExtractionParams{
	RequestID: "interview-42",
	Confirm:   ptr(true),
	Messages: []map[string]any{
		{"from": "teammate", "text": "We export every Friday."},
		{"from": "customer", "text": "Need a calendar for me@example.org"},
	},
}))

// Retrieve explicitly with the same full workspace key, in any state.
extraction := must(client.Insights.Extraction(ctx, "interview-42"))
fmt.Println(found["id"], external["id"], native["quote_start"], corrected["kind"], cleared["idea_id"], cleared["source_url"], submitted["status"], extraction["status"])
```

`Insights.List` sends `GET /insights` with `InsightListParams` (`Q`, `Origin` (`gist` or `external`), `SourceName`, `Kind` (`asked` or `struggled`), `IdeaID`, `From` and `To` as `YYYY-MM-DD` calendar dates, `Page` defaulting to 1, `PerPage` defaulting to 50 with a maximum of 60, and `Extra`) and returns one `*gist.Page` whose records come from `insights` and metadata comes from `pages`, ordered by newest `said_at` then `id` descending. `total_count` stays on the wire and is not a `Page` field or reader. Server `pages.next` links preserve the filters, omit `access_token` and are followed by `NextPage`, `Pager` and `Page.All`/`Pager.All` lazily without prefetching or sending credentials in query parameters; an empty page ends iteration. Date filters are inclusive calendar dates in the workspace timezone. Unknown filters, malformed paging and non-string or NUL filter values are rejected by the server with HTTP 422 `*gist.UnprocessableEntityError`; an unavailable or hidden workspace returns HTTP 404 `*gist.NotFoundError` with `Couldn't find Insight`.

`Insights.Find` sends `GET /insights/:id` and returns the unwrapped `insight` envelope with all server fields and explicit nulls preserved, including `origin`, `quote`, `kind`, `said_at`, `source_name`, `source_url`, `external_id`, `conversation_id`, `message_id`, `quote_start`, `quote_length`, `idea_id`, `contact_id` and `found_by_ai`. The `id` argument is validated locally before any request on `Find` and `Update`. Missing, foreign, hidden or dismissed insights and unavailable workspaces return HTTP 404 `*gist.NotFoundError`.

`Insights.Create` sends `POST /insights` and `Insights.Update` sends `PATCH /insights/:id`, both as flat JSON with no query string and returning the unwrapped `insight` envelope. `InsightParams` carries `Origin`, `Kind`, `Quote`, `SaidAt`, `SourceName` (`*string`), `SourceURL` (`*string`), `ExternalID` (`*string`), `ConversationID`, `MessageID`, `QuoteStart` (`*int`), `QuoteLength` (`*int`), `IdeaID`, `ContactID`, `RequestID` and `Extra`; nested values pass through unchanged and caller inputs are never mutated. External capture uses `Origin: "external"` with `Kind`, `Quote`, `SaidAt` and optional attribution, contact and idea links; Gist evidence uses `Origin: "gist"` with `ConversationID`, `MessageID`, `Quote` and exact integer `QuoteStart`/`QuoteLength` offsets. `QuoteStart` and `QuoteLength` are pointers so an explicit zero offset is sent while nil omits the field; `SourceName`, `SourceURL` and `ExternalID` pointers allow explicit empty strings. Use `Extra` for explicit JSON null: omitting `idea_id` or `source_url` preserves it, while `gist.Extra{"idea_id": nil, "source_url": nil}` clears the links in the PATCH body. The SDK performs no new business validation, never generates a `request_id` and sends a caller-owned `request_id` verbatim; the response omits it. Same key with the same canonical payload replays the existing insight with HTTP 200; a reused key with a different payload or a different key on the same Gist span returns plain `*gist.APIError` with status 409, code `not_unique`, field `request_id` and message `Request already used`. External capture disabled on the server returns HTTP 404 `*gist.NotFoundError` with `Couldn't find Insight`; invalid fields or offsets return HTTP 422 `*gist.UnprocessableEntityError` with code `invalid_record` and `Invalid Feedback parameters`; a 2xx response with an `errors` body raises `*gist.UnprocessableEntityError` retaining status 200.

Insights require OAuth `read_insights` for `List` and `Find` and `write_insights` for `Create` and `Update`, or a workspace API key. Read-only API keys can list and find; their POST and PATCH writes return HTTP 403 `*gist.PermissionError` with `This API key is read only`, while missing scope or missing permission returns HTTP 403 `*gist.PermissionError` with `Feedback access denied`. On update, omitted fields are preserved, explicit nulls clear `idea_id` (including the merged idea) and external source URL/name/external ID/contact fields; Gist-origin insights accept only `kind` and `idea_id` edits and reject other fields with HTTP 422. Writes are never retried after an uncertain delivery, read timeout, reset or 5xx; 429 responses and pre-connection failures follow the normal retry rules, and GET list/find follow the shared GET retry rules. Never log credentials, insight evidence or quotes.

`Insights.Extract` sends `POST /insights/extractions` with `InsightExtractionParams` (`RequestID`, `Confirm` (`*bool`), `Messages` (`[]map[string]any`) and `Extra`) and returns the unwrapped `extraction` envelope in any state (`queued`, `running`, `completed` or `failed`), preserving server fields such as `status`, `candidates` and `error`. `RequestID` is caller-owned, sent verbatim and never generated or normalized. `Confirm` is a pointer so explicit `false` is sent while nil omits the field, and explicit `true` is required by the server; the SDK never defaults or infers confirmation. `Messages` is an ordered slice of literal `{"from", "text"}` objects passed through without transcript business validation; message order and indices are preserved and caller inputs are never mutated. Missing or false confirmation, missing `request_id`, or invalid fields return HTTP 422 `*gist.UnprocessableEntityError` with code `invalid_record` and message `Invalid Feedback parameters`. Same full key with the same `request_id` and ordered messages replays the existing extraction; a different payload returns plain `*gist.APIError` with status 409, code `not_unique`, field `request_id` and message `Request already used`. The SDK never polls, fetches automatically or resubmits after an uncertain POST: 429 and pre-connection failures follow the normal retry rules, while read timeouts, resets and 5xx responses are not retried. Transcript text, evidence and credentials never appear in client or resource formatting or error messages.

`Insights.Extraction` sends `GET /insights/extractions/:request_id` with the opaque `request_id` percent-encoded once as one path segment (for example `interview-42`), no query or body, and returns the same unwrapped `extraction` envelope in any state. The local `request_id` argument is validated as nonblank and not `.` or `..` before any request. `Insights.Extract` and `Insights.Extraction` are API-key only with no OAuth scope: OAuth tokens get HTTP 401 `*gist.AuthenticationError`. Both require the same full workspace API key; read-only keys get HTTP 403 `*gist.PermissionError` (`This API key is read only` on POST, `Feedback access denied` on GET), and another full key in the same workspace or an unavailable workspace gets HTTP 404 `*gist.NotFoundError` with `Couldn't find Insight_extraction`. Stored extraction results expire one hour after storage or the last state replacement; after expiry lookup returns HTTP 404 and resubmitting the same `request_id` with `Insights.Extract` can queue new work. Lookup follows the shared GET retry rules, including bounded 5xx retries, and never polls or calls `Extract`.

## Boards and roadmap

```go
// Boards are paging-only: page/per_page, default per_page 50, maximum 60.
boards := must(client.Boards.List(ctx, gist.BoardListParams{Page: 1, PerPage: 20}))
for _, board := range boards.Items {
	fmt.Println(board["id"], board["name"])
}
fmt.Println(boards.Pages, boards.HasNextPage())
board := must(client.Boards.Find(ctx, 3))
fmt.Println(board["name"])

// List live roadmap posts; optional board_id and status filters plus paging.
roadmap := must(client.Roadmap.List(ctx, gist.RoadmapListParams{
	BoardID: 3,
	Status:  "planned",
	Page:    1,
	PerPage: 20,
}))
for _, post := range roadmap.Items {
	fmt.Println(post["id"], post["title"], post["status"])
}
fmt.Println(roadmap.Pages, roadmap.HasNextPage())
post := must(client.Roadmap.Find(ctx, 7))
fmt.Println(post["id"], post["title"], post["body_html"], post["board_id"], post["votes"], post["published_at"])
```

`Boards.List` sends `GET /boards` with `BoardListParams` (`Page` defaulting to 1, `PerPage` defaulting to 50 with a maximum of 60, and `Extra`) and returns one `*gist.Page` whose records come from `boards` and metadata comes from `pages`. `total_count` stays on the wire and is not a `Page` field or reader. `boards.list` is paging only; `Extra` values such as `board_id` or `q` are sent unchanged and rejected by the server with HTTP 422 `*gist.UnprocessableEntityError` (`invalid_record`, `Invalid Feedback parameters`), as are malformed paging values such as `page: "02"`. Server `pages.next` links preserve paging, omit credentials and are followed by `NextPage`, `Pager` and `Page.All`/`Pager.All` lazily without prefetching; repeated links stop iteration and foreign hosts resolve to the configured base URL. `Boards.Find` sends `GET /boards/:id` and returns the unwrapped `board` map, preserving unknown fields. The `id` argument is validated locally before any request and percent-encoded once as one path segment. Missing boards, unavailable portals and hidden workspaces return HTTP 404 `*gist.NotFoundError` with `Couldn't find Public_roadmap`. Both methods require OAuth `read_ideas` or a workspace API key; read-only keys may read, missing scope or permission returns HTTP 403 `*gist.PermissionError` with `Feedback access denied`, and invalid server IDs return HTTP 422. Both are GETs and follow the shared GET retry rules.

`Roadmap.List` sends `GET /roadmap` with `RoadmapListParams` (`BoardID`, `Status`, `Page` defaulting to 1, `PerPage` defaulting to 50 with a maximum of 60, and `Extra`) and returns one `*gist.Page` whose records come from `roadmap` and metadata comes from `pages`. `BoardID` filters by board, `Status` filters by status, and filters are passed through without local business validation; malformed `board_id`, invalid `status` and unknown filters return HTTP 422 `*gist.UnprocessableEntityError` (`invalid_record`, `Invalid Feedback parameters`), while an unknown board returns an empty page. The live post records contain the public post `id`, `title`, `body_html`, `board_id`, `status`, `votes` and `published_at` and preserve unknown fields. `total_count` stays on the wire, server next links retain filters and paging, and `NextPage`/`Pager` fetch lazily without prefetching. `Roadmap.Find` sends `GET /roadmap/:post_id` using the public post ID (not the idea ID), validates `post_id` locally before any request, percent-encodes it once and returns the unwrapped `post` map. Missing, draft, unpublished, paused or out-of-window posts return HTTP 404 `*gist.NotFoundError` with `Couldn't find Public_roadmap` without a draft lookup or fallback to `/posts`. Both methods require OAuth `read_ideas` or a workspace API key; read-only keys may read, missing scope or permission returns HTTP 403 `*gist.PermissionError` with `Feedback access denied`, and both GETs follow the shared GET retry rules.

## Posts and drafts

```go
// List private Feedback posts filtered by state and idea ID.
posts := must(client.Posts.List(ctx, gist.PostListParams{
	State:   "draft",
	IdeaID:  42,
	Page:    1,
	PerPage: 20,
}))
for _, post := range posts.Items {
	fmt.Println(post["id"], post["idea_id"], post["state"], post["version"])
}
fmt.Println(posts.Pages, posts.HasNextPage())

// Find one private post; draft and live payloads stay as separate objects.
draft := must(client.Posts.Find(ctx, 7))
payload, _ := draft["draft"].(map[string]any)
fmt.Println(draft["state"], draft["version"], payload["title"], draft["live"])

// Create a draft from a visible idea ID. A duplicate conflicts and never updates.
created := must(client.Posts.Create(ctx, gist.PostParams{IdeaID: 42}))
fmt.Println(created["id"], created["state"], created["idea_id"])

// Update replaces the complete draft with the caller's version.
// Extra preserves explicit JSON null board_id and assignee_id.
updated := must(client.Posts.Update(ctx, 7, gist.PostParams{
	Title:    "Export filtered reports",
	BodyHTML: "<p>Download the selected rows.</p>",
	Version:  2,
	Extra:    gist.Extra{"board_id": nil, "assignee_id": nil},
}))
updatedDraft, _ := updated["draft"].(map[string]any)
fmt.Println(updated["version"], updatedDraft["board_id"], updatedDraft["assignee_id"])

// Preview a versioned publish without writing. Inspect the snapshot, warning
// fields and caller-owned review before asking for explicit human approval.
preview := must(client.Posts.Preview(ctx, 7, gist.PostPreviewParams{
	Version: 2,
	Status:  "planned",
}))
previewPost, _ := preview["post"].(map[string]any)
previewDraft, _ := previewPost["draft"].(map[string]any)
review, reviewOK := preview["review"].(string)
fmt.Println(previewDraft["title"], previewPost["version"], preview["status"], preview["idea_status"], preview["names"], preview["links"], preview["audience"])
if reviewOK && review != "" {
	// Require a separate explicit approval; never infer it from the preview.
	fmt.Print("Publish the approved preview? [y/N] ")
	var publishAnswer string
	if _, err := fmt.Scanln(&publishAnswer); err == nil && publishAnswer == "y" {
		published := must(client.Posts.Publish(ctx, 7, gist.PostPublishParams{
			Version: 2,
			Status:  "planned",
			Review:  review,
		}))
		fmt.Println(published["state"], published["version"], published["status"])
	}
}

// Independently unpublish a different post after inspecting it and asking for
// separate explicit approval. Unpublish sends only the version.
publishedPost := must(client.Posts.Find(ctx, 9))
fmt.Println(publishedPost["id"], publishedPost["state"], publishedPost["version"])
fmt.Print("Unpublish post 9 at its inspected version? [y/N] ")
var unpublishAnswer string
if _, err := fmt.Scanln(&unpublishAnswer); err == nil && unpublishAnswer == "y" {
	unpublished := must(client.Posts.Unpublish(ctx, 9, gist.PostUnpublishParams{Version: publishedPost["version"]}))
	fmt.Println(unpublished["state"], unpublished["version"])
}

// Preview a status change on another post; explicit update_both false is
// preserved and sent. Inspect it, then require separate explicit approval.
updateBoth := false
statusPreview := must(client.Posts.StatusPreview(ctx, 8, gist.PostStatusParams{
	Version:    4,
	Status:     "planned",
	UpdateBoth: &updateBoth,
}))
statusReview, statusReviewOK := statusPreview["review"].(string)
fmt.Println(statusPreview["post"], statusPreview["next_post"], statusPreview["can_update_both"], statusPreview["notification"], statusPreview["stops_release"])
if statusReviewOK && statusReview != "" {
	fmt.Print("Apply the approved status change? [y/N] ")
	var statusAnswer string
	if _, err := fmt.Scanln(&statusAnswer); err == nil && statusAnswer == "y" {
		changed := must(client.Posts.ChangeStatus(ctx, 8, gist.PostStatusParams{
			Version:    4,
			Status:     "planned",
			UpdateBoth: &updateBoth,
			Review:     statusReview,
		}))
		fmt.Println(changed["status"], changed["version"], changed["state"])
	}
}
```

`Posts.List` sends `GET /posts` with `PostListParams` (`State` (`draft`, `published` or `unpublished`), `IdeaID`, `Page` defaulting to 1, `PerPage` defaulting to 50 with a maximum of 60, and `Extra`) and returns one `*gist.Page` whose records come from `posts` and metadata from `pages`. `total_count` stays on the wire and is not a `Page` field or reader. Unknown filters, invalid state, malformed `idea_id` or malformed paging return HTTP 422 `*gist.UnprocessableEntityError` (`invalid_record`, `Invalid Feedback parameters`), while an unknown positive `idea_id` returns an empty page. Server `pages.next` links preserve `state` and `idea_id` filters, omit credentials and are followed by `NextPage`, `Pager` and `Page.All`/`Pager.All` lazily without prefetching; repeated links stop iteration and foreign hosts resolve to the configured base URL.

`Posts.Find` sends `GET /posts/:id`, validates and percent-encodes the `id` once as one path segment, and returns the unwrapped `post` map preserving the state (`draft`, `published` or `unpublished`), integer `version`, `status`, separate `draft` and `live` objects with `title`, `body_html`, `board_id` and `assignee_id` (including null values), `votes` and unknown fields. Missing, hidden or unavailable posts and absent Feedback portals return HTTP 404 `*gist.NotFoundError` with `Couldn't find Post`.

`Posts.Create` sends `POST /posts` with flat `PostParams` (normally only `IdeaID`) and returns the unwrapped `post` envelope. A missing, invalid or extra attribute key returns HTTP 422 `*gist.UnprocessableEntityError`; a missing, foreign or hidden idea returns HTTP 404 `*gist.NotFoundError`; a second current post for the same idea returns plain `*gist.APIError` with status 409, code `not_valid`, field `post` and message `Feedback changed or already exists`, never an update.

`Posts.Update` sends `PATCH /posts/:id` with the complete flat draft (`Title`, `BodyHTML`, `BoardID`, `AssigneeID`, `Version`; all five keys are required by the server) and returns the unwrapped updated `post`. `BoardID` and `AssigneeID` are nullable: pass `Extra: gist.Extra{"board_id": nil, "assignee_id": nil}` to send explicit JSON nulls and clear them; because non-pointer string fields omit empty values, pass `Extra: gist.Extra{"body_html": ""}` to send an empty `body_html` in the full draft; omitting fields or adding extra keys returns HTTP 422. A stale or mismatched version returns plain `*gist.APIError` with status 409, code `not_valid` and message `Feedback changed or already exists`. `Posts.Create` and `Posts.Update` retry 429 and pre-connection failures only and are never retried after uncertain delivery, read timeout, reset or 5xx. `Posts.List` and `Posts.Find` follow the shared GET retry rules.

`Posts.Preview` sends `POST /posts/:id/preview` with flat `PostPreviewParams` (`Version`, `Status` and `Extra`) and returns the unwrapped `preview` map with `post` (the publication snapshot), `status`, `idea_status`, `audience`, `names`, `image_alts`, `links`, `images` and the caller-owned `review`, preserving unknown fields. It performs no write. `Posts.Publish` sends `POST /posts/:id/publish` with flat `PostPublishParams` (`Version`, `Status`, `Review` and `Extra`) and returns the unwrapped published `post` with `state` `published` and `live` copied from the reviewed draft. The review must come from the matching preview for the same post, version, status and snapshot. A stale or mismatched review or version, stale version, or published status conflict returns plain `*gist.APIError` with status 409, code `not_valid` and message `Feedback changed or already exists` without retrying or refreshing the preview. Callers must inspect previews and require separate explicit human approval before publishing; the SDK never infers approval, review, status or version.

`Posts.Unpublish` sends `POST /posts/:id/unpublish` with flat `PostUnpublishParams` (`Version` and `Extra`) and returns the unwrapped `post` with `state` `unpublished`, the same status, draft and live fields, and version incremented. Send only the version; status, review or extra keys are rejected by the server with HTTP 422. A stale version or a post not in state `published` returns plain `*gist.APIError` with status 409. Unpublish is independent of publish and must have its own explicit human approval; writes are never retried after uncertain delivery, read timeout, reset or 5xx.

`Posts.StatusPreview` sends `POST /posts/:id/status_preview` with flat `PostStatusParams` (`Version`, `Status`, `UpdateBoth` and `Extra`) and returns the unwrapped `preview` map with `topic_id`, `idea`, `next_idea`, `post`, `next_post`, `state`, `live_title`, `can_update_both`, `notification`, `review`, `stops_release` and `shared_release`. `UpdateBoth` is a `*bool` so explicit `false` is sent and preserved while `nil` omits it. `Posts.ChangeStatus` sends `POST /posts/:id/change_status` with the same flat `PostStatusParams` plus the caller-approved `Review` from the matching status preview and returns the unwrapped updated `post`. The same version, status and `update_both` must be used for preview and change; a stale or mismatched review or version, an `update_both` conflict, or a draft or unpublished post returns plain `*gist.APIError` with status 409 without refreshing the preview or writing. Missing or invalid keys, non-positive or non-integer version, invalid status, non-boolean `update_both`, missing or blank review and nested values return HTTP 422 `*gist.UnprocessableEntityError` with `invalid_record` and `Invalid Feedback parameters`; the SDK never infers or repairs version, status, review or `update_both`.

All `Posts` operations validate path ids locally before any I/O and percent-encode each segment once, validate `Preview`, `Publish`, `Unpublish`, `StatusPreview` and `ChangeStatus` inputs only via the server, and retry 429 and pre-connection failures only; writes are never retried after uncertain delivery, read timeout, reset or 5xx and never chain a follow-up request. Every `Posts` operation, including `List` and `Find`, requires OAuth scope `publish_feedback` or a full workspace API key. Read-only API keys get HTTP 403 `*gist.PermissionError` even on GET (`Feedback access denied`) and `This API key is read only` on writes; OAuth tokens without `publish_feedback` get HTTP 403 `Feedback access denied`; missing or invalid credentials get HTTP 401 `*gist.AuthenticationError`. The SDK never infers approval, review, version, status or `update_both`, never chains previews into actions, never refreshes stale reviews and never polls.

## Assets

```go
// Upload a file by path; the result has url, content_type and size
must(client.Assets.Upload(ctx, "cover.png"))

// Or pass a readable binary stream and ContentType
file := must(os.Open("cover.png"))
defer file.Close()
must(client.Assets.Upload(ctx, file, gist.UploadOptions{ContentType: "image/png"}))
```

`Assets.Upload(ctx, file, opts...)` accepts a path string or any `io.Reader` (for example `*os.File` or `*bytes.Reader`). `UploadOptions` controls optional `Filename` and `ContentType`. A path is read once in binary mode and closed by the SDK; a caller-provided stream is read once to the end and left open. The default filename is the path basename (or the basename of a stream's `Name`/`Path` when available), falling back to `upload`; the default content type is `application/octet-stream`. Multipart headers sanitise CR/LF, quotes (`%22`) and backslashes (`%5C`). The body is buffered once with an exact `Content-Length` and a single part named `file`. The API accepts JPEG, PNG, GIF and WebP files up to 5 MB and sniffs content; an oversized file returns HTTP 413 as plain `*gist.APIError`. Local file or stream read failures wrap the original I/O error, which you can inspect with `errors.Is` or `errors.As`. Uploads are POSTs and are not retried after a 503 or read timeout. Assets are API key only.

## News

```go
// News centers
must(client.NewsCenters.List(ctx))
must(client.NewsCenters.Find(ctx, 1))

// News items in a news center
must(client.NewsItems.List(ctx, 1, gist.NewsItemListParams{Status: "live"}))
must(client.NewsItems.Find(ctx, 1, 4))
// CoverImageURL can be an Assets.Upload URL
must(client.NewsItems.Create(ctx, 1, gist.NewsItemParams{
	AuthorID: 9,
	Status:   ptr("draft"),
	Translations: map[string]any{
		"en": map[string]any{"title": "New reports", "content": "<p>…</p>"},
	},
}))
must(client.NewsItems.Update(ctx, 1, 4, gist.NewsItemParams{
	Translations: map[string]any{"en": map[string]any{"title": "Updated reports"}},
}))
must(client.NewsItems.Delete(ctx, 1, 4))

// Preview shipping ordered ideas in a news center without publishing
shipPostsOnPublish := false
preview := must(client.NewsItems.ShippingPreview(ctx, 3, gist.NewsItemShippingPreviewParams{
	IdeaIDs:            []any{42, 57},
	ShipPostsOnPublish: &shipPostsOnPublish,
}))
if changes, ok := preview["changes"].([]any); ok {
	for _, change := range changes {
		item, _ := change.(map[string]any)
		fmt.Println("inspect the preview changes, never log the review:", item["topic_id"], item["idea"], item["next_idea"], item["post"], item["next_post"], item["state"])
	}
}
```

`NewsItemParams` uses pointers for optional string and boolean fields (`Status`, `CoverImageURL`, `IsPinned`, `SendAsPost`, `ReactionsEnabled`, `DeliverSilently`) so `ptr(false)` or `ptr("")` is sent explicitly, and `any` fields for timestamps (`ScheduledAt`, `ExpirationAt`, `PublishedAt`). `Labels` is a string slice; a non-nil empty slice sends `[]` to clear labels. Use `Extra` for explicit JSON `null`. News centers are not paginated. News item statuses are server-validated (`draft`, `scheduled`, `live`, `paused`, `expired`); deletes return the whole `{"message": ...}` body. News operations are API key only.

`news_items.shipping_preview` (`NewsItems.ShippingPreview`) sends `POST /news_centers/:news_center_id/news_items/shipping_preview` with `NewsItemShippingPreviewParams` (`IdeaIDs`, `ShipPostsOnPublish` and `Extra`) and returns the unwrapped `preview` map with `review`, ordered `changes` (`topic_id`, `idea`, `next_idea`, `post`, `next_post`, `state`, `live_title`, `can_update_both`, `notification`, `stops_release`, `shared_release`) and unknown server fields preserved. Only the news center slug ID is in the path; there is no news item ID. `IdeaIDs` is an ordered `[]any` passed through literally, so duplicates, counts and malformed values are left to the server and return HTTP 422 `*gist.UnprocessableEntityError` (`invalid_record`, `Invalid News shipping parameters`). `ShipPostsOnPublish` is a `*bool` so explicit `false` is sent and preserved while `nil` omits the field. `shipping_review` is rejected locally with `*gist.ArgumentError` (`shipping_review is not accepted`) before any I/O, including when supplied in `Extra`, without mutating caller inputs; it is never sent. Missing, blank, dot or dot-dot news center IDs are rejected locally and the slug is percent-encoded once; missing or foreign centers and hidden ideas return HTTP 404. Only a full workspace API key with publish access is accepted: OAuth tokens return HTTP 401 `*gist.AuthenticationError` and read-only keys return HTTP 403 `*gist.PermissionError` (`This API key is read only`). The call publishes and creates nothing, never chains a follow-up request, and retries only 429 and pre-connection failures, never after uncertain delivery, read timeout, reset or 5xx.

## Ecommerce

```go
// client.Ecommerce groups the ecommerce resources. Stores are identified by the
// store_id the API returns; customers, products, variants, categories and orders
// by the ids you send when you create them. Only stores can be listed, and only
// carts can be deleted.
store := must(client.Ecommerce.Stores.Create(ctx, gist.StoreParams{
	Name:         ptr("Acme Store"),
	Domain:       ptr("https://shop.acme.com"),
	CurrencyCode: ptr("USD"),
}))
storeID := store["store_id"]
must(client.Ecommerce.Stores.List(ctx))
must(client.Ecommerce.Stores.Find(ctx, storeID))
must(client.Ecommerce.Stores.Update(ctx, storeID, gist.StoreParams{Name: ptr("Acme")}))

must(client.Ecommerce.Customers.Create(ctx, storeID, gist.CustomerParams{
	CustomerID:   ptr("c1"),
	EmailAddress: ptr("ada@example.com"),
	FirstName:    ptr("Ada"),
}))
must(client.Ecommerce.Customers.Find(ctx, storeID, "c1"))
must(client.Ecommerce.Customers.Update(ctx, storeID, "c1", gist.CustomerParams{LastName: ptr("Lovelace")}))

must(client.Ecommerce.Categories.Create(ctx, storeID, gist.CategoryParams{
	CategoryID: ptr("cat1"),
	Name:       ptr("Widgets"),
}))
must(client.Ecommerce.Categories.Find(ctx, storeID, "cat1"))
must(client.Ecommerce.Categories.Update(ctx, storeID, "cat1", gist.CategoryParams{Name: ptr("Widgets and gadgets")}))

must(client.Ecommerce.Products.Create(ctx, storeID, gist.ProductParams{
	ProductID: ptr("p1"),
	Title:     ptr("Widget"),
	Price:     1000,
}))
must(client.Ecommerce.Products.Find(ctx, storeID, "p1"))
must(client.Ecommerce.Products.Update(ctx, storeID, "p1", gist.ProductParams{Price: 1200}))

must(client.Ecommerce.Variants.Create(ctx, storeID, "p1", gist.VariantParams{
	ProductVariantID: ptr("v1"),
	Title:            ptr("Large widget"),
	Price:            1200,
}))
must(client.Ecommerce.Variants.Find(ctx, storeID, "p1", "v1"))
must(client.Ecommerce.Variants.Update(ctx, storeID, "p1", "v1", gist.VariantParams{Price: 1300}))

lineItems := []map[string]any{
	{"product_id": "p1", "product_variant_id": "v1", "quantity": 1, "price": 1200},
}

// Create or replace the customer's active cart, then remove it
must(client.Ecommerce.Carts.Create(ctx, storeID, "c1", gist.CartParams{
	CurrencyCode: ptr("USD"),
	OrderTotal:   1200,
	LineItems:    lineItems,
	CheckoutURL:  ptr("https://shop.acme.com/cart"),
}))
must(client.Ecommerce.Carts.Delete(ctx, storeID, "c1"))

// Orders need ProcessedAt; updates must send LineItems too
must(client.Ecommerce.Orders.Create(ctx, storeID, gist.OrderParams{
	OrderID:         ptr("o1"),
	CustomerID:      ptr("c1"),
	CurrencyCode:    ptr("USD"),
	OrderTotal:      1200,
	FinancialStatus: ptr("pending"),
	ProcessedAt:     ptr("2026-12-18T10:00:00"),
	LineItems:       lineItems,
}))
must(client.Ecommerce.Orders.Update(ctx, storeID, "o1", gist.OrderParams{
	FinancialStatus: ptr("paid"),
	LineItems:       lineItems,
}))
```

`client.Ecommerce` is a namespace with seven resource readers (`Stores`, `Customers`, `Orders`, `Products`, `Variants`, `Categories`, `Carts`). Only `Ecommerce.Stores.List` is a list method and its page metadata is empty; only carts can be deleted, at `DELETE /ecommerce/stores/:store_id/customers/:customer_id/cart`. Order updates must include `LineItems` too. Ecommerce parameter structs use `*string`, `*int` and `*bool` fields to distinguish omission from explicit empty, zero or false values; `Price`, totals and timestamps are `any` fields, and `Extra` sends additional keys or explicit `null`. Ecommerce operations are API key only.

## Workspace

```go
info := must(client.TokenInfo(ctx))
fmt.Println(info["workspace_id"])
// => abcd1234
// Full response: {"workspace_id": "abcd1234", "token_type": "api_key", "expires_in": 0}
```

The workspace comes from the authenticated credential; there is no public workspace ID or secret parameter. Any valid token, including OAuth tokens and read-only API keys, can call `TokenInfo`. The operation calls `GET /token/info` and returns the whole body. The expected marker is `workspace_id`; a 2xx body with `errors` but no `workspace_id` returns `*gist.UnprocessableEntityError` with the actual status.

## Pagination

List methods return a `*gist.Page`, which wraps the records from **one page**. `Page.Items` is `[]map[string]any` and holds the object records. The typed pager iterates those objects. Use `Page.RawRecords()` for a shallow copy of the complete records array, including any unexpected scalar or null entries. `Page.Pages` holds pagination metadata from the response (`pages`, falling back to `page`, otherwise an empty map). Unpaginated endpoints still return a `*Page` with empty `Pages` and `HasNextPage() == false`: `SubscriptionTypes.List`, `Teams.List`, `Teammates.List`, `CompanyProperties.List`, `Contacts.Companies` (at most one company), `Pipelines.List`, `Stages.List`, `TicketTypes.List`, `TicketStates.List`, `NewsCenters.List` and `Ecommerce.Stores.List`. A missing or non-array records value (including `conversations: {}` or `tickets: {}`) produces an empty page.

A page supports local access without I/O: `Len()`, `Empty()`, `At(index)`, `Records()` (a slice copy), `Items`, `Pages`, `HasNextPage()`, explicit `NextPage(ctx)`, and lazy pagers `Pager().Next(ctx)` (Go 1.22+) and `Page.All(ctx)`/`Pager().All(ctx)` (Go 1.23+).

- Ordinary reads, indexing and metadata access never perform network I/O.
- `NextPage(ctx)` returns `nil, nil` when there is no non-empty string `next` link; otherwise it fetches exactly one successor page and returns a new `*Page`.
- `Pager().Next(ctx)` starts with the current page's records, lazily fetches later pages as it advances, returns `nil, nil` at the end, and after a page-fetch error returns that error once and then stops.
- On Go 1.23 and later, `page.All(ctx)` and `page.Pager().All(ctx)` return `iter.Seq2[map[string]any, error]`. Each record is yielded with a nil error; a page-fetch error is yielded once and then iteration stops. Stopping iteration early does not prefetch.
- Both lazy paths stop when there is no next link or when a next link repeats a link already fetched.
- Links accept relative links and absolute `http`/`https` links. Unparseable or unsupported links (for example `mailto:`, opaque schemes or malformed authorities) return `*gist.Error` before any request. Only the link's path and query are used on the configured `base_url`; the link's host, userinfo and scheme are ignored, so a token is never sent to a foreign host. The configured base path prefix is preserved exactly once. `NextPage` and paging use the same retry, error, marker and parsing rules as direct calls; list page fetches expect the records key, so an HTTP 200 `errors` body returns `*gist.UnprocessableEntityError`.

Go 1.22-compatible paging (also works on later versions):

```go
page := must(client.Contacts.List(ctx, gist.ContactListParams{PerPage: 1}))
fmt.Println(page.Len(), page.HasNextPage())
if next := must(page.NextPage(ctx)); next != nil {
	fmt.Println(next.At(0)["id"])
}

pager := page.Pager()
for {
	record, err := pager.Next(ctx)
	if err != nil {
		return err
	}
	if record == nil {
		break
	}
	fmt.Println(record["id"])
}
```

Go 1.23 and later range iteration:

```go
// Requires Go 1.23 or later.
page := must(client.Contacts.List(ctx))
for record, err := range page.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(record["id"])
}

for record, err := range page.Pager().All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(record["id"])
}
```

The range iterator lives behind a `//go:build go1.23` build constraint, so Go 1.22 builds without `iter` support and callers on Go 1.22 use `Pager.Next`.

### Conversations cursor

`Conversations.List` accepts `StartingAfter` for cursor pagination. Send the same `Order` and `OrderBy` with every request; cursors only work with `OrderBy: "updated_at"` or `OrderBy: "created_at"`. When more rows exist, `Pages` can include `starting_after` (the next cursor) alongside `next`:

```go
params := gist.ConversationListParams{
	Order:        "asc",
	OrderBy:      "updated_at",
	UpdatedSince: 1_700_000_000,
}
for {
	conversations := must(client.Conversations.List(ctx, params))
	for _, conversation := range conversations.Items {
		fmt.Println(conversation["id"])
	}
	cursor, _ := conversations.Pages["starting_after"].(string)
	if cursor == "" {
		break
	}
	params.StartingAfter = cursor
}
```

`NextPage` and lazy paging also work for conversations because they follow `pages["next"]`, which already carries the cursor and filters. Invalid or mismatched cursor queries return HTTP 400 `*gist.BadRequestError` with the server message. `Conversations.Search` preserves its POST body across pages; see [Search](#search). `Tickets.Search` does the same; see [Tickets](#tickets). `Articles.Search` drops filters from server links; see the workaround under [Articles and collections](#articles-and-collections).

## Errors

API and transport failures implement `error` and match the base `*gist.Error` through `errors.As`. Local misuse returns `*gist.ArgumentError`, which is not an SDK API error and is rejected locally before any I/O.

| Error | HTTP status | Notes |
| --- | --- | --- |
| `*gist.Error` | — | Base SDK error for API and transport failures; `ConnectionError` and `APIError` match it through `errors.As`. |
| `*gist.ArgumentError` | — | Local misuse: invalid options, missing or blank IDs, bad lookup combinations, non-array batch contacts, invalid upload input, invalid tag contacts. Never dispatched. |
| `*gist.APIError` | any non-2xx | Base API error; other statuses including 409, 413 and 3xx return it directly. Fields: `Status int`, `Headers map[string][]string` (lowercase names, all values preserved), `Body string` (raw response body), `Errors []map[string]any` (only object entries), `Code any`, `Message string`. |
| `*gist.BadRequestError` | 400 | Wraps `*APIError` via `Unwrap`. |
| `*gist.AuthenticationError` | 401 | Invalid token, or an OAuth token on a resource it cannot access. |
| `*gist.PermissionError` | 403 | Also returned when a read-only API key calls an operation outside the allowlisted GET and POST search operations, including `Posts.List`, `Posts.Find` and `Insights.Extraction` GET requests (`Feedback access denied`) and guard-blocked writes (`This API key is read only`). |
| `*gist.NotFoundError` | 404 | |
| `*gist.UnprocessableEntityError` | 422, or 2xx with `errors` | Also returned when the API answers 2xx with an `errors` body instead of the expected record, list key or whole-body marker (`Status` stays the real status, usually 200). |
| `*gist.RateLimitError` | 429 | Adds `Limit *int` and `ResetAt *time.Time` parsed from lowercase `x-ratelimit-limit` and `x-ratelimit-reset`; invalid or absent values are nil. `ResetAt` is UTC. |
| `*gist.ServerError` | 5xx | |
| `*gist.ConnectionError` | — | Timeouts, refused connections, DNS, TLS and other transport failures. Has `Message`, `Cause` and `Unwrap()`; `errors.Is` works for context cancellation and deadlines. |

To construct API errors in tests, use `NewAPIError`, `NewAPIErrorFromResponse` or `NewAPIErrorFromErrorBody`. These constructors have no client credential to redact.

**Raw bodies are sensitive.** The client redacts its own access token from error messages, response bodies, header values and structured error fields if the server echoes it. Other private data may remain. Avoid logging these fields or the underlying network error, which can include lookup queries.

Some API failures come back as HTTP 200 with a body such as `{"errors": ["Something went wrong. Please try again later."]}`. When a method expects a record, list key or whole-body marker and gets that instead, it returns `*gist.UnprocessableEntityError` whose `Status` is 200 and whose message is the first error message, or `The API returned errors with HTTP 200` when none is usable. The presence of the expected key wins even if `errors` is present. Whole-body methods without a marker (`Contacts.BatchStatus`, `SubscriptionTypes.Subscribe`, `SubscriptionTypes.Unsubscribe`, `Forms.Subscribe`, `Campaigns.Subscribe`, `Campaigns.Unsubscribe`) return such bodies unchanged. Whole-body marker operations (`Client.TokenInfo` expects `workspace_id`, `Contacts.BatchCreate` expects `batch_id`, `Collections.UpdateContents` and `HelpCenter.UpdateContents` expect `success`, `ArticleRedirects.Delete` expects `deleted`, and deletes of articles, collections and news items expect `message`) return the same `UnprocessableEntityError`.

Error messages use the first structured error's `code` and non-empty `message`, then the first useful string when there are no object entries, then top-level `errors` string, top-level `message`, top-level `error`, and finally `HTTP <status>` (or `The API returned errors with HTTP <status>` for 2xx error bodies). Non-JSON error bodies preserve the raw body and fallback status message. Invalid UTF-8 is replaced with U+FFFD. An empty or whitespace-only 2xx response returns a nil map for object methods (or an empty page for list methods) before envelope wrapping. Invalid non-empty JSON in a 2xx response returns plain `*gist.APIError` with `Message: "Invalid JSON in response (HTTP <status>)"`, raw body, headers and no retry.

**Approved Go difference — CORE-038.** When an object-returning method receives a 2xx JSON array or non-null scalar instead of an object, Go returns a typed `*gist.APIError` retaining the actual `Status`, lowercase `Headers` and raw `Body`, with message `Unexpected response body (HTTP <status>)`. For example, `GET /contacts/5` returning HTTP 200 `[1]` makes `Contacts.Find` return that `*APIError`; it does not silently discard the value. This is the approved difference from RESP-02 and CORE-038 in the shared contract and is not identical Ruby behavior. List methods instead wrap missing/non-array records as an empty page.

```go
_, err := client.Contacts.Find(ctx, 42)
var notFound *gist.NotFoundError
var rateLimited *gist.RateLimitError
var apiErr *gist.APIError
var connectionErr *gist.ConnectionError

switch {
case errors.As(err, &notFound):
	fmt.Println("not found", notFound.Status, notFound.Message)
case errors.As(err, &rateLimited):
	fmt.Println("rate limited", rateLimited.Limit, rateLimited.ResetAt)
case errors.As(err, &apiErr):
	// Log only selected fields; apiErr.Body may contain sensitive data.
	fmt.Println("API error", apiErr.Status, apiErr.Code, apiErr.Message)
case errors.As(err, &connectionErr):
	fmt.Println("connection error", connectionErr.Message)
}
```

Local validation failures use `*gist.ArgumentError` and never dispatch a request; server validation failures arrive as typed HTTP errors mapped by status. `errors.As` can match both the specific wrapper and `*gist.APIError` because each wrapper unwraps to `*gist.APIError`. `errors.Is` matches context cancellation and deadlines through `ConnectionError`'s cause.

## Retries

The client makes up to `max_retries` extra attempts (default `2`; `0` disables retries). All retry reasons in one call share a single attempt budget, so a call makes at most `max_retries + 1` total attempts; after the last attempt the final error is returned. Hidden HTTP transport retries are disabled: connections are fresh per request, request bodies are not replayable by the transport, and redirects are not followed.

- **429 on any method** waits until the `X-RateLimit-Reset` timestamp when it is in the future, capped at 10 seconds; without that header, or when the timestamp is invalid or in the past, it uses the exponential fallback (1 second, 2 seconds, 4, 8, then capped at 10 seconds).
- **Connection never established** (open/connect timeout, refused connection, DNS failure, host unreachable during connect) on any method retries with backoff `0.5 s × 2^attempt` plus up to 25% positive jitter, capped at 10 seconds.
- **GET only** retries failures after the connection is open (read timeouts, connection resets, malformed or truncated responses, post-connect TLS errors) and `502`, `503` or `504` responses, with the same `0.5 s` exponential backoff and cap.
- **TLS handshake or certificate verification failures while connecting** are never retried.
- **POST, PATCH and DELETE are never retried** after the request may have reached the server: read timeouts, resets, lost responses and `502`, `503` or `504` raise immediately (a POST that gets 503 makes exactly one request, including uploads). `500` and other `4xx` responses are never retried, and neither are `2xx` invalid JSON or `2xx` error bodies, or `3xx` responses.
- Retry waits stop immediately when the context is cancelled or its deadline expires. `WithPause` injects a deterministic sleep for tests without changing retry decisions.

## Thread safety

One `*gist.Client` can be shared across goroutines: each request has independent state, resource readers are built once and hold no per-request mutable state, and tokens and configuration are isolated per client instance. There is no connection pooling; each request opens its own connection and disables keep-alive reuse. Requests are safe to cancel concurrently through their contexts. `Client.String()`, `Client.GoString()`, resource formatting and transport formatting never include the access token; there is no public token reader.

## Supported Go versions

Go 1.22 and later. CI runs on Linux with Go 1.22.x, Go 1.23.x and the current stable release. The module has no third-party runtime dependencies and uses only the standard library (`net/http`, `encoding/json`, `context`, `iter` on Go 1.23+ and related packages). The Go 1.23 `iter.Seq2` methods are isolated behind a `//go:build go1.23` build constraint so Go 1.22 builds and tests remain supported; use `Pager.Next(ctx)` on Go 1.22 and `page.All(ctx)` or `page.Pager().All(ctx)` on Go 1.23+.

## Development

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
golangci-lint run ./...
go run ./cmd/parity
```

Tests are offline and use `net/http/httptest` fixtures; unit tests and CI never call the live Gist API. The parity command runs standalone against its checked-in inventory (189 operations and 560 contract case IDs) and marks only the approved CORE-038 Go difference. When a contract checkout is available locally, pass its path to also check for drift without exposing it to CI:

```sh
go run ./cmd/parity <path-to-contract.md>
```

The release metadata tests check `Version`, the dated `CHANGELOG.md` section, the MIT license, README coverage and the CI workflow. To verify a tag against `Version` and the changelog locally without pushing anything:

```sh
GITHUB_REF_TYPE=tag GITHUB_REF_NAME=v1.1.0 go test -count=1 -run TestReleaseMetadata .
```

### Live smoke check

`go run ./cmd/smoke` is a manual smoke check only. It creates, updates and deletes records across most resources (contacts, conversations, tags, companies, notes, pipelines, stages, deals, draft articles and news items) and adds ecommerce records and an uploaded image that the API cannot delete, so run it only against the authorized demo workspace and never in CI:

```sh
GIST_API_KEY=your-demo-key go run ./cmd/smoke
```

Use only the authorized demo workspace credential loaded into `GIST_API_KEY` for the smoke process; never use the internal workspace key. The command calls `TokenInfo` first and aborts before any mutation unless `workspace_id` equals `4uowcpnl`. It uses unique `t3test-go-<run>` labels and an `example.com` contact email, prints safe step names, outcomes, counts and skip reasons without credentials or customer data, and requires zero failures. It skips only `collections.update` until external-api #97 is fixed and the same data-dependent skips as the reference suite when prerequisites are absent; a failed prerequisite remains a failure. Teammate HTTP 500 (#111) gets no blanket exemption.

Ecommerce customer creation checks email DNS and rejects the reserved `example.com` domain. Only the synthetic ecommerce customer uses a unique `mailinator.com` address. Mailinator inboxes are public. Keep personal data and credentials out of all demo records.

## Releasing

1. Update `Version` in `core_transport.go` and the version in the README install and tag check commands. Add a matching dated section to `CHANGELOG.md`, for example `## 1.0.1 (2026-12-20)`. The first release is `Version = "1.0.0"` with `## 1.0.0 (2026-12-19)`. Undated, unreleased, empty or duplicate sections are rejected by the offline metadata checks and CI.
2. Merge the change to the default branch (`main`).
3. The owner creates and pushes a tag matching the version (`vX.Y.Z`), for example `git tag v1.0.1 && git push origin v1.0.1`. Go modules consume Git tags directly, so there is no registry publishing step or release workflow. Never push, tag or publish without the owner's explicit authorization.

The CI workflow runs offline with read-only permissions: it checks formatting, verifies the tag (when the workflow ref is a tag) against `Version` and the dated changelog, builds, vets, runs tests and race tests on Go 1.22.x, 1.23.x and stable, runs the standalone parity command without private docs, and runs golangci-lint v2.16.0 on stable. It never publishes, pushes tags or writes to the repository.

## License

MIT. See [LICENSE](LICENSE).
