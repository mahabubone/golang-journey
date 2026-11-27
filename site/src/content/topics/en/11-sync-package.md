---
title: "The sync Package"
description: "WaitGroup, Mutex, RWMutex, and Once — coordinate goroutines and fix data races."
order: 11
level: intermediate
tags: ["sync", "concurrency", "race"]
module: "11-sync-package"
outcomes:
  - "Wait for goroutines with `sync.WaitGroup`"
  - "Protect shared state with `Mutex` and `RWMutex`"
  - "Run setup exactly once with `sync.Once`"
  - "Find data races with `go test -race`"
---

Topic 10 moved values between goroutines through channels, so each value had
one owner. Sometimes several goroutines genuinely share state. `sync` provides
the tools for that: waiting, mutual exclusion, and one-time setup.

## The big picture

A **data race** happens when two goroutines access the same variable
concurrently and at least one writes it. The result is undefined. In this
module, 1000 goroutines increment `UnsafeCounter` and the program printed `971`
instead of `1000` — three increments were lost because `value++` is a
read-modify-write sequence.

`sync.WaitGroup` waits for a group of goroutines. `sync.Mutex` gives exclusive
access. `sync.RWMutex` allows many readers or one writer. `sync.Once` guarantees
a function runs once.

## Learn

1. [`sync` package](https://pkg.go.dev/sync) — `WaitGroup`, `Mutex`, `RWMutex`,
   `Once`, and more.
2. [`WaitGroup`](https://pkg.go.dev/sync#WaitGroup) — `Add`, `Done`, `Wait`.
3. [`RWMutex`](https://pkg.go.dev/sync#RWMutex) — `RLock` for readers, `Lock`
   for writers.
4. [`Once`](https://pkg.go.dev/sync#Once) — `Do` runs its function once.
5. [Race detector](https://go.dev/blog/race-detector) — how `-race` finds
   unsynchronized access.
6. [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency) —
   choosing between channels and locks.

## Understand

**Waiting.** `parallel` starts `n` goroutines and blocks until all finish:

```go
var wg sync.WaitGroup
wg.Add(n)

for i := 0; i < n; i++ {
	go func(i int) {
		defer wg.Done()
		work(i)
	}(i)
}

wg.Wait()
```

`Add` happens before the goroutines start, `Done` is deferred so it runs even
if `work` panics, and the loop variable is passed as an argument — otherwise
every closure could see the final value of `i`.

**Mutual exclusion.** `Counter` serializes every access:

```go
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}
```

`value++` reads, adds, and writes. Two goroutines doing that at once can both
read `5` and both write `6` — one increment disappears. A mutex makes the whole
sequence atomic with respect to other locked access. Notice that `Value()` also
locks: an unlocked reader racing with a locked writer is still a data race.

**Readers and writers.** `Registry` uses `RWMutex`:

```go
func (r *Registry) Get(key string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.items[key]
	return value, ok
}
```

Many `Get` calls can proceed together; `Set` takes `Lock` and gets exclusive
access. `Snapshot` holds `RLock` while copying the map, then returns a plain map
the caller may use without holding a lock. It is not automatically better than
`Mutex` — use it when reads clearly dominate.

**One-time setup.** `InitOnce.Get` calls `once.Do` on every invocation, but the
function inside runs only once:

```go
func (i *InitOnce) Get() string {
	i.once.Do(func() {
		i.value = "ready"
		i.calls++
	})
	return i.value
}
```

Even 50 concurrent callers produce `calls == 1`. There is no `Reset`: if you
need a fresh cycle, create a new `Once`.

**The race detector.** `go test -race ./...` instruments memory accesses and
reports races. Our safe tests pass. To see the detector work, add a test that
calls `UnsafeCounter.Inc` from several goroutines — it will report a race at
`c.value++`. Remove that experiment afterward so the module stays green.

**Channels or locks?** Pass a value down a channel when one goroutine owns it.
Use a mutex when several goroutines need to read or update the same state. Do
not copy a struct containing a `sync.Mutex` after first use — the copy would
have a different lock and the original's protection would be lost.

Common confusions:

- **"Do I need to lock reads too?"** Yes, if a writer can run at the same time.
- **"Why `defer mu.Unlock()`?"** It unlocks on every return path, including a
  panic in the critical section.
- **"Is `RWMutex` always faster?"** No. It helps only when readers greatly
  outnumber writers.
- **"Can I reuse a `Once`?"** No. It is one-shot by design; make a new one.

## Practice

Work in `11-sync-package/`.

1. **Run it.** `go run .` shows the racy counter (often under 1000), the safe
   counter (1000), the registry, and the once result.
2. **Meet the race detector.** Write a temporary test that increments
   `UnsafeCounter` in parallel and run `go test -race -run TestUnsafe ./...`.
   Read the report, then delete the test.
3. **Break the safe counter.** Remove the lock from `Counter.Value()`, run
   `go test -race ./...`, and read the failure. Restore it.
4. **Add `Delete`.** Give `Registry` a `Delete(key string)` method using
   `Lock`, and test that the key is gone.
5. **Add `Len`.** Give `Registry` a read-locked `Len() int` and test it after
   parallel writes.
6. **Try to reset `Once`.** Search the docs for `Reset`, confirm there is none,
   and explain why creating a new `InitOnce` is the answer.
7. **Use a channel instead.** Rewrite `Counter` as a goroutine that receives
   increment requests on a channel, with a `Value` method that asks for the
   current number. Test it and compare the two approaches.
8. **Benchmark it.** Add a `BenchmarkCounter` using `testing.B` that performs
   N increments, and run `go test -bench . ./...`. Compare locked and unlocked
   variants (the unlocked one only with `-race` off).

Hints: `go doc sync.WaitGroup`; `go test -race ./...` is the single most useful
command in concurrency work; `go test -run TestCounterParallel ./...` runs one test.

## Checkpoint

- [ ] I can explain why the unsafe counter lost increments.
- [ ] I can use `WaitGroup` to wait for a group of goroutines.
- [ ] I lock both reads and writes when state is shared.
- [ ] I know when `RWMutex` is appropriate and how `Snapshot` avoids holding a lock.
- [ ] I can explain what `sync.Once` guarantees.
- [ ] `go test ./...` and `go test -race ./...` pass in this folder.

## Go further

- [`sync` package](https://pkg.go.dev/sync)
- [Race detector](https://go.dev/blog/race-detector)
- [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency)
- Code for this topic: [11-sync-package on GitHub](https://github.com/mahabubone/golang-journey/tree/main/11-sync-package)
