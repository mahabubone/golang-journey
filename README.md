# golang-journey

My learning journal in Go: one small, self-contained module per topic, in the order I learn them.

## Prerequisites

- Go 1.22 or newer (the modules target `go 1.22`)
- Node.js 22.23+ and npm (only for the website)
- `make` (optional, but recommended)

## Layout

```
.
├── 01-hello-world/     # first topic — its own Go module
│   ├── go.mod
│   ├── main.go
│   └── main_test.go
├── site/               # Astro site published to GitHub Pages
│   └── src/content/topics/  # one Learn/Understand/Practice guide per topic
├── go.work             # ties all topic modules into one workspace
├── Makefile            # convenience targets for modules and the site
├── .golangci.yml       # shared linter config (golangci-lint v2)
└── .github/workflows/  # CI (fmt, vet, build, test, lint) + Pages deploy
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

make site-install  # install website dependencies (first time)
make site-dev      # preview at http://localhost:4321/golang-journey/en/ (or /bn/)
```

You can also work directly in a topic:

```bash
cd 01-hello-world
go run .
go test ./...
```

## Adding a new topic

```bash
make new-topic NAME=concurrency     # creates 02-concurrency/, adds it to go.work,
                                    # and writes en + bn guide stubs
make sync                           # refresh go.work.sum after dependency changes
```

Then fill in both guide stubs (see `site/AUTHORING.md`) and write the code in
`02-concurrency/main.go`. When you add dependencies, run `make tidy` from the
root. The new guide page appears on the site automatically.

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
| `make new-topic NAME=x` | Scaffold the next numbered module and guide stub |
| `make site-install` | `npm install` in `site/` |
| `make site-dev` | Start the Astro dev server |
| `make site-build` | Build the site into `site/dist/` |
| `make site-preview` | Preview the built site locally |
| `make site-check` | Validate site content and types |
| `make ci`      | Everything Go CI checks except lint |

Tests use the standard `testing` package with [testify](https://github.com/stretchr/testify)
for assertions.

## Website

The Astro site at <https://mahabubone.github.io/golang-journey/> publishes one
page per topic in **two languages**:

- English (`en-US`): <https://mahabubone.github.io/golang-journey/en/>
- বাংলা (`bn-BD`): <https://mahabubone.github.io/golang-journey/bn/>

Every guide follows the same **Learn → Understand → Practice** structure: read
the ideas, walk through the code, then do the exercises and tick the checkpoint.
A language switcher keeps you on the same page in the other language.

- Authoring rules and the guide template: [`site/AUTHORING.md`](site/AUTHORING.md)
- Site setup and structure: [`site/README.md`](site/README.md)
- The method: [English](https://mahabubone.github.io/golang-journey/en/method/) · [বাংলা](https://mahabubone.github.io/golang-journey/bn/method/)

Deployment is handled by `.github/workflows/pages.yml` on every push to `main`:
`npm ci`, `npm run check`, `npm run build`, then deploy `site/dist` to GitHub
Pages. In the repository settings, **Pages → Build and deployment → Source**
must be set to **GitHub Actions**.

## License

[MIT](LICENSE) — Mohammad Mahabub A., 2026.
