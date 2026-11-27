import { defineConfig } from 'astro/config';

// On GitHub Actions, GITHUB_REPOSITORY is "owner/repo". Using it here keeps the
// base path correct even if the repository is renamed or forked.
const repo = process.env.GITHUB_REPOSITORY?.split('/')[1] ?? 'golang-journey';

export default defineConfig({
  site: 'https://mahabubone.github.io',
  base: `/${repo}`,
  trailingSlash: 'always',
  build: { format: 'directory' },
  // Short URL paths (/en/, /bn/) with BCP 47 codes kept in src/i18n/ui.ts.
  i18n: {
    locales: ['en', 'bn'],
    defaultLocale: 'en',
    routing: {
      prefixDefaultLocale: true,
      // src/pages/index.astro handles / -> /en/ itself; Astro's own redirect
      // would conflict with that page and emit a build warning.
      redirectToDefaultLocale: false,
    },
  },
});
