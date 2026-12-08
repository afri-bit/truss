# Feature Specification: A shell per step

**Spec**: `034-shell-per-step` | **Created**: 2026-12-08 | **Status**: In progress (the executor first, the key follows)

Release row "A shell per step" in [`docs/MILESTONE.md`](../../docs/MILESTONE.md) (v0.4.0), plan row 4.
Decision: [ADR 0029](../../docs/decisions/0029-a-shell-is-named-not-chosen-by-path.md). Extends
[`001-host-pipeline-engine`](../001-host-pipeline-engine/spec.md) (the host shell),
[`002-local-run-log`](../002-local-run-log/spec.md) and
[`020-readable-run-log`](../020-readable-run-log/spec.md) (the run log). Risk class: tier 2
(process execution, the pipeline schema, the run-log format).

## Input

A flow says which shell each step needs, so one flow can mix them: a `bash` step, a `pwsh` step,
a `cmd` step. A flow that says nothing runs as it does today.

## User stories

1. **Say what a step needs** (P1). I write `shell: pwsh` on a step, a job or the flow. The step
   runs in PowerShell; a step with no setting runs as before.
2. **A missing shell is clear** (P1). On a host without `pwsh` the step fails before it starts and
   says so, with no exit code. `truss validate` warns, because the flow may be meant for another host.
3. **A flow cannot start a program of its own choosing** (P1). `shell` accepts five names, never
   a path, so reading a flow tells me which shells it can start.

## Requirements

- **FR-001** `shell` is one of `bash`, `sh`, `pwsh`, `powershell`, `cmd` on a step, a job or the
  flow (`flow:`, beside `workdir`). Anything else, a path included, is a validation error naming
  the allowed values. The nearest setting wins: step, then job, then flow. Schema `version` stays `"1"`.
- **FR-002** Without `shell` a step starts exactly as in v0.3: `/bin/sh -c <run>`; on Windows
  `%COMSPEC%` (else `cmd.exe`) with the command line `/s /c "<run>"`. `shell: sh` on Linux and macOS
  and `shell: cmd` on Windows start the same way.
- **FR-003** Each shell starts as in the table. The `run` text is the whole command: TRUSS adds no
  `-e`, `pipefail`, error preference, exit-code wrapper or `-ExecutionPolicy`.

  | `shell` | Program | Arguments | Where |
  |---|---|---|---|
  | `sh` | `/bin/sh`; on Windows `sh.exe` | `-c <run>` | all |
  | `bash` | `bash` | `-c <run>` | all |
  | `pwsh` | `pwsh` | `-NoProfile -NonInteractive -Command <run>` | all |
  | `powershell` | `powershell.exe` | `-NoProfile -NonInteractive -Command <run>` | Windows |
  | `cmd` | `%COMSPEC%` (else `cmd.exe`) | `/s /c "<run>"` | Windows |

  On a host where a shell is not available (`cmd` or `powershell` off Windows, or a program that
  is not installed) the step cannot start (FR-006).
- **FR-004** The program is found on the `PATH` of the TRUSS process, not on the step's `env`
  `PATH` and not relative to its `dir`. An empty or relative `PATH` entry (the current directory)
  is skipped. On Windows only a `.exe` counts, links are followed, and a `bash` or `sh` in a
  `System32`, `Sysnative`, `SysWOW64` or `WindowsApps` folder (the WSL launcher, whose processes are
  outside the job object) is skipped, so a Git for Windows `bash` later on the `PATH` is found. If
  only the launcher is there, the step fails and the message names Git for Windows. A Microsoft
  Store program (an app execution alias under `WindowsApps`, such as a Store `pwsh`) is not
  supported: it is not found. The check against the WSL launcher guards against accidents; it is
  not a boundary against whoever controls TRUSS's own `PATH`.
- **FR-005** Exit codes are the shell's own, not remapped. Cancellation, `timeout` and
  `kill_timeout` work as before: the whole process tree is ended. PowerShell's `-Command` reports
  the code of an `exit N` the text runs; without one it reports 0 or 1 from the last statement, and
  a failing earlier line does not fail the step. This is documented for users, not changed (a step
  that needs more writes `exit $LASTEXITCODE` itself).
- **FR-006** A shell that cannot be found or used fails the step before it starts, as a diagnostic
  with no exit code, never by falling back to the default shell. For example `shell "pwsh" was not
  found on this host`, `shell "cmd" is only available on Windows`, or the message of FR-004 that
  names Git for Windows. Other steps follow the usual failure rules.
- **FR-007** `truss validate` checks the value and the nearest-setting rule, and prints a warning
  (exit code 0) for a named shell missing on this host.
- **FR-008** When a step sets `shell`, its log shows one line after `started`:
  `step <id> shell <name> <path>` (the path is the last field and may hold spaces). A step without
  `shell` logs nothing new, and `setup shell` still names the host's default shell. A notification's `run:` and a hook use the default shell.

## Out of scope

A path or any other program as a shell; a container or remote shell (a later `runner`); making a
flow portable across shells (a `shell` value is a host requirement); `-File` and encoded commands;
fixing the PowerShell 5.1 code page (a step may set `[Console]::OutputEncoding` itself).

## Compatibility

Additive. A flow without `shell` and its run log are unchanged byte for byte. A TRUSS older than
this release that rejects unknown keys rejects `shell`. The log gains one line only for a step that
sets it; readers that look for the known lines still find them, and Desktop shows the new line as
a row in the step's card.

## Delivery

Two pull requests. 1: the executor (start a named shell, find it safely) with this spec and the
decision. 2: the `shell` key (parse, inheritance, validation, `truss validate`), the engine and run
log, `docs/pipeline-reference.md`, `CHANGELOG.md`, the end-to-end script. FR-001, FR-007 and FR-008
land with 2; until then no flow can set `shell`.

## Verification

Executor tests on every OS in CI: each shell's arguments, the default unchanged, an unknown name
refused, a shell not found has no exit code, a planted program in the working directory is not
chosen, the Windows rules (`.exe`, WSL launcher in every path form, the next match is taken) as
pure functions that run everywhere, and a process test per shell that is installed (exit code
kept, output captured, run text with quotes and `%` as written, a stopped step ends). A shell
listed in the `TRUSS_REQUIRE_SHELLS` environment variable fails its test instead of skipping it.
CI does not set it yet: the maintainer adds it to the test step of `ci.yml` (see the pull request).

Not verified on this machine (Linux, no `pwsh`): Windows and macOS runs; `powershell` 5.1 and
`pwsh` exit codes and quoting; Git for Windows `bash` and `sh` (its runtime reads the command line
itself and may expand an unquoted `*` in a one-word command); resolving 8.3 short names and
junctions beyond what Go's `EvalSymlinks` does; a UNC folder on the `PATH`.
