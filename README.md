# golang-journey

My learning journal in Go: one small, self-contained module per topic, in the order I learn them.

## Prerequisites

- Go 1.22 or newer (the modules target `go 1.22`)
- `make` (optional, but recommended)

## Layout

```
.
├── 01-hello-world/     # first topic — its own Go module
│   ├── go.mod
│   ├── main.go
│   └── main_test.go
├── go.work             # ties all topic modules into one workspace
├── Makefile            # convenience targets that loop over every module
├── .golangci.yml       # shared linter config (golangci-lint v2)
└── .github/workflows/  # CI: fmt, vet, build, test, lint
```

Each numbered folder is an independent module named
`github.com/mahabubone/golang-journey/<folder>`. Numbering keeps the learning
order obvious and makes it easy to add the next topic.

## Quick start

```bash
git clone https://github.com/mahabubone/golang-journey.git
cd golang-journey

make help          # list all targets
make run           # run the default topic (01-hello-world)
make test          # run tests in every module
make ci            # formatting + vet + build + test (same as CI)
```

You can also work directly in a topic:

```bash
cd 01-hello-world
go run .
go test ./...
```

## Adding a new topic

```bash
make new-topic NAME=concurrency     # creates 02-concurrency/ and adds it to go.work
make sync                           # refresh go.work.sum after dependency changes
```

Then edit `02-concurrency/main.go` and add a short `README.md` explaining what
you learned. When you add dependencies, run `make tidy` from the root.

## Tooling

| Target         | What it does |
| -------------- | ------------ |
| `make fmt`     | Format all modules with `go fmt` |
| `make fmt-check` | Fail if any `.go` file is not `gofmt`-clean |
| `make vet`     | `go vet ./...` in every module |
| `make build`   | `go build ./...` in every module |
| `make test`    | `go test ./...` in every module |
| `make tidy`    | `go mod tidy` in every module |
| `make sync`    | `go work sync` |
| `make lint`    | `golangci-lint run ./...` in every module (requires [golangci-lint v2](https://golangci-lint.run/docs/welcome/install/)) |
| `make run`     | Run one topic: `make run TOPIC=01-hello-world` |
| `make ci`      | Everything CI checks except lint |

Tests use the standard `testing` package with [testify](https://github.com/stretchr/testify)
for assertions.

## License

[MIT](LICENSE) — Mohammad Mahabub A., 2026.
