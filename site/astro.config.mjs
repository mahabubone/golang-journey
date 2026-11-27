import { defineConfig } from 'astro/config';

// On GitHub Actions, GITHUB_REPOSITORY is "owner/repo". Using it here keeps the
// base path correct even if the repository is renamed or forked.
const repo = process.env.GITHUB_REPOSITORY?.split('/')[1] ?? 'golang-journey';

export default defineConfig({
  site: 'https://mahabubone.github.io',
  base: `/${repo}`,
  trailingSlash: 'always',
  build: { format: 'directory' },
});
