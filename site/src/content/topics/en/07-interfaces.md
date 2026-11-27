---
title: "Interfaces"
description: "Implicit satisfaction, interface composition, io.Writer, type assertions, type switches, and the nil-interface gotcha."
order: 7
level: beginner
tags: ["interfaces", "io", "type-assertions"]
module: "07-interfaces"
outcomes:
  - "Define a small interface and let a type satisfy it implicitly"
  - "Compose interfaces and use `io.Writer` and `fmt.Stringer`"
  - "Use a type assertion and a type switch"
  - "Explain why an interface holding a nil pointer is not nil"
---

Methods let a type offer behavior. An interface describes behavior without
naming the type that provides it. This topic turns the shapes from the previous
topics into values that a single function can handle without knowing their
concrete types.

## The big picture

An interface is a set of method signatures. A type satisfies it by having those
methods — there is no `implements` keyword to declare. Small interfaces are the
Go idiom: `io.Writer` has one method, `fmt.Stringer` has one, and bigger ones are
built by combining them.

The example sums areas of different shapes, prints them through `io.Writer`,
inspects concrete types with a type switch, and demonstrates the classic nil
interface trap.

## Learn

1. [Interface types](https://go.dev/ref/spec#Interface_types) — a set of methods
   a type must have to satisfy the interface.
2. [Interfaces in Effective Go](https://go.dev/doc/effective_go#interfaces) —
   why small interfaces work well.
3. [`io.Writer`](https://pkg.go.dev/io#Writer) and
   [`fmt.Stringer`](https://pkg.go.dev/fmt#Stringer) — two one-method interfaces
   used all over the standard library.
4. [Type assertions](https://go.dev/ref/spec#Type_assertions) — `v, ok := x.(T)`
   checks the concrete type without panicking.

## Understand

**Implicit satisfaction.**

```go
type Shape interface {
	Area() float64
}

type Rectangle struct{ Width, Height float64 }
func (r Rectangle) Area() float64 { return r.Width * r.Height }
```

`Rectangle` satisfies `Shape` because it has `Area()`. Nothing connects the two
in writing. The compile-time checks make the relationship explicit for readers:

```go
var (
	_ Shape = Rectangle{}
	_ Shape = Circle{}
	_ Shape = &Triangle{}
)
```

`Triangle` has a pointer receiver, so only `*Triangle` belongs to its method
set. `func (t *Triangle) Area()` does not put `Area` on `Triangle` itself.

**Composition.** `DescribedShape` combines `Shape` with `fmt.Stringer`:

```go
type DescribedShape interface {
	Shape
	fmt.Stringer
}
```

Any type with both `Area()` and `String()` satisfies it. `writeAreas` takes an
`io.Writer` — one `Write` method — so it can write to a file, a buffer, or a
network connection without caring which.

**Type switch and type assertion.** An interface value carries both a concrete
type and a value. A type switch reads them:

```go
switch v := s.(type) {
case Rectangle:
	return v.String()
case Circle:
	return v.String()
case *Triangle:
	return fmt.Sprintf("triangle %.1fx%.1f", v.Base, v.Height)
case nil:
	return "<nil shape>"
}
```

A type assertion checks one specific type. Use the comma-ok form unless you are
certain:

```go
c, ok := s.(Circle) // ok == false for other types, no panic
```

**The nil gotcha.** A nil interface and an interface holding a nil pointer are
different:

```go
var empty Shape          // nil interface
var c *Circle            // nil pointer
var holding Shape = c    // non-nil interface with a nil *Circle inside

isNilShape(empty)   // true
isNilShape(holding) // false
```

Calling a method on `holding` may still panic because the concrete pointer is
nil. Always check the underlying value when nil is possible.

Common confusions:

- **"Where do I declare that a type implements an interface?"** You don't.
  Satisfaction is implicit; the `var _ Interface = Type{}` line is just a check.
- **"Can I make `[]Rectangle` into `[]Shape`?"** No. Slices are not covariant.
  Build a `[]Shape` explicitly, as `main` does.
- **"Why not one big interface with every method?"** Because every type would
  have to implement all of it. Small interfaces are easier to satisfy and
  easier to test.
- **"Does `s.(Circle)` always work?"** Only if `s` holds a `Circle`. Without the
  comma-ok form, a wrong guess panics.

## Practice

Work in `07-interfaces/`.

1. **Run it.** `go run .` prints the total, the descriptions, the written lines,
   and the nil results.
2. **Add a `Square`.** Give it `Area()` and `String()`, add a compile-time
   `var _ Shape = Square{}` check, and include it in `shapes`.
3. **Add a second interface.** Define `Perimeter() float64` on rectangles and
   circles, write a `totalPerimeter([]Perimeterer)`-style function, and test it.
4. **Write `areaOfAny`.** `func areaOfAny(v any) (float64, bool)` should use a
   type assertion to `Shape`, returning `false` for an `int`. Test both paths.
5. **Make writing fail.** Define a type with `Write([]byte) (int, error)` that
   always returns an error, pass it to `writeAreas`, and assert the error.
6. **Break it safely.** Change `radiusOf` to `c := s.(Circle)` (no comma-ok),
   then call it with a `Rectangle` in a throwaway test and read the panic.
7. **Describe the nil pointer.** Call `describe` with an interface holding
   `(*Circle)(nil)` and predict the result before running the test.

Hints: `go doc io.Writer`; `go test -run TestDescribe ./...`; `go vet ./...` will
catch an assertion used incorrectly.

## Checkpoint

- [ ] I can define a small interface and explain implicit satisfaction.
- [ ] I can say why only `*Triangle` satisfies `Shape`.
- [ ] I can use `io.Writer` without knowing the concrete writer.
- [ ] I can use a type switch and a comma-ok type assertion.
- [ ] I can explain the nil-interface vs nil-pointer difference.
- [ ] `go test ./...` passes in this folder.

## Go further

- [Go Spec — Interface types](https://go.dev/ref/spec#Interface_types)
- [Effective Go — Interfaces](https://go.dev/doc/effective_go#interfaces)
- [`io.Writer` documentation](https://pkg.go.dev/io#Writer)
- Code for this topic: [07-interfaces on GitHub](https://github.com/mahabubone/golang-journey/tree/main/07-interfaces)
