# webtyp/layout Architecture

## Package Layout

    webtyp/layout/
    ├── app/            # Browser & Demo entry points; BuildMenu: []view.Screen → []layout.UIModule + CanView
    ├── platformd/      # Shell: header, nav rail, hash routing, notifications,
    │                   # the one frame every screen sits in and its cards
    │   └── modules/    # Demo modules, one package each (devices, medicalhistory, about):
    │                   # view + data + icon, owned by the module, not the chassis
    ├── crudview/       # CRUD controller: state machine + orchestration.
    │                   # Draws NO card — hands platformd its Cards().
    ├── chatview/       # Chat view: inbox, presence list, thread & compose bar.
    │                   # Draws NO card — hands platformd its Cards().
    ├── apiexplorer/    # API explorer: reads /_routes (router.RouteTable), one row per
    │                   # endpoint with access and roles, and a form to call it.
    ├── schemaview/     # the database diagram: reads /_schema (erd.Report)
    ├── login/          # Pre-authentication screen: card on a brand backdrop.
    └── landing/        # Public multi-page website: typed sections in call
                        # order, explicit anchors, RenderPages() per URL.

## Ecosystem Placement & Invariants

`webtyp/layout` is the top-level UI presentation layer:
- **Imported only by:**
  1. An application's generated browser main (`web/browser/main.go` calls `appkit.Browser(config.App, layoutapp.New(tools))`; `layout` never imports `appkit`).
  2. The daemon's generated demo main (`web/browser/main.go` in demo mode calls `layoutapp.Demo`).
  3. Developer tools (`webtyp/devtools`).
- **Never imported by a domain module** (domain modules build `view.Screen` or return `view.Demo` from `seed.Demo`; they never import `webtyp/layout`).

## Who owns what

The outline of every screen and its cards have exactly one owner: `platformd`. A module declares what goes in
each card — `view.Screen{Main, Aside{Controls, List, Footer}, Focus}` — and `platformd` draws the frame
(`pd__screen`: exactly the panel, never scrolls) and the cards inside it: one (`pd__cards`) or two side by side
(`pd__cards-split`, a strip of one card at a time on a phone, `Focus` slides between them). Each card scrolls inside
itself (`Scroll()`, which always fades the edge that still hides content), never the frame. No module draws a frame, a card or a scroll area: the content changes, the
outline never does. `tests/screen_fits_test.go` proves it in headless Chrome with the real stylesheet.

`crudview` draws NO card: it is a CRUD controller whose `Cards()` hands `platformd` the form (main card) and
the scope/filter, list and actions (side card's bands), and keeps only the state machine. `chatview` does the same.

`landing` sits outside that trio: it is not an application shell but a public
site, so it owns page-level concerns the others never have — one document per
URL, per-page SEO metadata, and navigation by anchor. A section there holds a
*builder*, not an element: the header and footer are rendered once per emitted
page, and a `dom.Element` has exactly one parent, so a shared instance would
panic on the second page. Components (`infobar`, `sitenav`, `herobanner`,
`statgrid`, `contentcard`) are always embedded through `Render()` — a component
handed to `Child()` as itself serializes from its zero embedded `Element` and
disappears as an empty `<></>`.

The reference demo (the `about`, `devices` and `medicalhistory` modules) lives
in its own repo — [github.com/webtyp/app-demo](https://github.com/webtyp/app-demo) —
so the demo's ORM/storage/input dependencies never enter layout's `go.mod`.
Each module owns its view, its data and its icon (declared shared in the
untagged file, drawn in `<subpkg>/buildassets/svg.go` via `sprite.Define`). The
chassis only ships its own chrome glyphs
(`IconUser`, `IconBrand`, the menu button): content icons are a
module decision, and the rail renders whatever `Module.Icon()` returns.

Three tests in `conformance_test.go` make the split un-reintroducible:

- `TestOnlyOneOwnerOfTheGrid` fails if a second package emits
  `Split`/`MasterDetail` — a second skeleton is how the duplication started.
- `TestNoLocallyDeclaredSeams` rejects a locally-declared `Filterable`-style
  interface that forks an upstream contract.
- `TestEveryCardSlotIsDrawn` fails when a card slot (Main, a `view.Aside` band) exists but is
  never wired into `Render()`.

See [ARQ_REFACTOR.md](ARQ_REFACTOR.md) for why the two skeletons diverged and
what the construction harness has to say about it.

## Chassis contracts and menu assembly (`layout`, `layout/app`)

The contracts a chassis renders — `UIModule`, `GroupModule`, `Described`, `Notifier` — live in the root
package `layout` (aliased in `platformd`), so `crudview` and `apiexplorer` do not import `platformd` and an
app may bring its own chassis.

`layout/app.BuildMenu(screens []view.Screen, ids, allows)` turns the screens modules declare as data
(`view.Screen`) into `[]layout.UIModule` plus a `CanView` rule, without depending on `platformd`. A leaf
is a list (`Presenter`) or a component (`Component` + `Help`), and `BuildMenu` adds the «Developer tools» group (`terminal` glyph) holding the API explorer (`router.ResourceIntrospection`) and the database diagram (`erd.ResourceSchema`). `Platform.CanView == nil` shows nothing. Modules
declare screens in `webtyp/view` and do not import `layout`, so a `layout` release does not force a module
release — except a module whose `Component` screen is built with `chatview` or `crudview` (it imports them). A group has no permission of its own: it is shown only when the user may see at least one child,
and opening it opens the first visible child.

Selects are automatically sourced from a field's `Ref` or `Options` and follow their source presenter.

## Dependencies

    webtyp/layout → webtyp/html (element builders)
    webtyp/layout → webtyp/svg  (Icon helper, *Sprite)
    webtyp/layout → webtyp/dom  (Component, Event, lifecycle)
    webtyp/layout → webtyp/css  (Stylesheet, Token)
	webtyp/layout → webtyp/router (Caller interface)

---


## Platform Capabilities

Modules can declare optional capabilities by implementing interfaces defined in `platformd/capabilities.go`:

- **`Badged`**: A count the nav rail draws over the module's entry.
- **`Described`**: What the module is for (in plain words). The chassis draws a «?» help button beside the module title. When the module has steps, they are drawn in the panel and the panel opens automatically as a welcome card on first visit remembered per person with `webtyp/preferences`.
- **`AlertedModule`**: Alerts a person has not seen yet (`ModuleAlert`). The chassis draws an alert strip above the active module's content.

## Platform Lifecycle (`platformd`)

`Platform` implements `Init(ctx dom.Ctx)` + `Render() *dom.Element`. The framework calls `Init` exactly once when the component is first mounted — no `mounted` guard is needed.

The application chassis is built exclusively from the `Cover`, `Sidebar` and
`SlideDeck` layouts using the style DSL. Sizing, grid flow, mobile reflow, and
drawer navigation are defined by widget-level tokens and layout models. Route
selection and visibility are carried exclusively by reactive state attributes
(`data-current`, `data-open`) tied to `widget.Current` and `widget.Open` states,
completely eliminating legacy CSS class toggles.

`Cover` fixes the shell to the viewport height, so the shell itself never
scrolls; inside the active screen's frame, `pd__screen-scroll` is the only element that does. Any part rendering a bare `<svg>` declares `IconBox` — without a box an
svg falls back to 300×150 and breaks the layout. Both require `widget` v0.4.4 or
later.

### The stage is a SlideDeck, not a scroller

The module stage is **not** a horizontal scroller: panels are absolute layers
parked at `translateX(-100%)`, and the panel carrying `widget.Current` enters
sliding left→right (`SlideDeck`), each panel being an absolutely-positioned
containing block for its own content (a module's floating chrome — crudview's
Fab — resolves against ITS panel). Because the stage never scrolls, a swipe
inside a module's `MasterDetail` strip (the only horizontal snap scroller on the
page) can never chain onto it and drag the app to another section. `Activate`
writes `data-current`; the CSS transition does the rest — no `ScrollIntoView`.

```flowchart TD
A[New Platform] --> B[Render: build DOM tree with signal bindings]
B --> C[Init: create signals, register OnHashChange + OnScrollCapture]
C --> D{hash present?}
D -- yes --> E[Activate hash module]
D -- no --> F[Activate DefaultID / first module]
E & F --> G[Runtime — signals drive all UI updates]
G --> H[user clicks hamburger] --> I[menuOpen.Toggle <br/> BindAttrBool data-open patches UI]
G --> J[Notify called with a Duration] --> K[toastNodes builds desktop + mobile copies]
K --> L[notifications.Set / notificationsMobile.Set <br/> each BindChildren inserts its row]
L --> M{expires?} --> N[time.AfterFunc → dismiss]
L --> O{tap / hover / focus} --> P[dismiss, or pause/resume countdown]
G --> Q[hash changes] --> R[active.Set <br/> DeriveBool patches panel and link data-current]
G --> S[user scrolls a module container] --> T[onScroll: navStowed.Set <br/> hamburger data-open hides/reveals it]
```

### Signal fields on `Platform`

| Field | Type | Bound to |
|---|---|---|
| `active` | `*SignalString` | nav link `BindAttrBool("data-current", DeriveBool(...))`, panel `BindAttrBool("data-current", DeriveBool(...))`, header `BindText(DeriveString(...))` |
| `menuOpen` | `*SignalBool` | nav overlay `BindAttrBool("data-open", ...)`, navigation rail `BindAttrBool("data-open", ...)` |
| `notifications` | `*SignalNodes` | header `msgSlot` container via `BindChildren` |
| `notificationsMobile` | `*SignalNodes` | mobile `msg-slot-mobile` container via `BindChildren` |
| `navIcon` | `*SignalNodes` | hamburger button via `BindChildren` — the active module's glyph |
| `navStowed` | `*SignalBool` | hamburger `BindStateFunc(widget.Open, !Get())` — stowed while scrolling down |

### Activation flow (`Activate`)

`Activate(moduleID)` is the single write point for routing:
1. Early-return if `active == moduleID && !menuOpen` (no-op).
2. Check `p.CanView(moduleID)` if provided; fallback to default if denied.
3. `p.active.Set(moduleID)` — signals patch nav/panel state attributes reactively.
4. `p.menuOpen.Set(false)` — closes the mobile overlay.
5. `p.navIcon.Set(activeIcon().Render(...))` — the hamburger carries the new
   module's glyph on a phone, where no header names the section.
6. `p.lastScrollTop = 0; p.navStowed.Set(false)` — the section refresh resets the
   chrome: the new module starts from the top with the button in reach.
7. `SetHash("#" + moduleID)` — keeps the URL in sync.

### Scroll chrome (`onScroll`)

`Init` registers `OnScrollCapture` (dom's capture-phase document listener): the
`scroll` event does not bubble, and the vertical scrollers live inside other
packages' containers. `onScroll` drives the `navStowed` signal — scrolling down
past an 8px threshold stows the hamburger (`display: none` via
`RevealedBy(widget.Open)` with a negated binding); scrolling up or returning to
the top brings it back. It must be visible at rest: a module that fits without
scrolling would otherwise leave the menu unreachable.

### Notification flow (`Notify` / `dismiss`)

- `Notify(t, msg, d Duration)` appends to `rawNotifications` and calls
  `notifications.Set(toastNodes(""))` and
  `notificationsMobile.Set(toastNodes("-m"))`: every toast renders into BOTH
  slots — the header's `msg-slot` on wide screens and the mobile stack under
  the hamburger, because on a phone the header is `display:none` and a fixed
  descendant of a hidden ancestor is never painted. One `*Element` cannot have
  two parents, so the two copies carry distinct id/key suffixes.
- The duration is a typed decision, not a number: `Auto()` sizes it to the
  message (`clamp(2000ms, 1200ms + words×350ms, 8000ms)`), `Persistent()`
  keeps the toast until dismissed (the right call for errors, WCAG 2.2.1),
  `For(ms)` pins an exact window. Auto-dismiss runs on `time.AfterFunc`,
  which is why `p.mu` guards `rawNotifications`.
- A11y: `role="status"` (polite) for info/success, `role="alert"` (assertive)
  for warning/error. Tapping a toast dismisses it; hovering or focusing pauses
  the countdown (`pauseToast`/`resumeToast`) with the deadline fixed across the
  pause.
- `dismiss`: removes from `rawNotifications` (stopping a pending timer on the
  manual path), re-renders both slots → each `BindChildren` removes one keyed
  row; untouched rows keep DOM identity.

No `Update()` is called anywhere — all UI changes go through signal `Set`.

---

## Header chrome (`platformd`, v0.2.0 pass)

The header is a three-slot frame: **brand** at the leading edge, **messages**
centred (`CenterContent` on `msg-slot`), **user menu** at the trailing edge.
Parts touching the application frame — header, nav, menu, msg, and the
the cards, the `crudview` root — are squared with
`EdgeToEdge()`; interior elements keep their radius.

- **`Platform.Brand`** (`Brand` interface: `BrandName()`, `BrandMark()`) fills the
  leading slot. An empty mark falls back to the shell's `IconBrand` glyph at the
  same box as the avatar (`IconBox(IconLg)` + `Round(RadiusFull)` +
  `HideOverflow`); a `nil` Brand renders no slot at all. `AppName` is NOT a
  fallback: it titles the phone drawer, Brand lives in the desktop header, and
  only one of the two surfaces exists at a time.
- **Notifications** are plain text in severity colour: `Glyph(Subtle|Success|
  Accent|Danger)` emits `color` + `fill: currentColor` with no background box.
  On a phone there is no header to tint, so the same toast becomes a slab —
  `As(Inset)` + radius + `Raise(Floating)` — in the `msg-stack` under the
  hamburger, the severity colours still carried by the glyph variants.
- **Navigation semantics**: the current route renders `As(Accent)` (amber —
  "where I am"), hover renders `As(Inset)` (tonal). The light selection tint
  (`Highlight`) is deliberately not used in the nav; selected rows in consumer
  lists re-point at `Accent` for the same reason.
- **The module's name is the shell's, not the content's.** The `platformd` header
  carries the page's single `<h1>`: the module name (for a module inside a group,
  the active child's label) in a large size beside the app's mark, centred and
  smaller on a phone. The mark opens a panel with the app's name and
  `Platform.AppVersion`; the name is not drawn in the header. The header is the primary surface at every width; the cards draw no
  title band, so the article starts at the top of the frame. Inside the content only
  `<h2>` sections exist (`style.Heading()`).
- **On a phone the hamburger renders the active module's icon** (`navIcon`) instead
  of a fixed hamburger glyph — "you are here, and from here you change". The
  `iconMenu` glyph stays as fallback for a module that declares `Icon() == ""`.

---

## CRUD Layout (`crudview`)

Standard two-column layout: Form (left, 66vw) and List (right, 29vw).

### Structure

```flowchart TD
    CV[CrudView] --> L[Left Column: 66vw]
    CV --> R[Right Column: 29vw]
    L --> D[Description: shown when no record is selected]
    L --> F[Form: dom.Component]
    R --> SC[Scope slot: dom.Component]
    R --> S[Search: server search]
    R --> LIST[List: SignalNodes]
    R --> MORE[Show More: button]
    R --> EM[EmptyMessage: shown when list has no records]
    R --> B[CRUD Bar: Buttons]
```

### The `Scope` slot — which records, not which term

`crudview.Config.Scope dom.Component` is a control rendered in the **list header**,
above the search box, for a selector that decides *which records the list shows* —
"which professional / which área" (its ancestor is the legacy Pa100T professional
dropdown that re-scoped the whole screen). A control that is a **value of the record**
is not a Scope: it is a form field.

Deliberately, `Scope` is **not auto-wired to the list filter** even when it
satisfies `widget.Filterable`: `Filter` (e.g. a calendar) and `Scope` (a doctor)
write into the same single-term `Presenter.Filter(term)`, so together they could
not represent "doctor X + day Y". Changing the scope **re-scopes the data** — the
module that composes the `Scope` calls its presenter + `CrudView.Reload(done)` —
while `Filter` remains the term filter. `crudview` only renders the slot; wiring
is the consumer's, by design.

### Data Flow (`view.Presenter`)

`crudview` is a pure renderer: it never talks to a `router.Caller` and holds no data of its own.
A domain module builds a `view.Presenter` (via `view.New(caller, record, listOp, newList, project,
opts...)`, importing `view`+`model`+`router`, never `layout`) and hands it to `crudview.New(Config{
Presenter: p})`.

Every `view` read and write is **asynchronous**: the result arrives through a `done`
callback (`view` never blocks, never uses a channel — see the CALLBACK_LISTERS master
plan). `crudview` is the renderer that paints from inside those callbacks:

1. `Init` (or a save/delete callback) calls `Reload(done)`, which asks `Presenter.Reload(done)`
   to load the rows declared by `view.Page`; `paint()` repaints from `Presenter.Items()`.
   `filter()` asks the server via `Presenter.Search(term, done)` and `paint()` shows the result.
   Under the list, the «Show more results» button (`moreBtn`) calls `Presenter.More(done)` to
   append the next page while `Presenter.HasMore()` is true, and a muted note displays when no more results exist.
2. Save/Delete/Update follow the same shape: `crudview` syncs form values into
   `Presenter.Record()`, then calls `Presenter.Save([...], done)` /
   `Presenter.Delete([...], done)` / `Presenter.Update([...], done)`. The outcome — success
   or error — arrives through the callback, and only a successful write reloads the list.
   The user-facing hooks (`OnSaved`, `OnDeleted`, `OnUpdated`, and `OnAction` for actions) fire exactly once, with the
   `error` the callback delivered.

### Read-only lists — no form

A presenter with **no write capability** (no `view.Saver`, no `view.Updater`) over a record with no
form widgets — output rows such as a plan, an audit log, "who is connected" — builds a **standalone
list**: `crudview.New` succeeds with no form. A presenter that CAN write over a record without
widgets still fails in `New`, loudly: that is a missing widget declaration, not a read-only screen.

### Actions — commands on the whole list

A presenter may declare **actions** (`view.Actioner`, spec in `webtyp.com/view` SPECS §9): named
commands on the whole list, such as "Apply" on a list of pending network changes. They are not record
edits: no form, usually not undoable.

`crudview` draws one **text button per action** (`name="cv-action-<module>.<entity>.<verb>"`, the text of the action's `router.Operation`) in an action bar
(`crudview__action-bar`) inside the aside's controls band, below the filter — that band keeps its
size, so the list below keeps its fill. Labels are `lang.Translate(action.Label)`:

- disabled while the **presenter** has no items (not the filtered list: a search that hides every
  row does not disable an action over the whole list), and while that action is running;
- with `Confirm` set, the click opens a confirmation modal — a second `modaldialog` built like the
  delete confirmation: the question (`action.Confirm`, translated), **Cancel** and a button labelled
  with the action itself. Two explicit exits, no "×";
- the outcome goes to `CrudView.OnAction func(op router.Operation, err error)`, fired exactly once per run (the
  sibling of `OnSaved`); on success `Presenter.Run` has already reloaded the list.

A presenter with no actions renders no band at all.

### Signal Fields

| Field | Type | Role |
|---|---|---|
| `items` | `*SignalNodes` | Holds the rendered card elements for the list. |
| `selected` | `*SignalString` | Holds the ID of the currently selected item. |
| `search` | `*SignalString` | Holds the current search term; triggers `filter()` (server search). |
| `hasMore` | `*SignalBool` | Mirrors `Presenter.HasMore()`; controls the «Show more results» button. |
| `canSave` | `*SignalBool` | Controls the enabled state of the Save button. |
| `canDelete` | `*SignalBool` | Controls the enabled state of the Delete button. |

### El pegamento vive aquí

The high-level pattern for constructing a CRUD view is `crudview.New(Config)`. This constructor is the single place where the standard CRUD view↔form↔`Presenter` loop is wired:

- A module builds a `view.Presenter` (owns list/select/save/delete against a `router.Caller`) and passes it once via `Config{ParentID, Presenter}`.
- All callbacks (`OnSelect`, `OnNew`, `OnSave`, `OnDelete`, `OnCancel`) are automatically wired.
- Form inputs are automatically populated on selection using `form.LoadValues` with records returned by `Presenter.Select(id)`.
- Saves are validated and synced via `form.SyncValues` before shipping to `Presenter.Save`. The list updates directly by listening to `Presenter.OnChange`, with no reload after save.
- `OnSave`/`OnDelete` are only wired when `Presenter.CanSave()`/`CanDelete()` are true.
- Empty search string placeholders default to `"Search…"`, but can be customized via `Presenter.SearchPlaceholder()`.
- A select/radio/datalist fed by another table (a room's floor) gets its choices automatically from the field's `Ref`/`Options` which follow their source presenter live via `CrudView.SetOptions(fieldName, opts...)`.
- The `OnAfterReload func(list ListView)` hook runs at the end of `Reload()`, right after the list widget has been repopulated via `filter()`. It passes only the concrete `ListView` instance constructed by `Config.List`, adhering to the minimal API surface principle (items do not need to be passed separately as they are accessible directly via `list.Items()`).

#### Child tables in the form

A child whose foreign key is `model.Field.ShownInParentForm` is drawn under the parent's fields (`children.go`): a list
of rows, or tiles and a viewer when its rows are files. A child that is also `OneRowPerParent` is one record, not a
list (`onerow.go`):

- Its fields **replace** the parent's while the record on screen shows it, except those marked
  `model.Field.KeptBesideChild`, drawn after the child's (`form.Form.OnlyKeptBesideChild`); the replaced ones keep
  their values. The parent decides with
  `model.ChildChooser` (a consultation shows its own fields; a procedure shows its report); without it every child shows.
- A new parent that shows such a child is a draft: the row is shown started from it (`model.StartsFromParent`) and
  nothing is saved until the first change, which saves the parent and then creates the row with what the form holds.
  After that every change is auto-saved, field by field, like the parent.
  Opening another record while a save travels keeps what still has to be saved on its own record (`closed_edit.go`,
  `oneRowSection.leave`), and what is typed meanwhile stays to be saved (`form.StartSave`).
- Every record that prints a document (`view.PrintableRecord`) — the record on screen itself and each such row — adds
  a tile named by its `DocumentName()` to the file tiles, the record's first (`report.go`). A tap draws
  `Document(parent, photos)` (`parent` nil for the record itself) with the record's pictures through `Config.Documents`
  (`view.BrowserDeps.Documents`) and shows the PDF in the files' viewer. While it is open, any save of its record or
  change of the pictures redraws it 500 ms after the last one. The tiles show once the record is saved. A printable
  record without `Config.Documents` is a `New` error.

#### Principle: Standard-shaped tests

As a policy established in this layer (C4), no public high-level API should be published without a consumer-shaped test (like `crudview/consumer_test.go`) validating the entire integration of forms, models, and transport logic within this library.

---

**One record per organization.** When the presenter's model declares `OneRecordPerTenant`, `crudview` shows no list
and no «+»: after loading it opens the one record in the form, or the empty form to create it when there is none.

**Buttons on the open record (`view.ChosenButton`).** While one runs, the button is `widget.Busy` (pulsing, disabled)
and the message bar shows its `WhileRunning` text, then `WhenDone` on success. Its `Args` receive the open record with
its key kept even when the form does not send it (a `ServerOnly` id).

## Chat Layout (`chatview`)

`chatview` arranges four chat components (`inboxlist`, `presencelist`, `bubblethread`, `composebar`) in the cards platformd draws (`Cards()`):
- **`Aside`**: a tab strip over a deck (local to `chatview`) holding two tabs ("Conversations" and "People").
- **`Article`**: a header with the open room's title, `bubblethread.BubbleThread`, and `composebar.ComposeBar`.

### Data Flow (`Source`)

Like `crudview`, `chatview` is a pure layout renderer: it never talks to network/transport callers directly. Data operations are delegated asynchronously to a `Source` interface:

```go
type Source interface {
	Rooms(done func(rows []inboxlist.Row, err error))
	Messages(roomID string, done func(bubbles []bubblethread.Bubble, err error))
	Send(roomID, body string, done func(sent bubblethread.Bubble, err error))
	MarkRead(roomID string, done func(err error))
	People(done func(people []presencelist.Person, err error))
	OpenDirect(personID string, done func(roomID string, err error))
}
```

Every `Source` method is asynchronous and calls `done` exactly once upon completion. `chatview` handles selection, reading state, tab switching, and error propagation via `OnError`.

## API Explorer (`apiexplorer`)

A `platformd.UIModule` that reads the server's route table (`GET /_routes`,
`router.MountIntrospection`) and decodes it with `router.RouteTable` — the shape is owned by
`router`, next to its encoder; this package never redeclares it.

- **Why in the browser:** the table is already JSON. Rendering it server side would put the UI
  kit in a Cloudflare Worker (1 MB limit) or in `server/httpd` (absent from edge deployments).
- **Data flow:** `Activate()` fetches `/_routes` (each activation refreshes it); `Init` only wires
  the filter. Rows: method · path · access · permission (`resource:action`) · roles. Guarded routes
  no role holds (`RouteRecord.Orphan()`) are sorted first and styled as danger; `PolicyKnown ==
  false` shows `—`, never an empty list.
- **Trying a route:** path parameters get one input each; the body is built from the route's
  declared `args` (raw JSON only when it declared none); nothing is sent without pressing the
  button, and any method other than GET asks for a second click. A 403 is annotated with the
  permission and who holds it.
- **Never public in production:** the permission map of a service is a map of what to attack.
  Mount `MountIntrospection(...).Requires("api_explorer", model.Read)` and show the module only to
  roles that hold that permission.

A child table whose rows are not files lists its rows and adds one with «Add» when its presenter saves; rows are never edited there. Every child follows the record's `model.ChildChooser`.
