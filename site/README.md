# golang-journey site

The Astro site published to GitHub Pages at
<https://mahabubone.github.io/golang-journey/>. It turns the repo's topic guides
into a browsable learning site.

## Commands

Run these from this folder (or use the root `Makefile` targets):

```bash
npm install      # first time only
npm run dev      # local dev server
npm run build    # static build into dist/
npm run preview  # preview the built site
npm run check    # type + content validation
```

Because the site uses a base path, the dev server serves it at
<http://localhost:4321/golang-journey/>.

## Content

- `src/content/topics/*.md` — one guide per topic, validated by
  `src/content.config.ts`.
- `src/pages/index.astro` — landing page.
- `src/pages/topics/[...id].astro` — generated page for every guide.
- `src/pages/method.astro` — the Learn / Understand / Practice method.

See [AUTHORING.md](AUTHORING.md) for the guide template and frontmatter fields.
`make new-topic NAME=...` at the repo root creates both the Go module and a
guide stub with the correct fields.

## Deployment

`.github/workflows/pages.yml` builds with `npm ci && npm run check && npm run
build`, then deploys `site/dist` with the official GitHub Pages actions. The
repository's Pages settings must have **Source: GitHub Actions** selected.
