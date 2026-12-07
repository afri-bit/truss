# TRUSS and other tools

TRUSS is not a CI service. It runs your flows on your own machine, when you ask and when you
schedule it, and remembers every run. Most of the tools below run work somewhere else, or only
when something calls them. This page helps you pick, and says what TRUSS does not do.

What other tools call a pipeline or a workflow, TRUSS calls a [flow](overview.md#the-words).

## How TRUSS differs from CI

CI such as GitHub Actions or Jenkins builds and tests a change for everyone, on a server. TRUSS runs
your work on your machine and keeps what happened.

- **It runs where your files and tools already are.** Your shell, your environment, your
  credentials. No image to build, no runner to keep, no push to try a change.
- **It keeps running without you.** The [daemon](daemon.md) starts flows on a schedule, when files
  change or after another flow, and keeps the history. A schedule that passed while the laptop
  slept is skipped or caught up, as you choose.
- **It tells you.** A failure can raise a desktop notification, post to a webhook (Slack, Discord,
  Teams) or run a command.
- **You can look inside a failure.** `truss flows show <flow> <step>` shows a step's command and
  the environment it gets. `truss run <flow> --step <id>` runs just that step.
  See [Debug a failing flow](guide-debugging.md).
- **It is small.** One program, one YAML file per flow. No server to install, no account, no
  database, no container engine.

## Which tool when

| Tool | What it is | Choose it when | Choose TRUSS when |
|---|---|---|---|
| **GitHub Actions** | CI hosted by GitHub, started by repository events and schedules | The work must run on every push or pull request, for the whole team, with results next to the code | You want to run and fix the work on your machine first, or the work is yours alone: backups, syncs, reports, local builds |
| **Jenkins** | A CI server you run, with agents and plugins | A team needs one central server, many agents and approvals | You do not want to run a server for work that stays on one machine |
| **[act](https://github.com/nektos/act)** | Runs GitHub Actions workflows on your machine, in containers | You have Actions workflows and want to try them before pushing | You are not writing for GitHub Actions. TRUSS does not read Actions workflows. |
| **[Dagger](https://dagger.io)** | Pipelines written as code, run in containers by an engine | You want isolated, repeatable builds with a build cache, in a programming language | You want plain commands in a YAML file on the host, with no container engine, and a scheduler and history built in |
| **Make or [Task](https://taskfile.dev)** | A list of commands for a project | You only need named commands, with no history or schedule | You also want schedules, history and notifications. A TRUSS step can call `make` or `task`. |
| **cron or a systemd timer** | Starts one command at a fixed time | One command at a fixed time is all you need | You want several steps that wait for each other, a history you can read in the terminal or in Desktop, and a notice when one fails |

## What TRUSS does not do

Know these before you choose. The gaps that are planned are listed in
[Where TRUSS is going](overview.md#where-truss-is-going).

- **No isolation.** Steps run in your shell with your environment. A flow can behave differently on
  another machine, because the tools and files differ. Running a step in a container is planned,
  not available.
- **Not a team server.** The daemon listens on this machine only. There are no webhooks from
  GitHub, no pull request checks and no shared runners.
- **One shell per system.** A `run` string is a command for the system's shell (`sh` on Linux and
  macOS, `cmd` on Windows), so a flow may need changes to run on another system. See
  [Windows, macOS and Linux](guide-platforms.md). Choosing a shell per step is planned.
- **No matrix builds or artifacts**, and no passing of values from one step to the next yet.

## Use them together

Keep your CI for what must run on every push. A CI step can run the same flow you run on your
laptop, so both use the same commands:

```bash
go install github.com/afri-bit/truss/cmd/truss@latest   # needs Go; or download a release
truss run ci
```

`truss run` needs no daemon and no account. The commands in the flow must exist on the CI machine.
A flow that declares `secrets` needs them in TRUSS's own [secret store](guide-variables.md) on that
machine, because secrets cannot come from the CI's environment yet. A ready-made setup step and test
reports for CI are planned.

## Next

- [What TRUSS is](overview.md)
- [Install](install.md) (prebuilt programs and `go install`), then the [Quick start](getting-started.md)
