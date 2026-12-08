# Daemon HTTP API

This page is for people who write tools against the daemon. It is not part of the user documentation site: for scripts, the `--json` option of the commands is usually easier. The CLI and TRUSS Desktop use this API, and you can too.

Base path `/api/v1`, JSON bodies,
`snake_case` fields, RFC 3339 times, `Authorization: Bearer <token>` on every call, including a
path that does not exist: without the token any `/api/` path answers `401` (after the `Host` check, which answers `403`).

### Errors

A failed call answers with a fitting status and `{"error": "<message>", "code": "<code>"}`. The
message is for people and may change; **branch on `code`**. A daemon older than v0.4.0 sends no
`code`: go by the status. A client that does not know a code goes by its status too, because codes
are only ever added, never renamed or moved to another status. See
[spec 035](../specs/035-daemon-api-v1/spec.md) and
[ADR 0030](decisions/0030-daemon-api-v1-flows-paths-and-error-codes.md).

| Code | Status | When |
|---|---|---|
| `bad_request` | 400 | a malformed request or parameter |
| `unauthorized` | 401 | the token is missing or wrong |
| `forbidden_host` | 403 | the `Host` is not this machine |
| `not_local_peer` | 403 | the directory listing is asked from another machine |
| `permission_denied` | 403 | the daemon may not read the path |
| `not_found` | 404 | the flow, run or listed directory does not exist |
| `unknown_endpoint` | 404 | no such API path or method |
| `already_exists` | 409 | the name is taken by another file |
| `conflict` | 409 | not allowed in the run's state |
| `too_large` | 413 | the request is over its limit |
| `invalid_flow` | 422 | the flow file cannot run as it is, or cannot be read when it is registered |
| `internal` | 500 | anything else (the message is `internal error`; the cause is in the daemon log) |
| `shutting_down` | 503 | the daemon is stopping |

### Flows and pipelines

A flow is served under `/flows` and under `/pipelines`; the two answer the same. Prefer `/flows`.
The old paths are kept, not deprecated, and the JSON keeps its field names (`pipeline`,
`pipelines`) ([ADR 0021](decisions/0021-flow-is-the-word.md)). `GET /runs` takes `flow=` or
`pipeline=`. A daemon older than v0.4.0 answers `/flows` with `404` and no code.

| Method and path | Does |
|---|---|
| `GET /status` | Version, address, counts, limits. |
| `GET /metrics` | CPU and memory of the machine, the daemon and each running step, plus ten minutes of host history. See [Resource figures](#resource-figures). |
| `POST /shutdown` | Stops the daemon. |
| `GET /flows` (or `/pipelines`) | Registered flows with schedules, step graph and last run. `name` is the name the file gives; `registered_name` is the name it was registered under, when that differs. Any call that takes `{name}` accepts either. |
| `POST /flows` | Registers `{"path": "/abs/file.yaml", "name": "optional"}`. |
| `GET /flows/{name}` | One flow. |
| `DELETE /flows/{name}` | Unregisters it. |
| `POST /flows/{name}/pause`, `/resume` | Stops or restarts its schedules. |
| `POST /flows/{name}/runs` | Requests a run; answers `202` with the run. |
| `GET /fs?path=&hidden=` | Lists one directory for the register dialog: names of folders and `.yaml`/`.yml` files, never content. Empty `path` is your home. Answers `{path, parent, roots, entries[{name, kind, link}], truncated}`. See [decision 0010](decisions/0010-desktop-file-picker-lists-names-only.md). |
| `GET /runs?flow=&limit=` | Runs, newest first. |
| `GET /runs/{id}` | One run with its steps. |
| `POST /runs/{id}/cancel` | Cancels it. |
| `POST /runs` | Opens a *tracked local run* (see below): `{"pipeline": "name", "steps": [{"id": "a", "needs": []}]}`. Answers `201` with the run in state `running`. |
| `POST /runs/{id}/steps` | Reports a step of a local run: `{"id", "status", "exit_code", "error"}`. |
| `POST /runs/{id}/log?offset=` | Appends text to a local run's log at its current end; answers `204` with the headers below. Max 256 KiB. |
| `POST /runs/{id}/finish` | Closes a local run: `{"status": "succeeded" \| "failed" \| "cancelled", "reason"}`. |
| `GET /runs/{id}/log?offset=` | Log text from a byte offset. `X-Truss-Log-Offset` is the next offset, `X-Truss-Run-Status` the run status; an empty body for a finished run means the log is complete. |

Each step of a run the daemon started has `pid`, the process id of its current or last attempt.

### Resource figures

The daemon samples every 2 seconds and keeps ten minutes of host history in memory; it starts no
process and writes nothing to do so. `GET /metrics` answers:

```json
{
  "supported": true, "os": "linux", "interval_seconds": 2, "sampled_at": "2026-11-13T09:00:02Z",
  "host": {"cpu_percent": 23.4, "cores": [31.0, 15.8], "memory_total_bytes": 17179869184,
           "memory_used_bytes": 9126805504, "load": [0.52, 0.58, 0.59]},
  "daemon": {"pid": 4242, "cpu_percent": 0.4, "rss_bytes": 41943040, "threads": 14, "processes": 1, "tree": false},
  "steps": [{"run_id": "20261113-090001-a1b2c3", "step_id": "test/unit", "pid": 5123,
             "cpu_percent": 12.5, "rss_bytes": 104857600, "threads": 9, "processes": 3, "tree": true}],
  "history": [{"at": "2026-11-13T09:00:00Z", "cpu_percent": 21.0, "memory_used_bytes": 9120000000}]
}
```

- CPU percentages are shares of the whole machine: 100 means every core is busy.
- **Linux** reads `/proc`. A step counts its whole process group (`tree: true`); a process that
  moves to a group of its own (`setsid`, a daemonising tool) is no longer counted.
- **Windows** uses system calls and counts the step's shell only (`tree: false`); it has no `load`
  and no `threads`.
- **macOS** uses system calls. Like Linux, a step counts its whole process group (`tree: true`)
  and the host has `load`. Memory used is what Activity Monitor calls *Memory Used*. Processes
  of another user (a step that runs `sudo`) cannot be read and are left out.
- **Other systems**: `supported` is `false` and `reason` says why. There is no `host`,
  `steps` and `history` are empty, and `daemon` has only its `pid`.
- Only steps whose attempt is running now are listed. Tracked local runs are not measured.

See [spec 015](../specs/015-resource-metrics/spec.md) and
[decisions 0012](decisions/0012-daemon-samples-resources-with-the-standard-library.md) and
[0013](decisions/0013-macos-resource-figures-through-libsystem.md).

### Tracked local runs

`truss run --track` runs a flow in your shell, as `truss run` does, and reports it through
the four `POST /runs...` endpoints above, so it appears in `truss runs` and Desktop with the
trigger `local`. The daemon never starts it and it does not use a slot of `--max-runs` or block
the overlap policy of a flow of the same name. Only a `local` run that is `running` accepts
reports; anything else answers `409`. Bodies over the limits answer `413`; a log append must start
where the log ends (`409`), and repeating one the log already holds is harmless.

Cancelling a local run (Desktop, `truss cancel`, `POST /runs/{id}/cancel`) closes its record at
once and asks the CLI to stop: it notices within a fraction of a second and ends the run's
processes like an interrupt. If the daemon stops while a local run is `running`, the run is
closed as `failed`; the process in your shell carries on and stops reporting. See
[ADR 0007](decisions/0007-tracked-local-runs.md).

```console
$ TOKEN=$(jq -r .token ~/.truss/daemon.json)
$ curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:7878/api/v1/status
```

