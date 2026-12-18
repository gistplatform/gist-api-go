package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	gist "github.com/gistplatform/gist-api-go"
)

const (
	defaultBaseURL               = "https://api.getgist.com"
	demoWorkspaceID              = "4uowcpnl"
	collectionsUpdateSkipReason  = "the API returns 500 until convertfox-external-api#97 is fixed"
	smokePNGBase64               = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	missingWorkspaceIDSafeReason = "token_info has no workspace_id"
)

type smokeConfig struct {
	baseURL string
	sleep   func(time.Duration)
	pause   func(time.Duration)
}

type runOption func(*smokeConfig)

func withSleep(sleep func(time.Duration)) runOption {
	return func(cfg *smokeConfig) { cfg.sleep = sleep }
}

func withPause(pause func(time.Duration)) runOption {
	return func(cfg *smokeConfig) { cfg.pause = pause }
}

func main() {
	os.Exit(run(context.Background(), os.Getenv, os.Stdout, os.Stderr, defaultBaseURL))
}

func run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer, baseURL string, options ...runOption) int {
	cfg := smokeConfig{baseURL: baseURL}
	for _, option := range options {
		if option != nil {
			option(&cfg)
		}
	}

	apiKey := ""
	if getenv != nil {
		apiKey = getenv("GIST_API_KEY")
	}
	if strings.TrimSpace(apiKey) == "" {
		printLine(stderr, "usage: GIST_API_KEY=<api key> go run ./cmd/smoke\n")
		return 2
	}

	client, err := gist.NewClient(apiKey, clientOptions(cfg, gist.WithBaseURL(cfg.baseURL))...)
	if err != nil {
		printLine(stderr, "abort: smoke failed\n")
		return 1
	}
	info, err := client.TokenInfo(ctx)
	if err != nil {
		printLine(stderr, "abort: token_info failed\n")
		return 1
	}
	workspaceID, ok := info["workspace_id"].(string)
	if !ok || workspaceID != demoWorkspaceID {
		printLine(stderr, "abort: workspace identity mismatch\n")
		return 1
	}

	sleep := cfg.sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	smoke := newSmoke(ctx, client, cfg, sleep, stdout)
	smoke.run()
	printLine(stdout, "counts: passed=%d failed=%d skipped=%d\n", smoke.passed, smoke.failures, smoke.skipped)
	if smoke.failures > 0 {
		return 1
	}
	return 0
}

func clientOptions(cfg smokeConfig, options ...gist.Option) []gist.Option {
	out := make([]gist.Option, 0, len(options)+1)
	out = append(out, options...)
	if cfg.pause != nil {
		out = append(out, gist.WithPause(cfg.pause))
	}
	return out
}

func printLine(writer io.Writer, format string, args ...any) {
	if _, err := fmt.Fprintf(writer, format, args...); err != nil {
		return
	}
}

type smokeFailure struct {
	reason string
}

func (e *smokeFailure) Error() string { return e.reason }

type smokeSkip struct {
	reason string
}

func (e *smokeSkip) Error() string { return e.reason }

var errExpectationNotMet = errors.New("expected error was not raised")

type smoke struct {
	ctx    context.Context
	client *gist.Client
	cfg    smokeConfig
	out    io.Writer
	sleep  func(time.Duration)

	runID            string
	passed           int
	failures         int
	skipped          int
	skippedSteps     map[string]bool
	email            string
	teammateID       any
	teammateEmail    string
	teammateEmailSet bool
	teammatesListOK  bool
	teammatesEmpty   bool
	contactID        any
	conversationID   any
	messageID        any
	smokeTagID       any
	conversationTag  any
	companyID        any
	pipelineID       any

	campaignForUnsubscribeOK    bool
	campaignForUnsubscribeEmpty bool
}

func newSmoke(ctx context.Context, client *gist.Client, cfg smokeConfig, sleep func(time.Duration), out io.Writer) *smoke {
	instance := &smoke{
		ctx:          ctx,
		client:       client,
		cfg:          cfg,
		out:          out,
		sleep:        sleep,
		runID:        newRunID(),
		skippedSteps: make(map[string]bool),
	}
	instance.email = instance.name("contact") + "@example.com"
	return instance
}

func newRunID() string {
	random := make([]byte, 4)
	if _, err := rand.Read(random); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x%x", time.Now().UnixNano(), random)
}

func (s *smoke) name(label string) string {
	return "t3test-go-" + s.runID + "-" + label
}

func (s *smoke) pass(name string) {
	s.passed++
	printLine(s.out, "OK   %s\n", name)
}

func (s *smoke) recordSkip(name, reason string) {
	s.skipped++
	s.skippedSteps[name] = true
	printLine(s.out, "SKIP %s: %s\n", name, reason)
}

func (s *smoke) recordFailure(name, reason string) {
	if reason == "" {
		reason = "operation failed"
	}
	s.failures++
	printLine(s.out, "FAIL %s: %s\n", name, reason)
}

func stepValue[T any](s *smoke, name string, action func() (T, error)) (T, bool) {
	value, err := action()
	if err == nil {
		s.pass(name)
		return value, true
	}
	var skip *smokeSkip
	if errors.As(err, &skip) {
		s.recordSkip(name, skip.reason)
	} else {
		s.recordFailure(name, safeErrorReason(err))
	}
	var zero T
	return zero, false
}

func safeErrorReason(err error) string {
	if err == nil {
		return "operation failed"
	}
	var failure *smokeFailure
	if errors.As(err, &failure) {
		return failure.reason
	}
	var skip *smokeSkip
	if errors.As(err, &skip) {
		return skip.reason
	}
	if errors.Is(err, context.Canceled) {
		return "request cancelled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "request timed out"
	}
	var argument *gist.ArgumentError
	if errors.As(err, &argument) {
		return "invalid argument"
	}
	var auth *gist.AuthenticationError
	if errors.As(err, &auth) {
		return "authentication failed"
	}
	var permission *gist.PermissionError
	if errors.As(err, &permission) {
		return "permission denied"
	}
	var badRequest *gist.BadRequestError
	if errors.As(err, &badRequest) {
		return "bad request"
	}
	var notFound *gist.NotFoundError
	if errors.As(err, &notFound) {
		return "not found"
	}
	var unprocessable *gist.UnprocessableEntityError
	if errors.As(err, &unprocessable) {
		return "unprocessable entity"
	}
	var rateLimit *gist.RateLimitError
	if errors.As(err, &rateLimit) {
		return "rate limited"
	}
	var server *gist.ServerError
	if errors.As(err, &server) {
		return "server error"
	}
	var connection *gist.ConnectionError
	if errors.As(err, &connection) {
		return "connection failed"
	}
	var apiError *gist.APIError
	if errors.As(err, &apiError) {
		return fmt.Sprintf("API error (HTTP %d)", apiError.Status)
	}
	var base *gist.Error
	if errors.As(err, &base) {
		return "SDK error"
	}
	return "operation failed"
}

func (s *smoke) expectError(name, want string, matches func(error) bool, action func() error) {
	err := action()
	if err == nil || errors.Is(err, errExpectationNotMet) {
		s.recordFailure(name, "expected "+want+" to be raised")
		return
	}
	if matches(err) {
		s.pass(name)
		return
	}
	var skip *smokeSkip
	if errors.As(err, &skip) {
		s.recordSkip(name, skip.reason)
		return
	}
	var failure *smokeFailure
	if errors.As(err, &failure) {
		s.recordFailure(name, failure.reason)
		return
	}
	s.recordFailure(name, safeErrorReason(err))
}

func isAuthenticationError(err error) bool {
	var target *gist.AuthenticationError
	return errors.As(err, &target)
}

func isNotFoundError(err error) bool {
	var target *gist.NotFoundError
	return errors.As(err, &target)
}

func isConnectionError(err error) bool {
	var target *gist.ConnectionError
	return errors.As(err, &target)
}

func numericIDKey(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", false
	}
	rational, ok := new(big.Rat).SetString(trimmed)
	if !ok || !rational.IsInt() {
		return "", false
	}
	return rational.Num().String(), true
}

func idKey(value any) (string, bool) {
	switch typed := value.(type) {
	case nil:
		return "", false
	case string:
		if strings.TrimSpace(typed) == "" {
			return "", false
		}
		if key, ok := numericIDKey(typed); ok {
			return key, true
		}
		return strings.TrimSpace(typed), true
	case json.Number:
		return numericIDKey(typed.String())
	case int:
		return strconv.Itoa(typed), true
	case int8:
		return strconv.FormatInt(int64(typed), 10), true
	case int16:
		return strconv.FormatInt(int64(typed), 10), true
	case int32:
		return strconv.FormatInt(int64(typed), 10), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	case uint:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint8:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint16:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint32:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint64:
		return strconv.FormatUint(typed, 10), true
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || typed != math.Trunc(typed) {
			return "", false
		}
		return strconv.FormatFloat(typed, 'f', -1, 64), true
	default:
		return "", false
	}
}

func validID(value any) bool {
	_, ok := idKey(value)
	return ok
}

func sameID(left, right any) bool {
	leftKey, leftOK := idKey(left)
	rightKey, rightOK := idKey(right)
	return leftOK && rightOK && leftKey == rightKey
}

func idText(value any) (string, bool) {
	return idKey(value)
}

func idInt(value any) (int, bool) {
	key, ok := idKey(value)
	if !ok {
		return 0, false
	}
	parsed, err := strconv.Atoi(key)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func updatedRecord(record map[string]any, err error, field string, want any) (map[string]any, error) {
	if err != nil {
		return nil, err
	}
	if field == "id" {
		if !sameID(responseID(record), want) {
			return nil, &smokeFailure{reason: "update returned a different id"}
		}
	} else if record[field] != want {
		return nil, &smokeFailure{reason: "update did not return the expected " + field}
	}
	return record, nil
}

func responseID(record map[string]any) any {
	if record == nil {
		return nil
	}
	value, exists := record["id"]
	if !exists || !validID(value) {
		return nil
	}
	return value
}

func isMissingValue(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) == ""
	}
	return false
}

func (s *smoke) need(value any, reason string) (any, error) {
	if !isMissingValue(value) {
		return value, nil
	}
	return nil, &smokeFailure{reason: reason}
}

func (s *smoke) needWithProducer(value any, reason, producer string) (any, error) {
	if !isMissingValue(value) {
		return value, nil
	}
	if producer != "" && s.skippedSteps[producer] {
		return nil, &smokeSkip{reason: reason}
	}
	return nil, &smokeFailure{reason: reason}
}

func (s *smoke) teammateIDRequired() (any, error) {
	if !isMissingValue(s.teammateID) {
		return s.teammateID, nil
	}
	if s.teammatesEmpty {
		return nil, &smokeSkip{reason: "no teammate is available"}
	}
	return nil, &smokeFailure{reason: "no teammate is available"}
}

func (s *smoke) conversationIDRequired() (any, error) {
	return s.need(s.conversationID, "conversation was not created")
}

func (s *smoke) messageIDRequired() (any, error) {
	return s.need(s.messageID, "no message is available")
}

func (s *smoke) campaignIDRequired(campaign map[string]any) (any, error) {
	if campaign == nil {
		if s.campaignForUnsubscribeOK && s.campaignForUnsubscribeEmpty {
			return nil, &smokeSkip{reason: "no campaign"}
		}
		return nil, &smokeFailure{reason: "no campaign"}
	}
	id := responseID(campaign)
	if id == nil {
		return nil, &smokeFailure{reason: "no campaign"}
	}
	return id, nil
}

func workspaceIDPresent(info map[string]any) bool {
	if info == nil {
		return false
	}
	value, exists := info["workspace_id"]
	if !exists || value == nil {
		return false
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) != ""
	}
	return fmt.Sprint(value) != ""
}

func (s *smoke) run() {
	s.checkTeams()
	s.checkResources()
	s.checkContacts()
	s.checkPagination()
	s.checkEvent()
	s.checkConversations()
	s.checkMore()
	s.checkTags()
	s.checkContactDelete()
	s.checkErrors()
}

func (s *smoke) findFirst(name string, page *gist.Page, find func(context.Context, any) (map[string]any, error)) any {
	if page == nil {
		s.recordFailure(name+".find", name+".list failed")
		return nil
	}
	if page.Len() == 0 {
		s.recordSkip(name+".find", "the list is empty")
		return nil
	}
	id := responseID(page.At(0))
	if id == nil {
		s.recordFailure(name+".find", "record has no id")
		return nil
	}
	_, _ = stepValue(s, name+".find", func() (map[string]any, error) {
		return find(s.ctx, id)
	})
	return id
}

func (s *smoke) listAndFind(name string, list func(context.Context) (*gist.Page, error), find func(context.Context, any) (map[string]any, error)) {
	page, _ := stepValue(s, name+".list", func() (*gist.Page, error) {
		return list(s.ctx)
	})
	s.findFirst(name, page, find)
}

func (s *smoke) checkTeams() {
	teammates, teammatesOK := stepValue(s, "teammates.list", func() (*gist.Page, error) {
		return s.client.Teammates.List(s.ctx)
	})
	s.teammatesListOK = teammatesOK
	s.teammatesEmpty = teammatesOK && teammates.Len() == 0

	teams, _ := stepValue(s, "teams.list", func() (*gist.Page, error) {
		return s.client.Teams.List(s.ctx)
	})

	s.teammateID = s.findFirst("teammates", teammates, func(ctx context.Context, id any) (map[string]any, error) {
		return s.client.Teammates.Find(ctx, id)
	})
	if teammatesOK && teammates != nil && teammates.Len() > 0 {
		if first := teammates.At(0); first != nil {
			if email, ok := first["email"].(string); ok {
				s.teammateEmail = email
				s.teammateEmailSet = true
			}
		}
	}
	_ = s.findFirst("teams", teams, func(ctx context.Context, id any) (map[string]any, error) {
		return s.client.Teams.Find(ctx, id)
	})
}

func (s *smoke) checkResources() {
	s.listAndFind("segments",
		func(ctx context.Context) (*gist.Page, error) { return s.client.Segments.List(ctx) },
		func(ctx context.Context, id any) (map[string]any, error) { return s.client.Segments.Find(ctx, id) })
	s.listAndFind("forms",
		func(ctx context.Context) (*gist.Page, error) { return s.client.Forms.List(ctx) },
		func(ctx context.Context, id any) (map[string]any, error) { return s.client.Forms.Find(ctx, id) })
	s.listAndFind("campaigns",
		func(ctx context.Context) (*gist.Page, error) { return s.client.Campaigns.List(ctx) },
		func(ctx context.Context, id any) (map[string]any, error) { return s.client.Campaigns.Find(ctx, id) })
	s.listAndFind("subscription_types",
		func(ctx context.Context) (*gist.Page, error) { return s.client.SubscriptionTypes.List(ctx) },
		func(ctx context.Context, id any) (map[string]any, error) {
			return s.client.SubscriptionTypes.Find(ctx, id)
		})
	_, _ = stepValue(s, "events.list", func() (*gist.Page, error) {
		return s.client.Events.List(s.ctx, gist.EventListParams{EventType: "all"})
	})
}

func (s *smoke) checkContacts() {
	contact, _ := stepValue(s, "contacts.create", func() (map[string]any, error) {
		return s.client.Contacts.Create(s.ctx, gist.ContactParams{
			Email: s.email,
			Name:  s.name("contact"),
		})
	})
	s.contactID = responseID(contact)

	_, _ = stepValue(s, "contacts.find", func() (map[string]any, error) {
		id, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		found, err := s.client.Contacts.Find(s.ctx, id)
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(found), id) {
			return nil, &smokeFailure{reason: "find returned a different id"}
		}
		return found, nil
	})

	_, _ = stepValue(s, "contacts.find_by", func() (map[string]any, error) {
		id, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		found, err := s.client.Contacts.FindBy(s.ctx, gist.ContactLookup{Email: s.email})
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(found), id) {
			return nil, &smokeFailure{reason: "find_by returned a different id"}
		}
		return found, nil
	})

	_, _ = stepValue(s, "contacts.create upsert", func() (map[string]any, error) {
		id, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		updatedName := s.name("contact-updated")
		updated, err := s.client.Contacts.Create(s.ctx, gist.ContactParams{
			Email: s.email,
			Name:  updatedName,
		})
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(updated), id) {
			return nil, &smokeFailure{reason: "upsert returned a different id"}
		}
		name, ok := updated["name"].(string)
		if !ok || name != updatedName {
			return nil, &smokeFailure{reason: "upsert did not return the new name"}
		}
		return updated, nil
	})
}

func (s *smoke) checkPagination() {
	page, ok := stepValue(s, "contacts.list", func() (*gist.Page, error) {
		return s.client.Contacts.List(s.ctx, gist.ContactListParams{PerPage: 2})
	})
	if !ok {
		s.recordFailure("contacts.list next_page", "contacts.list failed")
		return
	}
	if !page.HasNextPage() {
		s.recordSkip("contacts.list next_page", "there is no next page")
		return
	}
	_, _ = stepValue(s, "contacts.list next_page", func() (struct{}, error) {
		following, err := page.NextPage(s.ctx)
		if err != nil {
			return struct{}{}, err
		}
		if following == nil || following.Len() == 0 || following.At(0) == nil {
			return struct{}{}, &smokeFailure{reason: "next page is empty"}
		}
		if page.Len() == 0 || page.At(0) == nil {
			return struct{}{}, &smokeFailure{reason: "first page is empty"}
		}
		firstID := responseID(page.At(0))
		followingID := responseID(following.At(0))
		if firstID == nil || followingID == nil {
			return struct{}{}, &smokeFailure{reason: "next page record has no id"}
		}
		if sameID(followingID, firstID) {
			return struct{}{}, &smokeFailure{reason: "next page starts with the same contact id"}
		}
		return struct{}{}, nil
	})
}

func (s *smoke) checkEvent() {
	_, _ = stepValue(s, "events.track", func() (map[string]any, error) {
		if _, err := s.need(s.contactID, "contact was not created"); err != nil {
			return nil, err
		}
		return s.client.Events.Track(s.ctx, gist.EventParams{
			EventName: s.name("event"),
			Email:     s.email,
		})
	})
}

func (s *smoke) checkConversations() {
	conversation, _ := stepValue(s, "conversations.create", func() (map[string]any, error) {
		if _, err := s.need(s.contactID, "contact was not created"); err != nil {
			return nil, err
		}
		return s.client.Conversations.Create(s.ctx, gist.ConversationParams{
			From: map[string]any{"email": s.email},
			Body: "Smoke test",
		})
	})
	s.conversationID = responseID(conversation)
	s.checkConversationActions()
	s.checkConversationMessages()
}

func (s *smoke) checkConversationActions() {
	_, _ = stepValue(s, "conversations.reply", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.Conversations.Reply(s.ctx, id, gist.ConversationParams{
			MessageType: "reply",
			From:        map[string]any{"type": "teammate", "teammate_id": teammate},
			Body:        "Smoke reply",
		})
	})

	_, _ = stepValue(s, "conversations.note", func() (map[string]any, error) {
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.Conversations.Reply(s.ctx, id, gist.ConversationParams{
			MessageType: "note",
			From:        map[string]any{"type": "teammate", "teammate_id": teammate},
			Body:        "Smoke note",
		})
	})

	_, _ = stepValue(s, "conversations.assign", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		teammateID, ok := idInt(teammate)
		if !ok {
			return nil, &smokeFailure{reason: "teammate id is not an integer"}
		}
		record, err := s.client.Conversations.Assign(s.ctx, id, gist.ConversationParams{
			TeammateID:   teammateID,
			AssigneeID:   teammateID,
			AssigneeType: "teammate",
		})
		return updatedRecord(record, err, "id", id)
	})

	_, _ = stepValue(s, "conversations.unassign", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		teammateID, ok := idInt(teammate)
		if !ok {
			return nil, &smokeFailure{reason: "teammate id is not an integer"}
		}
		return s.client.Conversations.Unassign(s.ctx, id, gist.ConversationParams{
			TeammateID: teammateID,
		})
	})

	_, _ = stepValue(s, "conversations.update close", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		teammateID, ok := idInt(teammate)
		if !ok {
			return nil, &smokeFailure{reason: "teammate id is not an integer"}
		}
		record, err := s.client.Conversations.Update(s.ctx, id, gist.ConversationParams{
			State:      "closed",
			TeammateID: teammateID,
		})
		return updatedRecord(record, err, "state", "closed")
	})
}

func (s *smoke) checkConversationMessages() {
	_, _ = stepValue(s, "conversations.messages", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		page, err := s.client.Conversations.Messages(s.ctx, id, gist.ConversationMessagesParams{WithNotes: true})
		if err != nil {
			return nil, err
		}
		if s.teammatesEmpty && page.Len() == 0 {
			return nil, &smokeFailure{reason: "expected the initial message"}
		}
		if !s.teammatesEmpty && page.Len() < 3 {
			return nil, &smokeFailure{reason: "expected at least 3 messages"}
		}
		first := page.At(0)
		if first == nil {
			return nil, &smokeFailure{reason: "message has no id"}
		}
		messageID := responseID(first)
		if messageID == nil {
			return nil, &smokeFailure{reason: "message has no id"}
		}
		s.messageID = messageID
		return first, nil
	})

	_, _ = stepValue(s, "conversations.tag", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		messageIDValue, err := s.messageIDRequired()
		if err != nil {
			return nil, err
		}
		messageID, ok := idInt(messageIDValue)
		if !ok {
			return nil, &smokeFailure{reason: "message id is not an integer"}
		}
		tagName := s.name("conversation-tag")
		conversation, err := s.client.Conversations.Tag(s.ctx, id, gist.ConversationParams{
			MessageID: messageID,
			Tags:      tagName,
		})
		if err != nil {
			return nil, err
		}
		var records []any
		if tags, ok := conversation["tags"].([]any); ok {
			records = tags
		}
		var found map[string]any
		for _, raw := range records {
			record, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if name, ok := record["name"].(string); ok && name == tagName {
				found = record
				break
			}
		}
		if found == nil {
			return nil, &smokeFailure{reason: "tag is missing from the conversation"}
		}
		s.conversationTag = responseID(found)
		return conversation, nil
	})

	_, _ = stepValue(s, "conversations.untag", func() (map[string]any, error) {
		id, err := s.conversationIDRequired()
		if err != nil {
			return nil, err
		}
		messageIDValue, err := s.messageIDRequired()
		if err != nil {
			return nil, err
		}
		tagIDValue, err := s.need(s.conversationTag, "the conversation was not tagged")
		if err != nil {
			return nil, err
		}
		messageID, ok := idInt(messageIDValue)
		if !ok {
			return nil, &smokeFailure{reason: "message id is not an integer"}
		}
		tagID, ok := idInt(tagIDValue)
		if !ok {
			return nil, &smokeFailure{reason: "tag id is not an integer"}
		}
		return s.client.Conversations.Untag(s.ctx, id, gist.ConversationParams{
			MessageID: messageID,
			TagID:     tagID,
		})
	})
}

func (s *smoke) checkMore() {
	s.checkWorkspace()
	s.checkCompanies()
	s.checkNotes()
	s.checkDeals()
	s.checkAssets()
	s.checkHelpCenter()
	s.checkNews()
	s.checkEcommerce()
	s.checkSearch()
	s.checkLookups()
}

func (s *smoke) checkWorkspace() {
	_, _ = stepValue(s, "token_info", func() (map[string]any, error) {
		info, err := s.client.TokenInfo(s.ctx)
		if err != nil {
			return nil, err
		}
		if !workspaceIDPresent(info) {
			return nil, &smokeFailure{reason: missingWorkspaceIDSafeReason}
		}
		return info, nil
	})
	_, _ = stepValue(s, "company_properties.list", func() (*gist.Page, error) {
		return s.client.CompanyProperties.List(s.ctx)
	})
}

func (s *smoke) checkCompanies() {
	externalID := s.name("company-external")
	companyName := s.name("company")
	domain := s.name("company") + ".example.com"
	company, _ := stepValue(s, "companies.create", func() (map[string]any, error) {
		return s.client.Companies.Create(s.ctx, gist.CompanyParams{
			ExternalID: externalID,
			Name:       companyName,
			Domain:     domain,
		})
	})
	s.companyID = responseID(company)

	_, _ = stepValue(s, "companies.find", func() (map[string]any, error) {
		id, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Companies.Find(s.ctx, id)
	})

	_, _ = stepValue(s, "companies.find_by", func() (map[string]any, error) {
		id, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		found, err := s.client.Companies.FindBy(s.ctx, gist.CompanyLookup{ExternalID: externalID})
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(found), id) {
			return nil, &smokeFailure{reason: "find_by returned a different id"}
		}
		return found, nil
	})

	_, _ = stepValue(s, "companies.update", func() (map[string]any, error) {
		id, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		updatedName := s.name("company-updated")
		updated, err := s.client.Companies.Update(s.ctx, id, gist.CompanyParams{Name: updatedName})
		if err != nil {
			return nil, err
		}
		name, ok := updated["name"].(string)
		if !ok || name != updatedName {
			return nil, &smokeFailure{reason: "update did not return the new name"}
		}
		return updated, nil
	})

	_, _ = stepValue(s, "companies.list", func() (*gist.Page, error) {
		return s.client.Companies.List(s.ctx, gist.CompanyListParams{PerPage: 5})
	})

	s.checkContactCompanies()
}

func (s *smoke) checkContactCompanies() {
	_, _ = stepValue(s, "contacts.add_company", func() (map[string]any, error) {
		contactID, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		companyID, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Contacts.AddCompany(s.ctx, contactID, gist.ContactCompanyParams{ID: companyID})
	})

	_, _ = stepValue(s, "contacts.companies", func() (*gist.Page, error) {
		contactID, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		companyID, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		page, err := s.client.Contacts.Companies(s.ctx, contactID)
		if err != nil {
			return nil, err
		}
		if !pageHasID(page, companyID) {
			return nil, &smokeFailure{reason: "contact companies do not include the company"}
		}
		return page, nil
	})

	_, _ = stepValue(s, "companies.contacts", func() (*gist.Page, error) {
		companyID, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		contactID, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		page, err := s.client.Companies.Contacts(s.ctx, companyID)
		if err != nil {
			return nil, err
		}
		if !pageHasID(page, contactID) {
			return nil, &smokeFailure{reason: "company contacts do not include the contact"}
		}
		return page, nil
	})

	_, _ = stepValue(s, "contacts.remove_company", func() (map[string]any, error) {
		contactID, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		companyID, err := s.need(s.companyID, "company was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Contacts.RemoveCompany(s.ctx, contactID, companyID)
	})
}

func pageHasID(page *gist.Page, target any) bool {
	if page == nil {
		return false
	}
	for _, record := range page.Items {
		if sameID(responseID(record), target) {
			return true
		}
	}
	return false
}

func (s *smoke) checkNotes() {
	s.checkNotesOn("contact_notes", s.client.ContactNotes, func() (any, error) {
		return s.need(s.contactID, "contact was not created")
	})
	s.checkNotesOn("company_notes", s.client.CompanyNotes, func() (any, error) {
		return s.need(s.companyID, "company was not created")
	})
}

func (s *smoke) checkNotesOn(name string, notes *gist.Notes, parentID func() (any, error)) {
	producer := name + ".create"
	note, _ := stepValue(s, producer, func() (map[string]any, error) {
		parent, err := parentID()
		if err != nil {
			return nil, err
		}
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		return notes.Create(s.ctx, parent, gist.NoteParams{
			Content:  "Smoke note",
			AuthorID: teammate,
		})
	})
	noteID := responseID(note)
	noteIDRequired := func() (any, error) {
		return s.needWithProducer(noteID, "note was not created", producer)
	}

	_, _ = stepValue(s, name+".find", func() (map[string]any, error) {
		parent, err := parentID()
		if err != nil {
			return nil, err
		}
		id, err := noteIDRequired()
		if err != nil {
			return nil, err
		}
		return notes.Find(s.ctx, parent, id)
	})

	_, _ = stepValue(s, name+".update", func() (map[string]any, error) {
		parent, err := parentID()
		if err != nil {
			return nil, err
		}
		id, err := noteIDRequired()
		if err != nil {
			return nil, err
		}
		record, err := notes.Update(s.ctx, parent, id, gist.NoteParams{Content: "Smoke note 2"})
		return updatedRecord(record, err, "content", "Smoke note 2")
	})

	_, _ = stepValue(s, name+".list", func() (*gist.Page, error) {
		parent, err := parentID()
		if err != nil {
			return nil, err
		}
		return notes.List(s.ctx, parent)
	})

	_, _ = stepValue(s, name+".delete", func() (map[string]any, error) {
		parent, err := parentID()
		if err != nil {
			return nil, err
		}
		id, err := noteIDRequired()
		if err != nil {
			return nil, err
		}
		return notes.Delete(s.ctx, parent, id)
	})
}

func (s *smoke) checkDeals() {
	pipeline, _ := stepValue(s, "pipelines.create", func() (map[string]any, error) {
		return s.client.Pipelines.Create(s.ctx, gist.PipelineParams{
			Name: s.name("pipeline"),
			Stages: []map[string]any{
				{"name": s.name("pipeline-stage"), "probability": 10},
			},
		})
	})
	s.pipelineID = responseID(pipeline)

	_, _ = stepValue(s, "pipelines.find", func() (map[string]any, error) {
		id, err := s.need(s.pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Pipelines.Find(s.ctx, id)
	})

	_, _ = stepValue(s, "pipelines.update", func() (map[string]any, error) {
		id, err := s.need(s.pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		record, err := s.client.Pipelines.Update(s.ctx, id, gist.PipelineParams{Name: s.name("pipeline-updated")})
		return updatedRecord(record, err, "name", s.name("pipeline-updated"))
	})

	_, _ = stepValue(s, "pipelines.list", func() (*gist.Page, error) {
		return s.client.Pipelines.List(s.ctx)
	})

	stageID := s.checkStages(s.pipelineID)
	s.checkDealRecords(s.pipelineID, stageID)

	_, _ = stepValue(s, "stages.delete", func() (map[string]any, error) {
		pipelineID, err := s.need(s.pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		stageIDValue, err := s.need(stageID, "stage was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Stages.Delete(s.ctx, pipelineID, stageIDValue)
	})

	_, _ = stepValue(s, "pipelines.delete", func() (map[string]any, error) {
		id, err := s.need(s.pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Pipelines.Delete(s.ctx, id)
	})
}

func (s *smoke) checkStages(pipelineID any) any {
	stage, _ := stepValue(s, "stages.create", func() (map[string]any, error) {
		parent, err := s.need(pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Stages.Create(s.ctx, parent, gist.StageParams{
			Name:        s.name("stage"),
			Probability: 50,
		})
	})
	stageID := responseID(stage)

	_, _ = stepValue(s, "stages.find", func() (map[string]any, error) {
		id, err := s.need(stageID, "stage was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Stages.Find(s.ctx, pipelineID, id)
	})

	_, _ = stepValue(s, "stages.update", func() (map[string]any, error) {
		id, err := s.need(stageID, "stage was not created")
		if err != nil {
			return nil, err
		}
		record, err := s.client.Stages.Update(s.ctx, pipelineID, id, gist.StageParams{Name: s.name("stage-updated")})
		return updatedRecord(record, err, "name", s.name("stage-updated"))
	})

	_, _ = stepValue(s, "stages.list", func() (*gist.Page, error) {
		parent, err := s.need(pipelineID, "pipeline was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Stages.List(s.ctx, parent)
	})
	return stageID
}

func (s *smoke) checkDealRecords(pipelineID, stageID any) {
	externalID := s.name("deal-external")
	deal, _ := stepValue(s, "deals.create", func() (map[string]any, error) {
		if _, err := s.need(pipelineID, "pipeline was not created"); err != nil {
			return nil, err
		}
		stage, err := s.need(stageID, "no stage")
		if err != nil {
			return nil, err
		}
		return s.client.Deals.Create(s.ctx, gist.DealParams{
			ExternalID: externalID,
			Name:       s.name("deal"),
			StageID:    stage,
		})
	})
	dealID := responseID(deal)

	_, _ = stepValue(s, "deals.find_by", func() (map[string]any, error) {
		found, err := s.client.Deals.FindBy(s.ctx, gist.DealLookup{ExternalID: externalID})
		if err != nil {
			return nil, err
		}
		id, err := s.need(dealID, "deal was not created")
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(found), id) {
			return nil, &smokeFailure{reason: "find_by returned a different id"}
		}
		return found, nil
	})

	_, _ = stepValue(s, "deals.find", func() (map[string]any, error) {
		id, err := s.need(dealID, "deal was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Deals.Find(s.ctx, id)
	})

	_, _ = stepValue(s, "deals.update", func() (map[string]any, error) {
		id, err := s.need(dealID, "deal was not created")
		if err != nil {
			return nil, err
		}
		record, err := s.client.Deals.Update(s.ctx, id, gist.DealParams{Name: s.name("deal-updated")})
		return updatedRecord(record, err, "name", s.name("deal-updated"))
	})

	_, _ = stepValue(s, "deals.list", func() (*gist.Page, error) {
		params := gist.DealListParams{}
		if pipelineID != nil {
			id, ok := idInt(pipelineID)
			if !ok {
				return nil, &smokeFailure{reason: "pipeline id is not an integer"}
			}
			params.PipelineID = id
		}
		return s.client.Deals.List(s.ctx, params)
	})

	_, _ = stepValue(s, "deals.delete", func() (map[string]any, error) {
		id, err := s.need(dealID, "deal was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Deals.Delete(s.ctx, id)
	})
}

func (s *smoke) checkAssets() {
	_, _ = stepValue(s, "assets.upload", func() (map[string]any, error) {
		image, err := base64.StdEncoding.DecodeString(smokePNGBase64)
		if err != nil {
			return nil, &smokeFailure{reason: "invalid smoke image"}
		}
		asset, err := s.client.Assets.Upload(s.ctx, bytes.NewReader(image), gist.UploadOptions{
			Filename:    s.name("asset") + ".png",
			ContentType: "image/png",
		})
		if err != nil {
			return nil, err
		}
		url, ok := asset["url"].(string)
		if !ok || !strings.HasPrefix(url, "https://") {
			return nil, &smokeFailure{reason: "upload returned no https url"}
		}
		return asset, nil
	})
}

func (s *smoke) checkHelpCenter() {
	collection, _ := stepValue(s, "collections.create", func() (map[string]any, error) {
		return s.client.Collections.Create(s.ctx, gist.CollectionParams{
			Translations: map[string]any{
				"en": map[string]any{"name": s.name("collection")},
			},
		})
	})
	collectionID := responseID(collection)

	_, _ = stepValue(s, "collections.find", func() (map[string]any, error) {
		id, err := s.need(collectionID, "collection was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Collections.Find(s.ctx, id)
	})

	s.recordSkip("collections.update", collectionsUpdateSkipReason)

	_, _ = stepValue(s, "collections.list", func() (*gist.Page, error) {
		return s.client.Collections.List(s.ctx)
	})

	s.checkArticles(collectionID)

	_, _ = stepValue(s, "collections.delete", func() (map[string]any, error) {
		id, err := s.need(collectionID, "collection was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Collections.Delete(s.ctx, id)
	})
}

func (s *smoke) checkArticles(collectionID any) {
	producer := "articles.create"
	translation := func(title string) (map[string]any, error) {
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"title":       title,
			"description": "Smoke",
			"html_text":   "<p>Smoke test</p>",
			"status":      "draft",
			"author_id":   teammate,
		}, nil
	}

	article, _ := stepValue(s, producer, func() (map[string]any, error) {
		parent, err := s.need(collectionID, "collection was not created")
		if err != nil {
			return nil, err
		}
		parentText, ok := idText(parent)
		if !ok {
			return nil, &smokeFailure{reason: "collection was not created"}
		}
		english, err := translation(s.name("article"))
		if err != nil {
			return nil, err
		}
		return s.client.Articles.Create(s.ctx, gist.ArticleParams{
			Translations: map[string]any{"en": english},
			ParentID:     &parentText,
		})
	})
	articleID := responseID(article)
	articleIDRequired := func() (any, error) {
		return s.needWithProducer(articleID, "article was not created", producer)
	}

	_, _ = stepValue(s, "articles.find", func() (map[string]any, error) {
		id, err := articleIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.Articles.Find(s.ctx, id)
	})

	_, _ = stepValue(s, "articles.update", func() (map[string]any, error) {
		id, err := articleIDRequired()
		if err != nil {
			return nil, err
		}
		english, err := translation(s.name("article-updated"))
		if err != nil {
			return nil, err
		}
		record, err := s.client.Articles.Update(s.ctx, id, gist.ArticleParams{
			Translations: map[string]any{"en": english},
		})
		return updatedRecord(record, err, "id", id)
	})

	_, _ = stepValue(s, "articles.list", func() (*gist.Page, error) {
		return s.client.Articles.List(s.ctx)
	})

	_, _ = stepValue(s, "articles.search", func() (*gist.Page, error) {
		return s.client.Articles.Search(s.ctx, gist.ArticleSearchParams{SearchText: s.name("article")})
	})

	_, _ = stepValue(s, "articles.settings", func() (map[string]any, error) {
		return s.client.Articles.Settings(s.ctx)
	})

	_, _ = stepValue(s, "articles.delete", func() (map[string]any, error) {
		id, err := articleIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.Articles.Delete(s.ctx, id)
	})
}

func (s *smoke) checkNews() {
	centers, ok := stepValue(s, "news_centers.list", func() (*gist.Page, error) {
		return s.client.NewsCenters.List(s.ctx)
	})
	if !ok {
		s.recordFailure("news_items", "news_centers.list failed")
		return
	}
	if centers == nil || centers.Len() == 0 {
		s.recordSkip("news_items", "there is no news center")
		return
	}
	var centerID any
	if first := centers.At(0); first != nil {
		centerID = responseID(first)
	}

	_, _ = stepValue(s, "news_centers.find", func() (map[string]any, error) {
		return s.client.NewsCenters.Find(s.ctx, centerID)
	})

	producer := "news_items.create"
	item, _ := stepValue(s, producer, func() (map[string]any, error) {
		teammate, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		status := "draft"
		return s.client.NewsItems.Create(s.ctx, centerID, gist.NewsItemParams{
			AuthorID: teammate,
			Status:   &status,
			Translations: map[string]any{
				"en": map[string]any{"title": s.name("news"), "content": "<p>Smoke</p>"},
			},
		})
	})
	itemID := responseID(item)
	itemIDRequired := func() (any, error) {
		return s.needWithProducer(itemID, "news item was not created", producer)
	}

	_, _ = stepValue(s, "news_items.find", func() (map[string]any, error) {
		id, err := itemIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.NewsItems.Find(s.ctx, centerID, id)
	})

	_, _ = stepValue(s, "news_items.update", func() (map[string]any, error) {
		id, err := itemIDRequired()
		if err != nil {
			return nil, err
		}
		record, err := s.client.NewsItems.Update(s.ctx, centerID, id, gist.NewsItemParams{
			Translations: map[string]any{
				"en": map[string]any{"title": s.name("news-updated"), "content": "<p>Smoke</p>"},
			},
		})
		return updatedRecord(record, err, "id", id)
	})

	_, _ = stepValue(s, "news_items.list", func() (*gist.Page, error) {
		return s.client.NewsItems.List(s.ctx, centerID)
	})

	_, _ = stepValue(s, "news_items.delete", func() (map[string]any, error) {
		id, err := itemIDRequired()
		if err != nil {
			return nil, err
		}
		return s.client.NewsItems.Delete(s.ctx, centerID, id)
	})
}

func (s *smoke) checkEcommerce() {
	storeName := s.name("store")
	stores, ok := stepValue(s, "ecommerce.stores.list", func() (*gist.Page, error) {
		return s.client.Ecommerce.Stores.List(s.ctx)
	})
	if !ok {
		s.recordFailure("ecommerce", "ecommerce.stores.list failed")
		return
	}
	var storeID any
	existingFound := false
	if stores != nil {
		for _, store := range stores.Items {
			if name, ok := store["name"].(string); ok && name == storeName {
				existingFound = true
				if id, exists := store["store_id"]; exists && validID(id) {
					storeID = id
				}
				break
			}
		}
	}
	if !existingFound {
		created, _ := stepValue(s, "ecommerce.stores.create", func() (map[string]any, error) {
			domain := "https://" + storeName + ".example.com"
			currency := "USD"
			return s.client.Ecommerce.Stores.Create(s.ctx, gist.StoreParams{
				Name:         &storeName,
				Domain:       &domain,
				CurrencyCode: &currency,
			})
		})
		if created != nil {
			if id, exists := created["store_id"]; exists && validID(id) {
				storeID = id
			}
		}
	}
	if storeID == nil {
		s.recordFailure("ecommerce", "no smoke store")
		return
	}

	_, _ = stepValue(s, "ecommerce.stores.find", func() (map[string]any, error) {
		return s.client.Ecommerce.Stores.Find(s.ctx, storeID)
	})
	_, _ = stepValue(s, "ecommerce.stores.update", func() (map[string]any, error) {
		record, err := s.client.Ecommerce.Stores.Update(s.ctx, storeID, gist.StoreParams{Name: &storeName})
		return updatedRecord(record, err, "name", storeName)
	})

	customerID := s.checkEcommerceCustomer(storeID)
	productID := s.checkEcommerceCatalog(storeID)
	s.checkEcommerceCartAndOrder(storeID, customerID, productID)
}

func (s *smoke) checkEcommerceCustomer(storeID any) string {
	customers := s.client.Ecommerce.Customers
	customerID := s.name("customer")
	email := customerID + "@mailinator.com"
	firstName := s.name("customer-first")
	_, _ = stepValue(s, "ecommerce.customers.create", func() (map[string]any, error) {
		return customers.Create(s.ctx, storeID, gist.CustomerParams{
			CustomerID:   &customerID,
			EmailAddress: &email,
			FirstName:    &firstName,
		})
	})
	_, _ = stepValue(s, "ecommerce.customers.find", func() (map[string]any, error) {
		return customers.Find(s.ctx, storeID, customerID)
	})
	lastName := s.name("customer-last")
	_, _ = stepValue(s, "ecommerce.customers.update", func() (map[string]any, error) {
		record, err := customers.Update(s.ctx, storeID, customerID, gist.CustomerParams{LastName: &lastName})
		return updatedRecord(record, err, "last_name", lastName)
	})
	return customerID
}

func (s *smoke) checkEcommerceCatalog(storeID any) string {
	ecommerce := s.client.Ecommerce
	categoryID := s.name("category")
	categoryName := s.name("category")
	_, _ = stepValue(s, "ecommerce.categories.create", func() (map[string]any, error) {
		return ecommerce.Categories.Create(s.ctx, storeID, gist.CategoryParams{
			CategoryID: &categoryID,
			Name:       &categoryName,
		})
	})
	_, _ = stepValue(s, "ecommerce.categories.find", func() (map[string]any, error) {
		return ecommerce.Categories.Find(s.ctx, storeID, categoryID)
	})
	updatedCategoryName := s.name("category-updated")
	_, _ = stepValue(s, "ecommerce.categories.update", func() (map[string]any, error) {
		record, err := ecommerce.Categories.Update(s.ctx, storeID, categoryID, gist.CategoryParams{Name: &updatedCategoryName})
		return updatedRecord(record, err, "name", updatedCategoryName)
	})

	productID := s.name("product")
	productTitle := s.name("product")
	_, _ = stepValue(s, "ecommerce.products.create", func() (map[string]any, error) {
		return ecommerce.Products.Create(s.ctx, storeID, gist.ProductParams{
			ProductID: &productID,
			Title:     &productTitle,
			Price:     1000,
		})
	})
	_, _ = stepValue(s, "ecommerce.products.find", func() (map[string]any, error) {
		return ecommerce.Products.Find(s.ctx, storeID, productID)
	})
	updatedProductTitle := s.name("product-updated")
	_, _ = stepValue(s, "ecommerce.products.update", func() (map[string]any, error) {
		record, err := ecommerce.Products.Update(s.ctx, storeID, productID, gist.ProductParams{Title: &updatedProductTitle})
		return updatedRecord(record, err, "title", updatedProductTitle)
	})
	s.checkEcommerceVariant(storeID, productID)
	return productID
}

func (s *smoke) checkEcommerceVariant(storeID, productID any) {
	variants := s.client.Ecommerce.Variants
	variantID := s.name("variant")
	variantTitle := s.name("variant")
	_, _ = stepValue(s, "ecommerce.variants.create", func() (map[string]any, error) {
		return variants.Create(s.ctx, storeID, productID, gist.VariantParams{
			ProductVariantID: &variantID,
			Title:            &variantTitle,
			Price:            1000,
		})
	})
	_, _ = stepValue(s, "ecommerce.variants.find", func() (map[string]any, error) {
		return variants.Find(s.ctx, storeID, productID, variantID)
	})
	updatedVariantTitle := s.name("variant-updated")
	_, _ = stepValue(s, "ecommerce.variants.update", func() (map[string]any, error) {
		record, err := variants.Update(s.ctx, storeID, productID, variantID, gist.VariantParams{Title: &updatedVariantTitle})
		return updatedRecord(record, err, "title", updatedVariantTitle)
	})
}

func (s *smoke) checkEcommerceCartAndOrder(storeID any, customerID string, productID string) {
	ecommerce := s.client.Ecommerce
	variantID := s.name("variant")
	lineItems := []map[string]any{
		{
			"product_id":         productID,
			"product_variant_id": variantID,
			"quantity":           1,
			"price":              1000,
		},
	}
	currency := "USD"
	checkoutURL := "https://" + s.name("checkout") + ".example.com/cart"
	_, _ = stepValue(s, "ecommerce.carts.create", func() (map[string]any, error) {
		return ecommerce.Carts.Create(s.ctx, storeID, customerID, gist.CartParams{
			CurrencyCode: &currency,
			OrderTotal:   1000,
			LineItems:    lineItems,
			CheckoutURL:  &checkoutURL,
		})
	})
	_, _ = stepValue(s, "ecommerce.carts.delete", func() (map[string]any, error) {
		return ecommerce.Carts.Delete(s.ctx, storeID, customerID)
	})

	orderID := s.name("order")
	processedAt := time.Now().UTC().Format("2006-01-02T15:04:05")
	pendingStatus := "pending"
	_, _ = stepValue(s, "ecommerce.orders.create", func() (map[string]any, error) {
		return ecommerce.Orders.Create(s.ctx, storeID, gist.OrderParams{
			OrderID:         &orderID,
			CustomerID:      &customerID,
			CurrencyCode:    &currency,
			OrderTotal:      1000,
			ProcessedAt:     &processedAt,
			LineItems:       lineItems,
			FinancialStatus: &pendingStatus,
		})
	})
	paidStatus := "paid"
	_, _ = stepValue(s, "ecommerce.orders.update", func() (map[string]any, error) {
		record, err := ecommerce.Orders.Update(s.ctx, storeID, orderID, gist.OrderParams{
			FinancialStatus: &paidStatus,
			LineItems:       lineItems,
		})
		return updatedRecord(record, err, "financial_status", paidStatus)
	})
}

func (s *smoke) checkLookups() {
	_, _ = stepValue(s, "teammates.find_by", func() (map[string]any, error) {
		email := strings.TrimSpace(s.teammateEmail)
		if !s.teammateEmailSet || email == "" {
			reason := "no teammate email"
			if s.teammatesListOK {
				return nil, &smokeSkip{reason: reason}
			}
			return nil, &smokeFailure{reason: reason}
		}
		teammateID, err := s.teammateIDRequired()
		if err != nil {
			return nil, err
		}
		found, err := s.client.Teammates.FindBy(s.ctx, gist.TeammateLookup{Email: email})
		if err != nil {
			return nil, err
		}
		if !sameID(responseID(found), teammateID) {
			return nil, &smokeFailure{reason: "find_by returned a different teammate"}
		}
		return found, nil
	})

	campaign, _ := stepValue(s, "campaigns.list for unsubscribe", func() (map[string]any, error) {
		page, err := s.client.Campaigns.List(s.ctx)
		if err != nil {
			return nil, err
		}
		s.campaignForUnsubscribeOK = true
		if page == nil || page.Len() == 0 {
			s.campaignForUnsubscribeEmpty = true
			return nil, nil
		}
		return page.At(0), nil
	})

	_, _ = stepValue(s, "campaigns.subscribe", func() (map[string]any, error) {
		id, err := s.campaignIDRequired(campaign)
		if err != nil {
			return nil, err
		}
		return s.client.Campaigns.Subscribe(s.ctx, id, gist.CampaignParams{Email: s.email})
	})
	_, _ = stepValue(s, "campaigns.unsubscribe", func() (map[string]any, error) {
		id, err := s.campaignIDRequired(campaign)
		if err != nil {
			return nil, err
		}
		return s.client.Campaigns.Unsubscribe(s.ctx, id, gist.CampaignParams{Email: s.email})
	})
}

func (s *smoke) checkSearch() {
	filterQuery := []map[string]any{
		{
			"criteria": []map[string]any{
				{"key": "state", "operator": "IN", "value": []string{"open", "closed"}},
			},
		},
	}
	first, ok := stepValue(s, "conversations.search", func() (*gist.Page, error) {
		return s.client.Conversations.Search(s.ctx, filterQuery, gist.ConversationSearchParams{PerPage: 1})
	})
	if !ok {
		s.recordFailure("conversations.search next_page", "conversations.search failed")
		return
	}
	if !first.HasNextPage() {
		s.recordSkip("conversations.search next_page", "there is no next page")
		return
	}
	_, _ = stepValue(s, "conversations.search next_page", func() (struct{}, error) {
		following, err := first.NextPage(s.ctx)
		if err != nil {
			return struct{}{}, err
		}
		if following == nil || following.Len() == 0 || following.At(0) == nil {
			return struct{}{}, &smokeFailure{reason: "next page is empty"}
		}
		if first.Len() == 0 || first.At(0) == nil {
			return struct{}{}, &smokeFailure{reason: "first page is empty"}
		}
		firstID := responseID(first.At(0))
		followingID := responseID(following.At(0))
		if firstID == nil || followingID == nil {
			return struct{}{}, &smokeFailure{reason: "next page record has no id"}
		}
		if sameID(followingID, firstID) {
			return struct{}{}, &smokeFailure{reason: "next page starts with the same conversation"}
		}
		return struct{}{}, nil
	})
}

func (s *smoke) checkTags() {
	tagName := s.name("tag")
	tag, _ := stepValue(s, "tags.create", func() (map[string]any, error) {
		return s.client.Tags.Create(s.ctx, gist.TagParams{Name: tagName})
	})
	s.smokeTagID = responseID(tag)
	params := gist.TagContactsParams{
		Name:     tagName,
		Contacts: []map[string]any{{"email": s.email}},
	}

	_, _ = stepValue(s, "tags.tag_contacts", func() (map[string]any, error) {
		if _, err := s.need(s.contactID, "contact was not created"); err != nil {
			return nil, err
		}
		if _, err := s.need(s.smokeTagID, "tag was not created"); err != nil {
			return nil, err
		}
		return s.client.Tags.TagContacts(s.ctx, params)
	})

	_, _ = stepValue(s, "tags.untag_contacts", func() (map[string]any, error) {
		if _, err := s.need(s.contactID, "contact was not created"); err != nil {
			return nil, err
		}
		if _, err := s.need(s.smokeTagID, "tag was not created"); err != nil {
			return nil, err
		}
		return s.client.Tags.UntagContacts(s.ctx, params)
	})

	_, _ = stepValue(s, "tags.delete", func() (map[string]any, error) {
		id, err := s.need(s.smokeTagID, "tag was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Tags.Delete(s.ctx, id)
	})
}

func (s *smoke) checkContactDelete() {
	deleted, _ := stepValue(s, "contacts.delete", func() (map[string]any, error) {
		id, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return nil, err
		}
		return s.client.Contacts.Delete(s.ctx, id)
	})
	if deleted == nil {
		s.recordFailure("contacts.find after delete", "contacts.delete did not succeed")
		return
	}

	s.expectError("contacts.find after delete", "NotFoundError", isNotFoundError, func() error {
		id, err := s.need(s.contactID, "contact was not created")
		if err != nil {
			return err
		}
		for attempt := 0; attempt < 10; attempt++ {
			if _, err := s.client.Contacts.Find(s.ctx, id); err != nil {
				return err
			}
			s.sleep(2 * time.Second)
		}
		return errExpectationNotMet
	})
}

func (s *smoke) checkErrors() {
	s.expectError("bad access token", "AuthenticationError", isAuthenticationError, func() error {
		client, err := gist.NewClient("bad", clientOptions(s.cfg, gist.WithBaseURL(s.cfg.baseURL))...)
		if err != nil {
			return err
		}
		_, err = client.Teammates.List(s.ctx)
		return err
	})

	s.expectError("unreachable base_url", "ConnectionError", isConnectionError, func() error {
		addr, err := closedLoopbackAddress()
		if err != nil {
			return err
		}
		client, err := gist.NewClient("x", clientOptions(
			s.cfg,
			gist.WithBaseURL("https://"+addr),
			gist.WithOpenTimeout(time.Second),
		)...)
		if err != nil {
			return err
		}
		_, err = client.Teammates.List(s.ctx)
		return err
	})
}

func closedLoopbackAddress() (string, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		return "", err
	}
	return addr, nil
}
