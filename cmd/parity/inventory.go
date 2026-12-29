package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	operationCount = 189
	coreCaseCount  = 132
	resCaseCount   = 428
	caseCount      = coreCaseCount + resCaseCount
)

type caseRange struct {
	prefix string
	first  int
	last   int
}

// caseInventory is the explicit shared-case inventory in contract order. Add
// new slices as ranges so reserved, noncontiguous IDs are listed explicitly
// instead of being derived from totals.
var caseInventory = []caseRange{
	{prefix: "CORE", first: 1, last: coreCaseCount},
	{prefix: "RES", first: 1, last: resCaseCount},
}

// operationNames is the compact contract operation inventory, in contract order.
var operationNames = []string{
	"client.token_info",
	"contacts.list",
	"contacts.find",
	"contacts.find_by",
	"contacts.create",
	"contacts.delete",
	"contacts.delete_by",
	"contacts.batch_create",
	"contacts.batch_status",
	"contacts.companies",
	"contacts.add_company",
	"contacts.remove_company",
	"conversations.list",
	"conversations.search",
	"conversations.find",
	"conversations.create",
	"conversations.update",
	"conversations.delete",
	"conversations.messages",
	"conversations.reply",
	"conversations.assign",
	"conversations.unassign",
	"conversations.prioritize",
	"conversations.counts",
	"conversations.team_counts",
	"conversations.teammate_counts",
	"conversations.tag",
	"conversations.untag",
	"events.list",
	"events.track",
	"tags.list",
	"tags.create",
	"tags.update",
	"tags.tag_contacts",
	"tags.untag_contacts",
	"tags.delete",
	"subscription_types.list",
	"subscription_types.find",
	"subscription_types.subscribe",
	"subscription_types.unsubscribe",
	"segments.list",
	"segments.find",
	"forms.list",
	"forms.find",
	"forms.submissions",
	"forms.subscribe",
	"campaigns.list",
	"campaigns.find",
	"campaigns.subscribe",
	"campaigns.unsubscribe",
	"teams.list",
	"teams.find",
	"teammates.list",
	"teammates.find",
	"teammates.find_by",
	"companies.list",
	"companies.find",
	"companies.find_by",
	"companies.create",
	"companies.update",
	"companies.delete",
	"companies.contacts",
	"company_properties.list",
	"company_properties.create",
	"contact_notes.list",
	"contact_notes.find",
	"contact_notes.create",
	"contact_notes.update",
	"contact_notes.delete",
	"company_notes.list",
	"company_notes.find",
	"company_notes.create",
	"company_notes.update",
	"company_notes.delete",
	"pipelines.list",
	"pipelines.find",
	"pipelines.create",
	"pipelines.update",
	"pipelines.delete",
	"stages.list",
	"stages.find",
	"stages.create",
	"stages.update",
	"stages.delete",
	"deals.list",
	"deals.find",
	"deals.find_by",
	"deals.create",
	"deals.update",
	"deals.delete",
	"articles.list",
	"articles.find",
	"articles.create",
	"articles.update",
	"articles.delete",
	"articles.search",
	"articles.settings",
	"collections.list",
	"collections.find",
	"collections.create",
	"collections.update",
	"collections.delete",
	"assets.upload",
	"news_centers.list",
	"news_centers.find",
	"news_items.list",
	"news_items.find",
	"news_items.create",
	"news_items.update",
	"news_items.delete",
	"ecommerce.stores.list",
	"ecommerce.stores.find",
	"ecommerce.stores.create",
	"ecommerce.stores.update",
	"ecommerce.customers.find",
	"ecommerce.customers.create",
	"ecommerce.customers.update",
	"ecommerce.orders.create",
	"ecommerce.orders.update",
	"ecommerce.products.find",
	"ecommerce.products.create",
	"ecommerce.products.update",
	"ecommerce.variants.find",
	"ecommerce.variants.create",
	"ecommerce.variants.update",
	"ecommerce.categories.find",
	"ecommerce.categories.create",
	"ecommerce.categories.update",
	"ecommerce.carts.create",
	"ecommerce.carts.delete",
	"article_redirects.list",
	"article_redirects.find",
	"article_redirects.create",
	"article_redirects.update",
	"article_redirects.delete",
	"collections.contents",
	"collections.update_contents",
	"help_center.contents",
	"help_center.update_contents",
	"ticket_types.list",
	"ticket_types.find",
	"ticket_states.list",
	"tickets.list",
	"tickets.find",
	"tickets.search",
	"tickets.create",
	"conversations.convert_to_ticket",
	"tickets.update",
	"tickets.messages",
	"tickets.add_note",
	"tickets.assign",
	"tickets.change_status",
	"tickets.link",
	"tickets.unlink",
	"tickets.share",
	"tickets.delete",
	"ideas.list",
	"ideas.find",
	"ideas.create",
	"ideas.update",
	"ideas.status_preview",
	"ideas.change_status",
	"idea_issues.list",
	"idea_issues.search",
	"idea_issues.create",
	"idea_issues.update",
	"idea_issues.refresh",
	"idea_issues.status_event",
	"idea_issues.unlink",
	"insights.list",
	"insights.find",
	"insights.create",
	"insights.update",
	"insights.extract",
	"insights.extraction",
	"boards.list",
	"boards.find",
	"roadmap.list",
	"roadmap.find",
	"posts.list",
	"posts.find",
	"posts.create",
	"posts.update",
	"posts.preview",
	"posts.publish",
	"posts.unpublish",
	"posts.status_preview",
	"posts.change_status",
	"news_items.shipping_preview",
}

// operationCaseData maps each covered operation to the contract case IDs whose
// tests exercise it. Only IDs and operation names are embedded; no contract prose.
const operationCaseData = `client.token_info|CORE-017,CORE-018
contacts.list|RES-068
contacts.find|RES-069,RES-070,RES-071,RES-072,RES-073
contacts.find_by|RES-074,RES-075,RES-076,RES-077
contacts.create|RES-078,RES-079,RES-080
contacts.delete|RES-081,RES-082,RES-083
contacts.delete_by|RES-084,RES-085,RES-086,RES-087
contacts.batch_create|RES-088,RES-089
contacts.batch_status|RES-090,RES-091
contacts.companies|RES-092,RES-093
contacts.add_company|RES-094,RES-095,RES-096,RES-097
contacts.remove_company|RES-098,RES-099,RES-100
conversations.list|RES-101,RES-102,RES-103
conversations.search|RES-104,RES-105,RES-106,RES-107,RES-108,RES-109,RES-110,RES-111
conversations.find|RES-112,RES-113
conversations.create|RES-114
conversations.update|RES-115,RES-116,RES-117
conversations.delete|RES-118
conversations.messages|RES-119,RES-120
conversations.reply|RES-121,RES-122,RES-123,RES-124,RES-125
conversations.assign|RES-126,RES-127
conversations.unassign|RES-128
conversations.prioritize|RES-129
conversations.counts|RES-130
conversations.team_counts|RES-131
conversations.teammate_counts|RES-132
conversations.tag|RES-133
conversations.untag|RES-134
events.list|RES-203,RES-204
events.track|RES-205
tags.list|RES-280
tags.create|RES-281,RES-282
tags.update|RES-283,RES-284,RES-285
tags.tag_contacts|RES-286,RES-287,RES-288,RES-289,RES-290
tags.untag_contacts|RES-291,RES-292,RES-293,RES-294
tags.delete|RES-295,RES-296
subscription_types.list|RES-272
subscription_types.find|RES-273,RES-279
subscription_types.subscribe|RES-274,RES-275,RES-276,RES-279
subscription_types.unsubscribe|RES-277,RES-278,RES-279
segments.list|RES-257,RES-259
segments.find|RES-258,RES-260
forms.list|RES-206
forms.find|RES-207,RES-208,RES-212
forms.submissions|RES-209,RES-210,RES-212
forms.subscribe|RES-211,RES-212
campaigns.list|RES-027
campaigns.find|RES-028,RES-033
campaigns.subscribe|RES-029,RES-030,RES-033
campaigns.unsubscribe|RES-031,RES-032,RES-033
teams.list|CORE-004,CORE-007,CORE-019,CORE-075,CORE-076,CORE-077,CORE-078,CORE-079,CORE-080,CORE-081,CORE-082,CORE-083,CORE-084,CORE-085,CORE-086,CORE-087,CORE-088,CORE-089,CORE-090,CORE-091,CORE-132,RES-305
teams.find|RES-306,RES-307,RES-308,RES-309,RES-310
teammates.list|RES-297
teammates.find|RES-298,RES-299,RES-300,RES-301
teammates.find_by|RES-302,RES-303,RES-304
companies.list|RES-045,RES-046
companies.find|RES-047,RES-048,RES-049
companies.find_by|RES-050,RES-051,RES-052,RES-053,RES-054
companies.create|RES-055,RES-056,RES-057
companies.update|RES-058,RES-059
companies.delete|RES-060,RES-061
companies.contacts|RES-062,RES-063
company_properties.list|RES-064
company_properties.create|RES-065,RES-066,RES-067
contact_notes.list|RES-233,RES-234
contact_notes.find|RES-235,RES-236
contact_notes.create|RES-237,RES-238,RES-246
contact_notes.update|RES-239,RES-240
contact_notes.delete|RES-241,RES-242
company_notes.list|RES-243,RES-245
company_notes.create|RES-244
pipelines.list|RES-247
pipelines.find|RES-248,RES-249
pipelines.create|RES-250,RES-256
pipelines.update|RES-251,RES-252
pipelines.delete|RES-253,RES-254,RES-255
stages.list|RES-261,RES-262
stages.find|RES-263,RES-264
stages.create|RES-265,RES-266,RES-271
stages.update|RES-267,RES-268
stages.delete|RES-269,RES-270
deals.list|RES-135,RES-136
deals.find|RES-137,RES-138
deals.find_by|RES-139,RES-140,RES-141
deals.create|RES-142,RES-147
deals.update|RES-143,RES-144
deals.delete|RES-145,RES-146
articles.list|RES-001
articles.find|RES-002,RES-003
articles.create|RES-004,RES-005
articles.update|RES-006,RES-007,RES-008
articles.delete|RES-009,RES-010,RES-011
articles.search|RES-012,RES-013
articles.settings|RES-014
collections.list|RES-034
collections.find|RES-035,RES-036
collections.create|RES-037,RES-038
collections.update|RES-039,RES-040,RES-041
collections.delete|RES-042,RES-043,RES-044
assets.upload|RES-015,RES-016,RES-017,RES-018,RES-019,RES-020,RES-021,RES-022,RES-023,RES-024,RES-025,RES-026
news_centers.list|RES-213
news_centers.find|RES-214,RES-215,RES-216
news_items.list|RES-217,RES-218
news_items.find|RES-219,RES-220,RES-221
news_items.create|RES-222,RES-223,RES-224
news_items.update|RES-225,RES-226,RES-227,RES-228
news_items.delete|RES-229,RES-230,RES-231,RES-232
ecommerce.stores.list|RES-148
ecommerce.stores.find|RES-149,RES-150,RES-151
ecommerce.stores.create|RES-152,RES-153
ecommerce.stores.update|RES-154,RES-155
ecommerce.customers.find|RES-156,RES-157,RES-158,RES-159,RES-160,RES-161
ecommerce.customers.create|RES-162,RES-163,RES-164
ecommerce.customers.update|RES-165,RES-166
ecommerce.orders.create|RES-167,RES-168,RES-169
ecommerce.orders.update|RES-170,RES-171,RES-172
ecommerce.products.find|RES-173,RES-174,RES-175
ecommerce.products.create|RES-176,RES-177,RES-178
ecommerce.products.update|RES-179,RES-180
ecommerce.variants.find|RES-181,RES-182,RES-183
ecommerce.variants.create|RES-184,RES-185,RES-186
ecommerce.variants.update|RES-187,RES-188
ecommerce.categories.find|RES-189,RES-190,RES-191
ecommerce.categories.create|RES-192,RES-193,RES-194
ecommerce.categories.update|RES-195,RES-196
ecommerce.carts.create|RES-197,RES-198,RES-199
ecommerce.carts.delete|RES-200,RES-201,RES-202
article_redirects.list|RES-311,RES-312
article_redirects.find|RES-313,RES-314
article_redirects.create|RES-315,RES-316
article_redirects.update|RES-317,RES-318
article_redirects.delete|RES-319,RES-320
collections.contents|RES-321,RES-322
collections.update_contents|RES-323,RES-324
help_center.contents|RES-325,RES-326
help_center.update_contents|RES-327,RES-328
ticket_types.list|RES-329,RES-330
ticket_types.find|RES-331,RES-332
ticket_states.list|RES-333,RES-334
tickets.list|RES-335,RES-336
tickets.find|RES-337,RES-338
tickets.search|RES-339,RES-340
tickets.create|RES-341,RES-342
conversations.convert_to_ticket|RES-343,RES-344
tickets.update|RES-345,RES-346
tickets.messages|RES-347,RES-348
tickets.add_note|RES-349,RES-350
tickets.assign|RES-351,RES-352
tickets.change_status|RES-353,RES-354
tickets.link|RES-355,RES-356
tickets.unlink|RES-357,RES-358
tickets.share|RES-359,RES-360
tickets.delete|RES-361,RES-362
ideas.list|RES-363,RES-364
ideas.find|RES-365,RES-366
ideas.create|RES-367,RES-368
ideas.update|RES-369,RES-370
ideas.status_preview|RES-371,RES-372
ideas.change_status|RES-373,RES-374
idea_issues.list|RES-375,RES-376
idea_issues.search|RES-377,RES-378
idea_issues.create|RES-379,RES-380
idea_issues.update|RES-381,RES-382
idea_issues.refresh|RES-383,RES-384
idea_issues.status_event|RES-385,RES-386
idea_issues.unlink|RES-387,RES-388
insights.list|RES-389,RES-390
insights.find|RES-391,RES-392
insights.create|RES-393,RES-394
insights.update|RES-395,RES-396
insights.extract|RES-397,RES-398
insights.extraction|RES-399,RES-400
boards.list|RES-401,RES-402
boards.find|RES-403,RES-404
roadmap.list|RES-405,RES-406
roadmap.find|RES-407,RES-408
posts.list|RES-409,RES-410
posts.find|RES-411,RES-412
posts.create|RES-413,RES-414
posts.update|RES-415,RES-416
posts.preview|RES-417,RES-418
posts.publish|RES-419,RES-420
posts.unpublish|RES-421,RES-422
posts.status_preview|RES-423,RES-424
posts.change_status|RES-425,RES-426
news_items.shipping_preview|RES-427,RES-428`

type parityInventory struct {
	Operations          []string
	Cases               []string
	OperationCases      map[string][]string
	ApprovedDivergences map[string]string
}

func defaultInventory() parityInventory {
	cases := expectedCaseList()
	return parityInventory{
		Operations:     append([]string(nil), operationNames...),
		Cases:          cases,
		OperationCases: parseOperationCaseData(operationCaseData),
		ApprovedDivergences: map[string]string{
			"CORE-038": "approved RESP-02 exception: object results that are arrays or non-null scalars return *APIError retaining status, headers and raw body instead of the JSON value",
		},
	}
}

func parseOperationCaseData(data string) map[string][]string {
	out := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		op, cases, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		for _, c := range strings.Split(cases, ",") {
			if c != "" {
				out[op] = append(out[op], c)
			}
		}
	}
	return out
}

func validateInventory(inv parityInventory) error {
	var problems []string
	if len(inv.Operations) != operationCount {
		problems = append(problems, fmt.Sprintf("expected %d operations, found %d", operationCount, len(inv.Operations)))
	}
	if dup := duplicates(inv.Operations); len(dup) > 0 {
		problems = append(problems, fmt.Sprintf("duplicate operations: %s", strings.Join(dup, ", ")))
	}
	if len(inv.Cases) != caseCount {
		problems = append(problems, fmt.Sprintf("expected %d cases, found %d", caseCount, len(inv.Cases)))
	}
	if dup := duplicates(inv.Cases); len(dup) > 0 {
		problems = append(problems, fmt.Sprintf("duplicate cases: %s", strings.Join(dup, ", ")))
	}
	expectedCases := expectedCaseList()
	missing, unexpected := diffStrings(expectedCases, inv.Cases)
	if len(missing) > 0 {
		problems = append(problems, fmt.Sprintf("missing cases: %s", strings.Join(missing, ", ")))
	}
	if len(unexpected) > 0 {
		problems = append(problems, fmt.Sprintf("unexpected cases: %s", strings.Join(unexpected, ", ")))
	}
	if len(missing) == 0 && len(unexpected) == 0 && strings.Join(expectedCases, ",") != strings.Join(inv.Cases, ",") {
		problems = append(problems, "case order differs from inventory")
	}
	knownOps := stringSet(inv.Operations)
	knownCases := stringSet(inv.Cases)
	for op, cases := range inv.OperationCases {
		if !knownOps[op] {
			problems = append(problems, fmt.Sprintf("operationCases references unknown operation %q", op))
		}
		if dup := duplicates(cases); len(dup) > 0 {
			problems = append(problems, fmt.Sprintf("operationCases[%s] has duplicate cases: %s", op, strings.Join(dup, ", ")))
		}
		for _, c := range cases {
			if !knownCases[c] {
				problems = append(problems, fmt.Sprintf("operationCases[%s] references unknown case %q", op, c))
			}
		}
		if path, err := operationSelector(op); err != nil || len(path) == 0 {
			problems = append(problems, fmt.Sprintf("operationCases references invalid operation %q", op))
		}
	}
	for c, text := range inv.ApprovedDivergences {
		if !knownCases[c] {
			problems = append(problems, fmt.Sprintf("approved divergence references unknown case %q", c))
		}
		if strings.TrimSpace(text) == "" {
			problems = append(problems, fmt.Sprintf("approved divergence %q has no description", c))
		}
	}
	for c := range inv.ApprovedDivergences {
		if c != "CORE-038" {
			problems = append(problems, fmt.Sprintf("approved divergences must contain only CORE-038, found %s", c))
		}
	}
	if len(inv.ApprovedDivergences) != 1 {
		problems = append(problems, fmt.Sprintf("approved divergences must contain only CORE-038, found %d", len(inv.ApprovedDivergences)))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

func expectedCaseList() []string {
	cases := make([]string, 0, caseCount)
	for _, span := range caseInventory {
		for i := span.first; i <= span.last; i++ {
			cases = append(cases, fmt.Sprintf("%s-%03d", span.prefix, i))
		}
	}
	return cases
}

func duplicates(values []string) []string {
	seen := map[string]int{}
	for _, v := range values {
		seen[v]++
	}
	var out []string
	for v, n := range seen {
		if n > 1 {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func stringSet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

func diffStrings(expected, actual []string) (missing, unexpected []string) {
	expectedSet := stringSet(expected)
	actualSet := stringSet(actual)
	for _, v := range expected {
		if !actualSet[v] {
			missing = append(missing, v)
		}
	}
	for _, v := range actual {
		if !expectedSet[v] {
			unexpected = append(unexpected, v)
		}
	}
	return missing, unexpected
}

// operationSelector converts a contract operation such as
// "ecommerce.stores.list" to the exported Go selector path below Client:
// ["Ecommerce", "Stores", "List"]. "client.token_info" resolves to
// ["TokenInfo"] on Client itself.
func operationSelector(op string) ([]string, error) {
	if op == "" {
		return nil, fmt.Errorf("empty operation")
	}
	parts := strings.Split(op, ".")
	for _, p := range parts {
		if p == "" {
			return nil, fmt.Errorf("invalid operation %q", op)
		}
	}
	if parts[0] == "client" {
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid client operation %q", op)
		}
		name, err := pascalName(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid operation %q: %w", op, err)
		}
		return []string{name}, nil
	}
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid operation %q", op)
	}
	path := make([]string, 0, len(parts))
	for _, p := range parts {
		name, err := pascalName(p)
		if err != nil {
			return nil, fmt.Errorf("invalid operation %q: %w", op, err)
		}
		path = append(path, name)
	}
	return path, nil
}

func pascalName(part string) (string, error) {
	if part == "" {
		return "", fmt.Errorf("empty name")
	}
	var b strings.Builder
	for _, word := range strings.Split(part, "_") {
		if word == "" {
			return "", fmt.Errorf("empty word in %q", part)
		}
		for _, r := range word {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "", fmt.Errorf("invalid character in %q", part)
			}
		}
		lower := strings.ToLower(word)
		switch lower {
		case "id":
			b.WriteString("ID")
		case "url":
			b.WriteString("URL")
		case "api":
			b.WriteString("API")
		default:
			runes := []rune(lower)
			runes[0] = unicode.ToUpper(runes[0])
			b.WriteString(string(runes))
		}
	}
	return b.String(), nil
}

func caseTestName(caseID string) string {
	return "Test" + strings.ReplaceAll(caseID, "-", "")
}
