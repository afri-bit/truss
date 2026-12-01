# Runs

The Runs page lists every run: those the daemon started or skipped, and those tracked from your
terminal with `truss run --track`. Newest first.

## The list

| You can | How |
|---|---|
| Filter by status | The buttons above the list: `all`, `queued`, `running`, `succeeded`, `failed`, `cancelled`, `skipped`. Each shows its count. |
| Filter by text | Type in the box: it matches the flow, the run id or the trigger. |
| Open a run | Click it. |

A **local** badge in the Trigger column marks a run from your terminal.

## One run

![A live run](images/desktop-run.png)

The page of a run shows:

| Area | Shows |
|---|---|
| Header | Progress, when it started or ended, the steps running now, its processes. |
| Steps | Each step, its state and how far the run is. Click a step to see only its output. |
| Workflow | The step graph, with the running step highlighted. |
| Log | The log, live while the run goes. |
| Resources | CPU and memory of the run, from the moment you open the page. |
| Configuration | The file and the settings of the run. |

| You can | How |
|---|---|
| Stop a running run | **Cancel**. Its steps are asked to stop, then ended. |
| Run it again | **Re-run**. Not offered for a run from your terminal, which has no registered flow behind it. |
| Search the log | The **Find** box. Only the steps with a match are shown, opened. |
| Open or close every step's output | The two buttons in the log's bar. |
| Wrap long lines or follow the end | The **Wrap** and **Follow** buttons. |

### Reading the log

The log is the same text `truss run` prints, shown as cards:

- **Setup:** the machine the steps ran on: system, architecture, shell and folder.
- One card per **step**: its name, its state, how long it took, and its output with line numbers
  counted from 1 in that card. Steps that run at the same time each keep their own card, so their
  lines never mix.
- **Summary:** how the run ended.

A step that succeeded starts closed. A step that is running, failed or stopped starts open, and so
is the summary. Click a card to open or close it.

## Same in the terminal

`truss runs`, `truss runs show <run-id>`, `truss logs <run-id>` and `truss cancel <run-id>`
([Command line reference](cli.md#runs)).
