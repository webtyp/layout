# Plan — One "working…" indicator for every wait

Status: **executed locally 2026-12-18 and verified in `mjosefa-cms` (D1-A, D2-A; component `busybar`, recipe `widgetstyle.Slide()`, `rpc.WatchInFlight`, mounted in `platformd`). Not published yet.**

## What the user sees today

Switching the area in `Reserva de hora` reloads the agenda: 1 to 3 seconds in which nothing moves. The user clicks again, thinks it froze, or does not know whether the click counted. The same happens on every screen that calls the server.

## Rule the owner set

The framework centralises every wait: one animation at the top of the screen says *something is being done*. A module never draws its own spinner.

## What exists (searched in the code, 2026-12-18) and what this plan reuses

| Piece | Where | Use in this plan |
|---|---|---|
| `widget.Busy`, a universal state (`data-busy`) every widget can wear | `widget/state.go` | The bar is a part that wears `Busy` while calls are in flight. No new state. Already used by `assistantpanel` (thinking) and `targethour`. |
| `widgetstyle` rules per state: `When(widget.Busy, part, ...)` | `widgetstyle` | The bar's look (hidden at rest, visible and animated when busy) is declared with the existing recipes. |
| Signals (`NewBool`, `NewString`, `DeriveBool`) and `Show` | `dom` | The in-flight count is a signal; the bar binds `Busy` to `count > 0` with `BindState`. |
| `rpc.Caller`: the one door to the server (`Call`, `CallKeyed`, `Dispatch`) | `rpc/caller.go` | The only place that needs to count. |
| `time.Timer` / `AfterFunc` | `time`, `dom` | The 150 ms show delay, as `idleGuard` already does in `platformd/idle.go`. |
| Message zone at the top of the shell (`pd__msg-slot`) | `layout/platformd` | The bar sits next to it; same top zone, no new layout. |

**What does NOT exist, so it is the only new code:** (1) the counter in `rpc.Caller`; (2) a recipe for an indeterminate sliding bar: `widgetstyle` has `Pulse`, `Breathe`, `Blink`, `Wave`, `Frame` (a flipbook) but nothing that slides a stripe along a bar. If `Frame` cannot draw it, one new recipe `Slide()` is added to `widgetstyle` (a defect of the recipe set, per the widget-styling rule), not CSS written by hand in the component.

Nothing else in the framework shows a global wait: `targethour`, `thumbstrip`, `assistantpanel` and `weekgrid` only mark their own parts as busy.

## Decisions

**D1 — Where the count is taken.**
- A) **In `rpc.Caller`** (recommended): every call, from every module, adds one to a counter when it starts and takes one off when it ends (success or error). No module changes, and a new module is covered on day one.
- B) Each view marks its own waits (`busy.Track(...)`). Every screen has to remember to do it; the ones that forget are the ones that look frozen.

**D2 — What the user sees.**
- A) **A thin animated bar along the top edge of the page** (recommended): visible from any screen, never covers content, the pattern of the web's own loaders (YouTube, GitHub). It appears only after 150 ms of waiting, so quick calls do not flicker, and leaves the moment the wait ends (owner, 2026-12-18: no minimum time, it must show the real wait).
- B) A spinner in the header. Smaller, easy to miss on a phone.

## Stages (each leaves `gotest` green)

1. **`rpc`**: an observable counter of calls in flight (`Caller` exposes it; a signal that changes between 0 and N). Behaviour tests: the count goes up on start, down on success, down on error, down on timeout; two calls at once give 2.
2. **Component** `webtyp/components/busybar` (name to approve): binds `widget.Busy` to the counter and draws the bar with the 150 ms delay. Adds the `Slide()` recipe to `widgetstyle` only if `Frame` cannot do it.
3. **Shell**: `platformd` mounts the bar once, at the top, fed by the app's `Caller`. One line for the app, none for a module.
4. **Check in the browser** on `mjosefa-cms`: change area in `Reserva de hora` and watch the bar; desktop and phone.

## Out of scope

Per-button "sending…" states (they belong to the button), skeleton screens, and progress with a percentage.
