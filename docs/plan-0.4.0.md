# Plan for v0.4.0

Status: proposed, 2026-12-07. Scope is [docs/MILESTONE.md](MILESTONE.md), section "v0.4.0"; this
file only says how the work is cut and ordered. If the two disagree, the milestone wins. Delete
this file when the release is tagged.

## Order and parallel work

1. **Wave 1, start now, all independent:** row 1 (steady Desktop, first, it is small), row 4
   (shell per step), row 3a (API errors and `flows` paths), and row 6a (the tray ADR, no code, so
   the maintainer's dependency answer and the packaging choice are not held up).
2. **Wave 2:** row 2 (flow file at hand; after 1 because both edit `app.js`, and after 3a if
   that has merged, so it uses the new error shape), row 3b-3d (event stream, OpenAPI and promise,
   Desktop on the stream; 3d after 2b), row 5 (step outputs; after 4 is not required, but 4 settles how a
   command reaches a shell).
3. **Wave 3:** row 6b-6d (tray code; needs 3b and the maintainer's answer on the library), row 7 (packaging
   waits for the tray ADR; CI integration is independent and can start any time after wave 1).
4. **Alongside, from wave 2:** row 8 (SDK and container designs). The container design waits
   for 4 and 5 to be merged, or at least specified.

This order differs from the milestone's "Order" (which stays the release order of record): row 4
and 3a start early because row 4 touches no file that rows 1 and 2 touch, 3a goes before 2a so 2a uses the
new error shape, and row 2 waits for row 1 because both edit `app.js`. 6a (ADR only) moves to
wave 1 so the dependency question and packaging are not held up. CI integration (`--job`) has no dependency on the tray or packaging.
The maintainer may reject the reordering; nothing in it changes scope.

Rows that must not run in parallel on the same files: 1, 2b and 3d (`app.js`), 3a and 2a
(`server.go` routes), 4 and 5b (`internal/runlog` and the executor; 4b and 5a/5b), 3d and 6 (Desktop and tray
both consume the stream). Stacked branches merge, never
rebase (MEM-0014).

## What needs the maintainer first

| Row | Question | Blocks |
|---|---|---|
| 6 | Which systray library (new third-party dependency). The binary is decided: a separate `truss-tray` (2026-12-09) | Tray code |
| 2 | Is "open with the default app" in v0.4.0 or only the `vscode://` link and "Copy path"? Recommendation: ADR written, feature behind the ADR, decided at its review | Part 2c |
| 7 | Anything that publishes, signs or costs money (Homebrew tap, Scoop bucket, macOS signing, install-script hosting) | Packaging PRs that publish |
| 3 | Does the OpenAPI test need a validator library (new dependency)? | 3c |
| 8 | Does the SDK prototype's first language bring a new toolchain or dependency? | SDK prototype |
| 7 | Does `setup-truss` live in this repository or in its own | CI integration |
| All | Several PRs per row, with stacked branches, instead of the milestone's one row, one branch, one PR (the 400-line guidance is the reason) | all rows |

## Rows

Row numbers here are the plan's own (packaging and CI integration share row 7). Spec numbers
continue from `032` and ADR numbers from `0028`; the numbers below are **indicative**. As the
milestone says, take the next free number when the spec or ADR is written; work starts in wave
order, so the real numbers may differ.

**Deviations from the milestone's "one row, one branch, one PR".** Most rows are cut into several
PRs to stay near 400 changed lines. The first PR of a row is on `<type>/<NNN-name>`; later PRs are
on `<type>/<NNN-name>-<part>` stacked on it (merge, never rebase, MEM-0014), and each sets
`SPECIFY_FEATURE_DIRECTORY=specs/<NNN-name>`. Every PR gets `reviewer` and `spec-reviewer`. Tier 2
PRs get `security-reviewer` and `portability-reviewer` as CLAUDE.md says; a PR that touches
neither process execution nor paths nor secrets (an ADR-only or Desktop-only PR) says in its
description why one was skipped. Contract, execution-safety and dependency decisions (rows 4 and
6) also use `/consult` before the ADR.

### 1. A steady Desktop

- Branch `bugfix/033-desktop-steady-refresh`, tier 1, spec `033-desktop-steady-refresh`. No ADR.
- Depends on: nothing. Do first.
- Cause confirmed in `internal/webui/assets/app.js`: `schedule()` calls `pollShell()` and
  `route()` every `settings.refresh` ms; `route()` ends in `main.replaceChildren(...)`. The same
  tick also rebuilds the sidebar daemon box (`paintDaemon`) and the breadcrumbs, so text selected
  there is lost too.
- PRs: one (~250 lines with the test).
  1. Browser test in `tests/ui/` first: select text in a panel, scroll a panel, wait two ticks,
     assert the selection, scroll and open sections are unchanged. Then the fix.
- Reviewers: reviewer, spec-reviewer.
- Decided (milestone): nothing is repainted anywhere on the page (main, breadcrumbs, sidebar)
  while text is selected. The event stream of row 3 replaces polling later; not waited for.
- Open (settle in the spec, no maintainer needed): repaint by diff or by skipping unchanged data.
  Skipping alone does not fix a live run page or Monitor, where the data changes every tick, so
  what changed must be updated in place there; the browser test includes a running run. If skipping is chosen, it leaves relative times ("2 min ago",
  "up 5 m") stale, so they are updated in place. Beware MEM-0012 (a flaky Enter-to-register test
  on a `route()` race): do not loosen it; the new guard must keep forced repaints (`route(true)`).

### 2. The flow file at hand

- Branch `feature/036-open-flow-file`, tier 2, spec `036-open-flow-file`, two ADRs as the
  milestone says: one for reading a registered file (extends 0010), one for "open with the
  default app" (constitution V).
- Depends on: 1 merged (`app.js`). Uses the error shape of 3a if merged; if not, it follows the
  current `{"error": "..."}` and 3a adapts it.
- PRs:
  - 2a ADR (read a file) and spec, daemon endpoint to read a registered flow file (size limit, registered
    files only, no path in the request) with tests (~300 lines).
  - 2b Desktop flow page: path link, read-only content with line numbers, "Copy path",
    `vscode://file/` link; browser tests (~300 lines).
  - 2c its own ADR and "Open with the default app" (daemon starts the OS opener for a registered
    file only; no command from the request), only if the maintainer says yes; separate PR and
    ADR so it can be dropped without leaving a half-applicable decision.
- Reviewers: 2a and 2c add `security-reviewer`; 2a and 2c add `portability-reviewer` (paths;
  `open`, `xdg-open`, `start`). 2b is Desktop only; it states why they are skipped.
- Decided: the daemon shows only registered files; `vscode://` needs nothing from the daemon.
- Open: size limit, `vscode://file/` form on Windows paths, whether 2c is in (the milestone
  leaves it to the row; the plan asks the maintainer because it is a principle V boundary).

### 3. A clean daemon API

- Branches `feature/035-daemon-api-v1` (3a), then `-events`, `-openapi`, `-desktop-events`
  suffixes (3b-3d); one spec `035-daemon-api-v1`; one ADR (revisits 0021: `/flows` next to `/pipelines`; also the event stream and error codes).
- Depends on: nothing for 3a. 3d waits for 3b. Tray (6) and the VS Code extension wait for 3b.
- PRs:
  - 3a ADR, spec, one error shape with codes, `flows` paths beside `pipelines` (old paths keep
    working) (~350 lines).
  - 3b event stream (`GET /events`, server-sent events from the standard library; run and flow
    changes) with auth, reconnect and a slow-client test (~350 lines).
  - 3c OpenAPI file plus a test that keeps it true against the routes, and the written `/api/v1`
    compatibility promise in `docs/daemon-api.md` (~300 lines).
  - 3d Desktop moves from polling to the stream, polling stays as the fallback when the stream
    is down (~250 lines; browser tests).
- Reviewers: security-reviewer on all four (auth on the stream, Host check, resource limits);
  portability-reviewer on 3b (long-lived connections on Windows) and 3c; 3a (errors and routes) and
  3d (Desktop only) say why it is skipped.
- Decided: old paths and fields stay (0021 point 3).
- Likely, settled in the ADR: server-sent events (one way, no dependency).
- Open: whether the OpenAPI test needs a validator library (ask first), the error code list, event names and payloads, where the OpenAPI file lives, whether
  `{"error": "..."}` keeps its `error` field beside the new `code`. Compatibility note required.

### 4. A shell per step

- Branch `feature/034-shell-per-step`, tier 2, spec `034-shell-per-step` (took the next free
  number; row 2 takes 036), ADR 0029 (new schema key and how a command is
  handed to each shell).
- Depends on: nothing. Builds on `Shell()` and `ShellCommand()` in
  `internal/executor/host.go` and the merged Windows `cmd` quoting fix (f33b360).
- Callers to check: `cmd/truss/run.go:202` and `internal/runs/manager.go:659` record
  `executor.Shell()` in the run log header; with a shell per step that field's meaning needs a
  note (run-log format is tier 2).
- PRs:
  - 4a (order reversed, so no accepted-but-ignored key reaches `main`) ADR, spec and the
    executor: per-shell start, the safe lookup, missing-shell error before the step starts,
    tests on every OS.
  - 4b the `shell` key on step, job and flow (inheritance step > job > flow), validation, the
    `truss validate` warning for a shell missing on this host, the engine, the run-log line,
    docs, changelog and the end-to-end script.
- Reviewers: security-reviewer and portability-reviewer on both.
- Decided: an absent `shell` keeps today's behaviour: `/bin/sh -c`; on Windows `%COMSPEC%` (else
  `cmd.exe`) with `/s /c "<run>"` as built by the quoting fix (`tree_windows.go`).
- Open: whether `shell: cmd` honours `COMSPEC`, exact quoting and exit-code mapping per shell; how the run log header records the shell
  per step.

### 5. Data between steps

- Branch `feature/037-step-outputs`, tier 2, spec `037-step-outputs`, an ADR (schema and run
  log format).
- Depends on: not on 4. Uses decision 0023 (`${NAME}`) and spec 026.
- PRs:
  - 5a ADR, spec, `$TRUSS_OUTPUT` file per step, parser (`NAME=value`, multi-line form, name
    rules, size limits), `needs` visibility in the engine (~350 lines).
  - 5b run log and display: outputs in the log, `truss flows show`, secret values redacted, `--job`
    scoping if it exists by then (~300 lines).
- Reviewers: security-reviewer (a step writes a file TRUSS reads; secret redaction; size
  limits) and portability-reviewer (temp file path and line endings on Windows).
- Decided: the format is `NAME=value` per line.
- Open: how jobs that `needs` a step see its values (output scope between jobs), multi-line syntax, name rules, limits, how a value from a secret stays redacted, output
  scope between jobs.

### 6. A tray icon

- Branch `feature/038-tray-icon`, tier 2, spec `038-tray-icon`, an ADR (0031: amends 0027 point 2
  and, for a claimed notification, point 4; settles cgo against 0013 and the library).
- Depends on: 6b-6d on 3b; 6a on nothing. **Ask the maintainer before adding the dependency.**
- PRs:
  - 6a ADR only, Proposed, with the library comparison; no dependency in the PR. The
    maintainer approves it before 6b (~200 lines).
  - 6b the tray process: status, menu to open Desktop, run or pause a flow, start or stop the
    daemon; no display exits with a message (~400 lines; split if over).
  - 6c `truss desktop` starts the tray (`--no-tray`; `--no-open` and `--demo` never; no start at
    login in v0.4.0, maintainer 2026-12-09); glossary entry "TRUSS Desktop" grows (~300 lines).
  - 6d notifications through the tray: the tray marker, the `notification` event and the claim
    call (ADR 0031); the daemon hands a notification to a connected tray, with no double
    delivery (~300 lines). Secret removal across channels is its own branch before 6d.
- Reviewers: security-reviewer and portability-reviewer on all four.
- Decided (milestone): `--no-open` and `--demo` start no tray, `--no-tray` skips it, the tray
  outlives the command and starts only if not running. Proposed, confirmed in the ADR: the tray
  is its own process talking to the daemon API; notifications go through it with the OS tools as
  fallback and a click opens the run.
- Decided 2026-12-09: a separate `truss-tray` program; no start at login. Open: the library, how the
  daemon knows the tray took a notification (ADR 0031 proposes the claim call), an "every failure"
  setting.

### 7. Packaging and CI integration

- Packaging (tier 2): branch `feature/039-packaging`, spec `039-packaging`, an ADR only if the install
  script or release layout is a contract. Depends on 6a's binary choice (decided: a separate `truss-tray`). PRs: 7a release builds
  and checksums (`release.yml`, decision 0014; ~300 lines); 7b install script and a tested `go install` (~300 lines);
  7c Homebrew and Scoop manifests (~200 lines). Anything that publishes or signs: ask the maintainer. Reviewers:
  devops-engineer writes, security-reviewer (supply chain) and portability-reviewer review.
- CI integration (tier 2): branch `feature/040-ci-integration`, spec `040-ci-integration`, an ADR
  (CLI output: log groups, result files). Independent of the rest after wave 1. PRs: 7d `--job`
  (~250 lines); 7e log-group markers and secrets from the environment (~250 lines); 7f JUnit and JSON result
  files (~350 lines); 7g `setup-truss` action (location open; ~200 lines). Reviewers: security-reviewer,
  portability-reviewer.
- Open: markers per CI provider, result file schema, `setup-truss` repository.

### 8. SDK and container designs

- Branches: `feature/041-sdk-design` and `feature/042-container-steps-design` for the design PRs,
  and `task/sdk-design-prototype` and `task/container-steps-design-prototype` for the prototypes. Specs folders
  `041-sdk-design` and `042-container-steps-design` each hold a `design.md`; one ADR each, Proposed. Tier 2.
- PRs per design: one PR with the ADR and design note, merged to `main` (~300 lines); one
  **draft** PR with the prototype that is not merged in v0.4.0 and is marked so at the top.
- Depends on: SDK on 3 (it is a client of the daemon API or writes flow files); containers on 4
  and 5.
- Reviewers: architect writes the ADRs; security-reviewer and portability-reviewer on the container design (a program starting
  containers on the host; file ownership and paths on each OS).
- Decided: the prototype promises no compatibility and is not on the docs site.
- Open: SDK shape (client, generator, step runner) and first language; container image choice,
  file ownership on each OS.

## Done already

Desktop colours (TRUSS Amber, ADR 0028, merged in #38).

## Not in this plan

The VS Code extension, a released SDK, a released `runner: docker`, remote workers, a packaged
Desktop window, a daemon beyond localhost, the MCP server and approval gates, email notifications
(milestone, "Not in v0.4.0").
