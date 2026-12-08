---
id: MEM-0016
type: procedural
title: Run the Desktop browser tests in a cloud session, and compare with main by worktree
summary: tests/ui needs a built bin/truss and NODE_PATH=/opt/node-tools/node_modules; compare against main with git worktree, never git stash
topics: [desktop, testing, tooling]
created: 2026-12-08T22:24:44Z
updated: 2026-12-08T22:24:44Z
author: orchestrator
source: conversation
status: active
confidence: high
related: [specs/033-desktop-steady-refresh, MEM-0012]
---

## What

How to run `tests/ui` in a cloud session, and the traps met while fixing spec 033.

- Build first: `go build -o bin/truss ./cmd/truss`. Playwright is installed outside the folder, so run
  `NODE_PATH=/opt/node-tools/node_modules node --test --test-concurrency=1 --test-timeout=120000`
  from `tests/ui` (a file name after `node --test` runs one file). The full suite takes a few minutes.
- `run.test.js` tests share one page and depend on the previous test: one test run on its own fails
  (it never loads the page). Run the whole file. A test that aborts before it cancels a slow run makes
  the next one fail too (`slow.yaml` skips an overlapping run).
- A wait for "a page with N cards" can match the previous page; wait for the run's own `h1` first.
  MEM-0012 is a different flake (Enter-to-register).

## Why it matters

A baseline taken with `git stash` when everything is committed stashes nothing, so the "baseline"
silently runs the branch. Two regression tests passed while guarding nothing until the fix was removed.

## How to apply

- Compare with `main` in a `git worktree add <dir> main`, build there, and point `TRUSS_BIN` at that binary.
- Prove each regression test by removing its fix (copy `app.js` aside, edit, run the test, copy back).
