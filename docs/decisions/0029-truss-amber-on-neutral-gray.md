# 0029. TRUSS Amber on neutral gray

- Status: Proposed
- Date: 2026-12-09

## Context

ADR 0028 chose warm stone neutrals. In use they read as yellow: a cream light theme, and a brown-black
dark theme with brown cards. The maintainer asked for the look of a modern web app: white and light
gray in light, a standard dark gray in dark. The chart colors, the status colors and the logo stay.

## Decision

1. The neutrals are **gray with no hue** (zinc-like). Light: page `#f6f6f8`, sidebar `#f0f0f3`, cards
   white. Dark: page `#0a0a0c`, sidebar `#0e0e11`, cards `#131316`. Text, lines and the log follow
   (`internal/webui/assets/style.css`, `site/src/styles/tokens.css`). This replaces point 2 of 0028.
2. Amber `#f5a524`, `--mark`, the status colors, the chart series and the logo are unchanged. Amber is
   used for the primary button, the mark and small dots, not as a tinted box: the "paused" badge and
   the "Demo data" pill are neutral with an amber dot, and the selected step is a neutral row.
3. The docs' code blocks are Starlight's own Expressive Code with its default syntax themes; only the
   block background and frame follow the palette (through Starlight's variables in `brand.css`).
4. No background grid or dot pattern on the site's home page, in its graph windows or in Desktop's
   step graph.

## Consequences

- Desktop, the site, and the four Desktop screenshots in `docs/images` change.
- Spec 017 FR-003 reads "neutral gray"; the logo and favicon are untouched.
- Extensions that copied 0028's tokens need the new values.
