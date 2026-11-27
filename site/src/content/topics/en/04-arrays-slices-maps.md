---
title: "Arrays, Slices & Maps"
description: "Fixed arrays, growable slices, shared backing storage, and key-value maps — with a word-frequency analyzer."
order: 4
level: beginner
tags: ["slices", "maps", "arrays"]
module: "04-arrays-slices-maps"
outcomes:
  - "Explain the difference between an array and a slice"
  - "Use `len`, `cap`, `append`, `copy`, and slice expressions"
  - "Read and write maps, including the comma-ok lookup"
  - "Spot when two slices share the same backing array"
---

So far our data has been single values. Now we collect them. Go has three
closely related tools: arrays for a fixed count, slices for a growable sequence,
and maps for key-value lookup. This topic builds a word-frequency analyzer that
uses all three.

## The big picture

An array's length is part of its type, so it cannot grow. A slice is a small
descriptor — a pointer to an array, a length, and a capacity — that can grow
with `append`. A map stores pairs and gives you O(1)-style lookup by key.

Understanding which of these share storage is the main practical skill here.
It explains why changing one slice sometimes changes another, and why passing
an array to a function does not change the caller's copy.

## Learn

Read these with the code open:

1. [Arrays](https://go.dev/tour/moretypes/3) — `[3]int` is a fixed-size value;
   the length is part of the type.
2. [Slices](https://go.dev/tour/moretypes/4) — `[]int` describes a stretch of
   an underlying array; it has `len` and `cap`.
3. [Slice length and capacity](https://go.dev/tour/moretypes/5) — `make([]int,
   len, cap)`, `append`, and why you must use the returned slice.
4. [Range](https://go.dev/tour/moretypes/6) — `for i, v := range slice` and
   `for k, v := range map`.
5. [Maps](https://go.dev/tour/moretypes/7) and
   [Maps continued](https://go.dev/tour/moretypes/8) — literals, `make`,
   zero values, and the comma-ok idiom.
6. [Introduction to Slices](https://go.dev/blog/slices-intro) and
   [Go Slices: usage and internals](https://go.dev/blog/slices) — the mental
   model behind backing arrays.
7. [Go maps in action](https://go.dev/blog/maps) — why map iteration order is
   deliberately unspecified.

## Understand

**Arrays are values.** `[3]int{1, 2, 3}` is three integers, and passing it to a
function copies all of them:

```go
func modifyArray(a [3]int) { a[0] = 99 }

arr := [3]int{1, 2, 3}
modifyArray(arr)
// arr is still [1 2 3]
```

**Slices are descriptors.** `modifySlice` receives a copy of the descriptor,
but the descriptor points at the same backing array:

```go
func modifySlice(s []int) { s[0] = 99 }

s := []int{1, 2, 3}
modifySlice(s)
// s is now [99 2 3]
```

A slice expression shares storage too:

```go
w := window(s, 1, 3) // s[1:3] -> [2, 3]
w[0] = 77            // s becomes [99, 77, 3]
```

`append` either fits in the existing capacity or allocates a bigger array.
Since the returned slice may point somewhere new, always use it:

```go
appended = append(base, more...) // correct
// append(base, more...)         // compile error: result unused
```

`copy` is the opposite: it writes into a separately allocated slice, so later
changes to one do not affect the other. That is what `appendAndCopy` shows.

**Nil vs empty.** `var s []int` is nil: length and capacity are zero and there
is no backing array. `[]int{}` and `strings.Fields("")` are empty but non-nil.
They behave the same for `len` and `range`, but `assert.Equal` tells them apart
— our first test originally failed on exactly that.

**Maps.** `countWords` uses a map as a counter:

```go
counts := make(map[string]int, len(words))
for _, w := range words {
	counts[w]++
}
```

Reading a missing key yields the zero value (`0` for `int`), which is why `++`
works on the first occurrence. When zero could also be a real value, use the
comma-ok form:

```go
n, ok := lookup(counts, "missing") // 0, false
```

A nil map can be read but not written to — create one with `make` or a literal
before assigning. Map iteration order is random by design, so `topWords` turns
the map into a slice of pairs and sorts it. The tie-break on `word` keeps
output stable when two words have the same count.

Common confusions:

- **"Is a slice an array?"** No. It is a view over an array: pointer, length,
  capacity. Arrays are values; slices are descriptors.
- **"Why didn't my `append` stick?"** You ignored the returned slice. When a
  new backing array is allocated, only the return value points to it.
- **"Why is map output in a different order each run?"** Iteration order is
  intentionally unspecified. Sort the keys or the pairs if you need a stable
  order.
- **"Is `map[string]int{}` the same as `var m map[string]int`?"** The first is
  initialized and writable; the second is nil and panics on assignment.

## Practice

Work in `04-arrays-slices-maps/`.

1. **Run it.** `go run .` prints the words, the top three, and four storage
   experiments.
2. **Predict the ranking.** Change `text` to a sentence with your name twice,
   predict the top three, then run it.
3. **Delete from a map.** Write `deleteWord(counts map[string]int, word string)`
   and test that the key disappears.
4. **List the keys.** Write `uniqueWords(counts map[string]int) []string` and
   test it with `assert.ElementsMatch` (order should not matter).
5. **Grow with capacity.** In `main`, append numbers one at a time to a slice
   and print `len` and `cap` after each step. Watch when capacity jumps.
6. **Prove aliasing.** Add a test where a slice from `window(s, 0, 2)` is
   changed and the original `s` reflects it.
7. **Break it safely.** Replace `appended = append(base, more...)` with a bare
   `append(base, more...)` and read the compiler error. Then restore it.
8. **Think before panicking.** Predict what happens if you write to a nil map,
   then try it in a tiny throwaway test and restore the file.

Hints: `go doc builtin.append`, `go doc builtin.copy`, and `go doc builtin.make`
are readable local references; `go test -run TestTopWords ./...` runs one test.

## Checkpoint

- [ ] I can explain why `modifyArray` changes nothing but `modifySlice` does.
- [ ] I know why the returned value of `append` matters.
- [ ] I can distinguish a nil slice from an empty one.
- [ ] I use the comma-ok form to check for a missing map key.
- [ ] I know why map iteration order cannot be relied on.
- [ ] `go test ./...` passes in this folder.

## Go further

- [A Tour of Go — More types](https://go.dev/tour/moretypes/3)
- [Go Slices: usage and internals](https://go.dev/blog/slices)
- [Go maps in action](https://go.dev/blog/maps)
- Code for this topic: [04-arrays-slices-maps on GitHub](https://github.com/mahabubone/golang-journey/tree/main/04-arrays-slices-maps)
