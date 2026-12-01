# Flows

The Flows page lists every flow registered with the daemon. Open one to see its steps, how its
recent runs went, and its settings.

![Flows](images/desktop-pipelines.png)

## The list

Each flow shows its state, schedule, next and last run, and the shape of its steps. Switch between
**cards** and a **list** at the right of the filter. Desktop remembers the choice in this browser.

| You can | How |
|---|---|
| Find a flow | Type in the filter. |
| Run it now | **Run now**. It is disabled for an invalid flow. |
| Pause or resume its schedules | **Pause schedule** and **Resume schedule**. Disabled for a flow without a schedule. Manual runs still work while paused. |
| Forget it | **Unregister**. The file and the run history stay. |

A flow can be **running**, **paused** (its schedules are stopped) or **invalid** (the file does not
load: the reason is shown, and the flow does not run until you fix it).

## Register a flow

The **Register a flow** panel takes the path of a flow file. Type it, or press **Browse…**.

A browser cannot show the full path of a file, so **Browse…** opens a list of your folders. It
starts in your home folder (or the folder of the path you typed) and shows folders and `.yaml` or
`.yml` files by name. Pick a file and its path fills the field. **Show hidden** lists folders that
start with a dot. **Escape** closes the picker. Desktop lists names only; it does not read your
files.

## One flow

Open a flow to see:

| Area | Shows |
|---|---|
| Tiles | Steps, concurrency, overlap, success rate, median duration and the next run. |
| Workflow | The step graph, colored by the result of the last run. |
| Runs | The history of this flow. |
| Configuration | The file, its schedules and its settings. |

The page follows your edits to the file. If you rename the flow in the file, Desktop shows the new
name, and **Registered as** shows the name it was registered under when that differs. The same
actions as in the list are available here.

## Same in the terminal

`truss register`, `truss unregister`, `truss pause`, `truss resume`, `truss trigger` and
`truss pipelines` ([Command line reference](cli.md#registered-flows)).
