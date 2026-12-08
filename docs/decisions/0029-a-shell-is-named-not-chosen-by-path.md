# 0029. A shell is named, not chosen by path

- Status: Proposed
- Date: 2026-12-08

## Context

A flow runs every step with the host's shell. v0.4.0 lets a flow say which shell a step needs
(`shell`), so one flow can mix shells. The pipeline file, the run log and process execution are
public contracts, and a flow file may come from someone else: every process TRUSS starts must be
one the user declared (constitution V). A security and a portability reviewer were asked
separately (event log, 2026-12-08); this record follows what they agree on and settles where
they differed.

## Decision

1. **A closed set of names.** `shell` is `bash`, `sh`, `pwsh`, `powershell` or `cmd`, on a step, a
   job or the flow. Anything else, a path included, is a validation error. The nearest setting
   wins: step, job, flow. Additive: schema `version` stays `"1"`.
2. **Absent means today.** Without `shell` a step starts exactly as in v0.3. `shell: sh` on Unix
   and `shell: cmd` on Windows are that same start. How each shell is started is in
   [spec 034](../../specs/034-shell-per-step/spec.md), FR-003.
3. **No wrapping.** The `run` text is the whole command: no `-e`, `pipefail`, error preference,
   exit-code wrapper or `-ExecutionPolicy` (it would lower the host's policy for any script the
   step calls). A profile is code the flow did not declare, so PowerShell starts with `-NoProfile`.
4. **Lookup is TRUSS's own.** The shell is found on the `PATH` of the TRUSS process, never the
   step's `env` `PATH` and never relative to its `dir`; an empty or relative `PATH` entry is
   skipped. On Windows only an `.exe` counts, and a `bash` or `sh` in a Windows folder
   (`System32`, `Sysnative`, `SysWOW64`, `WindowsApps`: the WSL launcher, whose processes are
   outside the job object) is skipped, so Git's bash later on the `PATH` is found. This guards
   against accidents, not against whoever controls TRUSS's own `PATH`. Store aliases are not
   supported.
5. **A missing shell fails before the step starts**: a diagnostic with no exit code, never a
   fallback to the default shell. `truss validate` checks the value and the nearest-setting rule,
   and warns (exit 0) for a shell missing on this host, because it may run elsewhere.
6. **Exit codes are the shell's own**; cancellation is unchanged (process group, job object).
7. **The run log gains one line**, only for a step that sets `shell` (spec 034, FR-008).
   `setup shell` keeps meaning the host's default shell; logs of flows without `shell` are
   unchanged. A notification's `run:` and a hook keep the default shell.

## Consequences

- Good: a flow names the shell it needs and cannot name a program; the default path does not
  move; old logs and readers keep working.
- Bad: `shell` is a host requirement, not portability. Windows PowerShell 5.1 prints in the OEM
  code page and `-Command` exit codes differ from `pwsh`; the spec says so. An older TRUSS that
  rejects unknown keys rejects `shell`. The Windows rules read paths as text and follow links;
  they are tested on every OS but proven on Windows only in CI.
- Follow-ups: the container design (`runner:`) builds on this key; a path for a shell, if ever
  wanted, needs its own decision and a trust model.
