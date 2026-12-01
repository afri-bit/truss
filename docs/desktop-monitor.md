# Monitor and Settings

## Monitor

The Monitor page shows how healthy the machine and the daemon are.

![Monitor](images/desktop-monitor.png)

| Area | Shows |
|---|---|
| Tiles | Health, CPU, memory, load average, run slots in use and step processes. |
| CPU and Memory | Charts of the last ten minutes. |
| Cores | The load of each core. |
| Processes | The daemon's process and every step that runs right now, with its CPU and memory. Click a step to open its run. |
| Health | The daemon's checks. |
| Availability | One cell per poll of the daemon: green when it answered, so a gap is easy to see. |
| Daemon | Version, process id, address and home folder. |

Figures come from the daemon on Linux, macOS and Windows. On another system the page says they are
not collected. CPU is a share of the whole machine: 100 means every core is busy. On a run's own
chart the memory line is scaled to fit, so only its shape compares with CPU; the figures above the
chart are the real ones. A run from your terminal is not measured.

## Settings

Open **Settings** from the menu in the header. Settings are kept in this browser and do not change
the daemon.

| Section | Setting | What it does |
|---|---|---|
| Appearance | Theme | Follow the system, or pin light or dark. |
| | Density | Comfortable, or compact to fit more rows. |
| | Sidebar | Expanded, or collapsed to icons (press `[`). |
| | Motion | Full, or reduced: no spinners, pulses or transitions. |
| Data | Refresh interval | How often pages ask the daemon for news: 1, 1.5, 3 or 5 seconds. |
| Log viewer | Wrap long lines | Otherwise lines scroll sideways. |
| | Timestamps | Show the time at the start of each line. |
| | Font size | 11, 12 or 13. |
| Daemon | Facts | Version, address, process id, home folder and parallel runs. |
| | Forget token | Makes this browser forget its access key. Run `truss desktop` to open the page again. |
