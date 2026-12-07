# 0028. TRUSS Amber on warm stone

- Status: Proposed
- Date: 2026-12-07

## Context

The brand was amber `#eaa53e` on a blue-tinted graphite `#0c0e12` (ADR 0016, spec 017). The
maintainer found it dated: a muted gold on blue-grey reads like an old terminal. They compared six
palettes (current amber, a modern amber, crimson, cyan, lime, violet) and chose a refined amber.
Red, violet and cyan were ruled out: red competes with Failed, violet breaks the no-violet rule,
cyan was "too blue".

## Decision

1. The accent is **TRUSS Amber `#f5a524`** (hue 37°, saturation 91%, lightness 55%): vivid, not
   neon, not pale. Text on an amber fill is `#1a1000` (9.2:1). Desktop's hover still darkens the fill
   by mixing in black; there are no separate hover or pressed tokens.
2. The neutrals are **warm stone**: near-black `#0b0a09` and near-white `#f6f5f3`, with a faint
   warm tint, so the greys and the amber are one family. The blue tint is gone.
3. Desktop gets a new token, `--mark`: `#f5a524` on dark, `#c26a00` on light, because amber on
   white is only 2:1. It colours the header logo, which is now drawn inline so it follows the app's
   theme, and the thin amber marks on light surfaces (the selected step, a busy core). The light
   mark is 3.9:1 on white and 3.3:1 on the sidebar, above the 3:1 rule for graphics. The favicon
   follows the system scheme. The site's logo keeps its own dark tile, so it needs no light variant.
4. Status colours are retuned for the new grounds: Running, Succeeded and Failed stay blue, green
   and red. Every text pair this change sets is 4.5:1 or more in both themes. `warn` is unchanged;
   its light badge is 4.4:1, as before. No violet.
5. Desktop's log stays dark in both themes. The docs' code blocks follow the scheme, as before.

## Consequences

- Desktop, the site, the docs and the logos change together; the screenshots are redone.
- Spec 017 FR-003 now reads "TRUSS Amber on warm stone"; ADR 0016 points here for the palette.
- `warn` is unchanged, close to amber and 4.4:1 in light; whether to retune it is left open.
- Extensions such as `truss-vscode` take their colours from these tokens.
