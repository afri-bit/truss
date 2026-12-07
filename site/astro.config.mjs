import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { trussDark, trussLight } from './src/styles/code-themes.mjs';

// Where the site is served. GitHub Pages serves a project at /<repo>/; set SITE_URL and SITE_BASE
// for another host (for example SITE_BASE=/ on a domain of its own).
const site = process.env.SITE_URL || 'https://afri-bit.github.io';
const base = process.env.SITE_BASE || '/truss';

export default defineConfig({
  site,
  base,
  // Mermaid, loaded only on a page with a diagram, is one large chunk by design.
  vite: { build: { chunkSizeWarningLimit: 1600 } },
  integrations: [
    starlight({
      title: 'TRUSS',
      description:
        'TRUSS runs your flows on your own machine: by hand, on a schedule or when files change, with a history, a command line, a local daemon and TRUSS Desktop.',
      logo: { src: './src/assets/logo.svg', alt: 'TRUSS' },
      favicon: '/favicon.svg',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/afri-bit/truss' }],
      // Starlight's own design; src/styles/brand.css only sets the TRUSS colours.
      customCss: ['./src/styles/brand.css'],
      components: {
        Footer: './src/components/DocsFooter.astro',
      },
      tableOfContents: { minHeadingLevel: 2, maxHeadingLevel: 3 },
      lastUpdated: false,
      // Code blocks: the brand's syntax colours (no violet), Starlight's own frame and copy button.
      // Every block is a plain code frame: no terminal window with dots, no drop shadow.
      expressiveCode: {
        themes: [trussDark, trussLight],
        defaultProps: { frame: 'code' },
        styleOverrides: { frames: { frameBoxShadowCssValue: 'none' } },
      },
      head: [
        { tag: 'meta', attrs: { name: 'theme-color', content: '#0b0a09' } },
      ],
      sidebar: [
        {
          label: 'Start here',
          items: [{ slug: 'docs/overview' }, { slug: 'docs/compare' }, { slug: 'docs/install' }, { slug: 'docs/getting-started' }],
        },
        {
          label: 'Guides',
          items: [
            { slug: 'docs/guide-schedules' },
            { slug: 'docs/guide-hooks' },
            { slug: 'docs/guide-notifications' },
            { slug: 'docs/guide-variables' },
            { slug: 'docs/guide-debugging' },
            { slug: 'docs/cli-guide' },
            { slug: 'docs/guide-platforms' },
          ],
        },
        {
          label: 'Flow file',
          items: [
            { slug: 'docs/pipeline-reference' },
            { slug: 'docs/ref-project' },
            { slug: 'docs/ref-steps' },
            { slug: 'docs/ref-triggers' },
            { slug: 'docs/ref-notify' },
            { slug: 'docs/ref-env' },
          ],
        },
        { label: 'Commands and daemon', items: [{ slug: 'docs/cli' }, { slug: 'docs/daemon' }] },
        {
          label: 'TRUSS Desktop',
          items: [
            { slug: 'docs/desktop' },
            { slug: 'docs/desktop-dashboard' },
            { slug: 'docs/desktop-flows' },
            { slug: 'docs/desktop-runs' },
            { slug: 'docs/desktop-monitor' },
          ],
        },
        { label: 'Concepts', items: [{ slug: 'docs/how-a-run-works' }] },
        { label: 'Help', items: [{ slug: 'docs/troubleshooting' }] },
      ],
    }),
  ],
});
