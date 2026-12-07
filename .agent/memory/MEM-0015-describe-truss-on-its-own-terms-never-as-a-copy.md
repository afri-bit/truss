---
id: MEM-0015
type: semantic
title: Describe TRUSS on its own terms, never as a copy of another product
summary: No 'like Docker Desktop' or 'like Jenkins' comparisons in docs, specs, milestone, PR text or UI; naming a tool TRUSS runs or integrates with is fine.
topics: [docs, owner-preferences, writing]
created: 2026-12-07T22:59:08Z
updated: 2026-12-07T22:59:08Z
author: orchestrator
source: maintainer, 2026-12-07 (repeated from an earlier session), v0.4.0 milestone review
status: active
confidence: high
---

## What

TRUSS is its own product, developed its own way. Text about it never sells it as a copy of
another product: no "like Docker Desktop", "like Jenkins", "Docker-style" or "inspired by X", in
docs, the site, specs, the milestone, ADRs, PR descriptions or the UI. An idea may come from
another product; the text does not say so.

## Why it matters

The maintainer has asked for this more than once. A comparison makes TRUSS look derivative
and ties its description to another product's.

## How to apply

- Describe what TRUSS does in its own words.
- Naming a tool TRUSS runs or integrates with is fine: the docker CLI, VS Code, GitHub Actions,
  Jenkins as a CI that calls `truss run`.
- Quoting the maintainer's original request in a historical record (a spec's Input line, an
  ADR's Context) is fine; do not rewrite history.
- `README.md` was brought in line on 2026-12-07 (f50fc3b); `docs/compare.md` is the one page
  where other tools are named on purpose: when to use TRUSS and when something else.
