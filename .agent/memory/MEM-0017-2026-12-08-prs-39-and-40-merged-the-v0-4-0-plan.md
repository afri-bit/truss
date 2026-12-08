---
id: MEM-0017
type: episodic
title: 2026-12-08 PRs 39 and 40 merged: the v0.4.0 plan and a steady Desktop
summary: Plan for v0.4.0 is docs/plan-0.4.0.md; row 1 done; next rows 4 (shell per step), 3a (API errors, flows paths), 6a (tray ADR)
topics: [release, planning, desktop]
created: 2026-12-08T22:24:44Z
updated: 2026-12-08T22:24:44Z
author: orchestrator
source: conversation
status: active
confidence: high
related: [specs/033-desktop-steady-refresh]
---

## What happened

The maintainer merged #39 (`docs/plan-0.4.0.md`) and #40 (spec 033, a steady Desktop) on 2026-12-08.
Row 1 of the plan is done. Wave 1 is left: row 4 (a shell per step, tier 2), row 3a (API errors and
`flows` paths) and row 6a (the tray ADR, no code). Spec and ADR numbers in the plan are indicative:
take the next free one.

## Outcome

Decided in #40: a selection holds back only its own region (the milestone's wording is page-wide, the
spec says so); the log element and `#log-count` are `data-keep`; `patch()`, `paint()` and
`textSelected()` in `internal/webui/assets/app.js` are how Desktop repaints. A view that paints a
region itself needs `data-keep`, or the patch wipes it. Still open for the maintainer, listed in the
plan: the systray library and the macOS cgo choice, "open with the default app", anything that
publishes or signs, where `setup-truss` lives, new dependencies for the OpenAPI test or the SDK prototype.

## Lesson

The plan follows CLAUDE.md for tier 2 (security and portability reviewers on every PR) and names a
reason when it skips one, although `/review` picks reviewers by path. Mutation-check each regression test.
