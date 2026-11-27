---
title: "Hello, World!"
description: "Your first Go program: packages, functions, modules, and table-driven tests with testify."
order: 1
level: beginner
tags: ["basics", "packages", "testing"]
module: "01-hello-world"
outcomes:
  - "Explain what `package main` and `func main()` do"
  - "Write a function that takes a string and returns a string"
  - "Run a table-driven test with testify"
---

Every journey starts somewhere. Ours starts with the smallest useful Go program:
one function, one printed line, and one test that proves the function behaves.

## The big picture

The topic folder `01-hello-world/` is its own Go **module**. That means it has a
`go.mod` listing its name and dependencies, and it can be built and tested on
its own. The root `go.work` ties all topic modules together so `make test` from
the repository root reaches every one of them.

## Learn

Read these in order. Keep them open while you look at `main.go`.

1. [`package main` and the `main` function](https://go.dev/tour/basics/1) — a
   runnable program lives in `package main`, and execution begins at
   `func main()`.
2. [Functions](https://go.dev/tour/basics/8) — Go functions take typed
   parameters and return typed values. `greet(name string) string` is about as
   small as a useful function gets.
3. [Imports](https://go.dev/tour/basics/3) — `import "fmt"` brings in the
   standard library's formatting package so we can print to the terminal.
4. [Modules](https://go.dev/doc/tutorial/create-module) — `go.mod` names the
   module and pins dependency versions; `go.sum` records their checksums.
5. [Table-driven tests](https://go.dev/wiki/TableDrivenTests) — describe cases
   as data, then loop over them with `t.Run` so each case gets its own name and
   failure report.
6. [testify](https://github.com/stretchr/testify) — `require` stops the test
   immediately on failure; `assert` records the failure and keeps going.

## Understand

Here is the whole program:

```go
package main

import "fmt"

func greet(name string) string {
	if name == "" {
		name = "world"
	}

	return "Hello, " + name + "!"
}

func main() {
	fmt.Println(greet(""))
}
```

Walk through it mentally:

- `main` calls `greet("")`. Since the name is empty, `greet` replaces it with
  `"world"` and returns `"Hello, world!"`. `fmt.Println` puts that on screen.
- `greet` is lowercase, so it is **unexported**: code outside `package main`
  cannot call it. That is fine — tests in the same package can.
- The `if` uses only a condition, no parentheses. Braces are required, even
  for a single statement.
- `+` concatenates strings. For lots of concatenation in a loop you would later
  reach for `strings.Builder`, but here it is perfectly fine.

The test does the same thing from the other side:

```go
for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		got := greet(tt.input)
		require.NotEmpty(t, got)
		assert.Equal(t, tt.want, got)
	})
}
```

`tt` is a copy of each case. `t.Run` gives each case a subtest name like
`named_gopher`, so a failure tells you exactly which input broke. The `require`
check guards against an empty result before the equality assertion runs.

Common confusions at this stage:

- **"Isn't Hello World trivial?"** The program is; the setup around it isn't.
  This topic establishes the module, test, and tooling habits every later
  topic reuses.
- **"Why keep the function separate from `main`?"** Because `main` prints and
  `greet` decides. Separating them makes the decision testable without
  capturing terminal output.
- **"Why `go.mod` in the subfolder instead of the root?"** Each topic is meant
  to stand alone, so its dependencies stay local to it.

## Practice

Do these in order, in `01-hello-world/`. Type the code yourself rather than
pasting it.

1. **Run it.** `go run .` should print `Hello, world!`.
2. **Change the default.** Make an empty name return `Hello, stranger!`, run
   the tests, and watch the failing case tell you why. Put it back.
3. **Add a case.** Add a table entry for `"Gopher"` — the test already covers
   it, but add another for a name with a space, e.g. `"Ada Lovelace"`.
4. **Add a new function.** Write `farewell(name string) string` that returns
   `Goodbye, <name>!`. Add a `TestFarewell` table-driven test.
5. **Break it on purpose.** Change `greet` to return `""` for `"Gopher"`, run
   `go test ./...`, and read the failure output. Restore it.
6. **Read the module files.** Open `go.mod` and `go.sum`. Identify the direct
   dependency and the transitive ones. Run `go mod tidy` and confirm nothing
   changes.

Hints: use `go test -v ./...` for verbose output; `go test -run TestGreet ./...`
runs just one test; `gofmt -w main.go` formats a file.

## Checkpoint

Before you move on, you should be able to answer yes to all of these:

- [ ] I can explain why the program starts at `func main()`.
- [ ] I can add a new case to the table without copying the test body.
- [ ] I know the difference between `require` and `assert`.
- [ ] I know what `go.mod` and `go.sum` are for.
- [ ] `go test ./...` passes in this folder.

## Go further

- [A Tour of Go — Basics](https://go.dev/tour/basics/1)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example — Hello World](https://gobyexample.com/hello-world)
- Code for this topic: [01-hello-world on GitHub](https://github.com/mahabubone/golang-journey/tree/main/01-hello-world)
