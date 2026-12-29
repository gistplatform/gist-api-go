package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestDefaultInventoryIsCompleteAndValid(t *testing.T) {
	inv := defaultInventory()
	if err := validateInventory(inv); err != nil {
		t.Fatalf("default inventory invalid: %v", err)
	}
	if len(inv.Operations) != 189 {
		t.Fatalf("operations = %d, want 189", len(inv.Operations))
	}
	if len(inv.Cases) != 560 {
		t.Fatalf("cases = %d, want 560", len(inv.Cases))
	}
	ops := map[string]bool{}
	for _, op := range inv.Operations {
		if ops[op] {
			t.Fatalf("duplicate operation %q", op)
		}
		ops[op] = true
	}
	wantCases := make([]string, 0, 560)
	for i := 1; i <= 132; i++ {
		wantCases = append(wantCases, fmt.Sprintf("CORE-%03d", i))
	}
	for i := 1; i <= 428; i++ {
		wantCases = append(wantCases, fmt.Sprintf("RES-%03d", i))
	}
	if strings.Join(inv.Cases, ",") != strings.Join(wantCases, ",") {
		t.Fatalf("case inventory does not match CORE-001..132 + RES-001..428")
	}
	for op, cases := range inv.OperationCases {
		if !ops[op] {
			t.Fatalf("operationCases references unknown operation %q", op)
		}
		for _, c := range cases {
			if !containsString(inv.Cases, c) {
				t.Fatalf("operationCases[%s] references unknown case %q", op, c)
			}
		}
	}
	if len(mergedOperationCases(inv)) == 0 {
		t.Fatal("operation case mapping is empty")
	}
	wantRedirectMappings := map[string]string{
		"article_redirects.list":   "RES-311,RES-312",
		"article_redirects.find":   "RES-313,RES-314",
		"article_redirects.create": "RES-315,RES-316",
		"article_redirects.update": "RES-317,RES-318",
		"article_redirects.delete": "RES-319,RES-320",
	}
	for op, want := range wantRedirectMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantContentsMappings := map[string]string{
		"collections.contents":        "RES-321,RES-322",
		"collections.update_contents": "RES-323,RES-324",
		"help_center.contents":        "RES-325,RES-326",
		"help_center.update_contents": "RES-327,RES-328",
	}
	for op, want := range wantContentsMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantTicketMappings := map[string]string{
		"ticket_types.list":  "RES-329,RES-330",
		"ticket_types.find":  "RES-331,RES-332",
		"ticket_states.list": "RES-333,RES-334",
		"tickets.list":       "RES-335,RES-336",
		"tickets.find":       "RES-337,RES-338",
		"tickets.search":     "RES-339,RES-340",
	}
	for op, want := range wantTicketMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantTicketWriteMappings := map[string]string{
		"tickets.create":                  "RES-341,RES-342",
		"conversations.convert_to_ticket": "RES-343,RES-344",
		"tickets.update":                  "RES-345,RES-346",
	}
	for op, want := range wantTicketWriteMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantTicketPrivateMappings := map[string]string{
		"tickets.messages":      "RES-347,RES-348",
		"tickets.add_note":      "RES-349,RES-350",
		"tickets.assign":        "RES-351,RES-352",
		"tickets.change_status": "RES-353,RES-354",
	}
	for op, want := range wantTicketPrivateMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantTicketLinkMappings := map[string]string{
		"tickets.link":   "RES-355,RES-356",
		"tickets.unlink": "RES-357,RES-358",
		"tickets.share":  "RES-359,RES-360",
		"tickets.delete": "RES-361,RES-362",
	}
	for op, want := range wantTicketLinkMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantIdeaMappings := map[string]string{
		"ideas.list":           "RES-363,RES-364",
		"ideas.find":           "RES-365,RES-366",
		"ideas.create":         "RES-367,RES-368",
		"ideas.update":         "RES-369,RES-370",
		"ideas.status_preview": "RES-371,RES-372",
		"ideas.change_status":  "RES-373,RES-374",
	}
	for op, want := range wantIdeaMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantIdeaIssueMappings := map[string]string{
		"idea_issues.list":   "RES-375,RES-376",
		"idea_issues.search": "RES-377,RES-378",
		"idea_issues.create": "RES-379,RES-380",
	}
	for op, want := range wantIdeaIssueMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantIdeaIssueSyncMappings := map[string]string{
		"idea_issues.update":       "RES-381,RES-382",
		"idea_issues.refresh":      "RES-383,RES-384",
		"idea_issues.status_event": "RES-385,RES-386",
		"idea_issues.unlink":       "RES-387,RES-388",
	}
	for op, want := range wantIdeaIssueSyncMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantInsightMappings := map[string]string{
		"insights.list":       "RES-389,RES-390",
		"insights.find":       "RES-391,RES-392",
		"insights.create":     "RES-393,RES-394",
		"insights.update":     "RES-395,RES-396",
		"insights.extract":    "RES-397,RES-398",
		"insights.extraction": "RES-399,RES-400",
	}
	for op, want := range wantInsightMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantBoardMappings := map[string]string{
		"boards.list": "RES-401,RES-402",
		"boards.find": "RES-403,RES-404",
	}
	for op, want := range wantBoardMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantRoadmapMappings := map[string]string{
		"roadmap.list": "RES-405,RES-406",
		"roadmap.find": "RES-407,RES-408",
	}
	for op, want := range wantRoadmapMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantPostMappings := map[string]string{
		"posts.list":           "RES-409,RES-410",
		"posts.find":           "RES-411,RES-412",
		"posts.create":         "RES-413,RES-414",
		"posts.update":         "RES-415,RES-416",
		"posts.preview":        "RES-417,RES-418",
		"posts.publish":        "RES-419,RES-420",
		"posts.unpublish":      "RES-421,RES-422",
		"posts.status_preview": "RES-423,RES-424",
		"posts.change_status":  "RES-425,RES-426",
	}
	for op, want := range wantPostMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	wantNewsShippingMappings := map[string]string{
		"news_items.shipping_preview": "RES-427,RES-428",
	}
	for op, want := range wantNewsShippingMappings {
		if got := strings.Join(inv.OperationCases[op], ","); got != want {
			t.Fatalf("operationCases[%s] = %q, want %q", op, got, want)
		}
	}
	// Every operation must have a case mapping or be explicitly discoverable
	// from an extra operation test. The three company_notes methods have no
	// contract case in the reference suite.
	missing := []string{}
	for _, op := range inv.Operations {
		if len(inv.OperationCases[op]) == 0 {
			missing = append(missing, op)
		}
	}
	wantMissing := []string{"company_notes.find", "company_notes.update", "company_notes.delete"}
	if strings.Join(missing, ",") != strings.Join(wantMissing, ",") {
		t.Fatalf("operations without mapped cases = %v, want %v", missing, wantMissing)
	}
	if len(inv.ApprovedDivergences) != 1 {
		t.Fatalf("approved divergences = %v, want only CORE-038", inv.ApprovedDivergences)
	}
	if _, ok := inv.ApprovedDivergences["CORE-038"]; !ok {
		t.Fatalf("CORE-038 is not marked as the approved divergence: %v", inv.ApprovedDivergences)
	}
	if !strings.Contains(inv.ApprovedDivergences["CORE-038"], "APIError") {
		t.Fatalf("CORE-038 divergence must describe the typed APIError: %q", inv.ApprovedDivergences["CORE-038"])
	}
}

func TestValidateInventoryRejectsBadShapes(t *testing.T) {
	base := defaultInventory()
	clone := func() parityInventory {
		out := base
		out.Operations = append([]string(nil), base.Operations...)
		out.Cases = append([]string(nil), base.Cases...)
		out.OperationCases = map[string][]string{}
		for k, v := range base.OperationCases {
			out.OperationCases[k] = append([]string(nil), v...)
		}
		out.ApprovedDivergences = map[string]string{}
		for k, v := range base.ApprovedDivergences {
			out.ApprovedDivergences[k] = v
		}
		return out
	}

	tests := []struct {
		name   string
		mutate func(*parityInventory)
		want   string
	}{
		{
			name:   "duplicate operation",
			mutate: func(inv *parityInventory) { inv.Operations = append(inv.Operations, inv.Operations[0]) },
			want:   "duplicate",
		},
		{
			name:   "duplicate case",
			mutate: func(inv *parityInventory) { inv.Cases = append(inv.Cases, inv.Cases[0]) },
			want:   "duplicate",
		},
		{
			name: "missing operation",
			mutate: func(inv *parityInventory) {
				inv.Operations = inv.Operations[:len(inv.Operations)-1]
			},
			want: "189",
		},
		{
			name: "missing new case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-311")
			},
			want: "RES-311",
		},
		{
			name: "missing content case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-321")
			},
			want: "RES-321",
		},
		{
			name: "missing ticket case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-329")
			},
			want: "RES-329",
		},
		{
			name: "missing ticket search case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-340")
			},
			want: "RES-340",
		},
		{
			name: "missing ticket create case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-342")
			},
			want: "RES-342",
		},
		{
			name: "missing ticket conversion case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-343")
			},
			want: "RES-343",
		},
		{
			name: "missing ticket update case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-346")
			},
			want: "RES-346",
		},
		{
			name: "missing ticket messages case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-347")
			},
			want: "RES-347",
		},
		{
			name: "missing ticket note case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-349")
			},
			want: "RES-349",
		},
		{
			name: "missing ticket assign case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-351")
			},
			want: "RES-351",
		},
		{
			name: "missing ticket status case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-353")
			},
			want: "RES-353",
		},
		{
			name: "missing ticket link case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-355")
			},
			want: "RES-355",
		},
		{
			name: "missing ticket unlink case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-357")
			},
			want: "RES-357",
		},
		{
			name: "missing ticket share case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-359")
			},
			want: "RES-359",
		},
		{
			name: "missing ticket delete case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-361")
			},
			want: "RES-361",
		},
		{
			name: "missing idea list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-363")
			},
			want: "RES-363",
		},
		{
			name: "missing idea find case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-365")
			},
			want: "RES-365",
		},
		{
			name: "missing idea create case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-367")
			},
			want: "RES-367",
		},
		{
			name: "missing idea update case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-369")
			},
			want: "RES-369",
		},
		{
			name: "missing idea status preview case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-371")
			},
			want: "RES-371",
		},
		{
			name: "missing idea change status case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-373")
			},
			want: "RES-373",
		},
		{
			name: "missing idea issue list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-375")
			},
			want: "RES-375",
		},
		{
			name: "missing idea issue search case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-377")
			},
			want: "RES-377",
		},
		{
			name: "missing idea issue create case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-379")
			},
			want: "RES-379",
		},
		{
			name: "missing idea issue update case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-381")
			},
			want: "RES-381",
		},
		{
			name: "missing idea issue refresh case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-383")
			},
			want: "RES-383",
		},
		{
			name: "missing idea issue status event case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-385")
			},
			want: "RES-385",
		},
		{
			name: "missing idea issue unlink case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-387")
			},
			want: "RES-387",
		},
		{
			name: "missing insight list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-389")
			},
			want: "RES-389",
		},
		{
			name: "missing insight find case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-391")
			},
			want: "RES-391",
		},
		{
			name: "missing insight create case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-393")
			},
			want: "RES-393",
		},
		{
			name: "missing insight update case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-396")
			},
			want: "RES-396",
		},
		{
			name: "missing insight extract case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-397")
			},
			want: "RES-397",
		},
		{
			name: "missing insight extraction case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-400")
			},
			want: "RES-400",
		},
		{
			name: "missing board list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-401")
			},
			want: "RES-401",
		},
		{
			name: "missing board find case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-403")
			},
			want: "RES-403",
		},
		{
			name: "missing roadmap list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-405")
			},
			want: "RES-405",
		},
		{
			name: "missing roadmap find case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-408")
			},
			want: "RES-408",
		},
		{
			name: "missing post list case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-409")
			},
			want: "RES-409",
		},
		{
			name: "missing post update case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-416")
			},
			want: "RES-416",
		},
		{
			name: "missing post preview case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-417")
			},
			want: "RES-417",
		},
		{
			name: "missing post change status case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-426")
			},
			want: "RES-426",
		},
		{
			name: "missing news shipping preview case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-427")
			},
			want: "RES-427",
		},
		{
			name: "missing news shipping preview behavior case",
			mutate: func(inv *parityInventory) {
				inv.Cases = removeString(inv.Cases, "RES-428")
			},
			want: "RES-428",
		},
		{
			name:   "extra case",
			mutate: func(inv *parityInventory) { inv.Cases = append(inv.Cases, "RES-999") },
			want:   "unexpected cases",
		},
		{
			name: "stale mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["article_redirects.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale contents mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["collections.contents"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ticket_types.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket search mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.search"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket create mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.create"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket conversion mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["conversations.convert_to_ticket"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket update mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.update"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket messages mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.messages"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket note mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.add_note"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket assign mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.assign"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket status mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.change_status"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket link mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.link"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket unlink mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.unlink"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket share mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.share"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale ticket delete mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["tickets.delete"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea find mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea create mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.create"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea update mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.update"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea status preview mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.status_preview"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea change status mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["ideas.change_status"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue search mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.search"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue create mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.create"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue update mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.update"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue refresh mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.refresh"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue status event mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.status_event"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale idea issue unlink mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["idea_issues.unlink"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight find mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight create mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.create"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight update mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.update"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight extract mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.extract"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale insight extraction mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["insights.extraction"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale board list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["boards.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale board find mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["boards.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale roadmap list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["roadmap.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale roadmap find mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["roadmap.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post list mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.list"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post find mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.find"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post create mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.create"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post update mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.update"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post preview mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.preview"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post publish mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.publish"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post unpublish mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.unpublish"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post status preview mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.status_preview"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale post change status mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["posts.change_status"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "stale news shipping preview mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["news_items.shipping_preview"] = []string{"RES-999"}
			},
			want: "unknown case",
		},
		{
			name: "unknown mapped operation",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["nope.list"] = []string{"RES-001"}
			},
			want: "unknown operation",
		},
		{
			name: "unknown mapped case",
			mutate: func(inv *parityInventory) {
				inv.OperationCases["contacts.list"] = append(inv.OperationCases["contacts.list"], "RES-999")
			},
			want: "unknown case",
		},
		{
			name: "approved divergence for unknown case",
			mutate: func(inv *parityInventory) {
				inv.ApprovedDivergences["RES-999"] = "not approved"
			},
			want: "approved divergence",
		},
		{
			name: "extra approved divergence",
			mutate: func(inv *parityInventory) {
				inv.ApprovedDivergences["CORE-037"] = "not approved"
			},
			want: "approved divergences",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := clone()
			tt.mutate(&inv)
			err := validateInventory(inv)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.want)) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.want)
			}
		})
	}
}

func TestOperationSelectorUsesGoPascalCaseNames(t *testing.T) {
	tests := []struct {
		op   string
		want string
	}{
		{"client.token_info", "TokenInfo"},
		{"contacts.list", "Contacts.List"},
		{"contacts.find_by", "Contacts.FindBy"},
		{"contacts.batch_create", "Contacts.BatchCreate"},
		{"contacts.batch_status", "Contacts.BatchStatus"},
		{"contacts.add_company", "Contacts.AddCompany"},
		{"contacts.remove_company", "Contacts.RemoveCompany"},
		{"conversations.team_counts", "Conversations.TeamCounts"},
		{"conversations.teammate_counts", "Conversations.TeammateCounts"},
		{"tags.tag_contacts", "Tags.TagContacts"},
		{"tags.untag_contacts", "Tags.UntagContacts"},
		{"subscription_types.unsubscribe", "SubscriptionTypes.Unsubscribe"},
		{"company_properties.create", "CompanyProperties.Create"},
		{"contact_notes.find", "ContactNotes.Find"},
		{"company_notes.delete", "CompanyNotes.Delete"},
		{"news_centers.list", "NewsCenters.List"},
		{"news_items.create", "NewsItems.Create"},
		{"assets.upload", "Assets.Upload"},
		{"ecommerce.stores.list", "Ecommerce.Stores.List"},
		{"ecommerce.carts.delete", "Ecommerce.Carts.Delete"},
		{"ecommerce.categories.update", "Ecommerce.Categories.Update"},
		{"article_redirects.list", "ArticleRedirects.List"},
		{"article_redirects.delete", "ArticleRedirects.Delete"},
		{"collections.contents", "Collections.Contents"},
		{"collections.update_contents", "Collections.UpdateContents"},
		{"help_center.contents", "HelpCenter.Contents"},
		{"help_center.update_contents", "HelpCenter.UpdateContents"},
		{"ticket_types.list", "TicketTypes.List"},
		{"ticket_types.find", "TicketTypes.Find"},
		{"ticket_states.list", "TicketStates.List"},
		{"tickets.list", "Tickets.List"},
		{"tickets.find", "Tickets.Find"},
		{"tickets.search", "Tickets.Search"},
		{"tickets.create", "Tickets.Create"},
		{"conversations.convert_to_ticket", "Conversations.ConvertToTicket"},
		{"tickets.update", "Tickets.Update"},
		{"tickets.messages", "Tickets.Messages"},
		{"tickets.add_note", "Tickets.AddNote"},
		{"tickets.assign", "Tickets.Assign"},
		{"tickets.change_status", "Tickets.ChangeStatus"},
		{"tickets.link", "Tickets.Link"},
		{"tickets.unlink", "Tickets.Unlink"},
		{"tickets.share", "Tickets.Share"},
		{"tickets.delete", "Tickets.Delete"},
		{"ideas.list", "Ideas.List"},
		{"ideas.find", "Ideas.Find"},
		{"ideas.create", "Ideas.Create"},
		{"ideas.update", "Ideas.Update"},
		{"ideas.status_preview", "Ideas.StatusPreview"},
		{"ideas.change_status", "Ideas.ChangeStatus"},
		{"idea_issues.list", "IdeaIssues.List"},
		{"idea_issues.search", "IdeaIssues.Search"},
		{"idea_issues.create", "IdeaIssues.Create"},
		{"idea_issues.update", "IdeaIssues.Update"},
		{"idea_issues.refresh", "IdeaIssues.Refresh"},
		{"idea_issues.status_event", "IdeaIssues.StatusEvent"},
		{"idea_issues.unlink", "IdeaIssues.Unlink"},
		{"insights.list", "Insights.List"},
		{"insights.find", "Insights.Find"},
		{"insights.create", "Insights.Create"},
		{"insights.update", "Insights.Update"},
		{"insights.extract", "Insights.Extract"},
		{"insights.extraction", "Insights.Extraction"},
		{"boards.list", "Boards.List"},
		{"boards.find", "Boards.Find"},
		{"roadmap.list", "Roadmap.List"},
		{"roadmap.find", "Roadmap.Find"},
		{"posts.list", "Posts.List"},
		{"posts.find", "Posts.Find"},
		{"posts.create", "Posts.Create"},
		{"posts.update", "Posts.Update"},
		{"posts.preview", "Posts.Preview"},
		{"posts.publish", "Posts.Publish"},
		{"posts.unpublish", "Posts.Unpublish"},
		{"posts.status_preview", "Posts.StatusPreview"},
		{"posts.change_status", "Posts.ChangeStatus"},
		{"news_items.shipping_preview", "NewsItems.ShippingPreview"},
		// Case and acronym rules for drift additions.
		{"client.api_url", "APIURL"},
		{"ecommerce.orders.find_by_id", "Ecommerce.Orders.FindByID"},
		{"contacts.find_by_url", "Contacts.FindByURL"},
		{"assets.upload_api_id", "Assets.UploadAPIID"},
	}
	for _, tt := range tests {
		got, err := operationSelector(tt.op)
		if err != nil {
			t.Errorf("operationSelector(%q) error: %v", tt.op, err)
			continue
		}
		if strings.Join(got, ".") != tt.want {
			t.Errorf("operationSelector(%q) = %q, want %q", tt.op, strings.Join(got, "."), tt.want)
		}
	}
	for _, bad := range []string{"", "client", "client.", "client.a.b", "contacts", ".contacts.list", "contacts..list", "contacts.list."} {
		if _, err := operationSelector(bad); err == nil {
			t.Errorf("operationSelector(%q) succeeded, want error", bad)
		}
	}
}

func TestAllInventoryOperationsMapToDistinctSelectors(t *testing.T) {
	inv := defaultInventory()
	seen := map[string]string{}
	for _, op := range inv.Operations {
		path, err := operationSelector(op)
		if err != nil {
			t.Fatalf("operationSelector(%q): %v", op, err)
		}
		key := strings.Join(path, ".")
		if other, ok := seen[key]; ok {
			t.Fatalf("operations %q and %q both map to %q", other, op, key)
		}
		seen[key] = op
	}
	for _, key := range []string{
		"TokenInfo",
		"Contacts.FindBy",
		"CompanyProperties.Create",
		"ContactNotes.List",
		"CompanyNotes.List",
		"Ecommerce.Stores.List",
		"Ecommerce.Customers.Update",
		"Ecommerce.Carts.Delete",
		"NewsCenters.Find",
		"NewsItems.Delete",
		"ArticleRedirects.List",
		"ArticleRedirects.Update",
		"ArticleRedirects.Delete",
		"Collections.Contents",
		"Collections.UpdateContents",
		"HelpCenter.Contents",
		"HelpCenter.UpdateContents",
		"TicketTypes.List",
		"TicketTypes.Find",
		"TicketStates.List",
		"Tickets.List",
		"Tickets.Find",
		"Tickets.Search",
		"Tickets.Create",
		"Conversations.ConvertToTicket",
		"Tickets.Update",
		"Tickets.Messages",
		"Tickets.AddNote",
		"Tickets.Assign",
		"Tickets.ChangeStatus",
		"Tickets.Link",
		"Tickets.Unlink",
		"Tickets.Share",
		"Tickets.Delete",
		"Ideas.List",
		"Ideas.Find",
		"Ideas.Create",
		"Ideas.Update",
		"Ideas.StatusPreview",
		"Ideas.ChangeStatus",
		"IdeaIssues.List",
		"IdeaIssues.Search",
		"IdeaIssues.Create",
		"IdeaIssues.Update",
		"IdeaIssues.Refresh",
		"IdeaIssues.StatusEvent",
		"IdeaIssues.Unlink",
		"Insights.List",
		"Insights.Find",
		"Insights.Create",
		"Insights.Update",
		"Insights.Extract",
		"Insights.Extraction",
		"Boards.List",
		"Boards.Find",
		"Roadmap.List",
		"Roadmap.Find",
		"Posts.List",
		"Posts.Find",
		"Posts.Create",
		"Posts.Update",
		"Posts.Preview",
		"Posts.Publish",
		"Posts.Unpublish",
		"Posts.StatusPreview",
		"Posts.ChangeStatus",
		"NewsItems.ShippingPreview",
	} {
		if _, ok := seen[key]; !ok {
			t.Errorf("expected selector %q in mapped inventory", key)
		}
	}
}

func TestCaseTestNames(t *testing.T) {
	if got := caseTestName("CORE-001"); got != "TestCORE001" {
		t.Fatalf("caseTestName(CORE-001) = %q", got)
	}
	if got := caseTestName("RES-310"); got != "TestRES310" {
		t.Fatalf("caseTestName(RES-310) = %q", got)
	}
	if got := caseTestName("RES-320"); got != "TestRES320" {
		t.Fatalf("caseTestName(RES-320) = %q", got)
	}
	if got := caseTestName("RES-328"); got != "TestRES328" {
		t.Fatalf("caseTestName(RES-328) = %q", got)
	}
	if got := caseTestName("RES-338"); got != "TestRES338" {
		t.Fatalf("caseTestName(RES-338) = %q", got)
	}
	if got := caseTestName("RES-339"); got != "TestRES339" {
		t.Fatalf("caseTestName(RES-339) = %q", got)
	}
	if got := caseTestName("RES-340"); got != "TestRES340" {
		t.Fatalf("caseTestName(RES-340) = %q", got)
	}
	if got := caseTestName("RES-341"); got != "TestRES341" {
		t.Fatalf("caseTestName(RES-341) = %q", got)
	}
	if got := caseTestName("RES-346"); got != "TestRES346" {
		t.Fatalf("caseTestName(RES-346) = %q", got)
	}
	if got := caseTestName("RES-347"); got != "TestRES347" {
		t.Fatalf("caseTestName(RES-347) = %q", got)
	}
	if got := caseTestName("RES-349"); got != "TestRES349" {
		t.Fatalf("caseTestName(RES-349) = %q", got)
	}
	if got := caseTestName("RES-351"); got != "TestRES351" {
		t.Fatalf("caseTestName(RES-351) = %q", got)
	}
	if got := caseTestName("RES-354"); got != "TestRES354" {
		t.Fatalf("caseTestName(RES-354) = %q", got)
	}
	if got := caseTestName("RES-355"); got != "TestRES355" {
		t.Fatalf("caseTestName(RES-355) = %q", got)
	}
	if got := caseTestName("RES-357"); got != "TestRES357" {
		t.Fatalf("caseTestName(RES-357) = %q", got)
	}
	if got := caseTestName("RES-359"); got != "TestRES359" {
		t.Fatalf("caseTestName(RES-359) = %q", got)
	}
	if got := caseTestName("RES-361"); got != "TestRES361" {
		t.Fatalf("caseTestName(RES-361) = %q", got)
	}
	if got := caseTestName("RES-362"); got != "TestRES362" {
		t.Fatalf("caseTestName(RES-362) = %q", got)
	}
	for _, id := range []string{
		"RES-363", "RES-364", "RES-365", "RES-366", "RES-367", "RES-368",
		"RES-369", "RES-370", "RES-371", "RES-372", "RES-373", "RES-374",
		"RES-375", "RES-376", "RES-377", "RES-378", "RES-379", "RES-380",
		"RES-381", "RES-382", "RES-383", "RES-384", "RES-385", "RES-386",
		"RES-387", "RES-388", "RES-389", "RES-390", "RES-391", "RES-392",
		"RES-393", "RES-394", "RES-395", "RES-396", "RES-397", "RES-398",
		"RES-399", "RES-400", "RES-401", "RES-402", "RES-403", "RES-404",
		"RES-405", "RES-406", "RES-407", "RES-408", "RES-409", "RES-410",
		"RES-411", "RES-412", "RES-413", "RES-414", "RES-415", "RES-416",
		"RES-417", "RES-418", "RES-419", "RES-420", "RES-421", "RES-422",
		"RES-423", "RES-424", "RES-425", "RES-426", "RES-427", "RES-428",
	} {
		want := "Test" + strings.ReplaceAll(id, "-", "")
		if got := caseTestName(id); got != want {
			t.Fatalf("caseTestName(%s) = %q, want %q", id, got, want)
		}
	}
}

func TestParseContractAndCompare(t *testing.T) {
	inv := defaultInventory()
	text := syntheticContract(inv.Operations, inv.Cases)
	parsed, err := parseContract(text)
	if err != nil {
		t.Fatalf("parseContract: %v", err)
	}
	if err := compareContract(inv, parsed); err != nil {
		t.Fatalf("compareContract: %v", err)
	}

	smallOps := []string{"client.token_info", "contacts.list", "ecommerce.stores.list"}
	smallCases := []string{"CORE-001", "RES-001"}
	small, err := parseContract(syntheticContract(smallOps, smallCases))
	if err != nil {
		t.Fatalf("parseContract small: %v", err)
	}
	if strings.Join(small.Operations, ",") != strings.Join(smallOps, ",") {
		t.Fatalf("parsed operations = %v", small.Operations)
	}
	if strings.Join(small.Cases, ",") != strings.Join(smallCases, ",") {
		t.Fatalf("parsed cases = %v", small.Cases)
	}
}

func TestParseContractRejectsMalformedAndDuplicates(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"missing heading", "# Contract\n", "missing"},
		{"empty operations", "## Operation inventory\n\n| Operation | Verb |\n| --- | --- |\n", "no entries"},
		{"duplicate operation", "## Operation inventory\n| Operation |\n| --- |\n| contacts.list |\n| contacts.list |\n", "duplicate"},
		{"duplicate case", "## Operation inventory\n| Operation |\n| --- |\n| contacts.list |\n| CORE-001 | x |\n| CORE-001 | x |\n", "duplicate"},
		{"bad case id", "## Operation inventory\n| Operation |\n| --- |\n| contacts.list |\n| RES-1 | x |\n", "invalid contract case ID"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseContract(tt.text)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.want)) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.want)
			}
		})
	}
}

func TestCompareContractRejectsDrift(t *testing.T) {
	inv := defaultInventory()
	tests := []struct {
		name     string
		ops      []string
		cases    []string
		wantText string
	}{
		{
			name:     "missing operation",
			ops:      removeString(inv.Operations, "contacts.find"),
			cases:    inv.Cases,
			wantText: "contacts.find",
		},
		{
			name:     "extra operation",
			ops:      append(append([]string(nil), inv.Operations...), "contacts.mystery"),
			cases:    inv.Cases,
			wantText: "contacts.mystery",
		},
		{
			name:     "operation order",
			ops:      swapFirstTwo(inv.Operations),
			cases:    inv.Cases,
			wantText: "operation order",
		},
		{
			name:     "missing article redirect operation",
			ops:      removeString(inv.Operations, "article_redirects.delete"),
			cases:    inv.Cases,
			wantText: "article_redirects.delete",
		},
		{
			name:     "missing contents operation",
			ops:      removeString(inv.Operations, "help_center.update_contents"),
			cases:    inv.Cases,
			wantText: "help_center.update_contents",
		},
		{
			name:     "missing ticket operation",
			ops:      removeString(inv.Operations, "tickets.find"),
			cases:    inv.Cases,
			wantText: "tickets.find",
		},
		{
			name:     "missing ticket search operation",
			ops:      removeString(inv.Operations, "tickets.search"),
			cases:    inv.Cases,
			wantText: "tickets.search",
		},
		{
			name:     "missing ticket create operation",
			ops:      removeString(inv.Operations, "tickets.create"),
			cases:    inv.Cases,
			wantText: "tickets.create",
		},
		{
			name:     "missing ticket conversion operation",
			ops:      removeString(inv.Operations, "conversations.convert_to_ticket"),
			cases:    inv.Cases,
			wantText: "conversations.convert_to_ticket",
		},
		{
			name:     "missing ticket update operation",
			ops:      removeString(inv.Operations, "tickets.update"),
			cases:    inv.Cases,
			wantText: "tickets.update",
		},
		{
			name:     "missing ticket messages operation",
			ops:      removeString(inv.Operations, "tickets.messages"),
			cases:    inv.Cases,
			wantText: "tickets.messages",
		},
		{
			name:     "missing ticket note operation",
			ops:      removeString(inv.Operations, "tickets.add_note"),
			cases:    inv.Cases,
			wantText: "tickets.add_note",
		},
		{
			name:     "missing ticket assign operation",
			ops:      removeString(inv.Operations, "tickets.assign"),
			cases:    inv.Cases,
			wantText: "tickets.assign",
		},
		{
			name:     "missing ticket status operation",
			ops:      removeString(inv.Operations, "tickets.change_status"),
			cases:    inv.Cases,
			wantText: "tickets.change_status",
		},
		{
			name:     "missing ticket link operation",
			ops:      removeString(inv.Operations, "tickets.link"),
			cases:    inv.Cases,
			wantText: "tickets.link",
		},
		{
			name:     "missing ticket unlink operation",
			ops:      removeString(inv.Operations, "tickets.unlink"),
			cases:    inv.Cases,
			wantText: "tickets.unlink",
		},
		{
			name:     "missing ticket share operation",
			ops:      removeString(inv.Operations, "tickets.share"),
			cases:    inv.Cases,
			wantText: "tickets.share",
		},
		{
			name:     "missing ticket delete operation",
			ops:      removeString(inv.Operations, "tickets.delete"),
			cases:    inv.Cases,
			wantText: "tickets.delete",
		},
		{
			name:     "missing ideas list operation",
			ops:      removeString(inv.Operations, "ideas.list"),
			cases:    inv.Cases,
			wantText: "ideas.list",
		},
		{
			name:     "missing ideas find operation",
			ops:      removeString(inv.Operations, "ideas.find"),
			cases:    inv.Cases,
			wantText: "ideas.find",
		},
		{
			name:     "missing ideas create operation",
			ops:      removeString(inv.Operations, "ideas.create"),
			cases:    inv.Cases,
			wantText: "ideas.create",
		},
		{
			name:     "missing ideas update operation",
			ops:      removeString(inv.Operations, "ideas.update"),
			cases:    inv.Cases,
			wantText: "ideas.update",
		},
		{
			name:     "missing ideas status preview operation",
			ops:      removeString(inv.Operations, "ideas.status_preview"),
			cases:    inv.Cases,
			wantText: "ideas.status_preview",
		},
		{
			name:     "missing ideas change status operation",
			ops:      removeString(inv.Operations, "ideas.change_status"),
			cases:    inv.Cases,
			wantText: "ideas.change_status",
		},
		{
			name:     "missing idea issues list operation",
			ops:      removeString(inv.Operations, "idea_issues.list"),
			cases:    inv.Cases,
			wantText: "idea_issues.list",
		},
		{
			name:     "missing idea issues search operation",
			ops:      removeString(inv.Operations, "idea_issues.search"),
			cases:    inv.Cases,
			wantText: "idea_issues.search",
		},
		{
			name:     "missing idea issues create operation",
			ops:      removeString(inv.Operations, "idea_issues.create"),
			cases:    inv.Cases,
			wantText: "idea_issues.create",
		},
		{
			name:     "missing idea issues update operation",
			ops:      removeString(inv.Operations, "idea_issues.update"),
			cases:    inv.Cases,
			wantText: "idea_issues.update",
		},
		{
			name:     "missing idea issues refresh operation",
			ops:      removeString(inv.Operations, "idea_issues.refresh"),
			cases:    inv.Cases,
			wantText: "idea_issues.refresh",
		},
		{
			name:     "missing idea issues status event operation",
			ops:      removeString(inv.Operations, "idea_issues.status_event"),
			cases:    inv.Cases,
			wantText: "idea_issues.status_event",
		},
		{
			name:     "missing idea issues unlink operation",
			ops:      removeString(inv.Operations, "idea_issues.unlink"),
			cases:    inv.Cases,
			wantText: "idea_issues.unlink",
		},
		{
			name:     "missing insight list operation",
			ops:      removeString(inv.Operations, "insights.list"),
			cases:    inv.Cases,
			wantText: "insights.list",
		},
		{
			name:     "missing insight update operation",
			ops:      removeString(inv.Operations, "insights.update"),
			cases:    inv.Cases,
			wantText: "insights.update",
		},
		{
			name:     "missing insight extract operation",
			ops:      removeString(inv.Operations, "insights.extract"),
			cases:    inv.Cases,
			wantText: "insights.extract",
		},
		{
			name:     "missing insight extraction operation",
			ops:      removeString(inv.Operations, "insights.extraction"),
			cases:    inv.Cases,
			wantText: "insights.extraction",
		},
		{
			name:     "missing board list operation",
			ops:      removeString(inv.Operations, "boards.list"),
			cases:    inv.Cases,
			wantText: "boards.list",
		},
		{
			name:     "missing board find operation",
			ops:      removeString(inv.Operations, "boards.find"),
			cases:    inv.Cases,
			wantText: "boards.find",
		},
		{
			name:     "missing roadmap list operation",
			ops:      removeString(inv.Operations, "roadmap.list"),
			cases:    inv.Cases,
			wantText: "roadmap.list",
		},
		{
			name:     "missing roadmap find operation",
			ops:      removeString(inv.Operations, "roadmap.find"),
			cases:    inv.Cases,
			wantText: "roadmap.find",
		},
		{
			name:     "missing post list operation",
			ops:      removeString(inv.Operations, "posts.list"),
			cases:    inv.Cases,
			wantText: "posts.list",
		},
		{
			name:     "missing post find operation",
			ops:      removeString(inv.Operations, "posts.find"),
			cases:    inv.Cases,
			wantText: "posts.find",
		},
		{
			name:     "missing post create operation",
			ops:      removeString(inv.Operations, "posts.create"),
			cases:    inv.Cases,
			wantText: "posts.create",
		},
		{
			name:     "missing post update operation",
			ops:      removeString(inv.Operations, "posts.update"),
			cases:    inv.Cases,
			wantText: "posts.update",
		},
		{
			name:     "missing post preview operation",
			ops:      removeString(inv.Operations, "posts.preview"),
			cases:    inv.Cases,
			wantText: "posts.preview",
		},
		{
			name:     "missing post publish operation",
			ops:      removeString(inv.Operations, "posts.publish"),
			cases:    inv.Cases,
			wantText: "posts.publish",
		},
		{
			name:     "missing post unpublish operation",
			ops:      removeString(inv.Operations, "posts.unpublish"),
			cases:    inv.Cases,
			wantText: "posts.unpublish",
		},
		{
			name:     "missing post status preview operation",
			ops:      removeString(inv.Operations, "posts.status_preview"),
			cases:    inv.Cases,
			wantText: "posts.status_preview",
		},
		{
			name:     "missing post change status operation",
			ops:      removeString(inv.Operations, "posts.change_status"),
			cases:    inv.Cases,
			wantText: "posts.change_status",
		},
		{
			name:     "missing news shipping preview operation",
			ops:      removeString(inv.Operations, "news_items.shipping_preview"),
			cases:    inv.Cases,
			wantText: "news_items.shipping_preview",
		},
		{
			name:     "missing case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-310"),
			wantText: "RES-310",
		},
		{
			name:     "missing new case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-320"),
			wantText: "RES-320",
		},
		{
			name:     "missing content case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-328"),
			wantText: "RES-328",
		},
		{
			name:     "missing ticket case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-338"),
			wantText: "RES-338",
		},
		{
			name:     "missing ticket search case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-340"),
			wantText: "RES-340",
		},
		{
			name:     "missing ticket create case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-342"),
			wantText: "RES-342",
		},
		{
			name:     "missing ticket conversion case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-344"),
			wantText: "RES-344",
		},
		{
			name:     "missing ticket update case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-346"),
			wantText: "RES-346",
		},
		{
			name:     "missing ticket messages case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-348"),
			wantText: "RES-348",
		},
		{
			name:     "missing ticket note case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-350"),
			wantText: "RES-350",
		},
		{
			name:     "missing ticket assign case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-352"),
			wantText: "RES-352",
		},
		{
			name:     "missing ticket status case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-354"),
			wantText: "RES-354",
		},
		{
			name:     "missing ticket link case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-356"),
			wantText: "RES-356",
		},
		{
			name:     "missing ticket unlink case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-358"),
			wantText: "RES-358",
		},
		{
			name:     "missing ticket share case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-360"),
			wantText: "RES-360",
		},
		{
			name:     "missing ticket delete case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-362"),
			wantText: "RES-362",
		},
		{
			name:     "missing idea list case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-364"),
			wantText: "RES-364",
		},
		{
			name:     "missing idea find case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-366"),
			wantText: "RES-366",
		},
		{
			name:     "missing idea create case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-368"),
			wantText: "RES-368",
		},
		{
			name:     "missing idea update case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-370"),
			wantText: "RES-370",
		},
		{
			name:     "missing idea status preview case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-372"),
			wantText: "RES-372",
		},
		{
			name:     "missing idea change status case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-374"),
			wantText: "RES-374",
		},
		{
			name:     "missing idea issue list case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-375"),
			wantText: "RES-375",
		},
		{
			name:     "missing idea issue search case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-377"),
			wantText: "RES-377",
		},
		{
			name:     "missing idea issue create case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-379"),
			wantText: "RES-379",
		},
		{
			name:     "missing idea issue update case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-381"),
			wantText: "RES-381",
		},
		{
			name:     "missing idea issue refresh case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-383"),
			wantText: "RES-383",
		},
		{
			name:     "missing idea issue status event case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-385"),
			wantText: "RES-385",
		},
		{
			name:     "missing idea issue unlink case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-387"),
			wantText: "RES-387",
		},
		{
			name:     "missing insight case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-396"),
			wantText: "RES-396",
		},
		{
			name:     "missing insight extract case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-397"),
			wantText: "RES-397",
		},
		{
			name:     "missing insight extraction case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-400"),
			wantText: "RES-400",
		},
		{
			name:     "missing board list case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-401"),
			wantText: "RES-401",
		},
		{
			name:     "missing board find case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-404"),
			wantText: "RES-404",
		},
		{
			name:     "missing roadmap list case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-406"),
			wantText: "RES-406",
		},
		{
			name:     "missing roadmap find case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-408"),
			wantText: "RES-408",
		},
		{
			name:     "missing post list case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-410"),
			wantText: "RES-410",
		},
		{
			name:     "missing post find case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-412"),
			wantText: "RES-412",
		},
		{
			name:     "missing post create case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-414"),
			wantText: "RES-414",
		},
		{
			name:     "missing post update case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-416"),
			wantText: "RES-416",
		},
		{
			name:     "missing post preview case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-418"),
			wantText: "RES-418",
		},
		{
			name:     "missing post publish case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-420"),
			wantText: "RES-420",
		},
		{
			name:     "missing post unpublish case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-422"),
			wantText: "RES-422",
		},
		{
			name:     "missing post status preview case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-424"),
			wantText: "RES-424",
		},
		{
			name:     "missing post change status case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-426"),
			wantText: "RES-426",
		},
		{
			name:     "missing news shipping preview case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-427"),
			wantText: "RES-427",
		},
		{
			name:     "missing news shipping preview behavior case",
			ops:      inv.Operations,
			cases:    removeString(inv.Cases, "RES-428"),
			wantText: "RES-428",
		},
		{
			name:     "extra case",
			ops:      inv.Operations,
			cases:    append(append([]string(nil), inv.Cases...), "RES-999"),
			wantText: "RES-999",
		},
		{
			name:     "case order",
			ops:      inv.Operations,
			cases:    swapFirstTwo(inv.Cases),
			wantText: "case order",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := parseContract(syntheticContract(tt.ops, tt.cases))
			if err != nil {
				t.Fatalf("parseContract: %v", err)
			}
			err = compareContract(inv, parsed)
			if err == nil {
				t.Fatal("expected drift error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.wantText)) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.wantText)
			}
		})
	}
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func mergedOperationCases(inv parityInventory) map[string][]string {
	out := map[string][]string{}
	for op, cases := range inv.OperationCases {
		out[op] = cases
	}
	return out
}

func syntheticContract(operations, cases []string) string {
	var b strings.Builder
	b.WriteString("# Synthetic SDK contract\n\n## Operation inventory\n\n")
	b.WriteString("| Operation | Verb | Path |\n| --- | --- | --- |\n")
	for _, op := range operations {
		fmt.Fprintf(&b, "| %s | GET | /synthetic |\n", op)
	}
	b.WriteString("\n## Named behavioural cases\n\n")
	b.WriteString("| Case ID | Ruby example | Behaviour | Input | Expected outcome |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "| %s | synthetic | synthetic | synthetic | synthetic |\n", c)
	}
	return b.String()
}

func removeString(values []string, remove string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v != remove {
			out = append(out, v)
		}
	}
	return out
}

func swapFirstTwo(values []string) []string {
	out := append([]string(nil), values...)
	if len(out) > 1 {
		out[0], out[1] = out[1], out[0]
	}
	return out
}

func TestResolveOperationsReadsReachableExportedAPI(t *testing.T) {
	dir := writeGistFixture(t, map[string]string{
		"gist.go": `package gist

import "context"

type Client struct {
	Contacts  *ContactsResource
	Ecommerce *EcommerceResource
	BaseURL   string
}

func (c *Client) TokenInfo(ctx context.Context) (map[string]any, error) { return nil, nil }

type ContactsResource struct{}

func (c *ContactsResource) List(ctx context.Context) (map[string]any, error) {
	return nil, nil
}
func (c *ContactsResource) FindBy(ctx context.Context, params any) (map[string]any, error) {
	return nil, nil
}

type EcommerceResource struct {
	Stores *StoresResource
}

type StoresResource struct{}

func (s *StoresResource) List(ctx context.Context) (map[string]any, error) {
	return nil, nil
}
`,
	})
	ops := []string{"client.token_info", "contacts.list", "contacts.find_by", "ecommerce.stores.list"}
	got, err := resolveOperations(dir, ops)
	if err != nil {
		t.Fatalf("resolveOperations: %v", err)
	}
	want := map[string]string{
		"client.token_info":     "gist.Client.TokenInfo",
		"contacts.list":         "gist.Client.Contacts.List",
		"contacts.find_by":      "gist.Client.Contacts.FindBy",
		"ecommerce.stores.list": "gist.Client.Ecommerce.Stores.List",
	}
	if len(got) != len(want) {
		t.Fatalf("resolved %d operations, want %d: %v", len(got), len(want), got)
	}
	for op, symbol := range want {
		if got[op] != symbol {
			t.Errorf("resolved[%s] = %q, want %q", op, got[op], symbol)
		}
	}
}

func TestResolveOperationsRejectsFixtureDrift(t *testing.T) {
	tests := []struct {
		name string
		ops  []string
		src  string
		want []string
	}{
		{
			name: "missing Client type",
			ops:  []string{"client.token_info"},
			src:  "package gist\ntype Other struct{}\n",
			want: []string{"Client"},
		},
		{
			name: "missing method",
			ops:  []string{"contacts.delete"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct{}
func (c *ContactsResource) List() {}
`,
			want: []string{"contacts.delete", "Contacts.Delete"},
		},
		{
			name: "missing resource field",
			ops:  []string{"teams.list"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct{}
func (c *ContactsResource) List() {}
`,
			want: []string{"teams.list", "Teams"},
		},
		{
			name: "unexported method is not reachable",
			ops:  []string{"contacts.list"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct{}
func (c *ContactsResource) list() {}
`,
			want: []string{"contacts.list", "List"},
		},
		{
			name: "field is not a method",
			ops:  []string{"contacts.list"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct { List int }
`,
			want: []string{"contacts.list", "not a method"},
		},
		{
			name: "method is not a resource field",
			ops:  []string{"contacts.list"},
			src: `package gist
type Client struct{}
func (c *Client) Contacts() *ContactsResource { return nil }
type ContactsResource struct{}
func (c *ContactsResource) List() {}
`,
			want: []string{"contacts.list", "not a resource field"},
		},
		{
			name: "unexpected exported resource method",
			ops:  []string{"contacts.list"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct{}
func (c *ContactsResource) List() {}
func (c *ContactsResource) Unexpected() {}
`,
			want: []string{"unexpected exported operation", "Contacts.Unexpected"},
		},
		{
			name: "unrelated type method is not reachable",
			ops:  []string{"contacts.delete"},
			src: `package gist
type Client struct { Contacts *ContactsResource }
type ContactsResource struct{}
func (c *ContactsResource) List() {}
type Other struct{}
func (o *Other) Delete() {}
`,
			want: []string{"contacts.delete", "Delete"},
		},
		{
			name: "no gist package files",
			ops:  []string{"client.token_info"},
			src:  "",
			want: []string{"gist"},
		},
		{
			name: "invalid source",
			ops:  []string{"client.token_info"},
			src:  "package gist\ntype Client struct {\n",
			want: []string{"parse"},
		},
		{
			name: "type check error",
			ops:  []string{"client.token_info"},
			src:  "package gist\ntype Client struct { Nope MissingType }\n",
			want: []string{"type-check"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.src != "" {
				writeFile(t, dir, "gist.go", tt.src)
			}
			_, err := resolveOperations(dir, tt.ops)
			if err == nil {
				t.Fatal("expected drift error")
			}
			lower := strings.ToLower(err.Error())
			for _, want := range tt.want {
				if !strings.Contains(lower, strings.ToLower(want)) {
					t.Errorf("error %q does not contain %q", err.Error(), want)
				}
			}
		})
	}
}

func writeGistFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeFile(t, dir, name, content)
	}
	return dir
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
}

func TestParseTestEvents(t *testing.T) {
	stdout := strings.Join([]string{
		`{"Action":"start","Package":"github.com/gistplatform/gist-api-go"}`,
		`{"Action":"run","Package":"github.com/gistplatform/gist-api-go","Test":"TestCORE001"}`,
		`{"Action":"output","Package":"github.com/gistplatform/gist-api-go","Test":"TestCORE001","Output":"=== RUN\n"}`,
		`{"Action":"pass","Package":"github.com/gistplatform/gist-api-go","Test":"TestCORE001"}`,
		`{"Action":"pass","Package":"github.com/gistplatform/gist-api-go"}`,
	}, "\n")
	events, err := parseTestEvents(stdout)
	if err != nil {
		t.Fatalf("parseTestEvents: %v", err)
	}
	if len(events) != 5 {
		t.Fatalf("events = %d, want 5", len(events))
	}
	if events[2].Output == "" || events[3].Test != "TestCORE001" || events[3].Action != "pass" {
		t.Fatalf("unexpected parsed events: %+v", events)
	}
	if _, err := parseTestEvents("not json\n"); err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestEvaluateTestsCoversAllOperationsAndCases(t *testing.T) {
	inv := defaultInventory()
	events := syntheticTestEvents(inv, []string{
		"TestCompanyNotesFind",
		"TestCompanyNotesUpdate",
		"TestCompanyNotesDelete",
		"TestClientDefaults",
	})
	summary, opTests, err := evaluateTests(inv, events)
	if err != nil {
		t.Fatalf("evaluateTests: %v", err)
	}
	if len(summary.Failed) != 0 || len(summary.Skipped) != 0 {
		t.Fatalf("unexpected failures/skips: %+v", summary)
	}
	if !summary.TopPassed["TestCORE001"] || !summary.TopPassed["TestRES310"] || !summary.TopPassed["TestRES320"] || !summary.TopPassed["TestRES328"] || !summary.TopPassed["TestRES338"] || !summary.TopPassed["TestRES340"] || !summary.TopPassed["TestRES346"] || !summary.TopPassed["TestRES347"] || !summary.TopPassed["TestRES354"] || !summary.TopPassed["TestRES355"] || !summary.TopPassed["TestRES362"] || !summary.TopPassed["TestRES363"] || !summary.TopPassed["TestRES364"] || !summary.TopPassed["TestRES365"] || !summary.TopPassed["TestRES366"] || !summary.TopPassed["TestRES367"] || !summary.TopPassed["TestRES368"] || !summary.TopPassed["TestRES369"] || !summary.TopPassed["TestRES370"] || !summary.TopPassed["TestRES371"] || !summary.TopPassed["TestRES372"] || !summary.TopPassed["TestRES373"] || !summary.TopPassed["TestRES374"] || !summary.TopPassed["TestRES375"] || !summary.TopPassed["TestRES376"] || !summary.TopPassed["TestRES377"] || !summary.TopPassed["TestRES378"] || !summary.TopPassed["TestRES379"] || !summary.TopPassed["TestRES380"] || !summary.TopPassed["TestRES381"] || !summary.TopPassed["TestRES382"] || !summary.TopPassed["TestRES383"] || !summary.TopPassed["TestRES384"] || !summary.TopPassed["TestRES385"] || !summary.TopPassed["TestRES386"] || !summary.TopPassed["TestRES387"] || !summary.TopPassed["TestRES388"] || !summary.TopPassed["TestRES389"] || !summary.TopPassed["TestRES390"] || !summary.TopPassed["TestRES391"] || !summary.TopPassed["TestRES392"] || !summary.TopPassed["TestRES393"] || !summary.TopPassed["TestRES394"] || !summary.TopPassed["TestRES395"] || !summary.TopPassed["TestRES396"] || !summary.TopPassed["TestRES397"] || !summary.TopPassed["TestRES398"] || !summary.TopPassed["TestRES399"] || !summary.TopPassed["TestRES400"] || !summary.TopPassed["TestRES401"] || !summary.TopPassed["TestRES402"] || !summary.TopPassed["TestRES403"] || !summary.TopPassed["TestRES404"] || !summary.TopPassed["TestRES405"] || !summary.TopPassed["TestRES406"] || !summary.TopPassed["TestRES407"] || !summary.TopPassed["TestRES408"] || !summary.TopPassed["TestRES409"] || !summary.TopPassed["TestRES410"] || !summary.TopPassed["TestRES411"] || !summary.TopPassed["TestRES412"] || !summary.TopPassed["TestRES413"] || !summary.TopPassed["TestRES414"] || !summary.TopPassed["TestRES415"] || !summary.TopPassed["TestRES416"] || !summary.TopPassed["TestRES417"] || !summary.TopPassed["TestRES418"] || !summary.TopPassed["TestRES419"] || !summary.TopPassed["TestRES420"] || !summary.TopPassed["TestRES421"] || !summary.TopPassed["TestRES422"] || !summary.TopPassed["TestRES423"] || !summary.TopPassed["TestRES424"] || !summary.TopPassed["TestRES425"] || !summary.TopPassed["TestRES426"] || !summary.TopPassed["TestRES427"] || !summary.TopPassed["TestRES428"] {
		t.Fatalf("required tests not recorded as passing")
	}
	if len(opTests) != 189 {
		t.Fatalf("operation coverage = %d, want 189", len(opTests))
	}
	for _, op := range inv.Operations {
		if len(opTests[op]) == 0 {
			t.Errorf("operation %s has no covering tests", op)
		}
	}
	assertContainsTest(t, opTests["client.token_info"], "TestCORE017")
	assertContainsTest(t, opTests["client.token_info"], "TestCORE018")
	assertContainsTest(t, opTests["contacts.list"], "TestRES068")
	assertContainsTest(t, opTests["ecommerce.stores.list"], "TestRES148")
	assertContainsTest(t, opTests["company_notes.find"], "TestCompanyNotesFind")
	assertContainsTest(t, opTests["company_notes.update"], "TestCompanyNotesUpdate")
	assertContainsTest(t, opTests["company_notes.delete"], "TestCompanyNotesDelete")
	assertContainsTest(t, opTests["article_redirects.list"], "TestRES311")
	assertContainsTest(t, opTests["article_redirects.list"], "TestRES312")
	assertContainsTest(t, opTests["article_redirects.find"], "TestRES313")
	assertContainsTest(t, opTests["article_redirects.find"], "TestRES314")
	assertContainsTest(t, opTests["article_redirects.create"], "TestRES315")
	assertContainsTest(t, opTests["article_redirects.create"], "TestRES316")
	assertContainsTest(t, opTests["article_redirects.update"], "TestRES317")
	assertContainsTest(t, opTests["article_redirects.update"], "TestRES318")
	assertContainsTest(t, opTests["article_redirects.delete"], "TestRES319")
	assertContainsTest(t, opTests["article_redirects.delete"], "TestRES320")
	assertContainsTest(t, opTests["collections.contents"], "TestRES321")
	assertContainsTest(t, opTests["collections.contents"], "TestRES322")
	assertContainsTest(t, opTests["collections.update_contents"], "TestRES323")
	assertContainsTest(t, opTests["collections.update_contents"], "TestRES324")
	assertContainsTest(t, opTests["help_center.contents"], "TestRES325")
	assertContainsTest(t, opTests["help_center.contents"], "TestRES326")
	assertContainsTest(t, opTests["help_center.update_contents"], "TestRES327")
	assertContainsTest(t, opTests["help_center.update_contents"], "TestRES328")
	assertContainsTest(t, opTests["ticket_types.list"], "TestRES329")
	assertContainsTest(t, opTests["ticket_types.list"], "TestRES330")
	assertContainsTest(t, opTests["ticket_types.find"], "TestRES331")
	assertContainsTest(t, opTests["ticket_types.find"], "TestRES332")
	assertContainsTest(t, opTests["ticket_states.list"], "TestRES333")
	assertContainsTest(t, opTests["ticket_states.list"], "TestRES334")
	assertContainsTest(t, opTests["tickets.list"], "TestRES335")
	assertContainsTest(t, opTests["tickets.list"], "TestRES336")
	assertContainsTest(t, opTests["tickets.find"], "TestRES337")
	assertContainsTest(t, opTests["tickets.find"], "TestRES338")
	assertContainsTest(t, opTests["tickets.search"], "TestRES339")
	assertContainsTest(t, opTests["tickets.search"], "TestRES340")
	assertContainsTest(t, opTests["tickets.create"], "TestRES341")
	assertContainsTest(t, opTests["tickets.create"], "TestRES342")
	assertContainsTest(t, opTests["conversations.convert_to_ticket"], "TestRES343")
	assertContainsTest(t, opTests["conversations.convert_to_ticket"], "TestRES344")
	assertContainsTest(t, opTests["tickets.update"], "TestRES345")
	assertContainsTest(t, opTests["tickets.update"], "TestRES346")
	assertContainsTest(t, opTests["tickets.messages"], "TestRES347")
	assertContainsTest(t, opTests["tickets.messages"], "TestRES348")
	assertContainsTest(t, opTests["tickets.add_note"], "TestRES349")
	assertContainsTest(t, opTests["tickets.add_note"], "TestRES350")
	assertContainsTest(t, opTests["tickets.assign"], "TestRES351")
	assertContainsTest(t, opTests["tickets.assign"], "TestRES352")
	assertContainsTest(t, opTests["tickets.change_status"], "TestRES353")
	assertContainsTest(t, opTests["tickets.change_status"], "TestRES354")
	assertContainsTest(t, opTests["tickets.link"], "TestRES355")
	assertContainsTest(t, opTests["tickets.link"], "TestRES356")
	assertContainsTest(t, opTests["tickets.unlink"], "TestRES357")
	assertContainsTest(t, opTests["tickets.unlink"], "TestRES358")
	assertContainsTest(t, opTests["tickets.share"], "TestRES359")
	assertContainsTest(t, opTests["tickets.share"], "TestRES360")
	assertContainsTest(t, opTests["tickets.delete"], "TestRES361")
	assertContainsTest(t, opTests["tickets.delete"], "TestRES362")
	assertContainsTest(t, opTests["ideas.list"], "TestRES363")
	assertContainsTest(t, opTests["ideas.list"], "TestRES364")
	assertContainsTest(t, opTests["ideas.find"], "TestRES365")
	assertContainsTest(t, opTests["ideas.find"], "TestRES366")
	assertContainsTest(t, opTests["ideas.create"], "TestRES367")
	assertContainsTest(t, opTests["ideas.create"], "TestRES368")
	assertContainsTest(t, opTests["ideas.update"], "TestRES369")
	assertContainsTest(t, opTests["ideas.update"], "TestRES370")
	assertContainsTest(t, opTests["ideas.status_preview"], "TestRES371")
	assertContainsTest(t, opTests["ideas.status_preview"], "TestRES372")
	assertContainsTest(t, opTests["ideas.change_status"], "TestRES373")
	assertContainsTest(t, opTests["ideas.change_status"], "TestRES374")
	assertContainsTest(t, opTests["idea_issues.list"], "TestRES375")
	assertContainsTest(t, opTests["idea_issues.list"], "TestRES376")
	assertContainsTest(t, opTests["idea_issues.search"], "TestRES377")
	assertContainsTest(t, opTests["idea_issues.search"], "TestRES378")
	assertContainsTest(t, opTests["idea_issues.create"], "TestRES379")
	assertContainsTest(t, opTests["idea_issues.create"], "TestRES380")
	assertContainsTest(t, opTests["idea_issues.update"], "TestRES381")
	assertContainsTest(t, opTests["idea_issues.update"], "TestRES382")
	assertContainsTest(t, opTests["idea_issues.refresh"], "TestRES383")
	assertContainsTest(t, opTests["idea_issues.refresh"], "TestRES384")
	assertContainsTest(t, opTests["idea_issues.status_event"], "TestRES385")
	assertContainsTest(t, opTests["idea_issues.status_event"], "TestRES386")
	assertContainsTest(t, opTests["idea_issues.unlink"], "TestRES387")
	assertContainsTest(t, opTests["idea_issues.unlink"], "TestRES388")
	assertContainsTest(t, opTests["insights.list"], "TestRES389")
	assertContainsTest(t, opTests["insights.list"], "TestRES390")
	assertContainsTest(t, opTests["insights.find"], "TestRES391")
	assertContainsTest(t, opTests["insights.find"], "TestRES392")
	assertContainsTest(t, opTests["insights.create"], "TestRES393")
	assertContainsTest(t, opTests["insights.create"], "TestRES394")
	assertContainsTest(t, opTests["insights.update"], "TestRES395")
	assertContainsTest(t, opTests["insights.update"], "TestRES396")
	assertContainsTest(t, opTests["insights.extract"], "TestRES397")
	assertContainsTest(t, opTests["insights.extract"], "TestRES398")
	assertContainsTest(t, opTests["insights.extraction"], "TestRES399")
	assertContainsTest(t, opTests["insights.extraction"], "TestRES400")
	assertContainsTest(t, opTests["boards.list"], "TestRES401")
	assertContainsTest(t, opTests["boards.list"], "TestRES402")
	assertContainsTest(t, opTests["boards.find"], "TestRES403")
	assertContainsTest(t, opTests["boards.find"], "TestRES404")
	assertContainsTest(t, opTests["roadmap.list"], "TestRES405")
	assertContainsTest(t, opTests["roadmap.list"], "TestRES406")
	assertContainsTest(t, opTests["roadmap.find"], "TestRES407")
	assertContainsTest(t, opTests["roadmap.find"], "TestRES408")
	assertContainsTest(t, opTests["posts.list"], "TestRES409")
	assertContainsTest(t, opTests["posts.list"], "TestRES410")
	assertContainsTest(t, opTests["posts.find"], "TestRES411")
	assertContainsTest(t, opTests["posts.find"], "TestRES412")
	assertContainsTest(t, opTests["posts.create"], "TestRES413")
	assertContainsTest(t, opTests["posts.create"], "TestRES414")
	assertContainsTest(t, opTests["posts.update"], "TestRES415")
	assertContainsTest(t, opTests["posts.update"], "TestRES416")
	assertContainsTest(t, opTests["posts.preview"], "TestRES417")
	assertContainsTest(t, opTests["posts.preview"], "TestRES418")
	assertContainsTest(t, opTests["posts.publish"], "TestRES419")
	assertContainsTest(t, opTests["posts.publish"], "TestRES420")
	assertContainsTest(t, opTests["posts.unpublish"], "TestRES421")
	assertContainsTest(t, opTests["posts.unpublish"], "TestRES422")
	assertContainsTest(t, opTests["posts.status_preview"], "TestRES423")
	assertContainsTest(t, opTests["posts.status_preview"], "TestRES424")
	assertContainsTest(t, opTests["posts.change_status"], "TestRES425")
	assertContainsTest(t, opTests["posts.change_status"], "TestRES426")
	assertContainsTest(t, opTests["news_items.shipping_preview"], "TestRES427")
	assertContainsTest(t, opTests["news_items.shipping_preview"], "TestRES428")
}

func TestEvaluateTestsFindsExtraOperationsInSubtests(t *testing.T) {
	inv := defaultInventory()
	events := syntheticTestEvents(inv, nil)
	events = append(events,
		goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations"},
		goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.find"},
		goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.find"},
		goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.update"},
		goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.update"},
		goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.delete"},
		goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations/company_notes.delete"},
		goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: "TestOperations"},
	)
	_, opTests, err := evaluateTests(inv, events)
	if err != nil {
		t.Fatalf("evaluateTests: %v", err)
	}
	assertContainsTest(t, opTests["company_notes.find"], "TestOperations/company_notes.find")
	assertContainsTest(t, opTests["company_notes.update"], "TestOperations/company_notes.update")
	assertContainsTest(t, opTests["company_notes.delete"], "TestOperations/company_notes.delete")
}

func TestEvaluateTestsRejectsGapsAndFailures(t *testing.T) {
	inv := defaultInventory()
	tests := []struct {
		name     string
		mutate   func([]goTestEvent) []goTestEvent
		wantText []string
	}{
		{
			name: "missing case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestCORE001" })
			},
			wantText: []string{"missing case", "CORE-001", "TestCORE001"},
		},
		{
			name: "missing article redirect case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES311" })
			},
			wantText: []string{"missing case", "RES-311", "TestRES311"},
		},
		{
			name: "missing contents case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES327" })
			},
			wantText: []string{"missing case", "RES-327", "TestRES327"},
		},
		{
			name: "missing ticket create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES341" })
			},
			wantText: []string{"missing case", "RES-341", "TestRES341"},
		},
		{
			name: "missing ticket messages case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES347" })
			},
			wantText: []string{"missing case", "RES-347", "TestRES347"},
		},
		{
			name: "missing ticket note case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES349" })
			},
			wantText: []string{"missing case", "RES-349", "TestRES349"},
		},
		{
			name: "missing ticket assign case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES351" })
			},
			wantText: []string{"missing case", "RES-351", "TestRES351"},
		},
		{
			name: "missing ticket status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES353" })
			},
			wantText: []string{"missing case", "RES-353", "TestRES353"},
		},
		{
			name: "missing ticket link case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES355" })
			},
			wantText: []string{"missing case", "RES-355", "TestRES355"},
		},
		{
			name: "missing ticket unlink case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES357" })
			},
			wantText: []string{"missing case", "RES-357", "TestRES357"},
		},
		{
			name: "missing ticket share case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES359" })
			},
			wantText: []string{"missing case", "RES-359", "TestRES359"},
		},
		{
			name: "missing ticket delete case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES361" })
			},
			wantText: []string{"missing case", "RES-361", "TestRES361"},
		},
		{
			name: "missing idea list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES363" })
			},
			wantText: []string{"missing case", "RES-363", "TestRES363"},
		},
		{
			name: "missing idea find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES365" })
			},
			wantText: []string{"missing case", "RES-365", "TestRES365"},
		},
		{
			name: "missing idea create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES367" })
			},
			wantText: []string{"missing case", "RES-367", "TestRES367"},
		},
		{
			name: "missing idea update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES369" })
			},
			wantText: []string{"missing case", "RES-369", "TestRES369"},
		},
		{
			name: "missing idea status preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES371" })
			},
			wantText: []string{"missing case", "RES-371", "TestRES371"},
		},
		{
			name: "missing idea change status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES374" })
			},
			wantText: []string{"missing case", "RES-374", "TestRES374"},
		},
		{
			name: "missing idea issue list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES375" })
			},
			wantText: []string{"missing case", "RES-375", "TestRES375"},
		},
		{
			name: "missing idea issue search case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES377" })
			},
			wantText: []string{"missing case", "RES-377", "TestRES377"},
		},
		{
			name: "missing idea issue create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES379" })
			},
			wantText: []string{"missing case", "RES-379", "TestRES379"},
		},
		{
			name: "missing idea issue update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES381" })
			},
			wantText: []string{"missing case", "RES-381", "TestRES381"},
		},
		{
			name: "missing idea issue refresh case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES383" })
			},
			wantText: []string{"missing case", "RES-383", "TestRES383"},
		},
		{
			name: "missing idea issue status event case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES385" })
			},
			wantText: []string{"missing case", "RES-385", "TestRES385"},
		},
		{
			name: "missing idea issue unlink case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES387" })
			},
			wantText: []string{"missing case", "RES-387", "TestRES387"},
		},
		{
			name: "missing insight list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES389" })
			},
			wantText: []string{"missing case", "RES-389", "TestRES389"},
		},
		{
			name: "missing insight find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES391" })
			},
			wantText: []string{"missing case", "RES-391", "TestRES391"},
		},
		{
			name: "missing insight create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES393" })
			},
			wantText: []string{"missing case", "RES-393", "TestRES393"},
		},
		{
			name: "missing insight update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES396" })
			},
			wantText: []string{"missing case", "RES-396", "TestRES396"},
		},
		{
			name: "missing insight extract case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES397" })
			},
			wantText: []string{"missing case", "RES-397", "TestRES397"},
		},
		{
			name: "missing insight extraction case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES400" })
			},
			wantText: []string{"missing case", "RES-400", "TestRES400"},
		},
		{
			name: "missing board list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES401" })
			},
			wantText: []string{"missing case", "RES-401", "TestRES401"},
		},
		{
			name: "missing board find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES403" })
			},
			wantText: []string{"missing case", "RES-403", "TestRES403"},
		},
		{
			name: "missing roadmap list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES405" })
			},
			wantText: []string{"missing case", "RES-405", "TestRES405"},
		},
		{
			name: "missing roadmap find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES407" })
			},
			wantText: []string{"missing case", "RES-407", "TestRES407"},
		},
		{
			name: "missing post list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES409" })
			},
			wantText: []string{"missing case", "RES-409", "TestRES409"},
		},
		{
			name: "missing post update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES416" })
			},
			wantText: []string{"missing case", "RES-416", "TestRES416"},
		},
		{
			name: "missing post preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES417" })
			},
			wantText: []string{"missing case", "RES-417", "TestRES417"},
		},
		{
			name: "missing post change status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES426" })
			},
			wantText: []string{"missing case", "RES-426", "TestRES426"},
		},
		{
			name: "missing news shipping preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES427" })
			},
			wantText: []string{"missing case", "RES-427", "TestRES427"},
		},
		{
			name: "missing news shipping preview behavior case",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool { return e.Test != "TestRES428" })
			},
			wantText: []string{"missing case", "RES-428", "TestRES428"},
		},
		{
			name: "unknown case CORE-133",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events, passingTest("TestCORE133"))
			},
			wantText: []string{"unknown case", "TestCORE133"},
		},
		{
			name: "unknown case RES-429",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events, passingTest("TestRES429"))
			},
			wantText: []string{"unknown case", "TestRES429"},
		},
		{
			name: "unknown case RES-999",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events, passingTest("TestRES999"))
			},
			wantText: []string{"unknown case", "TestRES999"},
		},
		{
			name: "malformed case test name",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events, passingTest("TestCORE001Extra"))
			},
			wantText: []string{"unknown case", "TestCORE001Extra"},
		},
		{
			name: "skipped required test",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestCORE001" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestCORE001", "missing case", "CORE-001"},
		},
		{
			name: "skipped article redirect case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES320" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES320", "missing case", "RES-320"},
		},
		{
			name: "skipped contents case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES328" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES328", "missing case", "RES-328"},
		},
		{
			name: "skipped ticket case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES338" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES338", "missing case", "RES-338"},
		},
		{
			name: "skipped ticket search case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES340" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES340", "missing case", "RES-340"},
		},
		{
			name: "skipped ticket update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES346" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES346", "missing case", "RES-346"},
		},
		{
			name: "skipped ticket messages case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES347" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES347", "missing case", "RES-347"},
		},
		{
			name: "skipped ticket note case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES350" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES350", "missing case", "RES-350"},
		},
		{
			name: "skipped ticket assign case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES352" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES352", "missing case", "RES-352"},
		},
		{
			name: "skipped ticket status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES354" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES354", "missing case", "RES-354"},
		},
		{
			name: "skipped ticket link case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES356" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES356", "missing case", "RES-356"},
		},
		{
			name: "skipped ticket unlink case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES358" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES358", "missing case", "RES-358"},
		},
		{
			name: "skipped ticket share case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES360" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES360", "missing case", "RES-360"},
		},
		{
			name: "skipped ticket delete case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES362" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES362", "missing case", "RES-362"},
		},
		{
			name: "skipped idea list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES363" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES363", "missing case", "RES-363"},
		},
		{
			name: "skipped idea find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES366" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES366", "missing case", "RES-366"},
		},
		{
			name: "skipped idea create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES368" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES368", "missing case", "RES-368"},
		},
		{
			name: "skipped idea update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES370" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES370", "missing case", "RES-370"},
		},
		{
			name: "skipped idea status preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES372" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES372", "missing case", "RES-372"},
		},
		{
			name: "skipped idea change status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES374" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES374", "missing case", "RES-374"},
		},
		{
			name: "skipped idea issue list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES376" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES376", "missing case", "RES-376"},
		},
		{
			name: "skipped idea issue search case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES378" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES378", "missing case", "RES-378"},
		},
		{
			name: "skipped idea issue create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES380" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES380", "missing case", "RES-380"},
		},
		{
			name: "skipped idea issue update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES382" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES382", "missing case", "RES-382"},
		},
		{
			name: "skipped idea issue refresh case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES384" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES384", "missing case", "RES-384"},
		},
		{
			name: "skipped idea issue status event case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES386" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES386", "missing case", "RES-386"},
		},
		{
			name: "skipped idea issue unlink case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES388" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES388", "missing case", "RES-388"},
		},
		{
			name: "skipped insight list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES389" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES389", "missing case", "RES-389"},
		},
		{
			name: "skipped insight find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES392" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES392", "missing case", "RES-392"},
		},
		{
			name: "skipped insight create case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES394" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES394", "missing case", "RES-394"},
		},
		{
			name: "skipped insight update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES396" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES396", "missing case", "RES-396"},
		},
		{
			name: "skipped insight extract case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES398" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES398", "missing case", "RES-398"},
		},
		{
			name: "skipped insight extraction case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES400" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES400", "missing case", "RES-400"},
		},
		{
			name: "skipped board list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES402" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES402", "missing case", "RES-402"},
		},
		{
			name: "skipped board find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES404" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES404", "missing case", "RES-404"},
		},
		{
			name: "skipped roadmap list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES406" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES406", "missing case", "RES-406"},
		},
		{
			name: "skipped roadmap find case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES408" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES408", "missing case", "RES-408"},
		},
		{
			name: "skipped post list case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES410" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES410", "missing case", "RES-410"},
		},
		{
			name: "skipped post update case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES416" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES416", "missing case", "RES-416"},
		},
		{
			name: "skipped post preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES418" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES418", "missing case", "RES-418"},
		},
		{
			name: "skipped post publish case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES420" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES420", "missing case", "RES-420"},
		},
		{
			name: "skipped post unpublish case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES422" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES422", "missing case", "RES-422"},
		},
		{
			name: "skipped post status preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES424" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES424", "missing case", "RES-424"},
		},
		{
			name: "skipped post change status case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES426" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES426", "missing case", "RES-426"},
		},
		{
			name: "skipped news shipping preview case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES427" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES427", "missing case", "RES-427"},
		},
		{
			name: "skipped news shipping preview behavior case",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES428" && events[i].Action == "pass" {
						events[i].Action = "skip"
					}
				}
				return events
			},
			wantText: []string{"skipped", "TestRES428", "missing case", "RES-428"},
		},
		{
			name: "skipped subtest",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events,
					goTestEvent{Action: "run", Test: "TestCORE001/sub"},
					goTestEvent{Action: "skip", Test: "TestCORE001/sub"},
					goTestEvent{Action: "pass", Test: "TestCORE001"},
				)
			},
			wantText: []string{"skipped", "TestCORE001/sub"},
		},
		{
			name: "failed required test",
			mutate: func(events []goTestEvent) []goTestEvent {
				for i := range events {
					if events[i].Test == "TestRES001" && events[i].Action == "pass" {
						events[i].Action = "fail"
					}
				}
				return events
			},
			wantText: []string{"failed", "TestRES001", "missing case", "RES-001"},
		},
		{
			name: "failed subtest",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events,
					goTestEvent{Action: "run", Test: "TestRES001/sub"},
					goTestEvent{Action: "fail", Test: "TestRES001/sub"},
				)
			},
			wantText: []string{"failed", "TestRES001/sub"},
		},
		{
			name: "package failure",
			mutate: func(events []goTestEvent) []goTestEvent {
				return append(events, goTestEvent{Action: "fail", Package: "github.com/gistplatform/gist-api-go"})
			},
			wantText: []string{"package failed"},
		},
		{
			name: "uncovered operations",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return !strings.HasPrefix(e.Test, "TestCompanyNotes")
				})
			},
			wantText: []string{"uncovered operation", "company_notes.find", "company_notes.update", "company_notes.delete"},
		},
		{
			name: "unexecuted article redirect mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES319" && e.Test != "TestRES320"
				})
			},
			wantText: []string{"uncovered operation", "article_redirects.delete", "missing case", "RES-319", "RES-320"},
		},
		{
			name: "unexecuted contents mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES327" && e.Test != "TestRES328"
				})
			},
			wantText: []string{"uncovered operation", "help_center.update_contents", "missing case", "RES-327", "RES-328"},
		},
		{
			name: "unexecuted ticket mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES337" && e.Test != "TestRES338"
				})
			},
			wantText: []string{"uncovered operation", "tickets.find", "missing case", "RES-337", "RES-338"},
		},
		{
			name: "unexecuted ticket search mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES339" && e.Test != "TestRES340"
				})
			},
			wantText: []string{"uncovered operation", "tickets.search", "missing case", "RES-339", "RES-340"},
		},
		{
			name: "unexecuted ticket create mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES341" && e.Test != "TestRES342"
				})
			},
			wantText: []string{"uncovered operation", "tickets.create", "missing case", "RES-341", "RES-342"},
		},
		{
			name: "unexecuted ticket conversion mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES343" && e.Test != "TestRES344"
				})
			},
			wantText: []string{"uncovered operation", "conversations.convert_to_ticket", "missing case", "RES-343", "RES-344"},
		},
		{
			name: "unexecuted ticket update mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES345" && e.Test != "TestRES346"
				})
			},
			wantText: []string{"uncovered operation", "tickets.update", "missing case", "RES-345", "RES-346"},
		},
		{
			name: "unexecuted ticket messages mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES347" && e.Test != "TestRES348"
				})
			},
			wantText: []string{"uncovered operation", "tickets.messages", "missing case", "RES-347", "RES-348"},
		},
		{
			name: "unexecuted ticket note mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES349" && e.Test != "TestRES350"
				})
			},
			wantText: []string{"uncovered operation", "tickets.add_note", "missing case", "RES-349", "RES-350"},
		},
		{
			name: "unexecuted ticket assign mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES351" && e.Test != "TestRES352"
				})
			},
			wantText: []string{"uncovered operation", "tickets.assign", "missing case", "RES-351", "RES-352"},
		},
		{
			name: "unexecuted ticket status mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES353" && e.Test != "TestRES354"
				})
			},
			wantText: []string{"uncovered operation", "tickets.change_status", "missing case", "RES-353", "RES-354"},
		},
		{
			name: "unexecuted ticket link mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES355" && e.Test != "TestRES356"
				})
			},
			wantText: []string{"uncovered operation", "tickets.link", "missing case", "RES-355", "RES-356"},
		},
		{
			name: "unexecuted ticket unlink mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES357" && e.Test != "TestRES358"
				})
			},
			wantText: []string{"uncovered operation", "tickets.unlink", "missing case", "RES-357", "RES-358"},
		},
		{
			name: "unexecuted ticket share mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES359" && e.Test != "TestRES360"
				})
			},
			wantText: []string{"uncovered operation", "tickets.share", "missing case", "RES-359", "RES-360"},
		},
		{
			name: "unexecuted ticket delete mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES361" && e.Test != "TestRES362"
				})
			},
			wantText: []string{"uncovered operation", "tickets.delete", "missing case", "RES-361", "RES-362"},
		},
		{
			name: "unexecuted idea list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES363" && e.Test != "TestRES364"
				})
			},
			wantText: []string{"uncovered operation", "ideas.list", "missing case", "RES-363", "RES-364"},
		},
		{
			name: "unexecuted idea find mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES365" && e.Test != "TestRES366"
				})
			},
			wantText: []string{"uncovered operation", "ideas.find", "missing case", "RES-365", "RES-366"},
		},
		{
			name: "unexecuted idea create mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES367" && e.Test != "TestRES368"
				})
			},
			wantText: []string{"uncovered operation", "ideas.create", "missing case", "RES-367", "RES-368"},
		},
		{
			name: "unexecuted idea update mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES369" && e.Test != "TestRES370"
				})
			},
			wantText: []string{"uncovered operation", "ideas.update", "missing case", "RES-369", "RES-370"},
		},
		{
			name: "unexecuted idea status preview mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES371" && e.Test != "TestRES372"
				})
			},
			wantText: []string{"uncovered operation", "ideas.status_preview", "missing case", "RES-371", "RES-372"},
		},
		{
			name: "unexecuted idea change status mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES373" && e.Test != "TestRES374"
				})
			},
			wantText: []string{"uncovered operation", "ideas.change_status", "missing case", "RES-373", "RES-374"},
		},
		{
			name: "unexecuted idea issue list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES375" && e.Test != "TestRES376"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.list", "missing case", "RES-375", "RES-376"},
		},
		{
			name: "unexecuted idea issue search mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES377" && e.Test != "TestRES378"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.search", "missing case", "RES-377", "RES-378"},
		},
		{
			name: "unexecuted idea issue create mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES379" && e.Test != "TestRES380"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.create", "missing case", "RES-379", "RES-380"},
		},
		{
			name: "unexecuted idea issue update mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES381" && e.Test != "TestRES382"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.update", "missing case", "RES-381", "RES-382"},
		},
		{
			name: "unexecuted idea issue refresh mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES383" && e.Test != "TestRES384"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.refresh", "missing case", "RES-383", "RES-384"},
		},
		{
			name: "unexecuted idea issue status event mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES385" && e.Test != "TestRES386"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.status_event", "missing case", "RES-385", "RES-386"},
		},
		{
			name: "unexecuted idea issue unlink mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES387" && e.Test != "TestRES388"
				})
			},
			wantText: []string{"uncovered operation", "idea_issues.unlink", "missing case", "RES-387", "RES-388"},
		},
		{
			name: "unexecuted insight list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES389" && e.Test != "TestRES390"
				})
			},
			wantText: []string{"uncovered operation", "insights.list", "missing case", "RES-389", "RES-390"},
		},
		{
			name: "unexecuted insight find mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES391" && e.Test != "TestRES392"
				})
			},
			wantText: []string{"uncovered operation", "insights.find", "missing case", "RES-391", "RES-392"},
		},
		{
			name: "unexecuted insight create mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES393" && e.Test != "TestRES394"
				})
			},
			wantText: []string{"uncovered operation", "insights.create", "missing case", "RES-393", "RES-394"},
		},
		{
			name: "unexecuted insight update mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES395" && e.Test != "TestRES396"
				})
			},
			wantText: []string{"uncovered operation", "insights.update", "missing case", "RES-395", "RES-396"},
		},
		{
			name: "unexecuted insight extract mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES397" && e.Test != "TestRES398"
				})
			},
			wantText: []string{"uncovered operation", "insights.extract", "missing case", "RES-397", "RES-398"},
		},
		{
			name: "unexecuted insight extraction mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES399" && e.Test != "TestRES400"
				})
			},
			wantText: []string{"uncovered operation", "insights.extraction", "missing case", "RES-399", "RES-400"},
		},
		{
			name: "unexecuted board list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES401" && e.Test != "TestRES402"
				})
			},
			wantText: []string{"uncovered operation", "boards.list", "missing case", "RES-401", "RES-402"},
		},
		{
			name: "unexecuted board find mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES403" && e.Test != "TestRES404"
				})
			},
			wantText: []string{"uncovered operation", "boards.find", "missing case", "RES-403", "RES-404"},
		},
		{
			name: "unexecuted roadmap list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES405" && e.Test != "TestRES406"
				})
			},
			wantText: []string{"uncovered operation", "roadmap.list", "missing case", "RES-405", "RES-406"},
		},
		{
			name: "unexecuted roadmap find mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES407" && e.Test != "TestRES408"
				})
			},
			wantText: []string{"uncovered operation", "roadmap.find", "missing case", "RES-407", "RES-408"},
		},
		{
			name: "unexecuted post list mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES409" && e.Test != "TestRES410"
				})
			},
			wantText: []string{"uncovered operation", "posts.list", "missing case", "RES-409", "RES-410"},
		},
		{
			name: "unexecuted post find mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES411" && e.Test != "TestRES412"
				})
			},
			wantText: []string{"uncovered operation", "posts.find", "missing case", "RES-411", "RES-412"},
		},
		{
			name: "unexecuted post create mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES413" && e.Test != "TestRES414"
				})
			},
			wantText: []string{"uncovered operation", "posts.create", "missing case", "RES-413", "RES-414"},
		},
		{
			name: "unexecuted post update mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES415" && e.Test != "TestRES416"
				})
			},
			wantText: []string{"uncovered operation", "posts.update", "missing case", "RES-415", "RES-416"},
		},
		{
			name: "unexecuted post preview mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES417" && e.Test != "TestRES418"
				})
			},
			wantText: []string{"uncovered operation", "posts.preview", "missing case", "RES-417", "RES-418"},
		},
		{
			name: "unexecuted post publish mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES419" && e.Test != "TestRES420"
				})
			},
			wantText: []string{"uncovered operation", "posts.publish", "missing case", "RES-419", "RES-420"},
		},
		{
			name: "unexecuted post unpublish mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES421" && e.Test != "TestRES422"
				})
			},
			wantText: []string{"uncovered operation", "posts.unpublish", "missing case", "RES-421", "RES-422"},
		},
		{
			name: "unexecuted post status preview mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES423" && e.Test != "TestRES424"
				})
			},
			wantText: []string{"uncovered operation", "posts.status_preview", "missing case", "RES-423", "RES-424"},
		},
		{
			name: "unexecuted post change status mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES425" && e.Test != "TestRES426"
				})
			},
			wantText: []string{"uncovered operation", "posts.change_status", "missing case", "RES-425", "RES-426"},
		},
		{
			name: "unexecuted news shipping preview mapping",
			mutate: func(events []goTestEvent) []goTestEvent {
				return filterEvents(events, func(e goTestEvent) bool {
					return e.Test != "TestRES427" && e.Test != "TestRES428"
				})
			},
			wantText: []string{"uncovered operation", "news_items.shipping_preview", "missing case", "RES-427", "RES-428"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := syntheticTestEvents(inv, []string{
				"TestCompanyNotesFind",
				"TestCompanyNotesUpdate",
				"TestCompanyNotesDelete",
			})
			events = tt.mutate(events)
			_, _, err := evaluateTests(inv, events)
			if err == nil {
				t.Fatal("expected parity error")
			}
			lower := strings.ToLower(err.Error())
			for _, want := range tt.wantText {
				if !strings.Contains(lower, strings.ToLower(want)) {
					t.Errorf("error %q does not contain %q", err.Error(), want)
				}
			}
		})
	}
}

func TestFormatReportShowsMappingAndApprovedDivergence(t *testing.T) {
	inv := defaultInventory()
	symbols := map[string]string{}
	for _, op := range inv.Operations {
		path, err := operationSelector(op)
		if err != nil {
			t.Fatal(err)
		}
		symbols[op] = "gist.Client." + strings.Join(path, ".")
	}
	opTests := map[string][]string{}
	for _, op := range inv.Operations {
		if cases := inv.OperationCases[op]; len(cases) > 0 {
			opTests[op] = []string{caseTestName(cases[0])}
		} else {
			opTests[op] = []string{"TestCompanyNotesFind"}
		}
	}
	report := formatReport(inv, symbols, opTests)
	for _, want := range []string{
		"client.token_info | go=gist.Client.TokenInfo | tests=TestCORE017",
		"contacts.find_by | go=gist.Client.Contacts.FindBy | tests=TestRES074",
		"ecommerce.stores.list | go=gist.Client.Ecommerce.Stores.List | tests=TestRES148",
		"article_redirects.list | go=gist.Client.ArticleRedirects.List | tests=TestRES311",
		"collections.contents | go=gist.Client.Collections.Contents | tests=TestRES321",
		"help_center.update_contents | go=gist.Client.HelpCenter.UpdateContents | tests=TestRES327",
		"tickets.list | go=gist.Client.Tickets.List | tests=TestRES335",
		"tickets.search | go=gist.Client.Tickets.Search | tests=TestRES339",
		"tickets.create | go=gist.Client.Tickets.Create | tests=TestRES341",
		"conversations.convert_to_ticket | go=gist.Client.Conversations.ConvertToTicket | tests=TestRES343",
		"tickets.update | go=gist.Client.Tickets.Update | tests=TestRES345",
		"tickets.messages | go=gist.Client.Tickets.Messages | tests=TestRES347",
		"tickets.add_note | go=gist.Client.Tickets.AddNote | tests=TestRES349",
		"tickets.assign | go=gist.Client.Tickets.Assign | tests=TestRES351",
		"tickets.change_status | go=gist.Client.Tickets.ChangeStatus | tests=TestRES353",
		"tickets.link | go=gist.Client.Tickets.Link | tests=TestRES355",
		"tickets.unlink | go=gist.Client.Tickets.Unlink | tests=TestRES357",
		"tickets.share | go=gist.Client.Tickets.Share | tests=TestRES359",
		"tickets.delete | go=gist.Client.Tickets.Delete | tests=TestRES361",
		"ideas.list | go=gist.Client.Ideas.List | tests=TestRES363",
		"ideas.find | go=gist.Client.Ideas.Find | tests=TestRES365",
		"ideas.create | go=gist.Client.Ideas.Create | tests=TestRES367",
		"ideas.update | go=gist.Client.Ideas.Update | tests=TestRES369",
		"ideas.status_preview | go=gist.Client.Ideas.StatusPreview | tests=TestRES371",
		"ideas.change_status | go=gist.Client.Ideas.ChangeStatus | tests=TestRES373",
		"idea_issues.list | go=gist.Client.IdeaIssues.List | tests=TestRES375",
		"idea_issues.search | go=gist.Client.IdeaIssues.Search | tests=TestRES377",
		"idea_issues.create | go=gist.Client.IdeaIssues.Create | tests=TestRES379",
		"idea_issues.update | go=gist.Client.IdeaIssues.Update | tests=TestRES381",
		"idea_issues.refresh | go=gist.Client.IdeaIssues.Refresh | tests=TestRES383",
		"idea_issues.status_event | go=gist.Client.IdeaIssues.StatusEvent | tests=TestRES385",
		"idea_issues.unlink | go=gist.Client.IdeaIssues.Unlink | tests=TestRES387",
		"insights.list | go=gist.Client.Insights.List | tests=TestRES389",
		"insights.find | go=gist.Client.Insights.Find | tests=TestRES391",
		"insights.create | go=gist.Client.Insights.Create | tests=TestRES393",
		"insights.update | go=gist.Client.Insights.Update | tests=TestRES395",
		"insights.extract | go=gist.Client.Insights.Extract | tests=TestRES397",
		"insights.extraction | go=gist.Client.Insights.Extraction | tests=TestRES399",
		"boards.list | go=gist.Client.Boards.List | tests=TestRES401",
		"boards.find | go=gist.Client.Boards.Find | tests=TestRES403",
		"roadmap.list | go=gist.Client.Roadmap.List | tests=TestRES405",
		"roadmap.find | go=gist.Client.Roadmap.Find | tests=TestRES407",
		"posts.list | go=gist.Client.Posts.List | tests=TestRES409",
		"posts.find | go=gist.Client.Posts.Find | tests=TestRES411",
		"posts.create | go=gist.Client.Posts.Create | tests=TestRES413",
		"posts.update | go=gist.Client.Posts.Update | tests=TestRES415",
		"posts.preview | go=gist.Client.Posts.Preview | tests=TestRES417",
		"posts.publish | go=gist.Client.Posts.Publish | tests=TestRES419",
		"posts.unpublish | go=gist.Client.Posts.Unpublish | tests=TestRES421",
		"posts.status_preview | go=gist.Client.Posts.StatusPreview | tests=TestRES423",
		"posts.change_status | go=gist.Client.Posts.ChangeStatus | tests=TestRES425",
		"news_items.shipping_preview | go=gist.Client.NewsItems.ShippingPreview | tests=TestRES427",
		"company_notes.delete | go=gist.Client.CompanyNotes.Delete | tests=TestCompanyNotesFind",
		"CORE-038",
		"approved divergence",
		"APIError",
		"SUMMARY: operations=189/189; cases=560/560; approved_divergences=1",
		"PARITY OK",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report missing %q", want)
		}
	}
}

func TestCLISuccessDriftAndFailureModes(t *testing.T) {
	inv := defaultInventory()
	dir := writeGistFixture(t, map[string]string{"gist.go": generatedFixtureSource(inv)})
	events := syntheticTestEvents(inv, []string{
		"TestCompanyNotesFind",
		"TestCompanyNotesUpdate",
		"TestCompanyNotesDelete",
	})
	runner := func(string) (string, string, error) { return marshalEvents(events), "", nil }

	var stdout, stderr bytes.Buffer
	code := runCLI(nil, dir, runner, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runCLI exit = %d, want 0; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "PARITY OK") || !strings.Contains(stdout.String(), "CORE-038") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}

	contractPath := filepath.Join(t.TempDir(), "contract.md")
	writeFile(t, filepath.Dir(contractPath), "contract.md", syntheticContract(inv.Operations, inv.Cases))
	stdout.Reset()
	stderr.Reset()
	code = runCLI([]string{contractPath}, dir, runner, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runCLI with contract exit = %d, want 0; stderr=%s", code, stderr.String())
	}

	driftPath := filepath.Join(t.TempDir(), "drift.md")
	writeFile(t, filepath.Dir(driftPath), "drift.md", syntheticContract(removeString(inv.Operations, "contacts.find"), inv.Cases))
	stdout.Reset()
	stderr.Reset()
	code = runCLI([]string{driftPath}, dir, runner, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "PARITY FAILED") || !strings.Contains(stderr.String(), "contract drift") || !strings.Contains(stderr.String(), "contacts.find") {
		t.Fatalf("drift exit=%d stderr=%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = runCLI([]string{filepath.Join(t.TempDir(), "missing.md")}, dir, runner, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "PARITY FAILED") {
		t.Fatalf("missing contract exit=%d stderr=%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = runCLI([]string{"a", "b"}, dir, runner, &stdout, &stderr)
	if code != 2 || !strings.Contains(strings.ToLower(stderr.String()), "usage") {
		t.Fatalf("usage exit=%d stderr=%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = runCLI(nil, dir, func(string) (string, string, error) { return "", "", fmt.Errorf("go test exploded") }, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "PARITY FAILED") || !strings.Contains(stderr.String(), "go test") {
		t.Fatalf("runner failure exit=%d stderr=%s", code, stderr.String())
	}

	skipped := syntheticTestEvents(inv, []string{
		"TestCompanyNotesFind", "TestCompanyNotesUpdate", "TestCompanyNotesDelete",
	})
	for i := range skipped {
		if skipped[i].Test == "TestCORE001" && skipped[i].Action == "pass" {
			skipped[i].Action = "skip"
		}
	}
	stdout.Reset()
	stderr.Reset()
	code = runCLI(nil, dir, func(string) (string, string, error) { return marshalEvents(skipped), "", nil }, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "skipped") || !strings.Contains(stderr.String(), "TestCORE001") {
		t.Fatalf("skipped exit=%d stderr=%s", code, stderr.String())
	}
}

func TestEndToEndFixtureModuleRunsRealGoTest(t *testing.T) {
	inv := defaultInventory()
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module github.com/gistplatform/gist-api-go\n\ngo 1.22\n")
	writeFile(t, dir, "gist.go", generatedFixtureSource(inv))
	writeFile(t, dir, "fixture_test.go", generatedFixtureTests(inv, ""))

	var stdout, stderr bytes.Buffer
	code := runCLI(nil, dir, executeGoTest, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("end-to-end exit = %d; stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	report := stdout.String()
	for _, want := range []string{
		"PARITY OK",
		"SUMMARY: operations=189/189; cases=560/560; approved_divergences=1",
		"client.token_info | go=gist.Client.TokenInfo |",
		"ecommerce.stores.list | go=gist.Client.Ecommerce.Stores.List | tests=TestRES148",
		"article_redirects.list | go=gist.Client.ArticleRedirects.List | tests=TestRES311",
		"help_center.contents | go=gist.Client.HelpCenter.Contents | tests=TestRES325",
		"tickets.find | go=gist.Client.Tickets.Find | tests=TestRES337",
		"tickets.search | go=gist.Client.Tickets.Search | tests=TestRES339",
		"tickets.create | go=gist.Client.Tickets.Create | tests=TestRES341",
		"conversations.convert_to_ticket | go=gist.Client.Conversations.ConvertToTicket | tests=TestRES343",
		"tickets.update | go=gist.Client.Tickets.Update | tests=TestRES345",
		"tickets.messages | go=gist.Client.Tickets.Messages | tests=TestRES347",
		"tickets.add_note | go=gist.Client.Tickets.AddNote | tests=TestRES349",
		"tickets.assign | go=gist.Client.Tickets.Assign | tests=TestRES351",
		"tickets.change_status | go=gist.Client.Tickets.ChangeStatus | tests=TestRES353",
		"tickets.link | go=gist.Client.Tickets.Link | tests=TestRES355",
		"tickets.unlink | go=gist.Client.Tickets.Unlink | tests=TestRES357",
		"tickets.share | go=gist.Client.Tickets.Share | tests=TestRES359",
		"tickets.delete | go=gist.Client.Tickets.Delete | tests=TestRES361",
		"ideas.list | go=gist.Client.Ideas.List | tests=TestRES363",
		"ideas.find | go=gist.Client.Ideas.Find | tests=TestRES365",
		"ideas.create | go=gist.Client.Ideas.Create | tests=TestRES367",
		"ideas.update | go=gist.Client.Ideas.Update | tests=TestRES369",
		"ideas.status_preview | go=gist.Client.Ideas.StatusPreview | tests=TestRES371",
		"ideas.change_status | go=gist.Client.Ideas.ChangeStatus | tests=TestRES373",
		"idea_issues.list | go=gist.Client.IdeaIssues.List | tests=TestRES375",
		"idea_issues.search | go=gist.Client.IdeaIssues.Search | tests=TestRES377",
		"idea_issues.create | go=gist.Client.IdeaIssues.Create | tests=TestRES379",
		"idea_issues.update | go=gist.Client.IdeaIssues.Update | tests=TestRES381",
		"idea_issues.refresh | go=gist.Client.IdeaIssues.Refresh | tests=TestRES383",
		"idea_issues.status_event | go=gist.Client.IdeaIssues.StatusEvent | tests=TestRES385",
		"idea_issues.unlink | go=gist.Client.IdeaIssues.Unlink | tests=TestRES387",
		"insights.list | go=gist.Client.Insights.List | tests=TestRES389",
		"insights.find | go=gist.Client.Insights.Find | tests=TestRES391",
		"insights.create | go=gist.Client.Insights.Create | tests=TestRES393",
		"insights.update | go=gist.Client.Insights.Update | tests=TestRES395",
		"insights.extract | go=gist.Client.Insights.Extract | tests=TestRES397",
		"insights.extraction | go=gist.Client.Insights.Extraction | tests=TestRES399",
		"boards.list | go=gist.Client.Boards.List | tests=TestRES401",
		"boards.find | go=gist.Client.Boards.Find | tests=TestRES403",
		"roadmap.list | go=gist.Client.Roadmap.List | tests=TestRES405",
		"roadmap.find | go=gist.Client.Roadmap.Find | tests=TestRES407",
		"posts.list | go=gist.Client.Posts.List | tests=TestRES409",
		"posts.find | go=gist.Client.Posts.Find | tests=TestRES411",
		"posts.create | go=gist.Client.Posts.Create | tests=TestRES413",
		"posts.update | go=gist.Client.Posts.Update | tests=TestRES415",
		"posts.preview | go=gist.Client.Posts.Preview | tests=TestRES417",
		"posts.publish | go=gist.Client.Posts.Publish | tests=TestRES419",
		"posts.unpublish | go=gist.Client.Posts.Unpublish | tests=TestRES421",
		"posts.status_preview | go=gist.Client.Posts.StatusPreview | tests=TestRES423",
		"posts.change_status | go=gist.Client.Posts.ChangeStatus | tests=TestRES425",
		"news_items.shipping_preview | go=gist.Client.NewsItems.ShippingPreview | tests=TestRES427",
		"CORE-038",
		"approved divergence",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("end-to-end report missing %q", want)
		}
	}

	writeFile(t, dir, "fixture_test.go", generatedFixtureTests(inv, "TestCORE001"))
	stdout.Reset()
	stderr.Reset()
	code = runCLI(nil, dir, executeGoTest, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("skipped end-to-end exit = %d, want 1; stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "skipped") || !strings.Contains(stderr.String(), "TestCORE001") {
		t.Fatalf("skipped end-to-end stderr = %s", stderr.String())
	}
}

func syntheticTestEvents(inv parityInventory, extraTests []string) []goTestEvent {
	events := []goTestEvent{
		{Action: "start", Package: "github.com/gistplatform/gist-api-go"},
	}
	for _, c := range inv.Cases {
		name := caseTestName(c)
		events = append(events,
			goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: name},
			goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: name},
		)
	}
	for _, name := range extraTests {
		events = append(events,
			goTestEvent{Action: "run", Package: "github.com/gistplatform/gist-api-go", Test: name},
			goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: name},
		)
	}
	events = append(events, goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go"})
	return events
}

func passingTest(name string) goTestEvent {
	return goTestEvent{Action: "pass", Package: "github.com/gistplatform/gist-api-go", Test: name}
}

func filterEvents(events []goTestEvent, keep func(goTestEvent) bool) []goTestEvent {
	out := make([]goTestEvent, 0, len(events))
	for _, e := range events {
		if keep(e) {
			out = append(out, e)
		}
	}
	return out
}

func assertContainsTest(t *testing.T, tests []string, want string) {
	t.Helper()
	for _, got := range tests {
		if got == want {
			return
		}
	}
	t.Errorf("tests %v do not contain %q", tests, want)
}

func marshalEvents(events []goTestEvent) string {
	var b strings.Builder
	for _, e := range events {
		data, _ := json.Marshal(e)
		b.Write(data)
		b.WriteByte('\n')
	}
	return b.String()
}

func generatedFixtureSource(inv parityInventory) string {
	type node struct {
		children map[string]bool
		methods  map[string]bool
	}
	nodes := map[string]*node{"": {children: map[string]bool{}, methods: map[string]bool{}}}
	getNode := func(prefix []string) *node {
		key := strings.Join(prefix, ".")
		n := nodes[key]
		if n == nil {
			n = &node{children: map[string]bool{}, methods: map[string]bool{}}
			nodes[key] = n
		}
		return n
	}
	for _, op := range inv.Operations {
		path, err := operationSelector(op)
		if err != nil {
			panic(err)
		}
		if len(path) == 1 {
			getNode(nil).methods[path[0]] = true
			continue
		}
		for i := 0; i < len(path)-1; i++ {
			prefix := path[:i]
			getNode(prefix).children[path[i]] = true
			getNode(append(append([]string(nil), prefix...), path[i]))
		}
		getNode(path[:len(path)-1]).methods[path[len(path)-1]] = true
	}
	typeName := func(prefix []string) string {
		if len(prefix) == 0 {
			return "Client"
		}
		return strings.Join(prefix, "") + "Resource"
	}
	var prefixKeys []string
	for key := range nodes {
		prefixKeys = append(prefixKeys, key)
	}
	sort.Strings(prefixKeys)
	var b strings.Builder
	b.WriteString("package gist\n\n")
	for _, key := range prefixKeys {
		n := nodes[key]
		var prefix []string
		if key != "" {
			prefix = strings.Split(key, ".")
		}
		fmt.Fprintf(&b, "type %s struct {\n", typeName(prefix))
		for child := range n.children {
			fmt.Fprintf(&b, "\t%s *%s\n", child, typeName(append(append([]string(nil), prefix...), child)))
		}
		b.WriteString("}\n")
		for method := range n.methods {
			fmt.Fprintf(&b, "func (c *%s) %s() {}\n", typeName(prefix), method)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func generatedFixtureTests(inv parityInventory, skipTest string) string {
	var b strings.Builder
	b.WriteString("package gist\n\nimport \"testing\"\n\n")
	writeTest := func(name string) {
		body := ""
		if name == skipTest {
			body = `t.Skip("fixture skip")`
		}
		fmt.Fprintf(&b, "func %s(t *testing.T) { %s }\n", name, body)
	}
	for _, c := range inv.Cases {
		writeTest(caseTestName(c))
	}
	for _, name := range []string{"TestCompanyNotesFind", "TestCompanyNotesUpdate", "TestCompanyNotesDelete"} {
		writeTest(name)
	}
	return b.String()
}

func TestOperationCoverageRequiresExactName(t *testing.T) {
	for _, name := range []string{"TestCompanyNotesFindBy", "TestCompanyNotesDeleteRejected", "TestCompanyNotes/Find"} {
		if testNameMatchesOperation(name, "company_notes.find") || testNameMatchesOperation(name, "company_notes.delete") {
			t.Errorf("unrelated test %s counted as operation coverage", name)
		}
	}
}
