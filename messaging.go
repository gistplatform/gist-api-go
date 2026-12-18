package gist

import (
	"context"
	"reflect"
	"strings"
)

// ConversationListParams are query options for Conversations.List.
type ConversationListParams struct {
	Page          int
	PerPage       int
	Order         string
	OrderBy       string
	Sort          string
	Status        string
	UpdatedSince  int64
	CreatedSince  int64
	StartingAfter string
	Extra         Extra
}

// ConversationMessagesParams are query options for Conversations.Messages.
type ConversationMessagesParams struct {
	Page      int
	PerPage   int
	WithNotes any
	Extra     Extra
}

// ConversationParams are open attributes for conversation writes. Explicit
// typed fields override Extra entries; SDK-forced fields win last.
type ConversationParams struct {
	From             map[string]any
	Body             string
	Title            string
	MessageType      string
	CustomProperties map[string]any
	State            string
	Status           string
	SnoozeUntil      int64
	TeammateID       int
	Email            string
	Type             string
	AssigneeID       int
	AssigneeType     string
	Priority         string
	Tags             any
	MessageID        int
	TagID            int
	SentFromDevice   string
	Extra            Extra
}

func messagingFirst[T any](values []T) T {
	var zero T
	if len(values) == 0 {
		return zero
	}
	return values[0]
}

func conversationListQuery(options ConversationListParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Sort != "" {
		typed["sort"] = options.Sort
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.UpdatedSince != 0 {
		typed["updated_since"] = options.UpdatedSince
	}
	if options.CreatedSince != 0 {
		typed["created_since"] = options.CreatedSince
	}
	if options.StartingAfter != "" {
		typed["starting_after"] = options.StartingAfter
	}
	return mergeExtra(options.Extra, typed, nil)
}

func conversationAttributes(options ConversationParams) map[string]any {
	typed := make(map[string]any)
	if options.From != nil {
		typed["from"] = options.From
	}
	if options.Body != "" {
		typed["body"] = options.Body
	}
	if options.Title != "" {
		typed["title"] = options.Title
	}
	if options.MessageType != "" {
		typed["message_type"] = options.MessageType
	}
	if options.CustomProperties != nil {
		typed["custom_properties"] = options.CustomProperties
	}
	if options.State != "" {
		typed["state"] = options.State
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	if options.SnoozeUntil != 0 {
		typed["snooze_until"] = options.SnoozeUntil
	}
	if options.TeammateID != 0 {
		typed["teammate_id"] = options.TeammateID
	}
	if options.Email != "" {
		typed["email"] = options.Email
	}
	if options.Type != "" {
		typed["type"] = options.Type
	}
	if options.AssigneeID != 0 {
		typed["assignee_id"] = options.AssigneeID
	}
	if options.AssigneeType != "" {
		typed["assignee_type"] = options.AssigneeType
	}
	if options.Priority != "" {
		typed["priority"] = options.Priority
	}
	if !isNilValue(options.Tags) {
		typed["tags"] = options.Tags
	}
	if options.MessageID != 0 {
		typed["message_id"] = options.MessageID
	}
	if options.TagID != 0 {
		typed["tag_id"] = options.TagID
	}
	if options.SentFromDevice != "" {
		typed["sent_from_device"] = options.SentFromDevice
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /conversations and returns one Page of conversations.
func (c *Conversations) List(ctx context.Context, params ...ConversationListParams) (*Page, error) {
	options := messagingFirst(params)
	spec := requestSpec{method: "GET", path: "/conversations", query: conversationListQuery(options)}
	return c.transport.listRequest(ctx, spec, "conversations")
}

// Find calls GET /conversations/:id and returns the unwrapped conversation.
func (c *Conversations) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.transport.objectRequest(ctx, requestSpec{method: "GET", path: path}, "conversation", true)
}

// Create calls POST /conversations and returns the unwrapped conversation.
func (c *Conversations) Create(ctx context.Context, params ConversationParams) (map[string]any, error) {
	return c.writeObject(ctx, "POST", "/conversations", conversationAttributes(params), "conversation", true)
}

// Update calls PATCH /conversations/:id and returns the unwrapped conversation.
func (c *Conversations) Update(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path, conversationAttributes(params), "conversation", true)
}

// Delete calls DELETE /conversations/:id and returns the unwrapped conversation.
func (c *Conversations) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.transport.objectRequest(ctx, requestSpec{method: "DELETE", path: path}, "conversation", true)
}

// Messages calls GET /conversations/:id/messages and returns one Page.
func (c *Conversations) Messages(ctx context.Context, id any, params ...ConversationMessagesParams) (*Page, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	options := messagingFirst(params)
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if !isNilValue(options.WithNotes) {
		typed["with_notes"] = options.WithNotes
	}
	spec := requestSpec{
		method: "GET",
		path:   path + "/messages",
		query:  mergeExtra(options.Extra, typed, nil),
	}
	return c.transport.listRequest(ctx, spec, "messages")
}

// Reply calls POST /conversations/:id/messages and returns the unwrapped message.
func (c *Conversations) Reply(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", path+"/messages", conversationAttributes(params), "message", true)
}

// Assign calls PATCH /conversations/:id/assign and returns the conversation.
func (c *Conversations) Assign(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path+"/assign", conversationAttributes(params), "conversation", true)
}

// Unassign calls PATCH /conversations/:id/assign with a forced null assignee_id.
func (c *Conversations) Unassign(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	body := mergeExtra(params.Extra, conversationAttributes(params), map[string]any{"assignee_id": nil})
	return c.writeObject(ctx, "PATCH", path+"/assign", body, "conversation", true)
}

// Prioritize calls PATCH /conversations/:id/priority and returns the conversation.
func (c *Conversations) Prioritize(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "PATCH", path+"/priority", conversationAttributes(params), "conversation", true)
}

// Counts calls GET /conversations/count and returns the unwrapped counts.
func (c *Conversations) Counts(ctx context.Context) (map[string]any, error) {
	return c.transport.objectRequest(ctx, requestSpec{method: "GET", path: "/conversations/count"}, "conversation_count", true)
}

// TeamCounts calls GET /conversations/count/teams and returns the unwrapped counts.
func (c *Conversations) TeamCounts(ctx context.Context) (map[string]any, error) {
	return c.transport.objectRequest(ctx, requestSpec{method: "GET", path: "/conversations/count/teams"}, "conversation_count", true)
}

// TeammateCounts calls GET /conversations/count/teammates and returns the unwrapped counts.
func (c *Conversations) TeammateCounts(ctx context.Context) (map[string]any, error) {
	return c.transport.objectRequest(ctx, requestSpec{method: "GET", path: "/conversations/count/teammates"}, "conversation_count", true)
}

// Tag calls POST /conversations/:id/tags and returns the unwrapped conversation.
func (c *Conversations) Tag(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "POST", path+"/tags", conversationAttributes(params), "conversation", true)
}

// Untag calls DELETE /conversations/:id/tags with a JSON body and returns the conversation.
func (c *Conversations) Untag(ctx context.Context, id any, params ConversationParams) (map[string]any, error) {
	path, err := requirePath("/conversations", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.writeObject(ctx, "DELETE", path+"/tags", conversationAttributes(params), "conversation", true)
}

// EventListParams are query options for Events.List.
type EventListParams struct {
	EventType string
	Page      int
	PerPage   int
	Order     string
	OrderBy   string
	Extra     Extra
}

// EventParams are open attributes for Events.Track.
type EventParams struct {
	EventName  string
	ID         any
	UserID     any
	Email      string
	ContactID  int
	Properties map[string]any
	OccurredAt int64
	Extra      Extra
}

func eventAttributes(options EventParams) map[string]any {
	typed := make(map[string]any)
	if options.EventName != "" {
		typed["event_name"] = options.EventName
	}
	if !isNilValue(options.ID) {
		typed["id"] = options.ID
	}
	if !isNilValue(options.UserID) {
		typed["user_id"] = options.UserID
	}
	if options.Email != "" {
		typed["email"] = options.Email
	}
	if options.ContactID != 0 {
		typed["contact_id"] = options.ContactID
	}
	if options.Properties != nil {
		typed["properties"] = options.Properties
	}
	if options.OccurredAt != 0 {
		typed["occurred_at"] = options.OccurredAt
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /events and returns one Page of events.
func (e *Events) List(ctx context.Context, params ...EventListParams) (*Page, error) {
	options := messagingFirst(params)
	typed := make(map[string]any)
	if options.EventType != "" {
		typed["event_type"] = options.EventType
	}
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	spec := requestSpec{method: "GET", path: "/events", query: mergeExtra(options.Extra, typed, nil)}
	return e.transport.listRequest(ctx, spec, "events")
}

// Track calls POST /events and returns the unwrapped event.
func (e *Events) Track(ctx context.Context, params EventParams) (map[string]any, error) {
	return e.writeObject(ctx, "POST", "/events", eventAttributes(params), "event", true)
}

// TagListParams are query options for Tags.List.
type TagListParams struct {
	Page    int
	PerPage int
	Order   string
	OrderBy string
	Extra   Extra
}

// TagParams are attributes for Tags.Create and Tags.Update.
type TagParams struct {
	Name string
}

// TagContactsParams are attributes for Tags.TagContacts and Tags.UntagContacts.
type TagContactsParams struct {
	Name     string
	Contacts any
	ID       any
}

func requireTagName(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", &ArgumentError{Message: "name is required"}
	}
	return name, nil
}

func tagContactMaps(contacts any, forceUntag bool) ([]map[string]any, error) {
	if isNilValue(contacts) {
		return nil, &ArgumentError{Message: "contacts must be a non-empty array"}
	}
	value := reflect.ValueOf(contacts)
	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return nil, &ArgumentError{Message: "contacts must be a non-empty array"}
	}
	if value.Len() == 0 {
		return nil, &ArgumentError{Message: "contacts must be a non-empty array"}
	}
	out := make([]map[string]any, 0, value.Len())
	for i := 0; i < value.Len(); i++ {
		item := value.Index(i)
		if item.Kind() == reflect.Interface {
			if item.IsNil() {
				return nil, &ArgumentError{Message: "each contact must be a map"}
			}
			item = item.Elem()
		}
		if item.Kind() != reflect.Map || item.Type().Key().Kind() != reflect.String {
			return nil, &ArgumentError{Message: "each contact must be a map"}
		}
		if item.IsNil() {
			return nil, &ArgumentError{Message: "each contact must be a map"}
		}
		copied := make(map[string]any, item.Len()+1)
		iter := item.MapRange()
		for iter.Next() {
			copied[iter.Key().String()] = iter.Value().Interface()
		}
		if forceUntag {
			copied["untag"] = true
		}
		out = append(out, copied)
	}
	return out, nil
}

func tagContactAttributes(params TagContactsParams, forceUntag bool) (map[string]any, error) {
	name, err := requireTagName(params.Name)
	if err != nil {
		return nil, err
	}
	contacts, err := tagContactMaps(params.Contacts, forceUntag)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"name": name, "contacts": contacts}
	if !isNilValue(params.ID) {
		body["id"] = params.ID
	}
	return body, nil
}

// List calls GET /tags and returns one Page of tags.
func (t *Tags) List(ctx context.Context, params ...TagListParams) (*Page, error) {
	options := messagingFirst(params)
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	spec := requestSpec{method: "GET", path: "/tags", query: mergeExtra(options.Extra, typed, nil)}
	return t.transport.listRequest(ctx, spec, "tags")
}

// Create calls POST /tags with only the validated name.
func (t *Tags) Create(ctx context.Context, params TagParams) (map[string]any, error) {
	name, err := requireTagName(params.Name)
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "POST", "/tags", map[string]any{"name": name}, "tag", true)
}

// Update calls POST /tags with the forced positional id and name.
func (t *Tags) Update(ctx context.Context, id any, params TagParams) (map[string]any, error) {
	if _, err := validateID(id, "id"); err != nil {
		return nil, err
	}
	name, err := requireTagName(params.Name)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"id": id, "name": name}
	return t.writeObject(ctx, "POST", "/tags", body, "tag", true)
}

// TagContacts calls POST /tags to apply a tag to contacts.
func (t *Tags) TagContacts(ctx context.Context, params TagContactsParams) (map[string]any, error) {
	body, err := tagContactAttributes(params, false)
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "POST", "/tags", body, "tag", true)
}

// UntagContacts calls POST /tags to remove a tag from contacts with forced untag true.
func (t *Tags) UntagContacts(ctx context.Context, params TagContactsParams) (map[string]any, error) {
	body, err := tagContactAttributes(params, true)
	if err != nil {
		return nil, err
	}
	return t.writeObject(ctx, "POST", "/tags", body, "tag", true)
}

// Delete calls DELETE /tags/:id and returns the unwrapped tag.
func (t *Tags) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/tags", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return t.transport.objectRequest(ctx, requestSpec{method: "DELETE", path: path}, "tag", true)
}

// List calls GET /teams and returns one Page of teams.
func (t *Teams) List(ctx context.Context) (*Page, error) {
	return t.transport.listRequest(ctx, requestSpec{method: "GET", path: "/teams"}, "teams")
}

// Find calls GET /teams/:id and returns the unwrapped team.
func (t *Teams) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/teams", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return t.transport.objectRequest(ctx, requestSpec{method: "GET", path: path}, "team", true)
}

// TeammateLookup identifies a teammate by email.
type TeammateLookup struct {
	Email string
}

// List calls GET /teammates and returns one Page of teammates.
func (t *Teammates) List(ctx context.Context) (*Page, error) {
	return t.transport.listRequest(ctx, requestSpec{method: "GET", path: "/teammates"}, "teammates")
}

// Find calls GET /teammates/:id and returns the unwrapped teammate.
func (t *Teammates) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/teammates", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return t.transport.objectRequest(ctx, requestSpec{method: "GET", path: path}, "teammate", true)
}

// FindBy calls GET /teammates?email=... and returns the unwrapped teammate.
func (t *Teammates) FindBy(ctx context.Context, lookup TeammateLookup) (map[string]any, error) {
	if err := requireNotBlank("email", lookup.Email); err != nil {
		return nil, err
	}
	spec := requestSpec{
		method: "GET",
		path:   "/teammates",
		query:  map[string]any{"email": lookup.Email},
	}
	return t.transport.objectRequest(ctx, spec, "teammate", true)
}

// SubscriptionTypeParams are open attributes for subscription type actions.
type SubscriptionTypeParams struct {
	Email            string
	UserID           any
	ContactID        int
	SubscribedStatus any
	Extra            Extra
}

func subscriptionTypeTyped(options SubscriptionTypeParams) map[string]any {
	typed := make(map[string]any)
	if options.Email != "" {
		typed["email"] = options.Email
	}
	if !isNilValue(options.UserID) {
		typed["user_id"] = options.UserID
	}
	if options.ContactID != 0 {
		typed["contact_id"] = options.ContactID
	}
	if !isNilValue(options.SubscribedStatus) {
		typed["subscribed_status"] = options.SubscribedStatus
	}
	return typed
}

// List calls GET /subscription_types and returns one Page.
func (s *SubscriptionTypes) List(ctx context.Context) (*Page, error) {
	return s.transport.listRequest(ctx, requestSpec{method: "GET", path: "/subscription_types"}, "subscription_types")
}

// Find calls GET /subscription_types/:id and returns the unwrapped subscription type.
func (s *SubscriptionTypes) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/subscription_types", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return s.transport.objectRequest(ctx, requestSpec{method: "GET", path: path}, "subscription_type", true)
}

// Subscribe calls POST /subscription_types/:id with subscribed_status forced true.
func (s *SubscriptionTypes) Subscribe(ctx context.Context, id any, params SubscriptionTypeParams) (map[string]any, error) {
	path, err := requirePath("/subscription_types", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	body := mergeExtra(params.Extra, subscriptionTypeTyped(params), map[string]any{"subscribed_status": true})
	return s.writeObject(ctx, "POST", path, body, "", false)
}

// Unsubscribe calls POST /subscription_types/:id with subscribed_status forced false.
func (s *SubscriptionTypes) Unsubscribe(ctx context.Context, id any, params SubscriptionTypeParams) (map[string]any, error) {
	path, err := requirePath("/subscription_types", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	body := mergeExtra(params.Extra, subscriptionTypeTyped(params), map[string]any{"subscribed_status": false})
	return s.writeObject(ctx, "POST", path, body, "", false)
}

// SegmentListParams are query options for Segments.List.
type SegmentListParams struct {
	Page         int
	PerPage      int
	Order        string
	OrderBy      string
	IncludeCount any
	Extra        Extra
}

// SegmentFindParams are query options for Segments.Find.
type SegmentFindParams struct {
	IncludeCount any
	Extra        Extra
}

func segmentListQuery(options SegmentListParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if !isNilValue(options.IncludeCount) {
		typed["include_count"] = options.IncludeCount
	}
	return mergeExtra(options.Extra, typed, nil)
}

func segmentFindQuery(options SegmentFindParams) map[string]any {
	typed := make(map[string]any)
	if !isNilValue(options.IncludeCount) {
		typed["include_count"] = options.IncludeCount
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /segments and returns one Page of segments.
func (s *Segments) List(ctx context.Context, params ...SegmentListParams) (*Page, error) {
	options := messagingFirst(params)
	spec := requestSpec{method: "GET", path: "/segments", query: segmentListQuery(options)}
	return s.transport.listRequest(ctx, spec, "segments")
}

// Find calls GET /segments/:id and returns the unwrapped segment.
func (s *Segments) Find(ctx context.Context, id any, params ...SegmentFindParams) (map[string]any, error) {
	path, err := requirePath("/segments", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	options := messagingFirst(params)
	spec := requestSpec{method: "GET", path: path, query: segmentFindQuery(options)}
	return s.transport.objectRequest(ctx, spec, "segment", true)
}

// FormListParams are query options for Forms.List.
type FormListParams struct {
	Page    int
	PerPage int
	Order   string
	OrderBy string
	Title   string
	Status  string
	Extra   Extra
}

// FormSubmissionListParams are query options for Forms.Submissions.
type FormSubmissionListParams struct {
	Page              int
	PerPage           int
	Order             string
	OrderBy           string
	SubscriptionState string
	Extra             Extra
}

// FormSubscribeParams are open attributes for Forms.Subscribe.
type FormSubscribeParams struct {
	Fields               map[string]any
	ConsentToProcess     any
	DoubleOptIn          any
	PageURL              string
	PageTitle            string
	IPAddress            string
	SubmittedAt          int64
	ConsentToProcessText string
	Extra                Extra
}

func formListQuery(options FormListParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Title != "" {
		typed["title"] = options.Title
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	return mergeExtra(options.Extra, typed, nil)
}

func formSubmissionListQuery(options FormSubmissionListParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.SubscriptionState != "" {
		typed["subscription_state"] = options.SubscriptionState
	}
	return mergeExtra(options.Extra, typed, nil)
}

func formSubscribeAttributes(options FormSubscribeParams) map[string]any {
	typed := make(map[string]any)
	if options.Fields != nil {
		typed["fields"] = options.Fields
	}
	if !isNilValue(options.ConsentToProcess) {
		typed["consent_to_process"] = options.ConsentToProcess
	}
	if !isNilValue(options.DoubleOptIn) {
		typed["double_opt_in"] = options.DoubleOptIn
	}
	if options.PageURL != "" {
		typed["page_url"] = options.PageURL
	}
	if options.PageTitle != "" {
		typed["page_title"] = options.PageTitle
	}
	if options.IPAddress != "" {
		typed["ip_address"] = options.IPAddress
	}
	if options.SubmittedAt != 0 {
		typed["submitted_at"] = options.SubmittedAt
	}
	if options.ConsentToProcessText != "" {
		typed["consent_to_process_text"] = options.ConsentToProcessText
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /forms and returns one Page of forms.
func (f *Forms) List(ctx context.Context, params ...FormListParams) (*Page, error) {
	options := messagingFirst(params)
	spec := requestSpec{method: "GET", path: "/forms", query: formListQuery(options)}
	return f.transport.listRequest(ctx, spec, "forms")
}

// Find calls GET /forms?form_id=:id and returns the unwrapped form.
func (f *Forms) Find(ctx context.Context, id any) (map[string]any, error) {
	if _, err := validateID(id, "id"); err != nil {
		return nil, err
	}
	spec := requestSpec{
		method: "GET",
		path:   "/forms",
		query:  map[string]any{"form_id": id},
	}
	return f.transport.objectRequest(ctx, spec, "form", true)
}

// Submissions calls GET /forms/:id/submissions and returns one Page.
func (f *Forms) Submissions(ctx context.Context, id any, params ...FormSubmissionListParams) (*Page, error) {
	path, err := requirePath("/forms", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	options := messagingFirst(params)
	spec := requestSpec{
		method: "GET",
		path:   path + "/submissions",
		query:  formSubmissionListQuery(options),
	}
	return f.transport.listRequest(ctx, spec, "form_subscriptions")
}

// Subscribe calls POST /forms/:id/subscribe and returns the whole body.
func (f *Forms) Subscribe(ctx context.Context, id any, params FormSubscribeParams) (map[string]any, error) {
	path, err := requirePath("/forms", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return f.writeObject(ctx, "POST", path+"/subscribe", formSubscribeAttributes(params), "", false)
}

// CampaignListParams are query options for Campaigns.List.
type CampaignListParams struct {
	Page    int
	PerPage int
	Order   string
	OrderBy string
	Name    string
	Status  string
	Extra   Extra
}

// CampaignParams are open attributes for campaign subscribe actions.
type CampaignParams struct {
	Email               string
	UserID              any
	StartingEmailIndex  int
	ReactivateIfRemoved any
	Extra               Extra
}

func campaignTyped(options CampaignParams) map[string]any {
	typed := make(map[string]any)
	if options.Email != "" {
		typed["email"] = options.Email
	}
	if !isNilValue(options.UserID) {
		typed["user_id"] = options.UserID
	}
	if options.StartingEmailIndex != 0 {
		typed["starting_email_index"] = options.StartingEmailIndex
	}
	if !isNilValue(options.ReactivateIfRemoved) {
		typed["reactivate_if_removed"] = options.ReactivateIfRemoved
	}
	return typed
}

func campaignListQuery(options CampaignListParams) map[string]any {
	typed := make(map[string]any)
	if options.Page != 0 {
		typed["page"] = options.Page
	}
	if options.PerPage != 0 {
		typed["per_page"] = options.PerPage
	}
	if options.Order != "" {
		typed["order"] = options.Order
	}
	if options.OrderBy != "" {
		typed["order_by"] = options.OrderBy
	}
	if options.Name != "" {
		typed["name"] = options.Name
	}
	if options.Status != "" {
		typed["status"] = options.Status
	}
	return mergeExtra(options.Extra, typed, nil)
}

// List calls GET /campaigns and returns one Page of campaigns.
func (c *Campaigns) List(ctx context.Context, params ...CampaignListParams) (*Page, error) {
	options := messagingFirst(params)
	spec := requestSpec{method: "GET", path: "/campaigns", query: campaignListQuery(options)}
	return c.transport.listRequest(ctx, spec, "campaigns")
}

// Find calls GET /campaigns/:id and returns the unwrapped campaign.
func (c *Campaigns) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/campaigns", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return c.transport.objectRequest(ctx, requestSpec{method: "GET", path: path}, "campaign", true)
}

// Subscribe calls POST /campaigns with forced id and returns the whole body.
func (c *Campaigns) Subscribe(ctx context.Context, id any, params CampaignParams) (map[string]any, error) {
	if _, err := validateID(id, "id"); err != nil {
		return nil, err
	}
	body := mergeExtra(params.Extra, campaignTyped(params), map[string]any{"id": id})
	return c.writeObject(ctx, "POST", "/campaigns", body, "", false)
}

// Unsubscribe calls POST /campaigns with forced id and unsubscribed true.
func (c *Campaigns) Unsubscribe(ctx context.Context, id any, params CampaignParams) (map[string]any, error) {
	if _, err := validateID(id, "id"); err != nil {
		return nil, err
	}
	body := mergeExtra(params.Extra, campaignTyped(params), map[string]any{"id": id, "unsubscribed": true})
	return c.writeObject(ctx, "POST", "/campaigns", body, "", false)
}
