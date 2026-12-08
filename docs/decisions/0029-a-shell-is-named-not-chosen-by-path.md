# 0029. A shell is named, not chosen by path

- Status: Proposed
- Date: 2026-12-08

## Context

A flow runs every step with the host's shell (`/bin/sh`, or `%COMSPEC%` on Windows). v0.4.0 lets a
flow say which shell a step needs (`shell`), so one flow can mix shells and names what each step
requires. The pipeline file, the run log and process execution are public contracts, and a flow
file may come from someone else: every process TRUSS starts must be one the user declared
(constitution V). Two reviewers (security and portability) were asked separately; this record
follows the points they agree on and settles where they differed.

## Decision

1. **A closed set of names.** `shell` is `bash`, `sh`, `pwsh`, `powershell` or `cmd`, on a step, a
   job or the flow (`flow:` next to `workdir`). Any other value, a path included, is a validation
   error. The nearest setting wins: step, job, flow. The key is additive; `version` stays `"1"`.
2. **Absent means today.** Without `shell` a step starts exactly as before: `/bin/sh -c`, and on
   Windows `%COMSPEC%` (else `cmd.exe`) with `/s /c "<run>"`. `shell: sh` on Unix and `shell: cmd`
   on Windows are that same start.
3. **How each starts.** The `run` text is the whole command: TRUSS adds no `-e`, `pipefail`,
   error preference, exit-code wrapper or `-ExecutionPolicy`.

   | Value | Program | Arguments |
   |---|---|---|
   | `sh` | Unix `/bin/sh`; Windows `sh.exe` | `-c <run>` |
   | `bash` | `bash` | `-c <run>` |
   | `pwsh` | `pwsh` | `-NoProfile -NonInteractive -Command <run>` |
   | `powershell` | Windows `powershell.exe` | same as `pwsh` |
   | `cmd` | Windows only, as the default | raw `/s /c "<run>"` |

   The raw Windows command line is built for `cmd` only; other shells get Go's own quoting.
4. **Lookup is TRUSS's own.** The program is found on the PATH of the TRUSS process, never the
   step's `env` PATH or its `dir`. A result that Go reports as relative to the current directory is
   refused. On Windows the file must be a `.exe`, and a `bash` or `sh` under `%SystemRoot%` or
   `WindowsApps` (the WSL launcher, which lives outside the job object) is refused with a message
   that names Git for Windows.
5. **A missing shell fails before the step starts**: a diagnostic with no exit code (`shell "pwsh"
   was not found on this host`). `truss validate` checks the value only and prints a **warning**
   (exit 0) for a shell missing here, because it may run on another host than the flow.
6. **Exit codes are the shell's own**, not remapped; cancellation is unchanged (process group,
   job object). What a shell reports for `-Command` is documented in the spec, not changed.
7. **The run log gains one line**, only when a step sets `shell`: `step <id> shell <name> <path>`
   after `started`. `setup shell` keeps meaning "the host's default shell". Logs of flows without
   `shell` are byte for byte as before.
8. Other callers (a notification's `run:`, hooks) keep the default shell.

## Consequences

- Good: a flow names the shell it needs, and cannot name a program; the default path does not
  move; old logs and readers keep working.
- Bad: `shell` is a host requirement, not portability (a `shell: cmd` flow does not run on Linux).
  Windows PowerShell 5.1 prints in the OEM code page and its `-Command` exit codes differ from
  `pwsh`; the spec states both. An older TRUSS that rejects unknown keys rejects `shell`.
- Follow-ups: the container design (`runner:`) builds on this key; an absolute path for a shell,
  if ever wanted, needs its own decision and a trust model.
