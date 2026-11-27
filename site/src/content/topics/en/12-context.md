---
title: "Context"
description: "Cancel work with WithCancel, bound it with timeouts and deadlines, and pass request-scoped values."
order: 12
level: intermediate
tags: ["context", "cancellation", "concurrency"]
module: "12-context"
outcomes:
  - "Pass a `context.Context` through functions that can block"
  - "Cancel work with `WithCancel` and detect it via `Done()` and `Err()`"
  - "Bound work with `WithTimeout` and `WithDeadline`"
  - "Store request-scoped values under a private key type"
---

Topic 11 protected shared state with locks. Topic 12 answers a different
question: how do you tell a chain of goroutines to stop? `context.Context` is
the standard answer, and it also carries request-scoped values.

## The big picture

A context carries a cancellation signal, an optional deadline, and a few
values. You create a root with `context.Background()`, derive children with
`WithCancel`, `WithTimeout`, or `WithDeadline`, and pass the context as the
first argument to anything that may block. When the parent is canceled, every
child is canceled too.

The example runs a small job pipeline in three ways: to completion, canceled,
and timed out.

## Learn

1. [`context.Context`](https://pkg.go.dev/context#Context) — the four methods:
   `Deadline`, `Done`, `Err`, and `Value`.
2. [`context` package](https://pkg.go.dev/context) — roots, derivation, and
   cancellation semantics.
3. [`WithCancel`](https://pkg.go.dev/context#WithCancel) — get a context and a
   function that cancels it.
4. [`WithTimeout`](https://pkg.go.dev/context#WithTimeout) and
   [`WithDeadline`](https://pkg.go.dev/context#WithDeadline) — time-based
   cancellation.
5. [`WithValue`](https://pkg.go.dev/context#WithValue) — request-scoped data with
   a type-safe key.
6. [Go Concurrency Patterns: Context](https://go.dev/blog/context) — why the
   API looks the way it does.

## Understand

**The interface.**

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}
```

`Done()` returns a channel that closes when cancellation happens. `Err()`
reports why: `context.Canceled` or `context.DeadlineExceeded`. `Background()`
is the root used when you have no parent; `TODO()` is a placeholder for code
that should eventually take a real context.

**Listening for cancellation.** `worker` checks `Done()` at every blocking
point:

```go
select {
case <-ctx.Done():
	return ctx.Err()
case job, ok := <-jobs:
	// ...
}
```

Canceling a context does not forcibly stop goroutines. It only closes a
channel. Your code must observe that channel and return. In `run`, the feeder,
the worker, and the collector all observe it — otherwise a goroutine could stay
blocked forever.

**Cancel and timeout.**

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

timeoutCtx, stop := context.WithTimeout(ctx, 5*time.Millisecond)
defer stop()
```

Both return a cancel function; call it even on the success path so timers and
internal resources are released. `WithDeadline` uses an explicit time instead
of a duration. Children inherit their parent's cancellation: canceling the
parent closes every descendant's `Done()`.

**Checking the reason.** After `Done()` closes, `ctx.Err()` tells you why:

```go
results, err := run(ctx, delay, jobs...)
if errors.Is(err, context.Canceled) {
	// someone called cancel
}
```

Tests use `assert.ErrorIs` for exactly this, so a deadline error cannot be
mistaken for an explicit cancel.

**Values.** `withUser` stores a value under a private key type:

```go
type userKey struct{}

func withUser(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}
```

Using a private struct type avoids collisions between packages that might both
choose the string key `"user"`. Values are for request-scoped data — a request
ID, a user ID, a trace ID — not for passing optional parameters. For those, use
explicit function arguments.

Common confusions:

- **"Does cancel kill goroutines?"** No. It closes `Done()`; functions must
  check it and return.
- **"Should I call the cancel function even when everything worked?"** Yes.
  `defer cancel()` (or `defer stop()`) is the standard pattern.
- **"Is `WithValue` a replacement for arguments?"** No. It is for data that
  travels with a request across many layers.
- **"Why a private key type?"** To keep unrelated packages from reading or
  overwriting each other's values.
- **"Context in a struct field?"** Avoid it. Pass it as the first parameter of
  functions that need it.

## Practice

Work in `12-context/`.

1. **Run it.** `go run .` prints a completed run, a canceled run, a timed-out
   run, and a value.
2. **Add a deadline demo.** Use `context.WithDeadline` with
   `time.Now().Add(5*time.Millisecond)` and print `ctx.Err()`.
3. **Fan out.** Start two workers with the same context and cancel it; verify
   both stop. Use `WaitGroup` from topic 11 to wait for them.
4. **Return the worker's error.** Have `worker` send its error on a channel and
   make `run` return that error instead of only `ctx.Err()`. Test both cancel
   and completion.
5. **Carry the user.** Call `withUser` before `run`, read `userFrom(ctx)` inside
   `worker`, and include the user in a log line. Test it.
6. **Break it safely.** Remove the `ctx.Done()` case from the final send
   `select` in `worker`, run the timeout test, and explain the possible leak.
   Restore it.
7. **Race check.** Run `go test -race ./...` while cancellation races with
   incoming jobs. The shared channels should keep it clean.
8. **Show key collision.** Store a value under the string key `"user"` in one
   place and read it in another, then switch to a private key type and explain
   why the second version is safer.

Hints: `go doc context`; `go test -run TestTimeoutStopsWork ./...`;
`errors.Is(err, context.Canceled)` is the reliable reason check.

## Checkpoint

- [ ] I pass a context as the first argument to blocking functions.
- [ ] I know that cancellation closes `Done()` and does not kill goroutines.
- [ ] I can create cancel, timeout, and deadline contexts and call their cancel functions.
- [ ] I can distinguish `Canceled` from `DeadlineExceeded` with `errors.Is`.
- [ ] I can store and read a context value using a private key type.
- [ ] `go test ./...` and `go test -race ./...` pass in this folder.

## Go further

- [`context` package](https://pkg.go.dev/context)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency)
- Code for this topic: [12-context on GitHub](https://github.com/mahabubone/golang-journey/tree/main/12-context)
