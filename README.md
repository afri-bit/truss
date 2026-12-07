<h1 align="center">TRUSS</h1>

<p align="center">
  <img src="docs/images/logo.svg" alt="TRUSS logo" width="128" height="128">
</p>

<p align="center">
  <strong>Flows that live on your machine.</strong><br>
  Write one YAML file. Run it by hand, on a schedule or when files change,<br>
  and see every run from the terminal or from TRUSS Desktop.
</p>

<p align="center">
  <a href="https://github.com/afri-bit/truss/actions/workflows/ci.yml"><img src="https://github.com/afri-bit/truss/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/go-1.27.3-00ADD8?logo=go" alt="Go"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License: Apache 2.0"></a>
</p>

<p align="center">
  <a href="#why-truss">Why TRUSS</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="docs/pipeline-reference.md">Flow file</a> ·
  <a href="docs/cli.md">Commands</a> ·
  <a href="docs/daemon.md">Daemon</a> ·
  <a href="docs/desktop.md">Desktop</a> ·
  <a href="docs/architecture.md">Architecture</a>
</p>

> **Status:** [v0.3.0](docs/MILESTONE.md) is the latest release. The flow file, the CLI and the daemon API may still change before 1.0.

<p align="center">
  <img src="docs/images/desktop-dashboard.png" alt="TRUSS Desktop dashboard" width="900">
</p>

## Contents

- [Why TRUSS](#why-truss)
- [What you get](#what-you-get)
- [Quick start](#quick-start)
- [Three ways to use TRUSS](#three-ways-to-use-truss)
- [A flow file](#a-flow-file)
- [Commands](#commands)
- [How it fits together](#how-it-fits-together)
- [Documentation](#documentation)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)

## Why TRUSS

TRUSS is for work that belongs on your machine: a build, a sync, a backup, a report, a check. You
describe it once in a YAML file. TRUSS runs it in your own shell, by hand, on a schedule or when
files change, keeps every run, and tells you when one fails. One program. No server to set up, no
account, no container engine.

It is **not a CI service**. Use it next to your CI, not instead of it.

| If you use | You may want TRUSS because |
|---|---|
| **GitHub Actions** or **Jenkins** | You can run and fix the work on your machine first, with no push and no queue. Work that is yours alone needs no server, no runner and no repository. |
| **[act](https://github.com/nektos/act)** | act runs GitHub Actions workflows locally. TRUSS has its own flow file, and adds a scheduler, a history and notifications, which act does not. |
| **[Dagger](https://dagger.io)** | Dagger runs pipelines written as code in containers. TRUSS runs plain commands in a YAML file on the host, with nothing but the binary to install. |
| **cron** or **Make** | You want several steps in order, a history of runs, and a notice when one fails. A step can still call `make`. |

```mermaid
flowchart LR
    subgraph today["Without: wait for a remote runner"]
        direction LR
        a1[Edit] --> a2[Commit] --> a3[Push] --> a4[Wait for CI] --> a5[Discover failure]
        a5 -.->|repeat| a1
    end
    subgraph withtruss["With TRUSS: a loop on your machine"]
        direction LR
        b1[Edit] --> b2[Run it here] --> b3[See which step failed] --> b4[Fix]
        b4 -.->|repeat| b1
    end
```

### What TRUSS does not do

- **No isolation.** Steps run in your shell with your environment. Containers per step are planned, not built.
- **Not a team server.** The daemon listens on this machine only. No webhooks from GitHub, no pull request checks.
- **One shell per system.** A `run` string is for the system's shell, so a flow may need changes to run on another system.
- **No matrix builds or artifacts,** and no values passed between steps yet.

The full comparison, with when to pick each tool, is in [TRUSS and other tools](docs/compare.md).

## What you get

- **Local first.** `truss run` executes a flow right where you are. No server, no account, no push.
- **A start in one command.** `truss init` asks a few questions and writes a project and a first flow.
- **Jobs and dependencies.** Group steps into jobs, let steps and jobs wait for each other, run independent work in parallel.
- **A built-in daemon.** `truss daemon start` starts a background service that watches your schedules and hooks, makes sure each flow runs when it should, and keeps the queue, the history and one API for every client.
- **Concurrency you control.** Steps per run, runs per machine, and whether a flow may overlap itself.
- **Schedules that survive a sleeping laptop.** Schedules live in the flow file. A run planned for 09:00 does not fire at 11:00 because you opened the lid late, unless you ask for a catch-up run.
- **Hooks.** While the daemon runs, start a flow when files change or when another flow ends.
- **Notifications.** A desktop notification, a webhook (Slack, Discord, Teams) or a command when a run fails, succeeds, recovers or changes.
- **Debugging.** Look at one step and the environment it gets, and run only that step.
- **Register what you want watched.** Your files stay in your projects; the daemon only remembers where they are and re-reads them when they change.
- **TRUSS Desktop.** A dashboard, flow controls, step graphs and live logs, built into the same binary.
- **One small binary.** Go standard library plus a YAML parser. Linux, macOS and Windows.

## Quick start

### Install

With Go 1.27.3 or newer:

```bash
go install github.com/afri-bit/truss/cmd/truss@latest
```

Or build from source:

```bash
git clone https://github.com/afri-bit/truss.git
cd truss
go build -o bin/truss ./cmd/truss
```

Or download a prebuilt binary for Linux, macOS or Windows (amd64 and arm64) from [GitHub Releases](https://github.com/afri-bit/truss/releases/latest). Each release lists SHA-256 checksums.

### 1. Run a flow by hand

In the folder of your project, `truss init` asks a few questions and writes a project and a first flow
(`truss init --yes` takes every suggestion). To see what is in them, here are two small files written by
hand. A project is a folder with a `truss.yaml` file that names it. Flows are files in `.truss/flows/`.
Create the project file:

```yaml
# truss.yaml
version: "1"

project:
  name: hello
```

Then add a flow, `.truss/flows/hello.yaml`:

```yaml
# .truss/flows/hello.yaml
version: "1"

steps:
  - id: greet
    run: echo "Hello from TRUSS"
```

```console
$ truss run hello
2026-11-12 09:00:00 ==== Setup: the environment the steps run in ====
2026-11-12 09:00:00 setup environment ready
2026-11-12 09:00:00 setup os linux
2026-11-12 09:00:00 setup arch amd64
2026-11-12 09:00:00 setup shell /bin/sh
2026-11-12 09:00:00 setup directory /home/me/project
2026-11-12 09:00:00 ==== Step greet ====
2026-11-12 09:00:00 step greet started
2026-11-12 09:00:00 step greet | Hello from TRUSS
2026-11-12 09:00:00 step greet finished duration 0.003s exit 0
2026-11-12 09:00:00 ==== Summary ====
2026-11-12 09:00:00 summary succeeded steps 1 duration 0.005s
```

Lines that start with `====` are headings: they open the setup, each step and the summary. What
a step prints always carries `step <id> |`, so TRUSS's own lines never look like your command's.

### 2. Let the daemon run it

```console
$ truss daemon start
daemon started (pid 4242, 127.0.0.1:7878)

$ truss register hello
registered hello (/home/me/project/.truss/flows/hello.yaml)

$ truss trigger hello --follow
...
2026-11-12 09:01:10 summary succeeded steps 1 duration 0.005s

$ truss runs
RUN                     FLOW      STATUS     TRIGGER  CREATED              DURATION  NOTE
20261112-090110-a3f9c1  hello     succeeded  manual   2026-11-12 09:01:10  0s
```

The daemon does not start by itself after a reboot. To have your schedules keep working, run
`truss daemon install` once; it starts the daemon at every login and needs no admin rights
(`truss daemon uninstall` takes it back). Details in [the daemon docs](docs/daemon.md#starting-at-login).

### 3. Put it on a schedule

Add a trigger to the flow file and save. The daemon picks the change up by itself.

```yaml
# .truss/flows/hello.yaml
version: "1"

on:
  schedule:
    - cron: "0 9 * * 1-5"   # weekdays at 09:00

steps:
  - id: greet
    run: echo "Hello from TRUSS"
```

```console
$ truss pipelines
NAME   STATE  NEXT RUN             LAST RUN                       FILE
hello  ready  2026-11-13 09:00:00  succeeded 2026-11-12 09:01:10  /home/me/project/.truss/flows/hello.yaml
```

### 4. Open TRUSS Desktop

```console
$ truss desktop
```

## Three ways to use TRUSS

| | You start | You use | Tracked by the daemon? |
|---|---|---|---|
| **1. Alone** | nothing | `truss run`, `truss validate` | No. The log is `.truss/state/<name>/run.log` in the project. Add `--track` (needs the daemon) to also record the run. |
| **2. With the daemon** | `truss daemon start` | the CLI: `register`, `trigger`, `runs`, `logs`, `cancel`, ... | Yes: schedules, queue, history. |
| **3. With the daemon and Desktop** | `truss daemon start`, then `truss desktop` | the same runs, seen and controlled in the browser | Yes, same state as path 2. |

The daemon is TRUSS's background service. You start it once and it stays in the background: it
watches schedules and hooks, starts each flow when it is due and keeps the history. Desktop and the
CLI are its clients: without a daemon Desktop shows nothing, and neither client starts or stops it.

Path 1 is deliberately separate. `truss run` executes in your shell with your environment, needs
no server, and behaves the same in CI. If you want a run to appear in the history and in Desktop,
either register the file and use `truss trigger` (the daemon runs it, with the daemon's environment),
or keep running in your shell and add `--track`: `truss run --track` still uses your environment and
only reports to the daemon, which shows it as a `local` run.

Flows are written in files, with your editor. Desktop watches and controls them; it does not edit them.

## A flow file

Each file in `.truss/flows/` is one flow. A project can hold as many as you need:
`build.yaml`, `test.yaml`, `nightly.yml`. Run one by its file name without the extension:
`truss run nightly`.

```yaml
# .truss/flows/nightly.yaml
version: "1"

flow:
  concurrency: 3            # steps at once
  overlap: skip             # never run on top of itself

on:
  schedule:
    - cron: "30 1 * * *"
      missed: run           # catch up once if the machine was off

env:
  STAGE: nightly

steps:
  - id: vet
    run: go vet ./...
  - id: unit
    run: go test ./...
    timeout: 10m
  - id: build
    needs: [vet, unit]      # waits for both
    run: go build -o dist/app ./cmd/app
  - id: publish
    needs: [build]
    run: ./scripts/publish.sh
    env:
      CHANNEL: nightly
```

`vet` and `unit` run side by side; `build` starts when both succeeded. The first failed step
fails the run and stops the rest, unless you opt into retries, `continue-on-error` or `if`
conditions. A file has `steps` or `jobs`, never both. Every field is described in the
[flow file reference](docs/pipeline-reference.md), and the layout of a project is in
[Project and files](docs/ref-project.md).

## Commands

| | Command | |
|---|---|---|
| **Start** | `truss init [--yes]` | Set up a project here with a first flow, by answering a few questions |
| | `truss flows new [<name>]` | Add another flow to the project |
| **Look** | `truss status` | One screen: project, daemon, flows, latest run |
| | `truss flows` | The flows of this project, and whether the daemon has them |
| **Run here** | `truss run <name\|path> [--track]` | Run a flow now; with no argument it is an error that lists the flows. `--track` also reports it to the daemon |
| **Debug** | `truss flows show <name\|path> <step>` | One step: its command, its neighbours and a table of the environment it can use (secrets as `set` or `missing`) |
| | `truss run <name\|path> --step <id>` \| `--from <id>` | Run one step, or a step and what needs it (`--with-needs`, `--env NAME=VALUE`); the saved run log stays |
| | `truss validate [<name\|path>]` | Check a flow and show its steps; with no argument, check the project and every flow |
| **Secrets** | `truss secret set <name>` \| `list` \| `remove <name>` | Store credentials for `secrets:` in a file (value from stdin) |
| **Daemon** | `truss daemon start` \| `stop` \| `status` | Manage the background service |
| | `truss daemon install` \| `uninstall` | Start the daemon at login, or stop doing so |
| | `truss desktop` | Open TRUSS Desktop |
| **Flows** | `truss register <name> [--name <name>]` | Make a flow known to the daemon |
| | `truss register <path> [--name <name>]` | Same, for a flow file by path |
| | `truss register --all` | Register every flow in the project |
| | `truss unregister <name>` | Forget it; the file and history stay |
| | `truss pipelines` | List registrations, next and last run |
| | `truss pause <name>` \| `resume <name>` | Stop or restart its schedules |
| | `truss cache clear <name>` | Empty a flow's cache folder (no daemon needed) |
| **Runs** | `truss trigger <name> [--follow]` | Start a run now |
| | `truss runs [<name>]` | List runs, newest first |
| | `truss logs <run-id> [--follow]` | Show a run log |
| | `truss cancel <run-id>` | End a queued or running run |

Details and exit codes: [command line reference](docs/cli.md).

## How it fits together

```mermaid
flowchart LR
    yaml[/"flow files in .truss/flows/"/]
    cli["truss CLI"]
    desktop["TRUSS Desktop"]
    subgraph daemon["truss daemon"]
        registry["Registry"]
        scheduler["Scheduler"]
        runs["Run queue and history"]
    end
    engine["Engine"]
    shell["Host shell"]

    cli -- "truss run" --> engine
    cli -- "HTTP, loopback" --> daemon
    desktop -- "HTTP, loopback" --> daemon
    yaml -.-> engine
    yaml -. registered .-> registry
    scheduler --> runs --> engine --> shell
```

`truss run` and the daemon drive the same engine, so a flow behaves the same either way.
The engine knows nothing about the daemon, and the daemon knows nothing about its clients.
The full map is in [docs/architecture.md](docs/architecture.md).

## Documentation

| Read this | When you want to |
|---|---|
| [What TRUSS is](docs/overview.md) | Know what it does and when to use it |
| [TRUSS and other tools](docs/compare.md) | Decide between TRUSS, GitHub Actions, Jenkins, act, Dagger, Make or cron |
| [Install](docs/install.md) and [Quick start](docs/getting-started.md) | Install it and run a first flow, then a scheduled one, in five minutes |
| Guides: [schedules](docs/guide-schedules.md), [hooks](docs/guide-hooks.md), [notifications](docs/guide-notifications.md), [variables and secrets](docs/guide-variables.md), [debugging](docs/guide-debugging.md), [the command line](docs/cli-guide.md), [Windows, macOS and Linux](docs/guide-platforms.md) | Do one thing, step by step |
| [Flow file reference](docs/pipeline-reference.md) | Know every key of the YAML, and which are required: [project](docs/ref-project.md), [steps and jobs](docs/ref-steps.md), [triggers](docs/ref-triggers.md), [notify](docs/ref-notify.md), [variables and secrets](docs/ref-env.md) |
| [Command line reference](docs/cli.md) and [the daemon](docs/daemon.md) | Look up a command, an exit code, a setting |
| [TRUSS Desktop](docs/desktop.md) | See what each page of the dashboard offers |
| [How a run works](docs/how-a-run-works.md) and [Troubleshooting](docs/troubleshooting.md) | Understand a run, or fix a problem |

For contributors: [Architecture](docs/architecture.md), [Glossary](docs/GLOSSARY.md), the
[daemon HTTP API](docs/daemon-api.md), [Milestone](docs/MILESTONE.md) (what each release includes),
[Decisions](docs/decisions/) (why) and [Specifications](specs/) (the requirements behind each feature).

The same docs are also a website with search and a home page, built from `docs/` by [`site/`](site/)
(`cd site && npm ci && npm run dev`).

## Roadmap

[`docs/MILESTONE.md`](docs/MILESTONE.md) holds what each release contains and what comes next.
Roughly, in this order: packaging (Homebrew, Scoop, an install script), values passed between steps,
a shell per step, and a setup step for CI; then `truss mcp` so an AI assistant can run your flows
safely, an approval gate and deeper debugging (a shell in a step's environment, stepping); later a runner per step (containers, then remote workers) and a daemon reachable beyond
localhost. Scope and order may change.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) has the rules for changing TRUSS: build and checks, specs and tests, branches and commits, pull requests and releases.

## License

TRUSS is released under the [Apache License 2.0](LICENSE). See [NOTICE](NOTICE).
