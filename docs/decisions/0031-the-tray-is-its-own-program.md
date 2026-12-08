# 0031. The tray is its own program

- Status: Proposed
- Date: 2026-12-08

## Context

The maintainer wants a tray icon in v0.4.0 (milestone, 2026-12-07): it shows whether the daemon
runs and how the last runs went, opens TRUSS Desktop, runs or pauses a flow, starts or stops the
daemon, and carries the desktop notifications of runs. The daemon runs headless (a login service, a
server, CI), so the tray cannot live in it. Decision [0004](0004-truss-desktop-is-a-web-application-embedded-in-the-binary.md)
said Desktop has no tray "yet"; decision [0013](0013-macos-resource-figures-through-libsystem.md) keeps
releases free of cgo; [0027](0027-notifications-are-declared-in-the-flow-file.md) point 2 says
notifications use the system's own tool. A tray needs a library, a new third-party dependency, so
the library and the build choice below are the maintainer's.

## Decision

**1. Library: `fyne.io/systray` (recommended).** Checked in the repositories on 2026-12-08.

| | fyne.io/systray | energye/systray | getlantern/systray |
|---|---|---|---|
| Licence | Apache-2.0 | Apache-2.0 | Apache-2.0 |
| Last commit, last tag | 2026-12-06, v1.12.2 (2026-06-09; pin a tag, not the newer commit) | 2026-01-31, v1.0.3 | 2023-11-10, v1.2.2 |
| macOS | cgo (Cocoa) | cgo (Cocoa) | cgo (Cocoa, WebKit) |
| Linux | no cgo; D-Bus StatusNotifierItem | no cgo; D-Bus | cgo; needs libappindicator or ayatana dev packages |
| Windows | no cgo (`x/sys`) | no cgo | no cgo (`lxn/walk` is in its `go.mod`, used only by an example) |
| New modules | itself, `godbus/dbus`, `x/sys` | itself, `godbus/dbus` | itself, `golog`, `walk`, `win`, `open-golang`, `govaluate` in `go.mod` |

It is the actively maintained fork of getlantern/systray, and its D-Bus code is the one we also
need for Linux notifications. On Linux it registers with `org.kde.StatusNotifierWatcher` and
registers again when one appears later; with none it only logs, so the tray must check for a host
itself, and on GNOME without the AppIndicator extension there is no icon. energye is a smaller
project with the same shape; getlantern is unmaintained and needs C libraries on Linux. A small
shim of our own (D-Bus, Win32, Cocoa) would rewrite what the library does and still need cgo on
macOS.

**2. Build: a separate `truss-tray` program (recommended).** Only macOS needs cgo.

| | One `truss` with cgo on macOS | Separate `truss-tray` |
|---|---|---|
| Release | Cocoa cannot be built from the Linux runner, so darwin builds move to a macOS runner; 0013 no longer holds for `truss` and the daemon | `truss` and the daemon stay `CGO_ENABLED=0`; only darwin `truss-tray` needs a macOS runner |
| `go install` | a Mac needs the Xcode tools | unchanged; `truss-tray` is a second `go install` |
| Daemon | links Cocoa and the library into the process that runs steps | no tray code in it |
| Windows | a console window at login | a GUI program (`-H=windowsgui`), no console; it has no stdout, so its messages go to the log |
| Cost | one file | two files per archive; versions must match (the tray compares its version with the daemon's and says so); Homebrew and Scoop install both |

Packaging (row 7) ships both programs in one archive per OS. `cmd/truss` must never import the
tray library or `internal/tray`; a CI step (not there today) lists `go list -deps -test ./cmd/truss`
for linux, darwin and windows. The tray code is `cmd/truss-tray` and
`internal/tray`, an API client that imports no daemon or engine package.

**3. Process model.** `truss-tray` is its own process. It reads the endpoint file like the CLI, calls
the daemon API and, from row 3, its event stream (until the stream exists it polls). It holds a
single-instance lock in the TRUSS home (a second one exits quietly; spec 038 fixes the lock per
system), logs there, and exits with a message when there is no display or no session bus. It waits and reconnects when the daemon is
down and shows "stopped"; it never starts the daemon on its own (0008). Quit ends only the tray.

**4. Starting it.** `truss desktop` starts `truss-tray` detached when a display exists and none runs;
`--no-tray` skips it; `--no-open` and `--demo` never start it. The program is found only beside the
running `truss` (symbolic links resolved), never on `PATH`; it is started the way the daemon is
(`Setsid` on Unix, `DETACHED_PROCESS` on Windows). Start at login is an explicit command, separate
from the daemon's, that extends the rules of [0008](0008-login-start-is-per-user-and-marker-owned.md)
(per user, a marker, no shell, the TRUSS home recorded): `truss desktop` never installs it (an
interpretation of "starts at login", question 4). The mechanism differs by system because a tray
needs a graphical session: a desktop entry in the autostart folder on Linux, a launchd agent for
the graphical session on macOS, a per-user logon entry on Windows. Spec 038 fixes the command name,
the programs it may start, the display check and the Windows entry; none of it is tried yet.

**5. Notifications through the tray (amends 0027 point 2).** The daemon sends a `notification`
event (id, run, flow, outcome, title, text; never a URL or secret) only to event-stream clients that
marked themselves as a tray. With none connected it uses the OS tool at once, as in v0.3.0. A tray
claims the notification with one call before it shows it; the first claim wins, a later one gets
`409`, and the daemon decides claim or fallback atomically after 2 seconds (inside the 15 seconds
of spec 030 FR-006), so nothing shows twice. This amends 0027 point 4 for a claimed notification:
it is at most once, a tray that claims and then fails to show only logs, with no retry and no
fallback. A claim ends when its stream closes. Notifications are not replayed after a reconnect,
and `truss run --notify` (a local run, no daemon) stays on the OS tool. On Linux a click opens the
run in TRUSS Desktop (question 3 for the other systems); the notification carries no token, the
tray builds the address when clicked. On macOS and Windows the tray does not claim in v0.4.0 and
the daemon keeps the OS tool, because showing it would make the tray start another program (item
6): so "shown as TRUSS" holds on Linux only, until packaging gives an application bundle and id.
Which runs notify stays as 0027 says. Row 3 must provide the tray marker, the event, the claim
call and its codes, and run events for the icon.

**6. What the tray may do.** It uses the CLI's token: any process of the same user can read the
endpoint file anyway, and a second token would add a contract item and stop no attacker. Its limits
are rules of the program, kept by a test of its fixed route list. It may: read status, flows and
runs; request a run of, pause or resume a registered flow; open TRUSS Desktop; run the sibling
`truss daemon start`; call `POST /shutdown`; claim and show a notification. It may not:
- run anything but that absolute sibling path, with fixed arguments; no `PATH`, no shell, no command
  from a flow, a name, a run reason, a notification or the API;
- call other routes (not `POST /pipelines`, which registers a flow, nor `/fs`, nor tracked runs);
- send the token before the endpoint file (a regular file of this user, no group or other access)
  and a literal loopback address check out; data from the daemon is shown, never acted on;
- open a URL it did not build from the endpoint and an escaped run id, or listen on a port;
- show untrusted text raw: valid UTF-8, control and direction characters removed, cut by length,
  menu mnemonics escaped, markup escaped in notification bodies; log the token or a notification text.
The daemon removes secrets from a notification before sending it; a claim lasts only while the
stream that made it stays open, so a stuck tray cannot swallow notifications; it limits subscribers
and event size. The login entry records the TRUSS home, because it starts without a shell.

## Consequences

- Good: the daemon and `truss` stay free of cgo and of tray code; 0013 stands; a desktop session
  without a tray still has Desktop and the OS-tool notifications.
- Bad: two programs per release and a version check; a macOS runner for darwin `truss-tray`.
  Three new modules (see the questions). On GNOME without the extension the tray shows nothing and
  says so in its log and in `truss desktop`.
- Notifications: on Linux a click can open the run (a D-Bus action; some servers ignore actions).
  On macOS a click action needs an application bundle and on Windows an application id; neither
  exists without packaging, so there the daemon keeps the OS tool, no click, and the tray's menu
  lists recent runs. This narrows the milestone's "shown as TRUSS, a click opens the run" to Linux
  (question 3). None of the per-system behaviour here (clicks, no icon on GNOME without the
  extension, login entries, the lock, `windowsgui`) is tried yet.
- Amends [0027](0027-notifications-are-declared-in-the-flow-file.md) point 2, and point 4 for a
  claimed notification; its status line says so. Spec 030 (FR-003, FR-006, Limits) follows with
  spec 038.
- Follow-ups: spec 038 and the glossary entry "TRUSS Desktop"; Desktop's address fragment takes only
  `#token=` today and must accept a route; a CI guard for the dependency; the tray's behaviour with
  no tray host. The dependency is added only after approval, at a tagged version, with `go.sum`,
  `go mod verify` and `govulncheck` in CI.
- Found while consulting, not decided here: `api.Dial` sends the token without checking that the
  address is loopback; `truss desktop` passes the token in the browser's arguments, which other users
  of the machine can read on Linux (a short-lived single-use code would fix it: row 3's call); the
  v0.3.0 `notify-send` text is not escaped for markup. The tray inherits the second until fixed.
- Any local process of the same user can "click" the tray's menu through D-Bus; that is the trust
  level of the token.

## Questions for the maintainer

1. **Library and three new modules.** Recommended: `fyne.io/systray` (adds `godbus/dbus` and `x/sys`).
2. **Binary.** Recommended: separate `truss-tray`. Costs: two files, a version check, a macOS runner.
3. **Click on macOS and Windows.** Accept "no click, a menu of recent runs" for v0.4.0, or add an
   application bundle and id to the packaging row?
4. **Start at login.** The milestone says the tray "also starts at login on a desktop". Recommended
   here: an explicit install command, never a side effect of `truss desktop`. Or should
   `truss daemon install` also install the tray?
5. **"Notify on every failure" in the tray.** Recommended: no. It would revisit 0027 (only a
   `notify:` block notifies). If wanted, a daemon-wide default in the daemon configuration is the one
   place for it; shown only in the tray, never through the OS tool.
