# golang-journey — topics & progress

A hands-on Go journal. Every numbered folder is an independent Go module with
working code, tests, and a bilingual **Learn → Understand → Practice** guide
(English `en-US` at `/en/`, বাংলা `bn-BD` at `/bn/`).

**Progress: 12 of 18 topics complete (67%) · 12 modules · 31 site pages built.**

Last updated: 2026-11-28.

## Completed topics

| # | Topic | Module | Level | Covered | Guides |
|---|-------|--------|-------|---------|--------|
| 01 | Hello, World! | [`01-hello-world`](01-hello-world/) | beginner | packages, `func main`, functions, table-driven tests with testify | [EN](site/src/content/topics/en/01-hello-world.md) · [BN](site/src/content/topics/bn/01-hello-world.md) |
| 02 | Values, Types & Control Flow | [`02-values-and-control-flow`](02-values-and-control-flow/) | beginner | variables, named types, constants/`iota`, conversions, `if`/`switch`/`for` | [EN](site/src/content/topics/en/02-values-and-control-flow.md) · [BN](site/src/content/topics/bn/02-values-and-control-flow.md) |
| 03 | Functions Deep Dive | [`03-functions-deep-dive`](03-functions-deep-dive/) | beginner | multiple/named returns, variadic, function values, closures, `defer`, recursion | [EN](site/src/content/topics/en/03-functions-deep-dive.md) · [BN](site/src/content/topics/bn/03-functions-deep-dive.md) |
| 04 | Arrays, Slices & Maps | [`04-arrays-slices-maps`](04-arrays-slices-maps/) | beginner | arrays vs slices, `len`/`cap`/`append`/`copy`, backing arrays, maps, comma-ok | [EN](site/src/content/topics/en/04-arrays-slices-maps.md) · [BN](site/src/content/topics/bn/04-arrays-slices-maps.md) |
| 05 | Structs & Methods | [`05-structs-and-methods`](05-structs-and-methods/) | beginner | structs, exported/unexported fields, value vs pointer receivers, `String()`, embedding | [EN](site/src/content/topics/en/05-structs-and-methods.md) · [BN](site/src/content/topics/bn/05-structs-and-methods.md) |
| 06 | Pointers & Nil | [`06-pointers-and-nil`](06-pointers-and-nil/) | beginner | `&`/`*`, pointer receivers, nil pointers/maps/slices, nil-safe helpers | [EN](site/src/content/topics/en/06-pointers-and-nil.md) · [BN](site/src/content/topics/bn/06-pointers-and-nil.md) |
| 07 | Interfaces | [`07-interfaces`](07-interfaces/) | beginner | implicit satisfaction, composition, `io.Writer`, type assertions/switches, nil gotcha | [EN](site/src/content/topics/en/07-interfaces.md) · [BN](site/src/content/topics/bn/07-interfaces.md) |
| 08 | Errors & Testing | [`08-errors-and-testing`](08-errors-and-testing/) | beginner | sentinel errors, custom errors, `%w`, `errors.Is/As`, error assertions, coverage | [EN](site/src/content/topics/en/08-errors-and-testing.md) · [BN](site/src/content/topics/bn/08-errors-and-testing.md) |
| 09 | Packages & Workspaces | [`09-packages-and-workspaces`](09-packages-and-workspaces/) | beginner | multiple packages, import paths, `internal/`, `go.work`, `go mod tidy` | [EN](site/src/content/topics/en/09-packages-and-workspaces.md) · [BN](site/src/content/topics/bn/09-packages-and-workspaces.md) |
| 10 | Goroutines & Channels | [`10-goroutines-and-channels`](10-goroutines-and-channels/) | beginner | `go`, channels, close/range, directional types, pipelines, `select`/timeout | [EN](site/src/content/topics/en/10-goroutines-and-channels.md) · [BN](site/src/content/topics/bn/10-goroutines-and-channels.md) |
| 11 | The sync Package | [`11-sync-package`](11-sync-package/) | intermediate | `WaitGroup`, `Mutex`, `RWMutex`, `Once`, data races, `-race` | [EN](site/src/content/topics/en/11-sync-package.md) · [BN](site/src/content/topics/bn/11-sync-package.md) |
| 12 | Context | [`12-context`](12-context/) | intermediate | `Done`/`Err`, `WithCancel`, `WithTimeout`, `WithDeadline`, derived contexts, `WithValue` | [EN](site/src/content/topics/en/12-context.md) · [BN](site/src/content/topics/bn/12-context.md) |

## Up next

| # | Topic | Will cover | Practice deliverable |
|---|-------|------------|----------------------|
| 13 | Files, JSON & IO | `os`, `encoding/json`, `io`, file read/write | JSON-backed todo store |
| 14 | HTTP APIs | `net/http`, handlers, status codes, JSON encode/decode | tiny REST todos |
| 15 | CLI Tools | `flag`, `os.Args`, exit codes, help text | real CLI wrapping topic 13 |
| 16 | Generics | type parameters, constraints, generic functions/types | `Map`/`Filter` helpers |
| 17 | Benchmarks & Profiling | `testing.B`, allocations, `pprof` intro | optimize the word-frequency counter |
| 18 | Shipping Go | build tags, `ldflags`, cross-compile, version flag | release-ready binary |

## Repository status

- [x] Go 1.22 modules, one per topic, joined by `go.work`
- [x] Standard-library `testing` + testify in every module
- [x] Makefile targets for Go and site (`make help`)
- [x] GitHub Actions CI: fmt, vet, build, test, lint
- [x] Astro 7 site with English and Bangla content collections
- [x] Language switcher, `hreflang` alternates, `/` → `/en/` redirect
- [x] GitHub Actions → Pages deployment workflow (`pages.yml`)
- [ ] Verify **Settings → Pages → Build and deployment → Source: GitHub Actions** on GitHub
- [ ] Topics 13–18 (table above)

## Checking progress

```bash
make ci            # fmt check + vet + build + test across every module
make site-check    # Astro type/content validation
make site-build    # static build into site/dist/
make site-dev      # local preview at /golang-journey/en/ and /bn/
```

To add the next topic, use `make new-topic NAME=<name>`: it creates the numbered
module, adds it to `go.work`, and writes English + Bangla guide stubs. Then
replace the stubs with real code, tests, and guides and update this file.

See [`site/AUTHORING.md`](site/AUTHORING.md) for the guide template.
