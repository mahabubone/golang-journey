---
title: "Functions Deep Dive"
description: "Multiple and named returns, variadic arguments, function values, closures, defer, and recursion."
order: 3
level: beginner
tags: ["functions", "closures", "defer"]
module: "03-functions-deep-dive"
outcomes:
  - "Return more than one value and check the second one"
  - "Write a variadic function and a function that takes another function"
  - "Explain what a closure captures and why counters stay independent"
  - "Use `defer` and predict the order of deferred calls"
---

Topic 01 introduced one small function. Functions are Go's main tool for
splitting work, and they have several features that look odd until you see them
in use. This topic gathers them into one small toolkit.

## The big picture

A function can return more than one value, accept an unknown number of
arguments, be stored in a variable, capture variables from its surroundings,
schedule work for later, and even call itself. None of these are separate
languages — they are all the same `func`, used in different ways.

The example is a tiny function toolkit that prints arithmetic results, a
counter, and a deferred message.

## Learn

Read these alongside the code:

1. [Functions continued — multiple results](https://go.dev/tour/basics/6) —
   `(quotient int, ok bool)` returns two values; assign both with `q, ok :=`.
2. [Named result parameters](https://go.dev/ref/spec#Function_definitions) —
   results can be named in the signature, and a bare `return` sends back their
   current values.
3. [Variadic functions](https://go.dev/ref/spec#Function_definitions) — `...int`
   collects any number of arguments into a slice inside the function.
4. [Function values](https://go.dev/tour/moretypes/9) — functions are values;
   you can pass one to another function.
5. [Function closures](https://go.dev/tour/moretypes/10) — a function literal
   can refer to variables from the scope where it was created.
6. [`defer`](https://go.dev/tour/flowcontrol/8) and
   [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover) —
   deferred calls run when the surrounding function returns, in reverse order.
7. [Recursion](https://go.dev/doc/effective_go) — a function that calls itself
   needs a base case that stops the calls.

## Understand

**Multiple returns.** `divide` returns a value and a success flag:

```go
func divide(a, b int) (quotient int, ok bool) {
	if b == 0 {
		return 0, false
	}

	return a / b, true
}

q, ok := divide(10, 2)
```

The named results are documentation as much as anything: they tell the reader
what each returned value means. Callers must handle `ok` — using `q` when it is
false would mean dividing by zero.

**Named results and the naked return.** `splitSum` uses both:

```go
func splitSum(values ...int) (total int, count int) {
	total = sum(values...)
	count = len(values)
	return
}
```

The bare `return` sends back `total` and `count` as they stand. It is compact,
but a long function can make you hunt for where each result was assigned.
Explicit `return total, count` is usually easier to read. Both behave the same.

**Variadic parameters.** `sum(values ...int)` can be called as `sum()`,
`sum(7)`, or `sum(1, 2, 3, 4)`. Inside, `values` is a normal `[]int`, so `range`
and `len` work as expected. Spreading a slice back in uses `sum(numbers...)` —
the ellipsis on the call side means "pass these elements individually".

**Function values.** `operation` is a named type for `func(int, int) int`:

```go
type operation func(int, int) int

func apply(op operation, a, b int) int {
	return op(a, b)
}

apply(add, 3, 4)
apply(multiply, 6, 7)
```

`add` is passed as a value, not called. `apply` decides *when* to call it. This
is the same idea behind callbacks and HTTP handlers later on.

**Closures.** `newCounter` returns a function that keeps using `n`:

```go
func newCounter() func() int {
	n := 0

	return func() int {
		n++
		return n
	}
}

next := newCounter()
fmt.Println(next(), next(), next()) // 1 2 3
```

`n` stays alive after `newCounter` returns because the inner function still
refers to it. Two calls to `newCounter` create two independent `n` variables —
the test checks exactly that. A closure captures the **variable**, not a copy of
its value at that moment.

**`defer`.** `defer f()` runs `f` when the current function returns, not when
the line is reached. In `main`, `defer trace("main")()` has two steps:
`trace("main")` runs immediately and prints `enter`, then the returned function
is deferred and prints `leave` at the end. The test `deferOrder` shows the
stack behavior:

```go
defer func() { order = append(order, "first") }()
defer func() { order = append(order, "second") }()
// result: ["second", "first"]
```

Last deferred, first run. Arguments to a deferred call are evaluated right
away, which is why `defer fmt.Println(x)` prints the value of `x` at the point
of the `defer`, not at return time.

**Recursion.** `factorial(n)` calls `factorial(n-1)` until `n <= 1`. That
condition is the base case. Without one, the calls never stop.

Common confusions:

- **"Does a naked `return` return nothing?"** No — with named results it
  returns their current values. Without named results, `return` alone is a
  compile error.
- **"Is `...int` the same as `[]int`?"** At the call site they differ: `sum(s)`
  passes one slice (wrong here), `sum(s...)` spreads it. Inside the function,
  `values` is just a slice.
- **"Does a closure copy the variable?"** No. It keeps a reference to the
  variable, so later changes are visible.
- **"Does `defer` run the function now?"** The deferred *call* runs at return;
  its arguments and any function-call expression used to produce it are
  evaluated now.

## Practice

Work in `03-functions-deep-dive/`.

1. **Run it.** `go run .` prints the toolkit and ends with `leave main`.
2. **Add recursion.** Write `power(base, exp int) int` recursively, then add a
   table-driven test (0 exponent, exponent 1, larger exponent).
3. **Write a variadic helper.** `max(values ...int) int` should return the
   largest value, or `0` for no arguments. Test both cases.
4. **Write another closure.** `newAdder(base int) func(int) int` returns a
   function that adds `base` to its argument. Test that two adders keep
   different bases.
5. **Make returns explicit.** In `splitSum`, replace the naked `return` with
   `return total, count`. Confirm the test still passes.
6. **Predict deferred order.** Add two more `defer` lines to `deferOrder` and
   predict the output *before* running the test. Then check.
7. **Break it safely.** In `newCounter`, change `n++` to `n += 2`, run the
   tests, read the failure, then restore it. Do not remove the base case of a
   recursive function and run it — that would recurse until the stack breaks.

Hints: `go test -run TestCounter ./...` runs one test; `go test -v ./...` shows
subtests; `go doc builtin.append` and `go doc fmt` are useful local references.

## Checkpoint

- [ ] I can return two values and check the second one before using the first.
- [ ] I can call a variadic function both with individual values and with `slice...`.
- [ ] I can explain why two counters from `newCounter` do not share state.
- [ ] I can predict the order of two deferred calls.
- [ ] I can write a recursive function with a base case.
- [ ] `go test ./...` passes in this folder.

## Go further

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Tour — Function values and closures](https://go.dev/tour/moretypes/9)
- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- Code for this topic: [03-functions-deep-dive on GitHub](https://github.com/mahabubone/golang-journey/tree/main/03-functions-deep-dive)
