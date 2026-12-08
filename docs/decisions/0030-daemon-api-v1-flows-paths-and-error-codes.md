# 0030. The daemon API v1: flows paths, error codes, and what comes next

- Status: Proposed
- Date: 2026-12-08

## Context

The CLI, TRUSS Desktop and, soon, a tray and an editor extension share one daemon API
(decision 0003). Decision 0021 made "flow" the user's word but kept "pipeline" in every released
machine contract and planned no change. Since then the API grew, and a client cannot tell why a
call failed without reading English: `{"error": "..."}` is all it gets. An unauthenticated caller
can also tell a route from a typo, because the unknown-path answer does not ask for the token.
The daemon runs commands for whoever holds its token, so the shape of its errors and the order of
its checks are part of its safety (constitution V). Consulted in writing: architect and
security-reviewer, 2026-12-08.

## Decision

Settled and built in v0.4.0 part 1 (spec 035):

1. **`flows` paths beside `pipelines`.** `/flows`, `/flows/{name}`, `/flows/{name}/pause`,
   `/resume` and `/runs` answer exactly as the `/pipelines` paths do, from one route table, so the
   two cannot drift. `GET /runs` accepts `flow=` beside `pipeline=`; naming two different flows is
   a 400. The old paths are kept and equivalent, not deprecated: no removal is planned. JSON
   field names stay (`pipeline`, `pipelines`; 0021 point 3). This revisits 0021 point 3 only for
   paths and the run filter.
2. **One error shape with a code.** Every non-2xx body is `{"error": "<message>", "code":
   "<code>"}`. The message is for people and may change; the code is the contract. A code is a
   constant chosen in the daemon, never built from input or error text. The list is closed in
   `internal/api` (`Code*`) and in spec 035: `bad_request` 400, `unauthorized` 401,
   `forbidden_host` 403, `not_local_peer` 403, `permission_denied` 403, `not_found` 404,
   `unknown_endpoint` 404, `already_exists` 409, `conflict` 409, `too_large` 413, `invalid_flow`
   422, `internal` 500, `shutting_down` 503.
3. **Adding a code.** Only when a client can act on it differently. A code is never renamed,
   reused or moved to another status. A client that does not know a code goes by the HTTP status;
   an empty code (a daemon older than v0.4.0) is treated the same way.
4. **Check order.** Host, then token for everything under `/api/` (any version), then the route.
   A caller without the token learns nothing about which paths exist. Any other path under `/api/`
   (any version) and any wrong method answer 404 `unknown_endpoint` to an authenticated caller. A
   path the mux would first clean and redirect (`/api/v1//status`) is redirected to an authenticated
   caller, as before.
5. **An internal error answers `internal error`**, with the cause in the daemon log. A write that failed because the client went away is neither answered nor logged. Messages of
   known errors (4xx) stay as they are.
6. **The Go client** reports `StatusError{Status, Code, Message}`. `Status` is the HTTP status
   (it was `Code`, an int, inside `internal/api`, which is not a public contract). The client keeps
   calling the `/pipelines` paths in this release, because they work with every daemon; it moves
   to `/flows` when the old daemons are no longer a concern.

Decided here, built in later parts (not yet contracts):

7. **Event stream.** `GET /api/v1/events` streams run and flow changes as server-sent events from
   the standard library, behind the same Host and token checks. Authentication is the
   `Authorization` header only: never a query string, cookie or `Last-Event-ID`; a browser
   `EventSource` cannot send it, so Desktop reads the stream with `fetch`. No CORS headers, and a
   request whose `Origin` is present and not this daemon's is refused. Bounded streams (a cap on
   concurrent ones, else 503), a bounded non-blocking queue per client (a slow client is dropped
   and falls back to polling), a write deadline, a heartbeat, and only data the existing endpoints
   already return (log text already masked). Clients may keep polling. Event names and payloads
   are settled in part 2.
8. **OpenAPI.** A file in `docs/` describes `/api/v1`; a test in `internal/daemon` fails when a
   route or an error code is missing from it or extra in it. A validator library would be a new
   dependency and is asked about first.
9. **Compatibility promise.** Within `/api/v1` TRUSS only adds: paths, optional request fields,
   response fields and error codes. Nothing is removed, renamed or retyped. Clients ignore unknown
   fields and codes. A breaking change needs `/api/v2` and an ADR. Written in `docs/daemon-api.md`
   in part 3.

## Consequences

- A script or extension can branch on `code`; messages can be reworded.
- **Unauthenticated callers see a different answer:** an unknown or wrongly spelled `/api/...`
  path without the token was 404 (or a redirect) and is now 401. No authenticated client changes.
- A new daemon answers `/flows`; an older one answers 404 without a code, which a client can
  use to fall back to `/pipelines`.
- `GET /status` does not advertise capabilities yet; whether it should is left to part 2.
- The Go field `StatusError.Code` changes type and meaning; all callers are in this repository.

## Alternatives considered

- **Rename the JSON fields with `/flows`**: breaks every released script; 0021 point 3 says no.
- **A new `/api/v2`**: nothing here is breaking, so it is not needed.
- **Mark `/pipelines` deprecated**: promises a removal nobody plans.
- **RFC 9457 problem details** (`type`, `title`, `status`): a larger shape and a media type for no
  gain to a local API; `error` stays for released clients.
- **Websockets instead of server-sent events**: two-way and a dependency, with no use for it.
