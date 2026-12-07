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
   neon, not pale. Hover `#ffb84d`, pressed `#d98a10`. Text on an amber fill is `#1a1000`.
2. The neutrals are **warm stone**: near-black `#0b0a09` and near-white `#f6f5f3`, with a faint
   warm tint, so the greys and the amber are one family. The blue tint is gone.
3. A new token, `--mark` (`--tr-mark` on the site), colours the logo: `#f5a524` on dark,
   `#c26a00` on light, because amber on white is only 2:1. Desktop draws its header mark inline so
   it follows the app's theme; the favicon follows the system scheme.
4. Status colours are retuned for the new grounds: Running, Succeeded and Failed stay blue, green
   and red. Every text pair is 4.5:1 or more in both themes; the light mark is 3.6:1, which passes
   the 3:1 rule for graphics. No violet.
5. Logs and code blocks stay dark in both themes, as before.

## Consequences

- Desktop, the site, the docs and the logos change together; the screenshots are redone.
- "Amber on graphite" in spec 017 and ADR 0016 now reads "TRUSS Amber on warm stone".
- `warn` is unchanged and still close to amber; whether to move it is left open.
- Extensions such as `truss-vscode` take their colours from these tokens.
