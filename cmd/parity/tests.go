package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

type goTestEvent struct {
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
	Output  string `json:"Output"`
}

type testRunSummary struct {
	TopPassed   map[string]bool
	Failed      []string
	Skipped     []string
	passedTests []string
}

func parseTestEvents(stdout string) ([]goTestEvent, error) {
	var events []goTestEvent
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var event goTestEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return nil, fmt.Errorf("invalid go test -json line %q: %w", line, err)
		}
		events = append(events, event)
	}
	return events, nil
}

func evaluateTests(inv parityInventory, events []goTestEvent) (testRunSummary, map[string][]string, error) {
	summary := testRunSummary{TopPassed: map[string]bool{}}
	knownCases := stringSet(inv.Cases)

	topSeen := map[string]bool{}
	topHadPass := map[string]bool{}
	topFailed := map[string]bool{}
	topSkipped := map[string]bool{}
	failedEvents := map[string]bool{}
	skippedEvents := map[string]bool{}
	passingEvents := map[string]bool{}
	var packageFailed []string
	var problems []string

	for _, event := range events {
		if event.Test == "" {
			if event.Action == "fail" {
				pkg := event.Package
				if pkg == "" {
					pkg = "(unknown package)"
				}
				packageFailed = append(packageFailed, pkg)
			}
			if event.Action == "skip" {
				pkg := event.Package
				if pkg == "" {
					pkg = "(unknown package)"
				}
				problems = append(problems, fmt.Sprintf("package skipped: %s", pkg))
			}
			continue
		}
		top := event.Test
		if slash := strings.Index(top, "/"); slash >= 0 {
			top = top[:slash]
		}
		topSeen[top] = true
		switch event.Action {
		case "pass":
			passingEvents[event.Test] = true
			if event.Test == top {
				topHadPass[top] = true
			}
		case "fail":
			topFailed[top] = true
			failedEvents[event.Test] = true
		case "skip":
			topSkipped[top] = true
			skippedEvents[event.Test] = true
		}
	}

	for pkg := range stringSet(packageFailed) {
		problems = append(problems, fmt.Sprintf("package failed: %s", pkg))
	}
	for name := range failedEvents {
		problems = append(problems, fmt.Sprintf("failed test %s", name))
	}
	for name := range skippedEvents {
		problems = append(problems, fmt.Sprintf("skipped test %s", name))
	}
	for name := range topHadPass {
		if !topFailed[name] && !topSkipped[name] {
			summary.TopPassed[name] = true
		}
	}
	for fullName := range passingEvents {
		top := fullName
		if slash := strings.Index(top, "/"); slash >= 0 {
			top = top[:slash]
		}
		if summary.TopPassed[top] {
			summary.passedTests = append(summary.passedTests, fullName)
		}
	}
	sort.Strings(summary.passedTests)
	summary.Failed = sortedKeys(failedEvents)
	summary.Skipped = sortedKeys(skippedEvents)

	for _, caseID := range inv.Cases {
		testName := caseTestName(caseID)
		if !summary.TopPassed[testName] {
			problems = append(problems, fmt.Sprintf("missing case %s: %s did not pass", caseID, testName))
		}
	}
	for top := range topSeen {
		if !strings.HasPrefix(top, "TestCORE") && !strings.HasPrefix(top, "TestRES") {
			continue
		}
		caseID, ok := parseCaseTestName(top)
		if !ok {
			problems = append(problems, fmt.Sprintf("unknown case test %s: malformed case test name", top))
			continue
		}
		if !knownCases[caseID] {
			problems = append(problems, fmt.Sprintf("unknown case test %s: unknown case %s", top, caseID))
		}
	}

	opTests := map[string][]string{}
	for _, op := range inv.Operations {
		matched := map[string]bool{}
		for _, caseID := range inv.OperationCases[op] {
			testName := caseTestName(caseID)
			if summary.TopPassed[testName] {
				matched[testName] = true
			}
		}
		for _, testName := range summary.passedTests {
			if testNameMatchesOperation(testName, op) {
				matched[testName] = true
			}
		}
		tests := sortedKeys(matched)
		opTests[op] = tests
		if len(tests) == 0 {
			problems = append(problems, fmt.Sprintf("uncovered operation %s: no passing test", op))
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return summary, opTests, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return summary, opTests, nil
}

func parseCaseTestName(testName string) (string, bool) {
	if !strings.HasPrefix(testName, "Test") {
		return "", false
	}
	rest := strings.TrimPrefix(testName, "Test")
	prefix := ""
	switch {
	case strings.HasPrefix(rest, "CORE"):
		prefix = "CORE"
		rest = rest[len("CORE"):]
	case strings.HasPrefix(rest, "RES"):
		prefix = "RES"
		rest = rest[len("RES"):]
	default:
		return "", false
	}
	if len(rest) != 3 {
		return "", false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return prefix + "-" + rest, true
}

func testNameMatchesOperation(testName, op string) bool {
	expected := operationTokens(op)
	if len(expected) == 0 {
		return false
	}
	testWords := map[string]bool{}
	for _, word := range identifierWords(testName) {
		testWords[stemWord(word)] = true
	}
	for _, token := range expected {
		if !testWords[stemWord(token)] {
			return false
		}
	}
	return true
}

func operationTokens(op string) []string {
	if strings.HasPrefix(op, "client.") {
		op = strings.TrimPrefix(op, "client.")
	}
	fields := strings.FieldsFunc(op, func(r rune) bool { return r == '.' || r == '_' })
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if field != "" {
			out = append(out, strings.ToLower(field))
		}
	}
	return out
}

func identifierWords(name string) []string {
	var words []string
	var current []rune
	runes := []rune(name)
	flush := func() {
		if len(current) > 0 {
			words = append(words, string(current))
			current = current[:0]
		}
	}
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && len(current) > 0 {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		current = append(current, unicode.ToLower(r))
	}
	flush()
	return words
}

func stemWord(word string) string {
	if len(word) > 4 && strings.HasSuffix(word, "ies") {
		return word[:len(word)-3] + "y"
	}
	if len(word) > 3 && strings.HasSuffix(word, "s") && !strings.HasSuffix(word, "ss") {
		return strings.TrimSuffix(word, "s")
	}
	return word
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func formatReport(inv parityInventory, symbols map[string]string, opTests map[string][]string) string {
	var b strings.Builder
	b.WriteString("GIST GO SDK PARITY REPORT\n")
	fmt.Fprintf(&b, "OPERATIONS (%d/%d)\n", len(inv.Operations), len(inv.Operations))
	for _, op := range inv.Operations {
		tests := append([]string(nil), opTests[op]...)
		sort.Strings(tests)
		fmt.Fprintf(&b, "%s | go=%s | tests=%s\n", op, symbols[op], strings.Join(tests, ","))
	}
	fmt.Fprintf(&b, "CASES (%d/%d)\n", len(inv.Cases), len(inv.Cases))
	for _, caseID := range inv.Cases {
		if description, ok := inv.ApprovedDivergences[caseID]; ok {
			fmt.Fprintf(&b, "%s | test=%s | pass | approved divergence: %s\n", caseID, caseTestName(caseID), description)
		} else {
			fmt.Fprintf(&b, "%s | test=%s | pass\n", caseID, caseTestName(caseID))
		}
	}
	b.WriteString("APPROVED DIVERGENCES\n")
	for _, caseID := range inv.Cases {
		if description, ok := inv.ApprovedDivergences[caseID]; ok {
			fmt.Fprintf(&b, "%s: %s\n", caseID, description)
		}
	}
	fmt.Fprintf(&b, "SUMMARY: operations=%d/%d; cases=%d/%d; approved_divergences=%d\n",
		len(inv.Operations), len(inv.Operations), len(inv.Cases), len(inv.Cases), len(inv.ApprovedDivergences))
	b.WriteString("PARITY OK\n")
	return b.String()
}
