# Release milestone

This file is the release scope for TRUSS. Feature specifications say how one capability behaves. This file says which capabilities belong in the current release and which wait.

Agents and contributors read it before choosing or expanding a feature. `main` is the default and integration branch. New work uses the branch names in `.specify/memory/constitution.md`.

## v0.1.0: the MVP

v0.1.0 was tagged on 2026-11-16. It is the first tagged release and the first version worth using every day on your own
machine: write a pipeline file, run it by hand, or hand it to the daemon and let it run on a
schedule, and watch all of it from the terminal or from TRUSS Desktop.

Every item in this section has a specification and an implementation that matches it. `go.mod`,
`cmd/truss` and Desktop said `0.1.0` at the tag, and the changelog has its `## [0.1.0]` section.

### In this release

| Capability | What it means | Spec | State |
|---|---|---|---|
| Local runs | `truss run <name>` executes a pipeline of the project (or any file by path) on the host shell, fail-fast | `001-host-pipeline-engine` | Implemented |
| Run log | Timestamped, readable log; `truss help`, `truss version` | `002-local-run-log` | Implemented |
| Step dependencies | `needs` between steps | `003-step-dependencies` | Implemented |
| Step concurrency | `pipeline.concurrency`, strict fields, stoppable process trees | `004-step-concurrency` | Implemented |
| Jobs, schedules, step settings | `jobs`, `on.schedule`, `env`, `dir`, `timeout`, `overlap`, `truss validate` | `005-jobs-schedules-and-step-settings` | Implemented |
| Daemon | Background service, registry, cron scheduling with missed-run policy, run queue and history, HTTP API, CLI commands | `006-daemon-registry-and-scheduling` | Implemented |
| Run tracking and queue | Queued runs survive a daemon restart; `truss run --track` reports a local run to the daemon (`local` trigger) | `010-run-tracking-and-queue` | Implemented |
| Secrets | `truss secret`, `secrets` in the pipeline file, redaction of values in step output | `012-secrets` | Implemented |
| TRUSS Desktop | Dashboard, pipeline control, run view with graph and live log, file picker, browser tests | `007-truss-desktop`, `013-desktop-polish`, `014-desktop-redesign` | Implemented |
| Resource figures | `GET /metrics`: host, daemon and step CPU and memory on Linux, macOS and Windows; step process ids; Desktop shows them (added by the maintainer, 2026-11-13) | `015-resource-metrics` | Implemented |
| Retries and conditions | `retries`, `retry_delay`, `continue-on-error`, `if` on steps, `if` on jobs | `009-retries-and-conditions` | Implemented |
| Project layout | `truss.yaml` is project metadata; pipelines are files in `.truss/flows/`; generated files in `.truss/state/` (added by the maintainer, 2026-11-15) | `016-project-layout` | Implemented |
| Documentation site | A site with the docs (search, sidebar, light and dark) and a home page, built from `docs/` (added by the maintainer, 2026-11-16) | `017-docs-site` | Implemented (the first deploy needs the repository's Pages setting) |

**Operating systems.** Linux, macOS and Windows. A `run` string is a command for that host's
shell; v0.1.0 does not promise that one file runs unchanged on every shell.

### Release checklist

The v0.1.0 checklist is done: the maintainer considers every item below complete (2026-11-19). It
is kept as the record of what the release needed.

- Daemon and Desktop are verified on Linux only. macOS and Windows build; their first proof is CI.
- TRUSS Desktop browser tests run on Linux in CI only.
- Start at login is automated by `truss daemon install` ([spec 011](../specs/011-daemon-start-at-login/spec.md)) but verified by generation and fakes only; its first real run on each OS is a maintainer try-out.
- [x] The pull requests for the project layout, the repository's own pipelines and the docs site are merged into `main`.
- [x] CI is green on Linux, macOS and Windows for them. The daemon, Desktop and the project layout have only run on Linux and macOS locally; Windows and the Desktop browser tests (Linux only, by design) get their first proof here.
- [x] You: try `truss daemon install` for real on each OS you support. It is verified by generation and fakes only ([spec 011](../specs/011-daemon-start-at-login/spec.md)).
- [x] You: Settings > Pages > Source: "GitHub Actions", so the docs site deploys from `main`.
- [x] `release/0.1.0` is merged into `main` through a pull request, then the tag is pushed (see "Releasing" in [CONTRIBUTING.md](../CONTRIBUTING.md)).

### Not in v0.1.0

- Container execution and remote workers
- Matrix builds, caches, artifacts, step outputs in conditions
- Encrypted or OS-keychain secret storage, per-pipeline secret scope
- Triggers other than cron and manual (file changes, webhooks)
- A packaged desktop window, tray icon and notifications
- SDKs and CI-provider plugins
- A pipeline file that is portable across host shells

## v0.2.0: debug a flow, and a richer terminal

v0.2.0 was tagged on 2026-11-19. It adds what makes TRUSS useful when a flow fails: look at one step, see everything it needs,
and run just that step with inputs of your choice. Alongside it come the changes made after
v0.1.0 was tagged (the table in v0.1.0 listed three of them before; they belong here).

### In this release

| Capability | What it means | Spec | State |
|---|---|---|---|
| Debug a step | `truss flows show <flow> <step>` shows a step's command, its neighbours and the environment it can use, with values (secrets as set or missing); `truss run <flow> --step <id>` (`--with-needs`, `--from`, `--env`) runs part of a flow without replacing the saved run log. The headline of the release (added by the maintainer, 2026-11-19) | `023-step-debugging` | Implemented |
| Flows follow their files | A registered file is the source of truth: the daemon notices an edit, shows a renamed flow under its new name and keeps its history (added by the maintainer, 2026-11-16) | `019-flows-follow-their-files` | Implemented |
| A readable run log | The run log has headings for the setup, each step and the summary, and TRUSS Desktop shows it as one card per step (added by the maintainer, 2026-11-16) | `020-readable-run-log` | Implemented |
| A richer command line | Read-only `status`, `dashboard`, `flows`, `project(s)`, `schedules`, `runs show`, `daemon logs`, `env`, `help <command>` and `--json`; ASCII screens (added by the maintainer, 2026-11-17) | `022-cli-enrichment` | Implemented |
| Desktop corrections | Flows page naming, Re-run, the Resources chart (added by the maintainer, 2026-11-16) | `018-desktop-corrections` | Implemented |
| Flows view toggle | The Flows page as cards or as a list (added by the maintainer, 2026-11-16) | `021-flows-view-toggle` | Implemented |

### Release checklist

- [x] The pull request of `023-step-debugging` is merged into `main`.
- [x] CI is green on Linux, macOS and Windows. The step view and the debug run have only run on macOS locally; Windows gets its first proof here.
- [x] `release/0.2.0`: `0.2.0-beta` becomes `0.2.0` in `go.mod`, `cmd/truss` and `internal/webui/VERSION`; `[Unreleased]` becomes `[0.2.0]` with the date; the release check passes.
- [x] `release/0.2.0` is merged into `main` through a pull request, then the maintainer pushes the tag (v0.2.0, published 2026-11-19).

### Not in v0.2.0

An interactive shell in a step's environment, step-by-step stepping, `--dry-run`, resuming from
the last failure, saving a debug log, debug runs through the daemon, event triggers (hooks), a daemon reachable beyond localhost, per-step runners (container,
other shells) and AI integration (an MCP server). Each needs its own decision and spec; see the
roadmap below.

## v0.3.0: set it and forget it

v0.3.0 was tagged on 2026-12-01. It makes TRUSS something you can leave running: it runs your flows
reliably, starts them on a schedule or when files change, tells you how they went, speaks one
vocabulary, and has documentation a new user can follow without reading everything. Scope agreed
with the maintainer on 2026-11-25.

### In this release

| Capability | What it means | Spec | State |
|---|---|---|---|
| One vocabulary | "Flow" is the user-facing word everywhere: the file key `flow:` (`pipeline:` still accepted), CLI help and output, Desktop, docs. `truss pipelines` keeps its name (it lists the flows the daemon has registered; `truss flows` lists the project's); the API paths stay | `024-flow-vocabulary` | Implemented |
| A neat command line | The commands keep their names; they gain the same flags everywhere (`--json`, `-f`, `-n`, `-q`, `--no-color`, `NO_COLOR`), one error format with a hint, "did you mean", grouped help, shell completion and a documented exit-code table | `025-cli-tidy` | Implemented |
| Built-in variables | `TRUSS_PROJECT_DIR`, `TRUSS_FLOW`, `TRUSS_JOB`, `TRUSS_STEP`, `TRUSS_ATTEMPT`, `TRUSS_RUN_ID`, `TRUSS_TRIGGER`, `TRUSS_TEMP_DIR`, `TRUSS_OS`, `TRUSS_ARCH` in every run, local or daemon; `TRUSS_*` names are reserved; `${NAME}` expands environment variables in `dir`, `workdir` and `env` values; a project-wide `env` in `truss.yaml` | `026-builtin-variables` | Implemented |
| Daemon configuration | `~/.truss/config.yaml` (address, max runs, history retention, timeouts, log size, notification defaults); flag over environment over file over default; `truss daemon config` shows each value and its source | `027-daemon-config` | Implemented |
| Robust runs | A step is asked to stop before it is killed (`kill_timeout`); no step outlives a crashed daemon; `daemon stop --wait`; crash-safe state; one daemon per TRUSS home; bounded log and history size | `028-robust-runs` | Implemented (part; see the spec's "Not done") |
| Local hooks | `on.file` starts a flow when files or folders change (polling, debounced); `on.run` starts a flow when another flow ends; both run in the daemon only | `029-local-hooks` | Implemented |
| Notifications | `notify:` on failure, success, recovery or change, as a desktop notification, a webhook (Slack, Discord, Teams, generic) or a command | `030-notifications` | Implemented |
| `truss init` | A wizard that writes `truss.yaml` and a first flow from a template, with a schedule, a hook or notifications; `--yes` for scripts | `031-truss-init` | Implemented |
| User documentation | The docs site in sections a user can follow: Overview, Get started, Guides, Concepts, Reference, Help; contributor material out of the user's way | `032-user-docs` | Implemented |

### Decisions (maintainer, 2026-11-25)

- The word is **flow**. `pipeline` stays accepted where it is a released contract (file key,
  `truss pipelines`, API paths) and is no longer used in new text.
- The command line keeps today's commands. It is tidied, not renamed.
- `${NAME}` expands environment variables by default; the `TRUSS_` prefix is reserved for TRUSS.
- File hooks poll; they add no dependency. A hook only fires while the daemon runs: changes made
  while it was stopped do not start a run.
- Notifications use the operating system's own tools. Email, and a tray or taskbar icon showing
  that the daemon runs, come later (the icon needs a new dependency and cgo).
- Packaging (Homebrew, Scoop, `go install`, an install script) is decided after this release's
  features.

### Not in v0.3.0

Passing data between steps (`TRUSS_OUTPUT`), a shell per step, CI integration (`setup-truss`,
`--job`, test reports), the MCP server, approval gates, webhooks from outside, a daemon reachable
beyond localhost, email notifications, the tray icon, packaging. See the roadmap.

## v0.4.0: run it everywhere, from anywhere

v0.4.0 makes one flow file run on every host shell and in CI, passes values between steps, and
makes TRUSS easier to reach: a steadier Desktop, the flow file one click away, a tray icon, a daemon
API an editor extension can build on, and packages to install from. It also designs the next two
big steps, flows written in code (SDK) and steps in containers, and proves each with a prototype.
Scope agreed with the maintainer on 2026-12-07. Spec numbers are given when each spec is written.

### In this release

| Capability | What it means | Spec | Tier | State |
|---|---|---|---|---|
| Desktop colours | TRUSS Amber on warm stone: a new palette and logo colour for Desktop and the docs site (merged in #38) | `017-docs-site` (amendment of 2026-12-07), ADR 0028 | 1 | Implemented |
| A steady Desktop | A refresh no longer rebuilds the page: selected text, scroll inside panels and open sections stay. Only what changed is repainted; nothing is repainted while text is selected. Today every refresh (1.5 s by default) rebuilds the view, so selected text is lost and parts of the page jump | `desktop-steady-refresh` | 1 (bug) | Planned |
| The flow file at hand | A flow's page shows its file: the path as a link, the content read-only with line numbers, "Copy path", and "Open in editor" (VS Code link, or the system's default app). The daemon shows only files that are registered | `open-flow-file` | 2 (daemon API) | Planned |
| A clean daemon API | The API the CLI, Desktop and a coming VS Code extension share: `flows` paths beside `pipelines` (revisits decision 0021; new ADR), an event stream so clients stop polling, one error shape with codes, a machine-readable description (OpenAPI), and a written compatibility promise for `/api/v1`. Desktop moves to the event stream | `035-daemon-api-v1` | 2 | In progress (flows paths and error codes built; event stream, OpenAPI file and Desktop on the stream to come) |
| A tray icon | An icon that shows whether the daemon runs and how the last runs went, a menu to open TRUSS Desktop, run or pause a flow and start or stop the daemon, and the desktop notifications of runs. `truss desktop` opens TRUSS Desktop as today and also starts the tray where there is a display (`--no-tray` skips it); the tray also starts at login on a desktop. See Decisions | `tray-icon` | 2 (new dependency, CLI) | Planned |
| A shell per step | `shell: bash \| sh \| pwsh \| powershell \| cmd` on a step, a job or the flow, so one flow can mix shells and says which shell each step needs. A shell that is not installed fails the step with a clear error before it starts | `shell-per-step` | 2 (execution) | Planned |
| Data between steps | A step writes `NAME=value` to `$TRUSS_OUTPUT`; steps and jobs that `needs` it see the value | `step-outputs` | 2 (schema, run log) | Planned |
| Packaging | Homebrew, Scoop, a tested `go install`, an install script with checksums; release builds for each OS; the macOS build setup follows the tray ADR (see Decisions) | `packaging` | 2 (releases) | Planned |
| CI integration | Keep GitHub Actions or Jenkins and call `truss run`: secrets from the environment, a `setup-truss` action, log groups, `--job`, JUnit and JSON results | `ci-integration` | 2 (CLI output) | Planned |
| SDK: design and prototype | How a program defines a flow and runs its steps through an SDK: what the SDK is (a client of the daemon API, a generator of flow files, or a runner of steps written as functions), which language first, and how its steps meet `needs`, outputs and the run log. An ADR and a working prototype; no released SDK | `sdk-design` | 2 (design) | Planned |
| Containers: design and prototype | How one flow runs some steps on the host and some in a container and comes back: `runner: docker` per step through the docker CLI, the project folder mounted as the workspace, variables and step outputs carried across, file ownership and paths on each OS, cancellation by container name. An ADR and a working prototype; no released `runner` key | `container-steps-design` | 2 (design) | Planned |

The VS Code extension itself is not part of this release; v0.4.0 makes the API ready for it.

### Order

1. A steady Desktop (bug), the flow file at hand (Desktop colours is done).
2. A clean daemon API, a shell per step, data between steps.
3. The tray icon, packaging, CI integration.
4. The two designs and prototypes, alongside: the container design builds on the shell per step
   and data between steps.

### Decisions (maintainer, 2026-12-07)

- The four items planned earlier for v0.4.0 (packaging, data between steps, a shell per step, CI
  integration) stay in it, beside the new ones. It is a large release; an item that is not ready
  moves to v0.5.0 rather than holding the tag.
- **Command names stay.** `truss dashboard` is the terminal dashboard and `truss desktop` opens
  TRUSS Desktop, as today; there is no `truss gui`. The tray is part of TRUSS Desktop:
  `truss desktop` starts it when a display exists and it is not running yet, `--no-tray` skips
  it, and on a machine without a display `truss desktop` behaves as today. `--no-open` and
  `--demo` do not start the tray, so a script that reads the address gets no extra process. The
  tray runs detached and outlives the command. A packaged window, if one comes, would open behind
  the same command. Nothing released changes meaning. The glossary entry "TRUSS Desktop" grows to
  include the tray with the tray spec.
- **Tray icon (proposed, to be confirmed in its ADR).** The tray is its own process, not part of
  the daemon. The daemon runs headless (a login service, a server, CI) and must keep working with
  no display; a tray needs a desktop session and, on macOS, the main thread and cgo. The tray
  talks to the daemon over its API like the web pages do and exits with a message where there
  is no display. It needs a new dependency (a systray library) and cgo on macOS. Decision 0013
  keeps releases free of cgo, so the ADR chose between a macOS `truss` binary built with cgo
  (daemon included) and a separate tray binary (decided: separate, see the bullet below).
- **Notifications through the tray (proposed, same ADR).** When a run ends and its flow's
  `notify:` asks for a desktop notification, the daemon hands it to the tray if one is
  connected; the tray shows it as TRUSS, and a click opens the run in TRUSS Desktop. Without a
  tray the daemon uses the OS tools of v0.3.0, so nothing is lost and nothing shows twice (the
  ADR says how the daemon knows the tray took it). The delivery path revisits decision 0027
  point 2 (the system's own tool, no new dependency), so the ADR amends 0027. Which runs notify
  stays as 0027 says (only a `notify:` block); a tray setting such as "every failure" would
  revisit it too and is left to the ADR.
- **Tray build and login (maintainer, 2026-12-09).** The tray is a separate `truss-tray` program, so
  `truss` and the daemon stay free of cgo; the library is still to be approved. The tray does not
  start at login in v0.4.0: it starts through `truss desktop` only (ADR 0031).
- **Design and prototype** items deliver an ADR (Proposed) and a design note
  (`specs/NNN-<slug>/design.md`), merged into `main`, and a prototype that runs, in a draft pull
  request on `task/<slug>-prototype` that is not merged in v0.4.0. The prototype promises no
  compatibility and is not on the docs site; turning it into a feature is a later release's spec.
- Opening a flow file in an editor: a `vscode://` link opens from the browser and needs nothing
  from the daemon. "Open with the default app" makes the daemon start a program the user did not
  declare as a step (constitution principle V), and the daemon may run with no display: it opens
  only a registered file, never a command from the request. Showing the content extends decision
  0010 (the file picker shows names only). Both get their own ADR.

### Starting an item

Each row is one branch (`feature/NNN-<slug>`, or `bugfix/` for the steady Desktop), one spec and
one pull request, delivered with `/feature` at the row's tier. Take the next free spec number when
the spec is written. Before the first line of code, read the row, the decisions above, and:

- **A steady Desktop.** `route()` and `schedule()` in `internal/webui/assets/app.js`; specs 013,
  014 and 018. Start from a browser test that selects text and waits for two refreshes. Settle:
  repaint by diff or by skipping unchanged data. The event stream of the API item replaces the
  polling later; do not wait for it.
- **Desktop colours.** Done (TRUSS Amber, ADR 0028). New Desktop work uses its tokens in
  `internal/webui/assets/style.css`.
- **The flow file at hand.** Decision 0010, `docs/daemon-api.md`, the Desktop flow page. Settle:
  how the content is served (a new endpoint for registered files only, a size limit), the
  `vscode://file/` link on each OS, and whether "open with the default app" is in (it needs its
  own ADR and `security-reviewer`).
- **A clean daemon API.** `docs/daemon-api.md`, `internal/api`, decisions 0003, 0011 and 0021.
  Settle: what is kept as is in `/api/v1`, the event stream (server-sent events are the likely
  choice: one way, standard library), the error codes, where the OpenAPI file lives and how a test
  keeps it true. Needs the ADR that revisits 0021. The tray and the VS Code extension build on it.
- **A tray icon.** Decisions 0004, 0008, 0013 and 0027, spec 030
  (notifications). Needs the API item's event stream. Its ADR settles: the systray library (a new
  dependency: ask the maintainer), how the
  daemon knows the tray took a notification, and the "every failure" setting. Then the spec, then
  code; update the glossary entry "TRUSS Desktop".
- **A shell per step.** `Shell()` and `ShellCommand()` in `internal/executor/host.go`, the
  Windows `cmd` quoting fix (`bugfix/windows-cmd-quoting`, merged at f33b360), decision 0002, `.claude/rules/execution-safety.md`.
  Settle: the default when `shell` is absent (today's behaviour must not change), how a command
  is passed to each shell (quoting, `cmd` /S /C, `pwsh -Command`), exit codes, and what
  `truss validate` says about a shell missing on this host. Run `portability-reviewer`.
- **Data between steps.** Decision 0023 (`${NAME}`), spec 026. Settle: the file format (`NAME=value`
  and multi-line values), name rules, size limits, how a value from a secret stays redacted, and
  how outputs show in the run log and `truss flows show`.
- **Packaging.** `.github/workflows/release.yml`, decision 0014. Waits for the tray ADR's binary
  choice. Anything that publishes, signs or costs money: ask the maintainer first.
- **CI integration.** `docs/cli.md`, decisions 0018 and 0022. Settle: `--job`, the log-group
  markers per CI, the JUnit and JSON result files, secrets read from the environment, and where
  the `setup-truss` action lives (this repository or its own).
- **SDK: design and prototype.** The maintainer's question: how a program runs the steps of a flow
  through an SDK. The design note compares the three shapes in the row, picks the first language,
  and keeps the SDK free of Go internals (it talks to the daemon API or writes flow files).
- **Containers: design and prototype.** The maintainer's example: a step on the host, the next ones
  in a container with the same workspace and context, then back on the host. Read the "Per-step
  platforms" roadmap item below. The design note settles what "context" carries (workspace,
  variables, step outputs, secrets), file ownership and paths on Linux, macOS and Windows, image
  choice, and cancellation. Builds on a shell per step and data between steps.

### Release checklist

- [ ] Every row is Implemented, or moved to v0.5.0 by the maintainer.
- [ ] The design items have their ADR and design note merged and their prototype pull request open.
- [ ] CI is green on Linux, macOS and Windows; the tray is tried by hand on each OS with a display.
- [ ] `release/0.4.0`: the `// version:` line in `go.mod`, `cmd/truss` and `internal/webui/VERSION`;
  `[Unreleased]` becomes `[0.4.0]`; `.github/scripts/release-check.sh v0.4.0 <date>` passes.
- [ ] `release/0.4.0` is merged into `main` through a pull request, then the maintainer pushes the tag.

### Not in v0.4.0

The VS Code extension itself, a released SDK, a released `runner: docker`, remote workers, a
packaged Desktop window, a daemon reachable beyond localhost, the MCP server and approval gates,
email notifications.

## Roadmap

What comes after v0.4.0, roughly in this order. Scope and order may change: a release holds only
what its section above lists. A box is ticked when the work is merged and has a spec. Each item
needs its own `specs/<feature>/spec.md`; the ones that change a contract or the execution of a
process are tier 2 and get an ADR.

**Done**

- [x] v0.1.0: local runs, the daemon and schedules, secrets, TRUSS Desktop, the project layout
- [x] v0.2.0: inspect a step and run part of a flow, the layered command line, the readable run log, flows that follow their file, the Flows list view, the docs site
- [x] v0.3.0: robust runs, local hooks, notifications, one vocabulary, a neat command line, `truss init`, user documentation

**v0.4.0**

- [ ] A steady Desktop, Desktop colours, the flow file at hand, a clean daemon API, a tray icon, a shell per step, data between steps, packaging, CI integration, and the SDK and container designs with prototypes: see its section above

**v0.5.0: agents**

- [ ] **`truss mcp`.** An MCP server over stdio, a thin client of the daemon API. It runs registered flows only (never an arbitrary command) and is read-only by default.
- [ ] **An approval gate**, recipes for running an agent as a step, a failure summary ready for an LLM.
- [ ] **Debug, phase 2.** `--shell`, `--break`, `--dry-run`, resume from the last failure, `requires:` on a step.

**Later**

- [ ] **Per-step platforms.** Designed and prototyped in v0.4.0. `runner: docker` for a step, using the docker CLI and the project folder mounted as the workspace (no new dependency, no image holding every tool), cancellation by container name. Then remote workers, so a flow keeps one environment while each step runs where its tool lives. Moving the environment between steps means the workspace, the variables and the step outputs; a general file sync waits for remote workers.
- [ ] **Hooks from outside.** Webhooks as triggers, once the daemon is reachable beyond localhost.
- [ ] **A daemon reachable beyond localhost.** TLS (or a documented SSH tunnel), scoped tokens (read-only against control), and an explicit `--allow-remote`. The daemon runs shell commands for whoever holds its token, so this needs an ADR and a security review, and comes before any remote worker.
- [ ] **Agents.** SDKs (designed and prototyped in v0.4.0). A VS Code extension on the daemon API. TRUSS runs agents and is called by them; it is not an LLM framework.
- [ ] **Desktop.** A packaged window (the tray icon comes in v0.4.0).
- [ ] **Flows.** Matrix builds and artifacts.
- [ ] **Ecosystem.** CI-provider plugins beyond the v0.4.0 integration.

## How to change this file

Change this file when the release scope changes. Do not treat a chat or a local note as the milestone. A new capability inside the current release gets its own `specs/<feature>/spec.md` in the same pull request as its code.
