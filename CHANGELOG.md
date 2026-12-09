# Changelog

All notable changes to TRUSS are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Dates below are when a release was made. 0.1.0 is the first release.

## [Unreleased]

### Added

- Daemon API: `/flows` paths and error codes  
  The daemon answers `/api/v1/flows...` as it does `/api/v1/pipelines...` (old paths and JSON field names are kept), `GET /runs` takes `flow=`, and every error body is now `{"error": "...", "code": "..."}` with a stable code (see `docs/daemon-api.md`; specs/035-daemon-api-v1, ADR 0030).
- A shell per step  
  A step, a job or the flow can say which shell runs its commands: `shell: bash`, `sh`, `pwsh`, `powershell` or `cmd`. The nearest setting wins (step, job, flow), so one flow can mix shells. Without `shell` nothing changes. TRUSS finds the shell on its own `PATH` and never takes a path, so a flow cannot name a program; on Windows it skips the WSL launcher and uses Git for Windows' `bash`. A shell that is not installed fails the step before it starts, with no exit code, and `truss validate` warns about it. The command text is passed as written, with no `-e` or `-ExecutionPolicy` added. The run log shows the shell on the line after a step that sets it (specs/034-shell-per-step, ADR 0029).
- TRUSS and other tools: why TRUSS, and when not  
  A new page in the docs (Start here) compares TRUSS with GitHub Actions, Jenkins, act, Dagger, Make and cron, says when to pick each, lists what TRUSS does not do (no isolation, no team server, one shell per system, no matrix builds or artifacts), and shows how to call `truss run` from your CI. The README's "Why TRUSS" and the home page ("Not a CI service") say the same in short.

### Changed

- Daemon API: stricter answers without the token  
  Any `/api/...` path called without the token now answers `401`, where an unknown path answered `404` (or a redirect), so a caller without the token cannot list routes. An internal error's message is `internal error` and no longer carries system text; the cause is in the daemon log. In `internal/api`, `StatusError.Code` (the HTTP status) is now `Status`, and `Code` is the string code.
- Home page, README and overview use one story and one word  
  The site's home page says "flows" where it said "pipelines" (title, hero, sample file and output, Desktop mock). The README names v0.3.0 as the latest release and starts with `truss init`, and the roadmap no longer lists hooks, which shipped. The overview no longer says "workflow".
- A fresher amber for Desktop, the docs and the logo  
  TRUSS Desktop, the docs and the logo use TRUSS Amber `#f5a524` on warm stone instead of the muted amber on blue-grey graphite, in both the dark and the light theme. The logo is a darker amber on light backgrounds so it stays visible (specs/017-docs-site, ADR 0028).

- Neutral gray instead of warm stone, and a hero that builds the flow  
  Desktop and the site use white and light gray in the light theme and a standard dark gray in the dark theme; the amber, the status and chart colors and the logo stay. Cards, the sidebar and the page are no longer tinted yellow, and the background grid is gone. The home page's hero now places the flow's step blocks one by one, connects them and then runs the flow (specs/017-docs-site, ADR 0029).

### Fixed

- Desktop no longer rebuilds a page on every refresh  
  Text you selected stays selected, panels keep their scroll, and only the parts that changed are repainted. While text is selected, that part of the page (the page, the sidebar, the log) waits until you let go (specs/033-desktop-steady-refresh).

## [0.3.0] - 2026-12-01

Set it and forget it: robust runs, hooks on file changes, notifications, built-in variables, a daemon config file, one vocabulary (flow), a neater command line, `truss init` and user documentation.

### Added

- Documentation for users, rewritten  
  The site now holds only what a user needs: Start here (what TRUSS is, install, quick start), Guides (schedules, hooks, notifications, variables and secrets, debugging, the command line, Windows/macOS/Linux), a Flow file reference with every key marked required or optional (project and files, steps and jobs, triggers, notify, variables and secrets), the command and daemon reference, a page for each screen of TRUSS Desktop, how a run works, and troubleshooting. The glossary, the architecture and the daemon's HTTP API stay in the repository's `docs/` folder for contributors (specs/032-user-docs).

- `truss init`: set up a project by answering a few questions  
  `truss init` writes `truss.yaml` and a first flow from a template it suggests from your files (Go, Node.js, Python, Make, a backup, or a plain start), started by hand, on a schedule in plain words or when files change, with a desktop notification on failure if you like. `--yes` takes every suggestion. `truss flows new <name>` adds another flow (specs/031-truss-init).

- Notifications: hear when a run fails, succeeds or recovers  
  A `notify` block in a flow file sends a desktop notification, posts to a webhook (Slack, Discord, Teams or JSON; the URL can stay in the secret store as `secret:NAME`) or runs a command, `on` failure (the default, missed schedules included), success, always, recovered or changed. The daemon notifies for registered flows; `truss run --notify` for a local run. A notification that fails is logged and never changes the run (specs/030-notifications, ADR 0027).

- Local hooks: start a flow when files change or another flow ends  
  `on.file` (`paths`, `ignore`, `debounce`) starts a registered flow once files under the paths change and then stay quiet; the run gets `$TRUSS_CHANGED_FILES`, a list of what changed. `on.run` (`flow`, `status`) starts a flow when another flow's run ends as asked. Both act only while the daemon runs and the flow is not paused; their runs have the triggers `file` and `run`. A flow has one hook-started run at a time (more wait and merge into one), loops stop after 10 runs, and a scan stops at 50,000 files and folders; a whole disk, `~` and `..` cannot be watched. `truss flows show` lists them (specs/029-local-hooks, ADR 0026).

- Steps are asked to stop before they are killed  
  On Linux and macOS a step that TRUSS stops (timeout, cancel, a failure elsewhere, `daemon stop`) gets `SIGTERM` and has `kill_timeout` (default `10s`, at most `1m`, settable per step or flow) to clean up before `SIGKILL`. On Windows a step's processes now end when TRUSS itself ends. A stopped step fails even if it exits `0`. `truss daemon stop --wait` lets runs finish first. A daemon run keeps at most 64 MiB of step output in its log (the summary is always kept), `daemon.log` is set aside at 10 MiB at a start, and a second Ctrl-C during `truss run` kills at once (specs/028-robust-runs, ADR 0024).

- Daemon configuration file  
  The daemon reads `~/.truss/config.yaml` when it starts: `address`, `max_runs` and `history` (finished runs kept, new). A `TRUSS_DAEMON_*` variable or a flag of `truss daemon start` wins over the file. `truss daemon config [--json]` shows each setting, its value and where it comes from (specs/027-daemon-config).

- Built-in variables, `${NAME}` and a project-wide env  
  Every run, local or daemon, sets `TRUSS_FLOW`, `TRUSS_STEP`, `TRUSS_JOB`, `TRUSS_ATTEMPT`, `TRUSS_RUN_ID`, `TRUSS_TRIGGER`, `TRUSS_PROJECT_DIR`, `TRUSS_TEMP_DIR` (a folder for one run), `TRUSS_OS` and `TRUSS_ARCH`; a file may not set them. An `env` value, a `dir` or a `workdir` may use `${NAME}` (`$$` is a `$`), and `truss.yaml` may hold an `env` for every flow of the project. A file that held a literal `${` or `$$` in such a value, or set one of these names, must change. `truss flows show <flow> <step>` lists the built-ins; its state `daemon-only` is now `each-run` (specs/026-builtin-variables, ADR 0023).

- Shell completion and a neater command line  
  `truss completion bash|zsh|fish|powershell` completes commands, subcommands and flow names. A mistyped command gets a suggestion (`did you mean "register"?`); wrong arguments show that command's usage instead of the whole list; advice in an error moves to a `hint:` line; `truss runs -n` is `--limit`; `truss help exit-codes` lists the exit codes. Commands, flags, standard output, JSON and exit codes are unchanged; only standard error of these errors changes (specs/025-cli-tidy, ADR 0022).

### Changed

- One word: flow  
  TRUSS says "flow" everywhere a user reads it: help, command output and table headers, validation and daemon error messages, run reasons, the daemon log, TRUSS Desktop and the docs. A flow file may call its main block `flow:`; `pipeline:` is still accepted, but not both in one file. `truss runs show last --flow <name>` joins `--pipeline`. Unchanged: the `truss pipelines` command, the API paths and JSON field names, `TRUSS_PIPELINE` and the run log. A script that matches English text must update: `registered 2 pipelines` is now `registered 2 flows`, the `PIPELINE` column of `truss runs` and `truss schedules` is `FLOW`, the `Pipeline` row of `runs show` is `Flow`, and error and reason texts (also in JSON values) say flow (specs/024-flow-vocabulary, ADR 0021).

## [0.2.0] - 2026-11-19

Debug a flow: look at one step and run just that step. Alongside it come a layered command line, a readable run log, flows that follow their files and Desktop corrections.

### Added

- Debug a flow: look at one step and run just that step  
  `truss flows show <flow> <step>` shows a step's command, the steps before and after it, its settings and a table of the environment it can use: each variable, where it comes from (pipeline, job, step, the secret store, TRUSS, or your shell), whether it is set, and its value. A secret shows `set` or `missing`, never a value; a variable with a token-like name shows `***`; `--values` also shows the values of host variables the command reads. `truss run <flow> --step <id>` runs only that step (add `--with-needs` for the steps it needs), `--from <id>` runs a step and everything that needs it, and `--env NAME=VALUE` sets or replaces a variable for the run, also on a whole run. A debug run prints its log and does not replace the saved `run.log`. `truss flows show <flow>` and the standard output of `truss run <flow>` are unchanged; the words `--step`, `--from`, `--with-needs` and `--env` are now options of `run`, so a file with one of those names needs `./` (specs/023-step-debugging, ADR 0020).
- A layered command line: ask TRUSS what is going on  
  New read-only commands answer the questions the CLI could not: `truss status` (project, daemon, flows, latest run), `truss dashboard` (an ASCII dashboard, live on a terminal), `truss project` and `truss projects`, `truss flows` with `show` and `graph` (schedules, environment and secret **names**, steps, the stages a flow runs in), `truss pipelines show`, `truss schedules`, `truss runs show <run-id|last>` (steps, exit codes, a timeline), `truss daemon logs`, `truss env`, and `truss help <command>`. `truss runs` gains `--status`, `--active` and `--limit`, and most commands gain `--json` for scripts. Every command of v0.1.0 keeps its name, output and exit codes. New words are taken only where the old command printed usage; `truss runs show` alone still lists the runs of a pipeline named `show`. The docs gain a page, [Using the command line](docs/cli-guide.md) (specs/022-cli-enrichment, ADR 0019).
- TRUSS Desktop: toggle between cards and a list on the Flows page  
  The Flows page can show the flows as cards (as before) or as a list, one row per flow with its state, schedule, next and last run, duration, step graph and actions. A switch beside the filter changes the view, and the choice is kept in the browser. No API change (specs/021-flows-view-toggle).

### Changed

- A failed `truss run` prints how to run only the failed step  
  After the summary, a failed local `truss run` prints one line on standard error: `to run only this step again: truss run <flow> --step <id>`. Standard output, the run log, the saved `run.log` and the exit code are unchanged. The line is left out as a command when the flow or the step id holds anything but letters, digits and `_ . / : @ + = -` (and `\` on Windows), or starts with `-`, `@` or `=`, because quoting differs between shells (specs/023-step-debugging).
- The run log has headings, and TRUSS Desktop shows it as cards  
  The run log has headings so the parts can be told apart. `truss run`, `truss logs`, the saved `run.log` and the daemon's log gain a `==== Setup: the environment the steps run in ====` line before the setup, a `==== Step <id> ====` line before each step (each attempt) and a `==== Summary ====` line before the summary, each timestamped like every line. This changes the log of v0.1.0, whose first line was `setup environment ready`. Nothing else in the log changes; a script that expects the first line to be `setup environment ready` must skip the heading. TRUSS Desktop shows the run's log as cards: the setup (which machine the steps ran on), one card per step and the summary. Cards of steps that went well are closed, the others open, and your choice stays while the log updates. Logs without headings group the same way (specs/020-readable-run-log, ADR 0018).
- Flows follow their registered file, a new name included  
  The daemon and TRUSS Desktop follow a registered file when its `pipeline.name` changes: the flow shows the new name, keeps all of its runs, and answers to both names in commands and the API. A registration keeps the name it was registered under for its history, schedules and data. The API adds the optional fields `registered_name` (on a pipeline) and `registered_pipeline` (on a run) while they differ from `name` and `pipeline`; `name` and `pipeline` now carry the name from the file. A name another flow holds, or one chosen with `--name`, is never replaced; a registration made earlier with `--name` follows the file unless it is registered again with `--name`. A file registered again without `--name` is no longer registered twice (and never a name clash), and `GET /pipelines` is sorted by the name shown. Views no longer lag an edit by up to a second (specs/019-flows-follow-their-files, ADR 0017).
- TRUSS Desktop: the page of registered pipelines is called Flows, and Re-run replaces Run again  
  The sidebar item, page heading, breadcrumbs and *Jump to…* entry and group that list registered pipelines now say *Flows* (the addresses and the API are unchanged), and the run page's *Run again* button is now *Re-run* (specs/018-desktop-corrections).

### Fixed

- TRUSS Desktop: the memory line stays inside the Resources chart  
  On a running run's Resources chart the memory line no longer leaves the chart and draws over the panel title. Memory is scaled into the CPU axis and the legend says *mem, scaled* (specs/018-desktop-corrections).

## [0.1.0] - 2026-11-16

The first release: run a pipeline file by hand, or let the daemon run it on a schedule, and watch it from the terminal or TRUSS Desktop, on Linux, macOS and Windows.

### Changed

- Project layout (breaking against earlier development builds; specs/016-project-layout, ADR 0015). `truss.yaml` is now project metadata only: `version`, `project.name` and `project.description`. The project's `truss.yaml` (in the working directory) with `steps` or `jobs` is rejected; a `truss.yaml` in another folder, given by path, runs as any pipeline file. Pipelines are files in `.truss/flows/` (`.yaml` or `.yml`), run by name with `truss run <name>`; `truss run <path>` still runs any file. `pipeline.name` is optional and defaults to the file name. A run's log and data move to `.truss/state/<name>/` (`run.log`, `data/`, `data/cache/`), and TRUSS writes `.truss/.gitignore` so git ignores only that folder. Older `.truss/run.log` and `.truss/data` are ignored. `truss register --all` registers every pipeline in a project. Pipeline files are capped at 1 MiB. A flow registered in a project runs its steps in the project root. The error `prepare data folder` is now `prepare state folder`. After a successful `register --all` (every flow registered, none failed) the CLI prints `registered N pipelines (M with schedules)`, or `registered 1 pipeline (M with schedules)` for one. No summary is printed when a flow failed.
- License: TRUSS is now released under the Apache License 2.0 (was MIT). Nothing was tagged under MIT. A `NOTICE` file ships in every release archive.
- Release process: the release check also compares the tag with `truss version` and with TRUSS Desktop's own version (`internal/webui/VERSION`), and accepts only the Keep a Changelog headings. Branches must start with `bugfix/`, `feature/`, `hotfix/`, `release/`, `task/` or `chore/`, and commits must be authored by `afri-bit`; CI and the agent hooks enforce both (ADR 0014, constitution 2.1.0).
- Queued runs survive a daemon restart. They stay `queued` when the daemon stops and start in request order when it starts again, instead of being cancelled. A queued run whose pipeline can no longer be loaded is closed as `failed`. Runs that were running are cancelled on a graceful stop, or closed as `failed` after a crash, as before.
- `truss help` and usage errors print the full command list. The first usage line is now `usage: truss <command> [arguments]`.
- Project process: `golangci-lint` (with `gosec`) is now a blocking CI check, also for Windows- and macOS-only files, and `scripts/verify.sh` runs the same quality gate locally.
- Project process: constitution 2.0.0. A specification travels with the code instead of gating it, and tests ship with the behavior (see `docs/decisions/0005-specs-record-they-do-not-gate.md`).
- Require Go 1.27.3. Go 1.22.5's standard library is affected by GO-2025-3956 (`os/exec` LookPath) and GO-2025-3750 (`os` and `syscall`), which the vulnerability scan reports through the host executor and CLI.
- Processes a Step starts are ended when that Step's shell exits, so a Step can no longer leave a background process running for a later Step.
- A Step ended by a signal is logged with a diagnostic and no Exit Code instead of `exit -1`.
- On Linux and macOS each Step runs in its own process group so TRUSS can end it with everything it started. A Step that waits for terminal input (a password prompt) is stopped by the terminal until `truss` is interrupted. Interrupting `truss` (Ctrl-C or SIGTERM) now ends the running Steps and exits with status 1.
- Unknown fields in a pipeline definition are now rejected, at the top level, under `pipeline`, and in a Step. Before, they were ignored. The error names the field and where it appears.

### Added

- **Documentation site.** The docs are now also a website with search, a sidebar and light and dark schemes, and a home page that shows a pipeline being built and run, schedules with a catch-up run, and TRUSS Desktop. It is built from `docs/` by `site/` (Astro and Starlight, pinned; not part of the product). A new *Getting started* page takes you from install to a scheduled pipeline. The brand is amber on graphite, the colours of TRUSS Desktop (specs/017-docs-site, ADR 0016). It is published to GitHub Pages from `main` by CI.
- **TRUSS Desktop redesign.** Collapsible sidebar, header with breadcrumbs, *Jump to…* and a settings menu, light and dark themes, a Monitor page (health checks, CPU, memory, cores, processes) and a Settings page. The run page shows progress, the running steps, a stage-by-stage step graph with the running step highlighted, and a live log with line numbers, find, wrap and follow. Pipeline cards keep every element in a fixed position (specs/014-desktop-redesign).
- **Resource figures.** `GET /api/v1/metrics` reports the machine's CPU, per-core load, memory and load average, the daemon's own process, and each running step's processes, with ten minutes of history. Steps carry their process id (`pid`). Linux, macOS and Windows. TRUSS Desktop shows these instead of simulated figures (specs/015-resource-metrics).
- **`truss desktop --demo`** shows TRUSS Desktop on moving sample data without a daemon, for trying it or reviewing its design. Off by default; Ctrl-C stops it.
- **Retries.** A step may set `retries` (0 to 100) and `retry_delay`. A failed attempt is run again; each attempt is logged with its own `started` and `finished` lines, and a `step <id> retry <n> of <total> in <delay>` line comes between them. The step's result is its last attempt (specs/009-retries-and-conditions).
- **`continue-on-error: true`** on a step. Its failure is logged and shown but does not fail the run or stop other steps. Steps that need it are skipped unless their `if` says otherwise.
- **Conditions.** `if` on a step or a job takes a small expression: `always()`, `success()`, `failure()`, `==`, `!=`, `&&`, `||`, `!`, parentheses, quoted text and `env.NAME`. A skipped step is logged as `step <id> skipped because <reason>` and shown as skipped. After a failure only steps whose condition calls `always()` or `failure()` start. Definitions without these fields behave exactly as before; an older TRUSS rejects them as unknown fields.
- The daemon API reports `attempts`, `continued_on_error` and `reason` on a step, only where they apply. TRUSS Desktop shows attempts, skip reasons and tolerated failures.
- **Start at login.** `truss daemon install` makes the daemon start at login (a systemd user unit on Linux, a launchd agent on macOS, a Task Scheduler task on Windows; no root or administrator rights) and `truss daemon uninstall` removes exactly what it created. `truss daemon status` shows whether login start is installed. Install refuses a binary in a temporary directory. See `specs/011-daemon-start-at-login`.
- **Tracked local runs.** `truss run --track` still executes in your shell with your environment, and also reports the run to the daemon: it shows up in `truss runs` and TRUSS Desktop with the trigger `local`, its steps and its log. It needs a running daemon and fails with the usual hint before running anything if there is none; if the daemon goes away mid-run, the run finishes normally with one warning. Cancelling a tracked run in the daemon or Desktop stops the local run. Desktop shows a `local` badge. New API v1 endpoints, additive: `POST /runs`, `POST /runs/{id}/steps`, `POST /runs/{id}/log?offset=`, `POST /runs/{id}/finish` (see `docs/decisions/0007-tracked-local-runs.md`).
- **Secrets.** `truss secret set|list|remove` keeps credentials in `secrets.json` in the TRUSS home (private file, not encrypted; `set` reads standard input or a hidden prompt, never an argument). A pipeline, job or step lists `secrets: [NAME]` and receives them as environment variables. A missing secret fails the run before any step starts. Stored values in step output are replaced by `***` in the run log, saved logs, API and Desktop; encoded or transformed values are not caught (specs/012-secrets, ADR 0006).
- **The daemon.** `truss daemon start`, `stop`, `status` and `run` manage a background service that listens on `127.0.0.1:7878`. It keeps its state under `~/.truss` (or `TRUSS_HOME`) and protects its HTTP API (`/api/v1`) with a token only your user can read.
- **Registered pipelines.** `truss register [<path>] [--name <name>]`, `unregister`, `pipelines`, `pause` and `resume`. The daemon stores the file's path, reads it again before every run, and notices edits.
- **Daemon runs.** `truss trigger <name> [--follow]`, `runs`, `logs <run-id> [--follow]` and `cancel`. Runs queue up; `--max-runs` limits how many execute at once (default 4). The newest 200 runs and their logs are kept.
- **Schedules.** `on.schedule` lists cron triggers with an optional `timezone` and a `missed` policy. A time that passed while the machine was off or asleep is skipped and recorded by default; `missed: run` starts one catch-up run.
- **Jobs.** `jobs` groups ordered steps under a name. Jobs wait for the jobs in their `needs`. In logs a job's step is named `job/step`.
- **Step settings.** `env` at pipeline, job and step level; `dir` and `timeout` per step. A step that exceeds its timeout fails with `timed out after <duration>`.
- **Workdir.** `pipeline.workdir` sets the directory steps start in, relative to where the run starts or absolute. A job's or step's `dir` still wins. A missing directory fails the step with a diagnostic and no exit code. Additive: existing files keep their meaning.
- **Data and cache folders.** Steps get `TRUSS_DATA_DIR` and `TRUSS_CACHE_DIR`: `~/.truss/pipelines/<name>/` and its `cache/` for daemon runs (kept when you unregister), `.truss/data` and `.truss/data/cache` for `truss run`. `truss cache clear <name>` empties a pipeline's cache.
- **Overlap policy.** `pipeline.overlap` is `queue` (default), `skip` or `parallel`.
- **`truss validate [<path>]`** checks a definition and prints its schedules and steps without running anything.
- **TRUSS Desktop.** `truss desktop` opens a dashboard served by the daemon: counters, active and upcoming runs, pipeline controls, and a run page with the step graph and a live log.
- **File picker for registering.** TRUSS Desktop's register form has a *Browse…* button. It uses the new `GET /api/v1/fs` endpoint, which lists directories and `*.yaml`/`*.yml` names (never content) starting at your home directory (specs/013-desktop-polish, ADR 0010).
- Browser tests for TRUSS Desktop in `tests/ui/` (Node and Playwright, run by a new `desktop-ui` CI job). Playwright is not a dependency of the product.
- TRUSS Desktop polish: a "Daemon unreachable" page, an error page with *Try again*, empty-log messages, a register form that keeps what you typed across refreshes, keyboard focus kept across refreshes, and keyboard access to run rows, step rows and graph nodes.
- Runs started by the daemon set `TRUSS_RUN_ID`, `TRUSS_PIPELINE` and `TRUSS_TRIGGER`.
- A cancelled daemon run closes its log with `summary cancelled steps <n> duration <d>`.
- Documentation: pipeline file reference, command line reference, daemon guide, TRUSS Desktop guide and an architecture page under `docs/`.
- Local run log in `.truss/run.log`. Each run shows a setup section, each Step's start, output, finish, duration and exit code, and a summary. The saved text is the text shown during the run. The latest log is replaced by the next finished run (specs/002-local-run-log).
- `truss help` and `truss version` (and `--help` and `--version`). They print usage or the version, exit 0, and start no Step.
- Optional `needs` on a Step. A Step starts only after every Step it lists has succeeded. Dependencies are validated before any command runs: unknown ids, self-dependencies, repeated ids, cycles, and a `needs` value that is not a list of ids are rejected (specs/003-step-dependencies).
- Optional `pipeline.concurrency`, a whole number of at least 1 that defaults to 1. Ready Steps start in definition order, never more than the limit at once. Any other value is rejected before a command starts (specs/004-step-concurrency).
- A `stopped` run-log line, `step <id> stopped because step <other> failed`, for a running Step that is stopped after another Step fails.
- Interrupt handling. Ctrl-C or SIGTERM ends every running Step, `truss` exits 1, and no log is saved for the interrupted run.
- Process-tree cleanup. A stopped Step's whole process tree is ended on Linux, macOS, and Windows. Processes a Step starts are ended when its shell exits.
- Go module `github.com/afri-bit/truss` for Go 1.27.3, and the `truss` command (`cmd/truss`).
- Pipeline schema version `"1"`. A definition has `version`, `pipeline.name`, and one or more `steps`. Each step has a unique `id` and a single `run` string. The host shell interprets that string, including quotes, pipes, and environment expansion.
- `truss run <path>` loads the given file. Any filename is valid. `truss run` with no path loads `truss.yaml` from the working directory.
- Sequential host execution. Steps run in definition order, in the invoker's working directory, and with the invoker's environment.
- A streaming transcript. Each step prints its id, then that step's stdout and stderr as the process writes them. A successful run exits 0 and prints no status block.
- Fail-fast results. A non-zero exit, or a command that cannot be started, marks that step and the pipeline failed. Later steps stay unrun. The process exits 1 and prints one error line naming the pipeline, the step, and the exit code or start error.
- Load and validation errors before any command runs: unreadable path, invalid YAML, missing or empty pipeline name, missing or empty steps, missing or empty step id, duplicate step ids, missing or empty `run`, and a missing or unsupported schema version. Any other invocation prints `usage: truss run [<path>]` and exits 1.
- Structured run data for each executed step: status (`succeeded` or `failed`), exit code when a command ran, captured output, and failure context when a command did not start.
- MIT license.
- Specification-driven workflow for contributors: project constitution (1.1.0, including test-first development), product glossary in `docs/GLOSSARY.md`, and the host pipeline engine specification, plan, contracts, and tasks under `specs/001-host-pipeline-engine/`.

### Security

- `truss run` no longer writes through symbolic links a repository can carry in `.truss`. A link planted at `.truss/run.log.tmp` used to receive the run log, overwriting a file outside the folder. A `.truss`, `.truss/data` or `.truss/data/cache` that is a link is now refused before any step starts; before, the run log, data and cache went into the folder the link pointed to (specs/002-local-run-log FR-018).

[Unreleased]: https://github.com/afri-bit/truss/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/afri-bit/truss/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/afri-bit/truss/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/afri-bit/truss/releases/tag/v0.1.0
