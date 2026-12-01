# Flow file reference

A flow is one YAML file in the `.truss/flows/` folder of a project. This page is the map: every key
you can write, whether it is required, and where it is explained. TRUSS rejects a key it does not
know, so a typo never silently changes what runs. `truss validate` checks a file without running it.

## A complete example

```yaml
# .truss/flows/nightly.yaml
version: "1"                  # required

flow:                         # optional
  name: nightly               # default: the file name
  concurrency: 2              # steps at once; default 1
  overlap: queue              # queue | skip | parallel; default queue
  workdir: app                # where steps start; default: the project folder
  kill_timeout: 10s           # time to stop cleanly; default 10s

on:                           # optional: what starts the flow besides you
  schedule:
    - cron: "0 9 * * 1-5"     # required in a schedule
      timezone: Europe/Berlin # default: this machine's time zone
      missed: skip            # skip | run; default skip
  file:
    paths: [inbox/]           # required in on.file
    ignore: ["**/*.tmp"]
    debounce: 5s              # default 2s
  run:
    flow: build               # required in on.run
    status: succeeded         # succeeded | failed | any; default succeeded

env:                          # optional: variables for every step
  STAGE: nightly

secrets: [GITHUB_TOKEN]       # optional: stored secrets for every step

notify:                       # optional
  on: [failure, recovered]    # default: failure
  desktop: true

jobs:                         # either jobs ...
  build:
    steps:
      - id: compile           # required
        run: make build       # required
        timeout: 10m
  test:
    needs: [build]
    steps:
      - id: unit
        run: make test

# steps:                      # ... or a plain list of steps, never both
#   - id: hello
#     run: echo hello
```

## Every key at a glance

**R** means the key is required where it appears. Everything else is optional.

| Key | | Default | Explained in |
|---|---|---|---|
| `version` | **R** | | here |
| `flow` | | | here |
| `flow.name` | | the file name | here |
| `flow.concurrency` | | `1` | here |
| `flow.overlap` | | `queue` | here |
| `flow.workdir` | | the project folder | here |
| `flow.kill_timeout` | | `10s` | [Steps and jobs](ref-steps.md#how-a-step-is-stopped) |
| `on.schedule[]` | | | [Triggers](ref-triggers.md#onschedule) |
| `on.schedule[].cron` | **R** | | [Triggers](ref-triggers.md#onschedule) |
| `on.schedule[].timezone` | | local time | [Triggers](ref-triggers.md#onschedule) |
| `on.schedule[].missed` | | `skip` | [Triggers](ref-triggers.md#missed-times) |
| `on.file.paths` | **R** | | [Triggers](ref-triggers.md#onfile-start-when-files-change) |
| `on.file.ignore` | | none | [Triggers](ref-triggers.md#onfile-start-when-files-change) |
| `on.file.debounce` | | `2s` | [Triggers](ref-triggers.md#onfile-start-when-files-change) |
| `on.run.flow` | **R** | | [Triggers](ref-triggers.md#onrun-start-when-another-flow-ends) |
| `on.run.status` | | `succeeded` | [Triggers](ref-triggers.md#onrun-start-when-another-flow-ends) |
| `env` | | none | [Variables and secrets](ref-env.md#env) |
| `secrets` | | none | [Variables and secrets](ref-env.md#secrets) |
| `notify.on` | | `failure` | [Notify](ref-notify.md) |
| `notify.desktop` | | `false` | [Notify](ref-notify.md) |
| `notify.webhook.url` | **R** | | [Notify](ref-notify.md#webhook) |
| `notify.webhook.format` | | `generic` | [Notify](ref-notify.md#webhook) |
| `notify.run` | | none | [Notify](ref-notify.md#run-a-command) |
| `steps` | one of the two | | [Steps and jobs](ref-steps.md#steps) |
| `jobs` | one of the two | | [Steps and jobs](ref-steps.md#jobs) |
| `steps[].id` | **R** | | [Steps and jobs](ref-steps.md#steps) |
| `steps[].run` | **R** | | [Steps and jobs](ref-steps.md#steps) |
| `steps[].needs`, `env`, `secrets`, `dir`, `timeout`, `kill_timeout`, `retries`, `retry_delay`, `continue-on-error`, `if` | | | [Steps and jobs](ref-steps.md#steps) |
| `jobs.<id>.steps` | **R** | | [Steps and jobs](ref-steps.md#jobs) |
| `jobs.<id>.needs`, `env`, `secrets`, `dir`, `if` | | | [Steps and jobs](ref-steps.md#jobs) |

A file must have at least one of `steps` or `jobs`, and not both. `notify` needs at least one of
`desktop`, `webhook` or `run`.

The `truss.yaml` project file has its own few keys: see [Project and files](ref-project.md).

## Top level

| Key | Required | Meaning |
|---|---|---|
| `version` | yes | The string `"1"`, in quotes. A bare number `1` is rejected. |
| `flow` | no | The name of the flow and how it runs. Without it, the flow is named after its file. |
| `on` | no | What starts the flow besides you: [`schedule`, `file`, `run`](ref-triggers.md). |
| `env` | no | Variables for every step: [Variables and secrets](ref-env.md#env). |
| `secrets` | no | Stored secrets for every step: [Variables and secrets](ref-env.md#secrets). |
| `notify` | no | Who hears how a run ended: [Notify](ref-notify.md). |
| `steps` | one of the two | A list of steps that can wait for each other. |
| `jobs` | one of the two | Named groups of steps that can wait for each other. |

Older files may call the `flow` block `pipeline`. TRUSS still reads it, but a file holds one or the other.

## `flow`

All keys are optional.

| Key | Default | Meaning |
|---|---|---|
| `name` | the file name without `.yaml` | The name of the flow in logs, in TRUSS Desktop and for the daemon. |
| `concurrency` | `1` | The most steps that run at the same time. A whole number, at least 1. |
| `overlap` | `queue` | What the daemon does when a run is requested while another run of this flow is active. |
| `workdir` | the project folder | The folder steps start in. Relative to the project folder, or absolute. The folder must exist. A job's or step's `dir` replaces it. |
| `kill_timeout` | `10s` | How long a step has to stop on its own before it is killed. [How a step is stopped](ref-steps.md#how-a-step-is-stopped). |

`overlap` values:

| Value | A second run request ... |
|---|---|
| `queue` | waits and starts when the first run ends. |
| `skip` | is dropped and recorded as skipped. Good for schedules that must not pile up. |
| `parallel` | starts next to the first run. |

## Recipes

**A scheduled job that must never overlap itself**

```yaml
version: "1"
flow:
  name: sync-photos
  overlap: skip
on:
  schedule:
    - cron: "*/10 * * * *"
steps:
  - id: sync
    run: rsync -a ~/Pictures/ /Volumes/backup/Pictures/
    timeout: 9m
```

**A morning job that still runs when the laptop opens late**

```yaml
on:
  schedule:
    - cron: "0 9 * * 1-5"
      missed: run
```

**Fan out, then fan in**

```yaml
version: "1"
flow:
  name: release
  concurrency: 4
steps:
  - { id: build,   run: make build }
  - { id: unit,    run: make test,  needs: [build] }
  - { id: lint,    run: make lint,  needs: [build] }
  - { id: package, run: make dist,  needs: [unit, lint] }
```

**Run only if a variable says so**

```yaml
steps:
  - { id: build,  run: make build }
  - { id: deploy, run: make deploy, needs: [build], if: env.STAGE == 'prod' }
```
