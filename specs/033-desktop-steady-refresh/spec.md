# Feature Specification: A steady Desktop

**Spec**: `033-desktop-steady-refresh` | **Created**: 2026-12-07 | **Status**: Implemented

Corrects [`013-desktop-polish`](../013-desktop-polish/spec.md) (a refresh keeps typed text and
focus) and [`014-desktop-redesign`](../014-desktop-redesign/spec.md). Release row: "A steady Desktop" in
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

- **FR-001** While text is selected inside a region (the page, the breadcrumbs, a sidebar or
  header status box, the run log), a refresh does not repaint **that region**. It catches up on the
  first refresh after the selection is gone. An action the reader takes (a button that reloads the
  page) still repaints at once. The milestone says "nothing is repainted while text is selected";
  this spec reads it per region, so that a selection in the sidebar does not freeze a live run's
  log and the other way round. The maintainer may ask for the page-wide reading.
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

Browser tests in `tests/ui/steady.test.js` (the first four failed on `main`): text selected on the
dashboard, in the sidebar and on a live run's page is still selected after two refreshes and its
element is the same element; when a run starts, the "Running now" tile shows it while an
unchanged tile is not rebuilt; a page held by a selection catches up when it is released; a
finished run's log keeps its line count; the Follow button still scrolls to the end of the log.
`tests/ui/run.test.js` has two corrections: the focus test no longer waits for the log element to
be replaced (it is kept now), and the card test waits for its own run's page first.
Not tested: scroll inside a panel and open sections on a page other than the log (they follow
from keeping the element), a selection inside the log, and keyboard focus on a card header across
a real repaint of the log (the focus test's step prints nothing, so the log is not repainted).

Not verified: Windows and macOS; the tests run on Linux in CI. Elements that change on every
refresh (for example the daemon's uptime) are replaced one by one; a long selection across a
changing element waits, by FR-001, until released.
