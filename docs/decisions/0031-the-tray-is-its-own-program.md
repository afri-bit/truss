# 0031. The tray is its own program

- Status: Proposed
- Date: 2026-12-08

## Context

The maintainer wants a tray icon in v0.4.0 (milestone, 2026-12-07): it shows whether the daemon
runs and how the last runs went, opens TRUSS Desktop, runs or pauses a flow, starts or stops the
daemon, and carries the desktop notifications of runs. The daemon runs headless (a login service, a
server, CI), so the tray cannot live in it. Decision [0004](0004-desktop-is-an-embedded-web-app.md)
left the tray for later; [0013](0013-macos-resource-figures-through-libsystem.md) keeps releases free
of cgo; [0027](0027-notifications-are-declared-in-the-flow-file.md) point 2 says notifications use
the system's own tool. A tray needs a library, a new third-party dependency, so the library and the
build choice are the maintainer's: this record recommends, it does not add anything.

## Decision

**1. Library: `fyne.io/systray` (recommended).** Checked in the repositories on 2026-12-08.

| | fyne.io/systray | energye/systray | getlantern/systray |
|---|---|---|---|
| Licence | Apache-2.0 | Apache-2.0 | Apache-2.0 |
| Last commit; last tag | 2026-12-06; v1.12.2 (2026-06-09), pin a tag | 2026-01-31; v1.0.3 | 2023-11-10; v1.2.2 |
| macOS | cgo (Cocoa) | cgo (Cocoa) | cgo (Cocoa, WebKit) |
| Linux | no cgo; D-Bus | no cgo; D-Bus | cgo; needs appindicator or ayatana dev packages |
| Windows | no cgo (`x/sys`) | no cgo | no cgo |
| Modules it adds | itself, `godbus/dbus`, `x/sys` | itself, `godbus/dbus` | itself, `golog`, `walk`, `win`, `open-golang`, `govaluate` (in its `go.mod`) |

It is a maintained fork of getlantern/systray and brings `godbus/dbus`, which Linux notifications
with a click also need. On Linux it registers with `org.kde.StatusNotifierWatcher` and again when
one appears; with none it only logs, so the tray checks for a host itself, and on GNOME without the
AppIndicator extension there is no icon. energye is smaller with the same shape; getlantern is
unmaintained. A shim of our own (D-Bus, Win32, Cocoa) would rewrite the library and still need cgo
on macOS. Three modules are new to `go.mod` (it has only `yaml.v3`): pin tags, commit `go.sum`, run
`go mod verify` and `govulncheck` in CI.

**2. Build: a separate `truss-tray` program (recommended).** Only macOS needs cgo.

| | One `truss` with cgo on macOS | Separate `truss-tray` |
|---|---|---|
| Release | Cocoa cannot be built on the Linux runner: darwin builds move to a macOS runner; 0013 no longer holds for `truss` and the daemon | `truss` and the daemon stay `CGO_ENABLED=0`; only darwin `truss-tray` needs a macOS runner |
| `go install` | a Mac needs the Xcode tools | `truss` unchanged; on a Mac `truss-tray` needs the Xcode tools |
| Daemon | links Cocoa and the library into the process that runs steps | no tray code in it |
| Windows | a console window at login | a GUI program (`-H=windowsgui`); no stdout, so messages go to its log |
| Cost | one file | two files per archive; versions must match (the tray refuses write actions when they differ); Homebrew and Scoop install both |

Packaging (row 7 of [the plan](../plan-0.4.0.md)) ships both in one archive per OS. `cmd/truss` must not import the library or
`internal/tray`; a CI step (not there today) checks `go list -deps -test ./cmd/truss` for linux,
darwin and windows with `CGO_ENABLED=0`, and that `cmd/truss-tray` does import the library, so a
guard that matches nothing is noticed. The tray is `cmd/truss-tray` and `internal/tray`, an API
client that imports no daemon or engine package. Detaching a process and opening a URL (today in
`cmd/truss`, per-OS files) move to a small shared package that both programs use.

**3. Process model.** `truss-tray` is its own process. It reads `daemon.json` like the CLI and calls
the daemon API and, once it exists, the event stream. It holds a single-instance lock in the TRUSS
home (a second one exits quietly; a stale lock never blocks a restart), logs there (mode 0600) and
exits with a message when there is no display. On Linux it checks for a session bus itself before calling the
library: `godbus/dbus` v5.1.0 runs `dbus-launch` from `PATH` when it finds none (read in the module),
which would start a program nobody declared. An unset, empty or `autolaunch:` address, with no
bus socket in the runtime folder, counts as no bus (spec 038 tests it). It waits and reconnects when the daemon is down, shows
"stopped", and re-reads and re-checks `daemon.json` on each reconnect. It starts the daemon only on
a menu click (0008), without a console window on Windows. Quit ends only the tray.

**4. Starting it.** `truss desktop` starts `truss-tray` detached (as the daemon is) when a display
exists and none runs; `--no-tray` skips it; `--no-open` and `--demo` never start it. It is found only
beside the running `truss` (`truss-tray.exe` on Windows), symbolic links resolved, never on `PATH`;
the same rule finds `truss` from the tray. Start at login is an explicit command, separate from the
daemon's, that extends [0008](0008-login-start-is-per-user-and-marker-owned.md): per user, a marker,
no shell, the TRUSS home recorded with each format's own quoting, golden tested. 0008's marker text
and its list of three programs grow for the tray; spec 038 fixes both. `truss desktop` never installs
it: this reads the milestone's "starts at login" as opt-in (question 4). A graphical session is
needed, so: an autostart desktop entry on Linux, a launchd agent for the graphical session on macOS,
a per-user logon entry (run only when the user is logged on) on Windows. Spec 038 fixes the command,
the display check, the lock and the Windows entry per system. None is tried yet.

**5. Notifications through the tray (amends 0027 point 2 and, once claimed, point 4).**
The daemon sends a `notification` event (id, run, flow, outcome, title, text) only to event-stream
clients that declared they take notifications; with none it uses the OS tool at once, as in v0.3.0.
The tray claims it with one call that names the notification and the stream id the daemon gave it
on connect (the stream itself only carries events to the tray), before showing it. The daemon decides once per notification, under one lock: the first claim to arrive
answers `200` and is final (the tray shows it, the daemon never repeats it, and a tray that then
fails to show only logs: at most once); any other claim, a claim after the fallback and a claim from a
stream that was not offered the notification answer `409`; no claim within 2 seconds, a stream lost before the claim, or a daemon stopping means the OS
tool at once. The 2 seconds count inside the 15 of spec 030 FR-006. Nothing is replayed after a
reconnect, and the daemon limits subscribers and event size. `truss run --notify` stays on the OS
tool. On Linux the tray shows it over D-Bus and a click opens the run (some servers ignore
actions); the notification carries no token, the tray builds the address on click. On macOS and
Windows the tray does not declare notifications in v0.4.0 (it still gets run events for its icon):
showing one would start another program, and a click needs an application bundle or id that
packaging does not give yet. The daemon keeps the OS tool there, so it shows as the system tool
and not as TRUSS (question 3). Which runs notify stays as 0027 says. The marker, event and claim
call are 6d's scope on top of row 3's stream. Secrets are removed from the text once, before every
channel, in `notify`: today none is (`internal/daemon/notify.go:36` copies the reason), so that is a
separate branch before 6d, a change to spec 030 FR-006.

**6. What the tray may do.** It uses the CLI's token: any process of the same user can read
`daemon.json`, and a second token would add a contract item and stop no attacker. Its limits are
rules of the program, kept by a test of its fixed list of calls. It may read status, flows and runs;
request a run of, pause or resume a registered flow; call `POST /shutdown`; claim a notification;
start the daemon and open a URL as below. It may not:
- start any program but two, each by a fixed name with fixed arguments and no shell: the sibling
  `truss daemon start` (an absolute path), and the system's URL opener (`xdg-open` through `PATH`;
  `/usr/bin/open`; `rundll32.exe` from the system directory), one shared opener that `truss desktop`
  uses too, so the two cannot drift apart, with a URL it built from `daemon.json` and an escaped run id; never a
  command from a flow, a name, a reason, a notification or the API;
- call other routes: not `POST /pipelines` (it registers a flow), `/fs` or the tracked-run routes;
- send the token before `daemon.json` checks out (opened without following links, `O_NOFOLLOW` on
  Unix and a refused reparse point on Windows, then checked on the open file: a regular file of
  this user in a home that is this user's; owner and mode on Unix, owner and folder rights on
  Windows) and the address is a literal loopback address; a stale file whose process is gone or
  foreign is not trusted ([0011](0011-daemon-state-trust-and-endpoint-identity.md); on Windows
  spec 038 fixes what passes and `portability-reviewer` checks it, since the file has its folder's
  rights there);
- use daemon data except as an escaped path segment of a fixed route, checked against the name
  and id grammar, on a click; text from the daemon is shown only as valid UTF-8 with control and
  direction characters removed, cut by length, menu mnemonics escaped, markup escaped; act only on
  notification ids it made, from the notification server's own bus name;
- log the token, a URL it built, `daemon.json` or a notification text; listen on a port.

The opener puts the token in its arguments, as `truss desktop` does today (`docs/daemon.md`): if
no browser runs yet, for as long as that browser runs, and now on every "open Desktop" and
notification click. A short-lived single-use code would end it and is an open follow-up for the
daemon API (question 5). Any process of the same user can click the tray's menu over D-Bus, register
as a tray or claim notifications: the trust level of the token. Starting the daemon from the tray
gives it the session's environment, not the login shell's; spec 038 says so.

## Consequences

- Good: the daemon and `truss` stay free of cgo and tray code; 0013 stands; without a tray, Desktop
  and the OS-tool notifications work as in v0.3.0.
- Bad: two programs per release, a version check, a macOS runner for darwin `truss-tray`, three
  new modules. On GNOME without the extension the tray shows nothing and logs why. The milestone's
  "shown as TRUSS, a click opens the run" holds on Linux only. Nothing per-system here (clicks,
  the missing icon, login entries, the lock, `windowsgui`) is tried yet.
- Amends 0027 point 2 and point 4 (claimed only); its status line says "proposed". Spec 030
  (FR-003, FR-006, Limits) follows with spec 038, and the glossary entry "TRUSS Desktop".
- Follow-ups, each its own branch: a loopback check in `api.Dial` (it sends the token without
  one); markup escaping in the v0.3.0 `notify-send` text; secret removal across channels (before
  6d); the single-use code. Desktop's `#token=` fragment must accept a route, with 6c or 6d, or a
  click opens no run even on Linux. Plan row 6 follows this record.

## Questions for the maintainer

1. **Library.** Recommended `fyne.io/systray` (adds `godbus/dbus` and `x/sys`).
2. **Binary.** Recommended separate `truss-tray`: two files, a version check, a macOS runner.
3. **macOS and Windows.** Accept the OS tool, no click, shown as the system tool and not as TRUSS
   in v0.4.0, or add an application bundle and id to the packaging row?
4. **Start at login.** Recommended an explicit install command. Or should `truss daemon install`
   also install the tray?
5. **Token in the opener's arguments** (visible to other users of the machine for as long as the
   browser runs, on each click) until a single-use code exists: accept for v0.4.0?
6. **"Notify on every failure" in the tray.** Recommended no: it would revisit 0027 (only a
   `notify:` block notifies). If wanted, a daemon-wide default in the daemon configuration is the one
   place for it, shown only in the tray, never through the OS tool.
