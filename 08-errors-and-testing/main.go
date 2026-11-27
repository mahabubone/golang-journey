// Package main explores error values, wrapping, inspection, and error testing.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Sentinel errors let callers check a specific failure reason with errors.Is.
var (
	ErrEmptyInput    = errors.New("empty input")
	ErrInvalidFormat = errors.New("invalid format")
	ErrInvalidNumber = errors.New("invalid number")
)

// ParseError is a custom error carrying the input that failed.
type ParseError struct {
	Input  string
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("cannot parse %q: %s", e.Input, e.Reason)
}

// Unwrap links a ParseError to a sentinel so errors.Is can find it.
func (e *ParseError) Unwrap() error {
	return ErrInvalidFormat
}

// parsePort parses a "name=port" line. Each failure has a specific error.
func parsePort(line string) (string, int, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", 0, ErrEmptyInput
	}

	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("%w: expected name=port, got %q", ErrInvalidFormat, line)
	}

	name := strings.TrimSpace(parts[0])
	port, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return "", 0, &ParseError{Input: line, Reason: "port is not an integer"}
	}

	if port < 1 || port > 65535 {
		return "", 0, fmt.Errorf("%w: %d is out of range", ErrInvalidNumber, port)
	}

	return name, port, nil
}

// parseAll adds context to any error from parsePort, preserving the original
// reason through %w.
func parseAll(lines []string) (map[string]int, error) {
	ports := make(map[string]int, len(lines))

	for i, line := range lines {
		name, port, err := parsePort(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		ports[name] = port
	}

	return ports, nil
}

// classify uses errors.Is to recognize wrapped sentinel errors.
func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ErrEmptyInput):
		return "nothing to parse"
	case errors.Is(err, ErrInvalidNumber):
		return "bad number"
	case errors.Is(err, ErrInvalidFormat):
		return "bad format"
	default:
		return "unknown error"
	}
}

// badInput uses errors.As to reach a custom error type inside a chain.
func badInput(err error) string {
	var pe *ParseError
	if errors.As(err, &pe) {
		return pe.Input
	}

	return ""
}

func main() {
	lines := []string{"http=80", "db=5432", "", "broken", "web=abc", "api=70000"}

	for _, line := range lines {
		name, port, err := parsePort(line)
		if err != nil {
			fmt.Printf("%-12q -> %-16s | input=%q\n", line, classify(err), badInput(err))
			continue
		}

		fmt.Printf("%-12q -> %s=%d\n", line, name, port)
	}

	all, err := parseAll([]string{"http=80", "db=5432"})
	fmt.Printf("all=%v err=%v\n", all, err)

	_, err = parseAll([]string{"http=80", "web=abc"})
	fmt.Printf("wrapped err=%v | classify=%s | Is(ErrInvalidFormat)=%t\n",
		err, classify(err), errors.Is(err, ErrInvalidFormat))
}
