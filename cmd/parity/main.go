package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type testRunner func(dir string) (stdout string, stderr string, err error)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "PARITY FAILED: cannot determine module root: %v\n", err)
		os.Exit(1)
	}
	os.Exit(runCLI(os.Args[1:], dir, executeGoTest, os.Stdout, os.Stderr))
}

func runCLI(args []string, dir string, runner testRunner, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		_, _ = fmt.Fprintln(stderr, "usage: parity [path-to-contract.md]")
		return 2
	}
	report, err := runParity(args, dir, runner)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "PARITY FAILED: %s\n", err)
		return 1
	}
	if _, err := fmt.Fprint(stdout, report); err != nil {
		_, _ = fmt.Fprintf(stderr, "cannot write parity report: %v\n", err)
		return 1
	}
	return 0
}

func runParity(args []string, dir string, runner testRunner) (string, error) {
	inv := defaultInventory()
	if err := validateInventory(inv); err != nil {
		return "", fmt.Errorf("invalid local inventory: %w", err)
	}
	if len(args) == 1 {
		contractPath := args[0]
		data, err := os.ReadFile(contractPath)
		if err != nil {
			return "", fmt.Errorf("cannot read contract %s: %w", contractPath, err)
		}
		parsed, err := parseContract(string(data))
		if err != nil {
			return "", err
		}
		if err := compareContract(inv, parsed); err != nil {
			return "", err
		}
	}

	symbols, err := resolveOperations(dir, inv.Operations)
	if err != nil {
		return "", fmt.Errorf("operation API drift:\n%w", err)
	}

	if runner == nil {
		runner = executeGoTest
	}
	testStdout, testStderr, runErr := runner(dir)
	events, parseErr := parseTestEvents(testStdout)

	var problems []string
	if runErr != nil {
		message := fmt.Sprintf("go test failed: %v", runErr)
		if strings.TrimSpace(testStderr) != "" {
			message += "\n" + strings.TrimSpace(testStderr)
		}
		problems = append(problems, message)
	}
	if parseErr != nil {
		problems = append(problems, parseErr.Error())
	}
	if parseErr == nil && runErr != nil && len(events) == 0 && len(problems) > 0 {
		return "", errors.New(strings.Join(problems, "\n"))
	}
	if parseErr == nil {
		_, opTests, evalErr := evaluateTests(inv, events)
		if evalErr != nil {
			problems = append(problems, evalErr.Error())
		} else if len(problems) == 0 {
			return formatReport(inv, symbols, opTests), nil
		}
	}
	if len(problems) > 0 {
		return "", errors.New(strings.Join(problems, "\n"))
	}
	return "", errors.New("no test results")
}

func executeGoTest(dir string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", ".")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout.String(), stderr.String(), fmt.Errorf("go test timed out")
	}
	return stdout.String(), stderr.String(), err
}
