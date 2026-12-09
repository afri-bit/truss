# Feature Specification: A clean daemon API, part 1

**Spec**: `035-daemon-api-v1` | **Created**: 2026-12-08 | **Status**: Implemented (part 1)

Release row "A clean daemon API" in [`docs/MILESTONE.md`](../../docs/MILESTONE.md) (v0.4.0), plan
row 3. Risk class: tier 2 (the daemon API is a public contract). Decisions:
[ADR 0030](../../docs/decisions/0030-daemon-api-v1-flows-paths-and-error-codes.md), which revisits
[0021](../../docs/decisions/0021-flow-is-the-word.md). Builds on spec
[006](../006-daemon-registry-and-scheduling/spec.md). This part covers the `flows` paths and the error shape. The
event stream, the OpenAPI file and the written promise come in later parts and are not yet required.

## User stories

1. **Say "flow" to the API** (P1). A tool author calls `/api/v1/flows` and gets what the CLI and
   Desktop get from `/pipelines`, without learning a second word.
2. **Know why a call failed** (P1). A script branches on a stable `code`, not on English text.
3. **Learn nothing without the token** (P1). A caller that has no token or the wrong Host cannot
   tell which paths exist.

## Requirements

- **FR-001** `GET` and `POST /flows`, `GET` and `DELETE /flows/{name}`, `POST
  /flows/{name}/pause`, `/resume` and `/runs` exist and answer exactly as the same `/pipelines`
  path: same status, same body. Both prefixes are served from one table.
- **FR-002** The old `/pipelines` paths and every JSON field name keep working unchanged
  (`pipeline`, `pipelines`).
- **FR-003** `GET /runs` accepts `flow=` beside `pipeline=` with the same meaning. Both given with
  the same value is fine; different values answer `400 bad_request`.
- **FR-004** Every non-2xx answer under `/api/` has the body `{"error": "<message>", "code":
  "<code>"}`, both always present. The code is one of the table below, chosen by the daemon and
  never built from input.
- **FR-005** A code is never renamed, reused or moved to another status. New codes may be added.
  Clients treat an unknown or empty code by its HTTP status.
- **FR-006** Checks run in this order: Host (`403 forbidden_host`), then the token for any path
  under `/api/` of any version (`401 unauthorized`, one code for missing and wrong), then the
  route. Without the token, no path answers 404, 405 or a redirect.
- **FR-007** An error that no code maps answers `500 internal` with the message `internal error`;
  the cause goes to the daemon log, not to the caller.
- **FR-008** The Go client's `api.StatusError` has `Status` (HTTP), `Code` and `Message`. A body
  with no code (a daemon older than v0.4.0) gives an empty `Code`.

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
| `internal` | 500 | anything else |
| `shutting_down` | 503 | the daemon is stopping |

## Compatibility note

Additive for every authenticated client: new paths, a new filter name, a new field `code`. Three
observable changes, all deliberate:

1. An unauthenticated request to an unknown or misspelled `/api/...` path answers `401`, where it
   answered `404` (or a redirect). The token check now comes before the route.
2. An internal error's message is `internal error` where it carried the system's text.
3. In `internal/api` (not a public contract), `StatusError.Code` was the HTTP status (an int); it is
   now `Status`, and `Code` is the string code.

## Acceptance

Contract tests in `internal/daemon/api_v1_test.go` (every flows path equals its pipelines path;
the runs filter; one case per code; no path answers without the token or with a foreign Host, for
both prefixes and four methods, and nothing is registered or stopped by those calls; an
unmapped error hides its cause) and `internal/api/client_test.go` (an answer with and without a
code).

## Out of scope (later parts, ADR 0030 points 7 to 9)

The event stream, the OpenAPI file and its test, the `/api/v1` promise in `docs/daemon-api.md`,
Desktop on the stream.
