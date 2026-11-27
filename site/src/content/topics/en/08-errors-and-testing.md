---
title: "Errors & Testing"
description: "Sentinel errors, custom types, %w wrapping, errors.Is/As, and testing failures with testify."
order: 8
level: beginner
tags: ["errors", "testing", "wrapping"]
module: "08-errors-and-testing"
outcomes:
  - "Return errors instead of panicking for expected failures"
  - "Wrap errors with `%w` and preserve the original reason"
  - "Use `errors.Is` and `errors.As` to inspect an error chain"
  - "Test failures with `assert.ErrorIs`, `ErrorAs`, and `ErrorContains`"
---

So far we have returned `bool` or `error` almost as an afterthought. This topic
takes errors seriously: how to name them, how to add context without losing the
original reason, how to inspect them, and how to test that failures fail for the
*right* reason.

## The big picture

An error is just a value implementing `Error() string`. Go returns errors
instead of throwing exceptions for expected failures — bad input, missing
files, failed parsing. Wrapping with `%w` builds a chain: a high-level message
on the outside, the original cause on the inside. `errors.Is` and `errors.As`
let callers search that chain.

The example parses `name=port` lines. Empty input, bad syntax, a non-number,
and an out-of-range port are four distinct, testable failures.

## Learn

1. [Error handling and Go](https://go.dev/blog/error-handling-and-go) — why
   errors are values and how to handle them.
2. [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) —
   `%w`, `errors.Is`, and `errors.As`.
3. [`errors` package](https://pkg.go.dev/errors) — `New`, `Is`, `As`, `Unwrap`.
4. [Effective Go — Errors](https://go.dev/doc/effective_go#errors) — conventions
   for creating and returning errors.
5. [Add a test](https://go.dev/doc/tutorial/add-a-test) and
   [`testing` package](https://pkg.go.dev/testing) — table-driven tests and
   subtests.

## Understand

**Errors are values.**

```go
type error interface {
	Error() string
}
```

Any type with that method is an error. `errors.New("empty input")` creates a
simple one. We store three such values as **sentinel errors**:

```go
var (
	ErrEmptyInput    = errors.New("empty input")
	ErrInvalidFormat = errors.New("invalid format")
	ErrInvalidNumber = errors.New("invalid number")
)
```

Callers can compare against these with `errors.Is` even after wrapping. Exported
sentinels are a contract: "this specific thing can go wrong".

**Custom errors carry data.** `ParseError` records the offending input:

```go
type ParseError struct {
	Input  string
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("cannot parse %q: %s", e.Input, e.Reason)
}

func (e *ParseError) Unwrap() error { return ErrInvalidFormat }
```

`Unwrap` connects the custom type to a sentinel, so it joins the error chain.

**Wrapping adds context.** `parseAll` knows which line failed but not why:

```go
return nil, fmt.Errorf("line %d: %w", i+1, err)
```

`%w` wraps; `%v` would only format the message and break the chain. The result
reads `line 2: cannot parse "web=abc": port is not an integer`, yet
`errors.Is(err, ErrInvalidFormat)` still returns true.

**Inspecting an error chain.**

```go
errors.Is(err, ErrInvalidFormat) // walks the chain by equality
errors.As(err, &pe)              // finds the first *ParseError in the chain

var pe *ParseError
if errors.As(err, &pe) {
	fmt.Println(pe.Input)
}
```

`Is` matches identity, not message text. `As` needs a pointer to a pointer
because it writes the found value through that pointer. `classify` uses `Is`,
while `badInput` uses `As` to retrieve the custom field.

**Errors, not panics.** `parsePort` returns an error for bad input. Panics are
for programmer mistakes or impossible states; callers should not have to
recover from ordinary bad data. This is why `parseAll` can simply check `err`
and return a better message.

**Testing errors.** Assert both *that* it failed and *why*:

```go
assert.ErrorIs(t, err, ErrInvalidFormat)
require.ErrorAs(t, err, &pe)
assert.ErrorContains(t, err, "line 2")
```

`require` stops the test if there is no error, so the following assertions do
not dereference a nil pointer. Table-driven cases keep the four failure modes
honest. `go test -cover ./...` currently reports about 72% coverage — a useful
prompt to ask which paths are untested.

Common confusions:

- **"`%w` or `%v`?** Use `%w` when callers should still be able to use
  `errors.Is`/`As`. Use `%v` only when you intentionally want a plain string.
- **"Does `errors.Is` compare messages?"** No. It compares error identity, or
  asks each wrapper to `Unwrap` and tries again.
- **"Why `&pe` where `pe` is already a pointer?"** `errors.As` writes the found
  pointer into `pe`, so it needs the address of that variable.
- **"Should I panic on invalid input?"** No. Return an error; let the caller
  decide what to do.

## Practice

Work in `08-errors-and-testing/`.

1. **Run it.** `go run .` parses six lines and shows a wrapped error at the end.
2. **Detect duplicates.** Add `ErrDuplicate`, make `parseAll` return it when a
   name appears twice, and test with `assert.ErrorIs`.
3. **Add a CSV parser.** Write `parsePortsCSV(s string)` that splits on commas,
   calls `parsePort` for each part, and wraps errors with the item index.
4. **See the chain break.** Change one `%w` to `%v`, run
   `go test -run TestParseAllWrapsLineNumber`, and watch `ErrorIs` fail. Restore it.
5. **Write a custom error.** Define `RangeError` with `Value`, `Min`, and `Max`
   fields plus `Error()` and `Unwrap()`. Use it for out-of-range ports and test
   it with `ErrorAs`.
6. **Raise coverage.** Add cases until `go test -cover ./...` reports over 90%.
   Say which branches you covered.
7. **Use `t.Helper()`.** Write a helper that calls `t.Helper()` before asserting
   parse results, and use it in two tests so failures point at the caller.
8. **Break it safely.** Make `parsePort` return `nil` for a bad port and run
   the error tests. Read which assertions fail, then restore it.

Hints: `go doc errors.Is`; `go test -v ./...` shows every subtest;
`go test -coverprofile=cover.out ./...` plus `go tool cover -func=cover.out`
shows coverage per function.

## Checkpoint

- [ ] I can return an error for bad input instead of panicking.
- [ ] I know why `%w` preserves the cause and `%v` does not.
- [ ] I can use `errors.Is` and `errors.As` on a wrapped error.
- [ ] I can write a custom error type with `Error()` and `Unwrap()`.
- [ ] I can test that a failure has the expected cause, not just that it failed.
- [ ] `go test ./...` passes in this folder.

## Go further

- [Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [`errors` package](https://pkg.go.dev/errors)
- Code for this topic: [08-errors-and-testing on GitHub](https://github.com/mahabubone/golang-journey/tree/main/08-errors-and-testing)
