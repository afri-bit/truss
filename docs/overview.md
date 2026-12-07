# What TRUSS is

TRUSS runs your automation on your own machine: by hand, on a schedule, when files change, or after
another flow. It remembers every run. The unit is a **flow**: a YAML file of steps, each step a
command for your system's shell. One program, no server to set up, no account.

```yaml
# .truss/flows/backup.yaml
version: "1"
flow:
  name: backup
on:
  schedule:
    - cron: "0 2 * * *"           # every night at 02:00
notify:
  desktop: true                   # tell me when it fails
steps:
  - id: copy
    run: rsync -a ~/photos/ /mnt/backup/photos/
```

## What you get

- **Run a flow here and now.** `truss run backup` runs it, prints a readable log and keeps it.
- **Run it on its own.** A small background service, the [daemon](daemon.md), starts flows on a
  schedule, when files change, or after another flow, and keeps their history.
- **See what happened.** The command line and [TRUSS Desktop](desktop.md) show every run, every
  step and every exit code. A failure can notify you.
- **Fix it fast.** Look at one step and run only that step ([debug a flow](guide-debugging.md)).

## Is TRUSS the right tool?

TRUSS is for work that belongs on your machine: a build, a sync, a backup, a report, a check. You
run it by hand or let the daemon run it, and you see how it went. It is not a CI service: it has
no server for a team, no pull request checks and no containers.

| You want to | Use |
|---|---|
| Run work on your machine, by hand or on a schedule, and see how it went | TRUSS |
| Build and test on every push, for the whole team | Your CI. It can call `truss run`, so the same flow runs on your laptop and in CI. |
| Try GitHub Actions workflows locally | [act](https://github.com/nektos/act) |
| Isolated builds with a build cache, written in a programming language | [Dagger](https://dagger.io) |
| A list of commands for a project, without history or schedules | Make or [Task](https://taskfile.dev). A TRUSS step can call `make` or `task`. |
| One command at a fixed time, nothing else | cron or a systemd timer |

[TRUSS and other tools](compare.md) compares TRUSS with GitHub Actions, Jenkins, act, Dagger, Make
and cron, and lists what TRUSS does not do.

## The words

| Word | Meaning |
|---|---|
| **Project** | A folder with a `truss.yaml`. Its flows are files in `.truss/flows/`. |
| **Flow** | One YAML file: what to run and when. |
| **Step** | One command of a flow. A step can wait for other steps (`needs`). |
| **Job** | A named group of steps that run one after another. |
| **Run** | One execution of a flow, with its log and result. |
| **Trigger** | Why a run started: `manual`, `schedule`, `catch-up`, `file`, `run` or `local`. |
| **Daemon** | The background service that starts flows and keeps their history. |

## Where TRUSS is going

These are planned and not available yet:

- Install with Homebrew, Scoop or a one-line script.
- Pass values from one step to the next.
- Choose the shell of a step, so one file runs on every system.
- A ready-made setup step and test reports for GitHub Actions and Jenkins. Today a CI step can run `truss run`.
- Let an AI assistant run your flows, safely, through an MCP server.

## Where to start

| To | Read |
|---|---|
| Decide whether TRUSS fits | [TRUSS and other tools](compare.md) |
| Install TRUSS | [Install](install.md) |
| Run your first flow in five minutes | [Quick start](getting-started.md) |
| Do one thing: a schedule, a hook, a notification, a secret | The guides, starting with [schedules](guide-schedules.md) |
| Look up a key of the flow file | [Flow file reference](pipeline-reference.md) |
| Look up a command | [Command line reference](cli.md) |
| Use the browser dashboard | [TRUSS Desktop](desktop.md) |
| Fix a problem | [Troubleshooting](troubleshooting.md) |
