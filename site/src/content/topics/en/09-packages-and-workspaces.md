---
title: "Packages & Workspaces"
description: "Split code into packages, understand exported/unexported and internal/, and work across modules with go.work."
order: 9
level: beginner
tags: ["packages", "modules", "workspace"]
module: "09-packages-and-workspaces"
outcomes:
  - "Split a module into multiple packages and import them by full path"
  - "Explain exported vs unexported identifiers and `internal/` visibility"
  - "Write internal and external tests for the same package"
  - "Use `go.work`, `go mod tidy`, and `go work sync` across modules"
---

Every topic so far was one folder with one `main` package. This topic opens up
the structure: a module containing several packages, an `internal/` package
with restricted visibility, and the workspace that ties all nine topic modules
together.

## The big picture

A **module** is a directory with a `go.mod` — a unit of versioning and
dependencies. A **package** is a directory of `.go` files compiled together. A
module can hold many packages; a package always belongs to exactly one module.

This repository is a workspace of separate modules. That is why each topic has
its own `go.mod`, while the root `go.work` lets `make test` reach all of them.

## Learn

1. [Packages](https://go.dev/tour/basics/1) — every file starts with a package
   clause, and `main` is the package that builds an executable.
2. [Exported names](https://go.dev/tour/basics/3) — a capital first letter makes
   an identifier visible outside its package.
3. [Import declarations](https://go.dev/ref/spec#Import_declarations) — imports
   use the full module path plus the package directory.
4. [Managing dependencies](https://go.dev/doc/modules/managing-dependencies) and
   [Module layout](https://go.dev/doc/modules/layout) — `go.mod`, `go.sum`, and
   `go mod tidy`.
5. [Workspaces](https://go.dev/ref/mod#workspaces) — `go.work` lets several
   modules be used together without publishing them.

## Understand

**A module with three packages.** `go list ./...` reports:

```
github.com/mahabubone/golang-journey/09-packages-and-workspaces
github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil
github.com/mahabubone/golang-journey/09-packages-and-workspaces/report
```

The import path is the module path from `go.mod` plus the folder name. There is
no separate `go.mod` in `report` or `internal/textutil` — subpackages stay in
the parent module.

**Using the packages.** `main.go` imports both and knows nothing about their
insides:

```go
import (
	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil"
	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/report"
)

b.WriteString(report.Line(textutil.Title(item), "done"))
```

`report.Line` pads a label; `textutil.Title` capitalizes words. Neither cares
about the other, and `main` composes them.

**Exported vs unexported.** In `textutil`, `Title` and `Normalize` start with a
capital and are visible to callers. `clean` is lowercase and stays private:

```go
func Title(s string) string  { /* exported */ }
func clean(s string) string  { /* package-only */ }
```

The two test files in that folder show the difference. `textutil_test.go` uses
`package textutil` and can call `clean`; `external_test.go` uses
`package textutil_test` and can only call exported names. Both compile into one
test binary, so you get white-box and black-box tests from the same directory.

**`internal/`.** Go allows imports of a package under `internal/` only from
code within the directory tree rooted at `internal/`'s parent. Here that means
this module can use `internal/textutil`, but another topic module cannot, even
though all modules share a workspace. It is a boundary for implementation
details you may change freely.

**The workspace.** The root `go.work` lists every topic module:

```
go 1.22

use (
	./01-hello-world
	...
	./09-packages-and-workspaces
)
```

`make test` loops over modules and runs `go test ./...` in each, which reaches
all three packages here. `make tidy` runs `go mod tidy` per module; `make sync`
runs `go work sync` at the root. Keeping dependencies in the module (not the
workspace) is what makes each topic independently runnable.

Common confusions:

- **"Does the package name have to match the folder?"** By convention yes, but
  the import path comes from the folder and the identifier comes from the
  `package` clause. Keeping them equal avoids surprises.
- **"Does `internal` mean private to one file?"** No. It is an import rule at
  the directory level: only the parent tree may import it.
- **"Can one module import another module in this repo?"** Yes, because
  `go.work` makes them visible locally. Outside the workspace you need a
  `require` and a published version (or a `replace`).
- **"Do subpackages need their own `go.mod`?"** No. Only give a folder its own
  `go.mod` when you want it to be a separately versioned module — which is
  exactly what each numbered topic does.

## Practice

Work in `09-packages-and-workspaces/`.

1. **Run it.** `go run .` prints three padded report lines.
2. **List the packages.** Run `go list ./...` and name the three paths.
3. **Add a package.** Create `summary/summary.go` with `Count(items []string)
   int`, import it in `main.go`, and add `summary/summary_test.go`.
4. **Add an exported constant.** Put `const Version = "1.0"` in `report` and
   read it from `report_test.go`.
5. **Test the boundary.** Predict what happens if another topic module imports
   `09-packages-and-workspaces/internal/textutil`. Explain why the compiler
   forbids it.
6. **Rename a package folder.** Rename `report/` to `format/`, update both
   import paths, and run `make test` from the repository root.
7. **Workspace commands.** From the root, run `make tidy`, `make sync`, then
   `make test`. Say which file each command changes.
8. **Break it safely.** Lowercase `Title` to `title`, run the tests, and read
   the compile errors in `main.go` and `external_test.go`. Restore it.

Hints: `go doc ./...` lists local packages; `go list -deps .` shows the import
graph; `grep -R "internal/textutil" --include=*.go .` finds its users.

## Checkpoint

- [ ] I can split a module into packages and import them by full path.
- [ ] I know which identifiers are exported and which stay private.
- [ ] I can explain what `internal/` prevents.
- [ ] I can write a test in `package x` and another in `package x_test`.
- [ ] I know what `go.work`, `go mod tidy`, and `go work sync` each do.
- [ ] `go test ./...` passes in this folder and `make test` passes at the root.

## Go further

- [A Tour of Go — Packages](https://go.dev/tour/basics/1)
- [Module layout](https://go.dev/doc/modules/layout)
- [Workspaces](https://go.dev/ref/mod#workspaces)
- Code for this topic: [09-packages-and-workspaces on GitHub](https://github.com/mahabubone/golang-journey/tree/main/09-packages-and-workspaces)
