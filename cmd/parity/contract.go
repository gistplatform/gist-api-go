package main

import (
	"fmt"
	"regexp"
	"strings"
)

var contractCasePattern = regexp.MustCompile(`^(CORE|RES)-\d{3}$`)

type contractInventory struct {
	Operations []string
	Cases      []string
}

func parseContract(text string) (contractInventory, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	operationStart := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "## Operation inventory" {
			operationStart = i
			break
		}
	}
	if operationStart == -1 {
		return contractInventory{}, fmt.Errorf("contract is missing the '## Operation inventory' section")
	}

	var operations []string
	for i := operationStart + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "## ") {
			break
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 2 {
			continue
		}
		first := strings.TrimSpace(cells[1])
		if first == "" || first == "Operation" || onlyTableMarkup(first) {
			continue
		}
		operations = append(operations, first)
	}
	if len(operations) == 0 {
		return contractInventory{}, fmt.Errorf("contract operation inventory has no entries")
	}
	if dup := duplicates(operations); len(dup) > 0 {
		return contractInventory{}, fmt.Errorf("duplicate contract operations: %s", strings.Join(dup, ", "))
	}

	var cases []string
	for _, line := range lines {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 2 {
			continue
		}
		first := strings.TrimSpace(cells[1])
		if !strings.HasPrefix(first, "CORE-") && !strings.HasPrefix(first, "RES-") {
			continue
		}
		if !contractCasePattern.MatchString(first) {
			return contractInventory{}, fmt.Errorf("invalid contract case ID: %q", first)
		}
		cases = append(cases, first)
	}
	if len(cases) == 0 {
		return contractInventory{}, fmt.Errorf("contract named behavioural cases have no entries")
	}
	if dup := duplicates(cases); len(dup) > 0 {
		return contractInventory{}, fmt.Errorf("duplicate contract cases: %s", strings.Join(dup, ", "))
	}
	return contractInventory{Operations: operations, Cases: cases}, nil
}

func onlyTableMarkup(s string) bool {
	for _, r := range s {
		if r != '-' && r != ':' && r != ' ' {
			return false
		}
	}
	return true
}

func compareContract(expected parityInventory, actual contractInventory) error {
	var differences []string
	missingOps, extraOps := diffStrings(expected.Operations, actual.Operations)
	if len(missingOps) > 0 {
		differences = append(differences, fmt.Sprintf("operations missing from contract: %s", strings.Join(missingOps, ", ")))
	}
	if len(extraOps) > 0 {
		differences = append(differences, fmt.Sprintf("operations unexpected in contract: %s", strings.Join(extraOps, ", ")))
	}
	if len(missingOps) == 0 && len(extraOps) == 0 && strings.Join(expected.Operations, ",") != strings.Join(actual.Operations, ",") {
		differences = append(differences, "operation order differs from inventory")
	}
	missingCases, extraCases := diffStrings(expected.Cases, actual.Cases)
	if len(missingCases) > 0 {
		differences = append(differences, fmt.Sprintf("cases missing from contract: %s", strings.Join(missingCases, ", ")))
	}
	if len(extraCases) > 0 {
		differences = append(differences, fmt.Sprintf("cases unexpected in contract: %s", strings.Join(extraCases, ", ")))
	}
	if len(missingCases) == 0 && len(extraCases) == 0 && strings.Join(expected.Cases, ",") != strings.Join(actual.Cases, ",") {
		differences = append(differences, "case order differs from inventory")
	}
	if len(differences) > 0 {
		return fmt.Errorf("contract drift: %s", strings.Join(differences, "; "))
	}
	return nil
}
