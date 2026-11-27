---
title: "Pointers & Nil"
description: "Address-of and dereference, pointer receivers, nil pointers, nil maps, and nil slices — without the fear."
order: 6
level: beginner
tags: ["pointers", "nil", "memory"]
module: "06-pointers-and-nil"
outcomes:
  - "Take an address with `&` and read or write through it with `*`"
  - "Explain why a value parameter cannot mutate the caller's value"
  - "Write nil-safe methods and helpers"
  - "Distinguish nil pointers, nil maps, and nil slices"
---

Topic 05 used pointer receivers without dwelling on the pointers themselves.
This topic does that: what an address is, how to use it, what `nil` means for
each reference type, and how to avoid the panics that give pointers a bad name.

## The big picture

A variable holds a value. A pointer holds the *address* of a value. Passing a
value copies it; passing a pointer lets the callee reach the original. `nil` is
the zero value of pointers, slices, maps, channels, functions, and interfaces —
it means "no value yet", and what you may safely do with it depends on the type.

The example compares a broken increment with a working one, then explores nil
in settings, maps, and slices.

## Learn

1. [Pointers](https://go.dev/tour/moretypes/1) — `&x` gives the address of `x`;
   `*p` reads or writes the value at that address.
2. [Pointers vs values](https://go.dev/doc/effective_go#pointers_vs_values) —
   when to pass a value and when to pass a pointer.
3. [Nil values](https://go.dev/ref/spec#Nil_values) — the zero value of a
   pointer is `nil`; dereferencing it panics.
4. [Introduction to Slices](https://go.dev/blog/slices-intro) — why a nil slice
   can be appended to but a nil map cannot be written to.

## Understand

**Address and dereference.**

```go
n := 10
p := &n    // p holds the address of n
*p = 20    // write through the pointer
fmt.Println(n) // 20
```

In a declaration, `*int` means "pointer to int". In an expression, `*p` means
"the value at p". These are two different uses of the same symbol.

**Why the broken increment fails.**

```go
func brokenIncrement(n int) int { return n + 1 } // n is a copy
func increment(n *int)      { *n++ }  // reaches the original
```

Go has no reference parameters. A pointer is how you pass the *location* of a
value so a function can change it.

**Pointers to structs.** Go dereferences automatically for field access:

```go
s := DefaultSettings() // *Settings
s.Theme = "light"      // shorthand for (*s).Theme = "light"
```

`DefaultSettings` returns `&Settings{...}`. Taking the address of a literal is
safe: Go keeps the value alive as long as the pointer exists, moving it to the
heap when needed. You do not manage that yourself.

**`nil` pointers.** `var missing *int` is nil. Comparing it to `nil` is fine;
reading `*missing` is not — it panics. That is why `increment` checks `n == nil`
and why `Describe` checks its receiver:

```go
func (s *Settings) Describe() string {
	if s == nil {
		return "<nil settings>"
	}
	// ...
}
```

Calling a method on a nil pointer is legal. The method just has to handle it.
`Apply` goes further and returns an `error` instead of panicking when passed
nil.

**`nil` maps and slices.** Reading a nil map returns the zero value, but
writing panics:

```go
var counts map[string]int
fmt.Println(counts["go"]) // 0 — safe
counts["go"]++            // panic: assignment to entry in nil map
```

`ensureMap` replaces a nil map with a fresh one and leaves an existing map
alone. A nil slice is gentler: `len` is zero and `append` allocates storage for
you. That is why `var words []string; words = append(words, "go")` works.

Common confusions:

- **"Does `*` mean multiply?"** In an expression, `*` before a pointer means
  dereference; between two numbers it means multiply. Context decides.
- **"Can I do pointer arithmetic?"** No. Go pointers are safe: no adding
  offsets, no casting to integers.
- **"Is a pointer to a struct the struct?"** No. It is an address. Field access
  looks the same because Go inserts the dereference for you.
- **"Is nil the same as zero?"** For a pointer, nil *is* its zero value. For a
  slice, nil and `[]string{}` are different values that behave alike for `len`
  and `range`.

## Practice

Work in `06-pointers-and-nil/`.

1. **Run it.** `go run .` shows a broken and a working increment, then the nil
   experiments.
2. **Swap two values.** Write `swap(a, b *int)` and a test proving both values
   change.
3. **Try a pointer to a pointer.** Write `setToZero(pp **int)` that sets the
   pointed-to int to zero. Test it with `&p`.
4. **Make a nil-safe counter.** Write `Add(counts map[string]int, key string)
   map[string]int` that creates the map if needed and returns it. Test it with a
   nil map.
5. **See the panic, safely.** Remove the nil check in `increment` and call
   `increment(nil)` in a throwaway test. Read the panic, then restore the file.
6. **Inspect an address.** Print `p` and `&n` and confirm they match; use
   `assert.Same` in a test to check pointer identity.
7. **Look under the hood.** Run `go build -gcflags='-m' .` and find the line
   saying the value in `DefaultSettings` escapes to the heap. That is Go's
   escape analysis, not something you request.
8. **Clone a settings value.** Write `(s *Settings) Clone() *Settings` that
   returns a pointer to a copy, and test that changing the clone leaves the
   original alone.

Hints: `go doc builtin.new`; `go test -run TestNilSettings ./...`; `go vet ./...`
usually catches suspicious pointer use.

## Checkpoint

- [ ] I can explain `&x` and `*p` in my own words.
- [ ] I know why `brokenIncrement` cannot change its argument.
- [ ] I can call a method on a nil pointer safely by checking the receiver.
- [ ] I can append to a nil slice and explain why writing to a nil map panics.
- [ ] I know returning `&Settings{...}` from a function is safe.
- [ ] `go test ./...` passes in this folder.

## Go further

- [A Tour of Go — Pointers](https://go.dev/tour/moretypes/1)
- [Effective Go — Pointers vs values](https://go.dev/doc/effective_go#pointers_vs_values)
- [Go Spec — Nil values](https://go.dev/ref/spec#Nil_values)
- Code for this topic: [06-pointers-and-nil on GitHub](https://github.com/mahabubone/golang-journey/tree/main/06-pointers-and-nil)
