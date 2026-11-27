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
<http://localhost:4321/golang-journey/en/> (Bangla: `.../bn/`). The root URL
redirects to `/en/`.

## Languages

Two locales are published side by side:

| URL path | BCP 47 code | Content |
| -------- | ----------- | ------- |
| `/en/`   | `en-US`     | `src/content/topics/en/`, `src/content/guides/en.md` |
| `/bn/`   | `bn-BD`     | `src/content/topics/bn/`, `src/content/guides/bn.md` |

UI strings for both languages are in `src/i18n/ui.ts`. Every page has a language
switcher that keeps you on the same page, plus `hreflang` alternate links.

## Content

- `src/content/topics/<locale>/*.md` — one guide per topic and locale, validated
  by `src/content.config.ts`.
- `src/content/guides/<locale>.md` — long-form static pages (the study method).
- `src/pages/[locale]/index.astro` — localized landing page.
- `src/pages/[locale]/topics/[...id].astro` — generated page for every guide.
- `src/pages/[locale]/method.astro` — the Learn / Understand / Practice method.

See [AUTHORING.md](AUTHORING.md) for the guide template and frontmatter fields.
`make new-topic NAME=...` at the repo root creates both the Go module and guide
stubs in both languages.

## Deployment

`.github/workflows/pages.yml` builds with `npm ci && npm run check && npm run
build`, then deploys `site/dist` with the official GitHub Pages actions. The
repository's Pages settings must have **Source: GitHub Actions** selected.
