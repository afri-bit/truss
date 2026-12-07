# Plan for v0.4.0

Status: proposed, 2026-12-07. Scope is [docs/MILESTONE.md](MILESTONE.md), section "v0.4.0"; this
file only says how the work is cut and ordered. If the two disagree, the milestone wins. Delete
this file when the release is tagged.

## Order and parallel work

1. **Wave 1, start now, all independent:** row 1 (steady Desktop, first, it is small), row 4
   (shell per step), row 3a (API errors and `flows` paths).
2. **Wave 2:** row 2 (flow file at hand; after 1 because both edit `app.js`, and after 3a if
   that has merged, so it uses the new error shape), row 3b-3d (event stream, OpenAPI and promise,
   Desktop on the stream), row 5 (step outputs; after 4 is not required, but 4 settles how a
   command reaches a shell).
3. **Wave 3:** row 6 (tray; needs 3b and the maintainer's answer on the library), row 7 (packaging
   waits for the tray ADR; CI integration is independent and can start any time after wave 1).
4. **Alongside, from wave 2:** row 8 (SDK and container designs). The container design waits
   for 4 and 5 to be merged, or at least specified.

Rows that must not run in parallel on the same files: 1 and 2 (`app.js`), 3a and 2 (`server.go`
routes), 3d and 6 (Desktop and tray both consume the stream). Stacked branches merge, never
rebase (MEM-0014).

## What needs the maintainer first

| Row | Question | Blocks |
|---|---|---|
| 6 | Which systray library (new third-party dependency), and one binary with cgo on macOS or a separate tray binary (decision 0013) | Tray code, packaging |
| 2 | Is "open with the default app" in v0.4.0 or only the `vscode://` link and "Copy path"? Recommendation: ADR written, feature behind the ADR, decided at its review | Part 2b |
| 7 | Anything that publishes, signs or costs money (Homebrew tap, Scoop bucket, macOS signing, install-script hosting) | Packaging PRs that publish |
| 7 | Does `setup-truss` live in this repository or in its own | CI integration |
| All | Spec and ADR numbers below are reserved by order; check `specs/` and `docs/decisions/` again when each is written | none |

## Rows

Spec numbers continue from `032`. ADR numbers continue from `0028`. Tier 2 rows need
`security-reviewer` and `portability-reviewer` in `/review` where marked; every PR gets the
general `reviewer` and `spec-reviewer`.

### 1. A steady Desktop

- Branch `bugfix/steady-desktop`, tier 1, spec `033-desktop-steady-refresh`. No ADR.
- Depends on: nothing. Do first.
- Cause confirmed in `internal/webui/assets/app.js`: `schedule()` calls `pollShell()` and
  `route()` every `settings.refresh` ms; `route()` ends in `main.replaceChildren(...)`. The same
  tick also rebuilds the sidebar daemon box (`paintDaemon`) and the breadcrumbs, so text selected
  there is lost too.
- PRs: one (~250 lines with the test).
  1. Browser test in `tests/ui/` first: select text in a panel, scroll a panel, wait two ticks,
     assert the selection, scroll and open sections are unchanged. Then the fix.
- Reviewers: reviewer, spec-reviewer.
- Decided: skip the repaint when the loaded data is unchanged, and never repaint `main` while a
  non-empty selection lies inside it. The event stream of row 3 replaces polling later; not waited
  for.
- Open (settle in the spec, no maintainer needed): skipping leaves relative times ("2 m ago",
  "up 5 m") stale, so they are updated in place. Beware MEM-0012 (a flaky Enter-to-register test
  on a `route()` race): do not loosen it; the new guard must keep forced repaints (`route(true)`).

### 2. The flow file at hand

- Branch `feature/034-open-flow-file`, tier 2, spec `034-open-flow-file`, ADR 0029 (reads a
  registered file; extends 0010; "open with the default app").
- Depends on: 1 merged (`app.js`). Uses the error shape of 3a if merged; if not, it follows the
  current `{"error": "..."}` and 3a adapts it.
- PRs:
  - 2a ADR and spec, daemon endpoint to read a registered flow file (size limit, registered
    files only, no path in the request) with tests (~300 lines).
  - 2b Desktop flow page: path link, read-only content with line numbers, "Copy path",
    `vscode://file/` link; browser tests (~300 lines).
  - 2c "Open with the default app" (daemon starts the OS opener for a registered file only; no
    command from the request), only if the maintainer says yes; separate PR so it can be dropped.
- Reviewers: 2a and 2c add `security-reviewer`; 2c adds `portability-reviewer` (`open`,
  `xdg-open`, `start`).
- Decided: the daemon shows only registered files; `vscode://` needs nothing from the daemon.
- Open: size limit, `vscode://file/` form on Windows paths, whether 2c is in.

### 3. A clean daemon API

- Branch per PR `feature/035-daemon-api-v1` (3a), then `feature/035-api-events`,
  `feature/035-api-openapi`, `feature/035-desktop-events`; one spec `035-daemon-api-v1`; ADR 0030
  (revisits 0021: `/flows` next to `/pipelines`; also the event stream and error codes).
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
- Reviewers: security-reviewer on 3a and 3b (auth on the stream, Host check, resource limits);
  portability-reviewer not needed (no process or path work).
- Decided: server-sent events are the likely choice (one way, no dependency); old paths and
  fields stay (0021 point 3).
- Open: the error code list, event names and payloads, where the OpenAPI file lives, whether
  `{"error": "..."}` keeps its `error` field beside the new `code`. Compatibility note required.

### 4. A shell per step

- Branch `feature/036-shell-per-step`, tier 2, spec `036-shell-per-step`, small ADR 0031 (new
  schema key and how a command is handed to each shell).
- Depends on: nothing. Builds on `Shell()` and `ShellCommand()` in
  `internal/executor/host.go` and the merged Windows `cmd` quoting fix (f33b360).
- Callers to check: `cmd/truss/run.go:202` and `internal/runs/manager.go:659` record
  `executor.Shell()` in the run log header; with a shell per step that field's meaning needs a
  note (run-log format is tier 2).
- PRs:
  - 4a ADR, spec, schema key `shell` on step, job and flow (inheritance step > job > flow),
    validation, `truss validate` message for a shell missing on this host (~350 lines).
  - 4b executor: per-shell argument forms (`bash -c`, `sh -c`, `pwsh -Command`,
    `powershell -Command`, `cmd /S /C`), exit codes, missing-shell error before the step starts,
    Linux and Windows tests, end-to-end script addition (~350 lines).
- Reviewers: security-reviewer and portability-reviewer on both.
- Decided: an absent `shell` keeps today's behaviour byte for byte (`/bin/sh -c`, `cmd /c`).
- Open: exact quoting and exit-code mapping per shell; how the run log header records the shell
  per step.

### 5. Data between steps

- Branch `feature/037-step-outputs`, tier 2, spec `037-step-outputs`, ADR 0032 (schema and run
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
- Open: multi-line syntax, name rules, limits, how a value from a secret stays redacted, output
  scope between jobs.

### 6. A tray icon

- Branch `feature/038-tray-icon`, tier 2, spec `038-tray-icon`, ADR 0033 (amends 0027 point 2;
  settles cgo against 0013 and the library).
- Depends on: 3b. **Ask the maintainer before adding the dependency.**
- PRs:
  - 6a ADR only, Proposed, with the library comparison; no dependency in the PR. The
    maintainer approves it before 6b (~200 lines).
  - 6b the tray process: status, menu to open Desktop, run or pause a flow, start or stop the
    daemon; no display exits with a message (~400 lines; split if over).
  - 6c `truss desktop` starts the tray (`--no-tray`; `--no-open` and `--demo` never), start at
    login for the tray; glossary entry "TRUSS Desktop" grows (~300 lines).
  - 6d notifications through the tray: daemon hands a notification to a connected tray, with
    no double delivery (~300 lines).
- Reviewers: security-reviewer and portability-reviewer on all four.
- Decided: the tray is its own process, talks to the daemon over the API, and `--no-open` or
  `--demo` start nothing extra (milestone Decisions).
- Open: library, one binary with cgo versus separate tray binary, how the daemon knows the tray
  took a notification, an "every failure" setting.

### 7. Packaging and CI integration

- Packaging: branch `feature/039-packaging`, spec `039-packaging`, ADR 0034 only if the install
  script or release layout is a contract. Depends on 6a's binary choice. PRs: 7a release builds
  and checksums (`release.yml`, decision 0014); 7b install script and a tested `go install`;
  7c Homebrew and Scoop manifests. Anything that publishes or signs: ask the maintainer. Reviewers:
  devops-engineer writes, security-reviewer (supply chain) and portability-reviewer review.
- CI integration: branch `feature/040-ci-integration`, spec `040-ci-integration`, ADR 0035
  (CLI output: log groups, result files). Independent of the rest after wave 1. PRs: 7d `--job`
  (~250 lines); 7e log-group markers and secrets from the environment; 7f JUnit and JSON result
  files (~350 lines); 7g `setup-truss` action (location open). Reviewers: security-reviewer,
  portability-reviewer.
- Open: markers per CI provider, result file schema, `setup-truss` repository.

### 8. SDK and container designs

- Branches: `task/041-sdk-design` and `task/042-container-steps-design` for the design PRs, and
  `task/sdk-prototype` and `task/container-steps-prototype` for the prototypes. Specs folders
  `041-sdk-design` and `042-container-steps-design` each hold a `design.md`; ADRs 0036 and
  0037, Proposed. Tier 2.
- PRs per design: one PR with the ADR and design note, merged to `main` (~300 lines); one
  **draft** PR with the prototype that is not merged in v0.4.0 and is marked so at the top.
- Depends on: SDK on 3 (it is a client of the daemon API or writes flow files); containers on 4
  and 5.
- Reviewers: architect writes the ADRs; security-reviewer on the container design (a program
  starting containers on the host).
- Decided: the prototype promises no compatibility and is not on the docs site.
- Open: SDK shape (client, generator, step runner) and first language; container image choice,
  file ownership on each OS.

## Done already

Desktop colours (TRUSS Amber, ADR 0028, merged in #38).

## Not in this plan

The VS Code extension, a released SDK or `runner: docker`, remote workers, a packaged Desktop
window, a daemon beyond localhost, the MCP server (milestone, "Not in v0.4.0").
