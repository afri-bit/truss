# Dashboard

The Dashboard is the first page. It answers one question: how is everything today?

![Dashboard](images/desktop-dashboard.png)

## What you see

The header shows how many runs can go at once and how long the daemon has been up.

| Tile | Shows |
|---|---|
| Flows registered | How many flows the daemon knows, and how many have a schedule. |
| Running now | Runs going right now, of the slots available. |
| Queued | Runs waiting for a free slot. |
| Succeeded today | Runs that succeeded since midnight, and their average time. |
| Failed today | Runs that failed since midnight, and the failure rate. |
| Skipped today | Runs skipped because of `overlap` or a missed schedule. |

| Panel | Shows |
|---|---|
| Active runs | Every run that is running or queued, with its progress. |
| Activity | Runs started per hour over the last 24 hours. |
| Recent runs | The latest runs and how they ended. **All runs** opens the Runs page. |
| System | CPU and memory of this machine. **Monitor** opens the Monitor page. |
| Health | Whether the daemon and the checks are fine. |
| Coming up | The next scheduled runs and their flows. |

## What you can do

- Press **Register flow** to add a flow ([Flows](desktop-flows.md#register-a-flow)).
- Click a run to open it ([Runs](desktop-runs.md)), or a flow to open it ([Flows](desktop-flows.md)).
- Press `/` to jump to any flow or run by name.

## Same in the terminal

`truss status` is the one-screen summary, and `truss dashboard` draws a live version in plain text.
