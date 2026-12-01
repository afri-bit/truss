# What TRUSS is

TRUSS runs your workflows on your own machine: by hand, on a schedule, when files change, or after
another workflow. It remembers every run. A workflow is a **flow**: a YAML file of steps, each
step a command for your system's shell.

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

| You want to | Use |
|---|---|
| Run a build, sync, backup or report on your machine, by hand or on a schedule, and see how it went | TRUSS |
| Build and test on every push, on GitHub's or Jenkins' machines | Your CI. It can call `truss run`, so the same flow runs on your laptop and in CI. |
| Run GitHub Actions workflows locally | [act](https://github.com/nektos/act) |
| A list of commands for a project, without history or schedules | Make or [Task](https://taskfile.dev). A TRUSS step can call `make` or `task`. |
| One command at a fixed time, nothing else | cron or a systemd timer |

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
- Run TRUSS inside GitHub Actions and Jenkins.
- Let an AI assistant run your flows, safely, through an MCP server.

## Where to start

| To | Read |
|---|---|
| Install TRUSS | [Install](install.md) |
| Run your first flow in five minutes | [Quick start](getting-started.md) |
| Do one thing: a schedule, a hook, a notification, a secret | The guides, starting with [schedules](guide-schedules.md) |
| Look up a key of the flow file | [Flow file reference](pipeline-reference.md) |
| Look up a command | [Command line reference](cli.md) |
| Use the browser dashboard | [TRUSS Desktop](desktop.md) |
| Fix a problem | [Troubleshooting](troubleshooting.md) |
