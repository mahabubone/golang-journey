---
title: "Goroutines & Channels"
description: "Start goroutines, pass data through channels, build a pipeline, and use select with timeouts and default."
order: 10
level: beginner
tags: ["goroutines", "channels", "concurrency"]
module: "10-goroutines-and-channels"
outcomes:
  - "Start a goroutine with `go`"
  - "Send, receive, and close channels safely"
  - "Build a pipeline with directional channel types"
  - "Use `select` with a timeout and a non-blocking `default`"
---

So far every statement ran in order. Go's headline feature is doing several
things at once safely. A goroutine is a lightweight unit of work; a channel is
the typed pipe that lets goroutines exchange values without shared memory.

## The big picture

`go f()` starts `f` in a new goroutine and returns immediately. A channel is a
typed conduit: `ch <- value` sends, `<-ch` receives. Unbuffered channels make
sender and receiver meet; buffered ones hold a few values. Closing a channel
tells receivers no more values are coming.

The example builds a small pipeline — generate numbers, square them, sum them —
then explores buffering and `select`.

## Learn

1. [Goroutines](https://go.dev/tour/concurrency/1) — `go f()` runs concurrently;
   the Go runtime manages the threads.
2. [Channels](https://go.dev/tour/concurrency/2) — typed pipes with send and
   receive operators.
3. [Buffered channels](https://go.dev/tour/concurrency/3) — `make(chan int, 2)`
   holds two values before a sender must wait.
4. [Range and close](https://go.dev/tour/concurrency/5) — `for v := range ch`
   ends when the sender closes the channel.
5. [Select](https://go.dev/tour/concurrency/6) — wait on several channel
   operations at once; `default` makes it non-blocking.
6. [Go pipelines](https://go.dev/blog/pipelines) — the pattern used by
   `generate` and `square`.

## Understand

**Starting work.** `go func() { ... }()` launches a goroutine. In `generate`
the goroutine sends each number and then closes the channel:

```go
func generate(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()

	return out
}
```

Because the channel is unbuffered, each send waits until the next stage is
ready to receive. That back-pressure is a feature: the pipeline cannot outrun
its consumer.

**Directional channels.** `square` takes `<-chan int` and returns `<-chan int`:

```go
func square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()

	return out
}
```

Inside the function, `out` is a bidirectional `chan int`, but callers only get
the receive-only view. `trySend` takes `chan<- int` — a send-only view — so it
cannot accidentally receive. The compiler enforces the contract.

**Who closes?** The sender. `generate` closes `out` when it has sent everything;
`square` closes its own `out` when `range in` ends. A receiver never closes a
channel it does not own, and sending after a close panics.

**Collecting.** `collect` and `sum` drain a channel with `range`. The loop ends
only because upstream closed it. Forget the `close` and the loop waits forever.

**Buffering.** `make(chan int, 2)` lets two sends complete with no receiver
waiting. Our first version of `buffered` tried to send three values into a
channel of capacity 2 and hit the classic deadlock:

```
fatal error: all goroutines are asleep - deadlock!
```

Fixing it meant demonstrating the real point: two sends fit, and a third would
block until a receiver made room. `trySend` shows the non-blocking alternative:

```go
select {
case ch <- value:
	return true
default:
	return false // channel is full
}
```

**`select`.** It waits for whichever case is ready. `firstValue` listens to two
channels and a timer:

```go
select {
case v := <-a:
	return v, true
case v := <-b:
	return v, true
case <-time.After(50 * time.Millisecond):
	return 0, false
}
```

Without the timer case, an empty channel pair would block forever. With several
ready cases, Go picks one at random — do not rely on ordering.

**Race detector.** `go test -race ./...` instruments the code and reports
unsafe concurrent access. This module passes because each value has a single
owner as it moves through the pipeline. Topic 11 introduces `sync` for the
cases where goroutines really do share state.

Common confusions:

- **"`go f()` or `f()`?"** `f()` runs now and blocks until done. `go f()` starts
  it and the current function keeps going.
- **"Can I receive from a closed channel?"** Yes — you get the zero value and
  `ok == false`, or `range` simply ends. Sending to a closed channel panics.
- **"Is buffered the same as asynchronous?"** Only up to capacity. A full
  buffered channel still blocks the sender.
- **"Does `select` prefer the first case?"** No. Among ready cases it chooses
  randomly, which prevents starvation.

## Practice

Work in `10-goroutines-and-channels/`.

1. **Run it.** `go run .` prints each stage and the `select` results.
2. **Add a stage.** Write `cube(in <-chan int) <-chan int` and insert it
   between `generate` and `sum`. Test the new pipeline result.
3. **Merge two channels.** Write `merge(a, b <-chan int) <-chan int` using
   `select` and close its output when both inputs are drained. Test the count.
4. **Shorten the timeout.** Change `firstValue` to 10 ms and verify the timeout
   case still wins on empty channels.
5. **See a deadlock.** In a throwaway program, send on an unbuffered channel
   with no receiver. Read the runtime error, then delete the program.
6. **Feel capacity.** Make a channel of capacity 1, send one value, then use
   `trySend` for a second. Which branch runs?
7. **Meet the race detector.** Add a shared `total` incremented by two
   goroutines and run `go test -race ./...`. Read the report and remove the
   experiment. Topic 11 fixes this with `sync`.
8. **Forget to close.** Predict what happens if `generate` does not close
   `out`. Explain why `collect` never returns, then restore the `close`.

Hints: `go doc sync` is next topic's territory; `go test -race ./...` is the
best concurrency debugging tool; `go test -run TestPipeline ./...` runs one test.

## Checkpoint

- [ ] I can start a goroutine and explain why `main` must still wait for it.
- [ ] I can send, receive, and close a channel without panicking.
- [ ] I can explain why the sender closes a channel.
- [ ] I can build a two-stage pipeline with directional types.
- [ ] I can use `select` with a timeout and with `default`.
- [ ] `go test ./...` and `go test -race ./...` pass in this folder.

## Go further

- [A Tour of Go — Concurrency](https://go.dev/tour/concurrency/1)
- [Go pipelines](https://go.dev/blog/pipelines)
- [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency)
- Code for this topic: [10-goroutines-and-channels on GitHub](https://github.com/mahabubone/golang-journey/tree/main/10-goroutines-and-channels)
