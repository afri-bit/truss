# Feature Specification: A steady Desktop

**Spec**: `033-desktop-steady-refresh` | **Created**: 2026-12-07 | **Status**: Implemented

Corrects [`014-desktop-redesign`](../014-desktop-redesign/spec.md) and
[`018-desktop-corrections`](../018-desktop-corrections/spec.md). Release row: "A steady Desktop" in
[`docs/MILESTONE.md`](../../docs/MILESTONE.md) (v0.4.0), plan row 1. Risk class: tier 1 (a bug in
the behavior of TRUSS Desktop; no API or file-format change). Written alongside the fix.

## The problem

Every refresh (1.5 s by default) rebuilt the whole page and the sidebar status boxes. Text the
reader had selected was lost, panels jumped back to the top, and the log was repainted when
nothing had arrived.

## User stories

1. **Read and copy in peace** (P1). A reader selects text anywhere on a page, or in the sidebar,
   and keeps it for as long as they want: it is still selected after any number of refreshes.
2. **See only what changed** (P1). When a refresh brings news (a run starts, a count goes up),
   the numbers that changed update; everything else stays where it is, with its scroll position,
   its open sections and its keyboard focus.

## Requirements

- **FR-001** While text is selected inside the page or a sidebar status box,
  a refresh does not repaint that region. It catches up on the first refresh after the selection
  is gone. An action the reader takes (a button that reloads the page) still repaints at once.
- **FR-002** A refresh of the same page changes only the parts of it that differ. A part that
  looks the same is not rebuilt, so its scroll position, open state, focus and selection stay.
  Moving to another page still starts clean.
- **FR-003** The run log is repainted only when its content or its view settings changed, and
  not while text in it is selected. Its scroll position stays when nothing arrived.
- **FR-004** A form being typed into and an open dialog are left alone, as before.

## Out of scope

The event stream that replaces polling (v0.4.0, "A clean daemon API"); the refresh interval
setting; the relative-time wording; the animated parts of the page.

## Compatibility

Desktop's own behavior only. No API, file format, address or CLI change.

## Verification

Browser tests in `tests/ui/steady.test.js` (all failed before the change): text selected on the
dashboard, in the sidebar and on a live run's page is still selected after two refreshes and its
element is the same element; when a run starts, the "Running now" tile shows it while an
unchanged tile is not rebuilt.

Not verified: Windows and macOS; the tests run on Linux in CI. Elements that change on every
refresh (for example the daemon's uptime) are replaced one by one; a long selection across a
changing element waits, by FR-001, until released.
