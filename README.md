# layout
<img src="docs/img/badges.svg">

The framework's one panel layout (`layout/app`): every app draws its screens with it and configures it with data, never replaces it (ARCHITECTURE D97)

## Docs

Permanent documentation only — plans and stages live outside the README and are ephemeral.

- [Architecture](docs/ARCHITECTURE.md) — package layout, platform lifecycle, signal fields, activation and notification flows
- [Translation Dictionary](docs/DICTIONARY.md) — how consumers provide a translation dictionary for layout's UI chrome
- [Refactor arquitectónico](docs/ARQ_REFACTOR.md) — por qué `crudview` y `twocolumns` deben fusionarse, evaluado contra el construction harness
- [Reverse Engineering](docs/IE_LAYOUT.md) — Reference from pa100t shell
- [Reverse Engineering Module](docs/IE_MODULE_CONTENT.md) — Reference from pa100t crud module
- [`api-design` skill](https://github.com/webtyp/devskills/blob/main/skills/api-design/SKILL.md) — ecosystem principles: typed, explicit APIs that fail at compile time

## Theming — surface vs tint vs inherited ink

A consumer sets the palette in one place, `config/buildassets/css.go`, and may express the
primary colour either way — layouts must render correctly under both:

- **solid** — `css.Set(css.ColorPrimary, "#…")` rewrites `--color-primary`;
  every consumer (fills, icon tints, text, borders) repaints.
- **gradient** — `css.SetGradient(css.ColorPrimary, "135deg", from, to)` adds a
  companion `--color-primary-image` painted as `background-image` on **every
  element styled `style.As(style.Primary)`**. It is a *surface-only* mechanism
  by construction; each element re-origins the gradient over its own box.

So an element must pick the right primitive:

| Intent | Primitive | Emits |
|---|---|---|
| A filled surface — button, chip, card, panel, a band with its own colour | `style.As(X)` | background + text + border + radius default. Reads the gradient. |
| A tinted icon / text on the element's *own* neutral background | `style.Glyph(X)` | `color: var(--color-<x>)` (X's **base** colour). No background. |
| Text sitting on an ancestor already `style.As(X)` of the same family | *nothing* | `color` inherits `--color-on-<x>` (the reset sets no `color` on `h1..h6`). |

`style.As(X)` used only to colour text drags in a background, border and radius (a detached rectangle under a
gradient). Icons paint through `currentColor`, always solid: a gradient never reaches an icon.

## Packages

Each subpackage keeps its runtime UI in the package root and its build-time CSS/SVG/JS producers in `<subpkg>/buildassets/` (`RenderCSS`, `IconSvg`, `RenderJS`).

### layout & layout/app

The `layout` package defines the root chassis contracts: `UIModule` (identity, presentation, activation), `GroupModule` (nested children), and `Described` (help strings and steps). These allow a module to declare its capabilities without importing a specific shell.

The `webtyp.com/layout/app` subpackage (`layoutapp`) owns the browser entry points:
- **Run the app's browser** → `browser.Run(config.App, config.Browser, layoutapp.New(devtools.Menu()))` (generated into `web/browser/main.go` by `appkitc`; the app does not write it). It queries `authority.me` for the profile, routes to first-setup, login, or the platform chassis, and manages user session and idle timeouts.
- **A module's demo** → the module returns `view.Demo` from `seed.Demo`; the daemon calls `layoutapp.Demo(seed.Demo)`. The address picks the case (`?case=1`, the first by default): who it acts as and the devices it simulates (`view.DemoDevices`); with several cases the person's menu lists them ([app/demo.go](app/demo.go)). A module's wasm test runs `demotest.EveryCase(t, seed.Demo)`: every case must open ([app/demotest](app/demotest/demotest.go)).
- **«Peripherals»** in the person's menu, with no module configuring it: added when one view offers the camera (`Menu.OffersCamera`), it opens the [peripheral check](https://github.com/webtyp/components/blob/main/peripheralcheck/README.md) full screen, saving nothing ([app/peripherals.go](app/peripherals.go)).
- `app.BuildMenu`: turns a tree of `view.Screen` into a layout-agnostic `[]layout.UIModule` plus a `CanView` rule for visibility based on user permissions.

- `layout.SumOf`: combines any slice of `countbadge.CountBadge` into one reactive badge taking the most urgent visible level.

### platformd

The platform shell, providing the header, navigation rail, and module hosting.
The stage is a slide-deck of layers (not a scroller): the active module slides
in left→right, and a swipe inside a module can never chain onto the stage. On a
phone the hamburger carries the active module's icon and stows while you scroll
down.

- `Platform.Brand` (`BrandName()`/`BrandMark()`): optional leading header slot; empty mark falls back to the shell's default glyph.

The reference demo lives in [github.com/webtyp/app-demo](https://github.com/webtyp/app-demo), so its dependencies do
not weigh on this `go.mod`. Each module owns its view, data and icon; adding one is a package plus one line in
`p.Modules`, no `if` in the shell.

### apiexplorer

A screen that lists every endpoint of the running server (`GET /_routes`) with its access,
permission and the roles that hold it, and lets an authorized user call each one. Never expose
it publicly in production — see `apiexplorer/README.md`. In the menu it lives inside the «Developer tools» group.

An app with a server hands its tools already built: `app.Tools{Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer()), schemaview.Screen(schemaview.FromServer())}}` (that is what `devtools.Menu()` returns with `-tags dev`). `layout/app` names no tool, so an app built without them never carries their code to the browser. A demo uses `app.LocalTools([]crud.Module{mod}, ddl.Step{Name: "shop", Run: migrate.Migrate})` to build them from in-process data. Passing no tools (`app.Tools{}`) leaves the whole group out.

`app.Tools{ScreenWatchers: []view.ScreenWatcher{…}}` tells each watcher the screen the person opens (`view.Screen`, or only its ID for a developer screen): an AI assistant puts it in its context, `webtyp.com/webmcp` registers that screen's agent tools. The chassis calls `platformd.Platform.OnScreenShown`; nothing else knows who listens.

### schemaview

A screen that displays the app's database diagram (`GET /_schema`) and the list of model errors, each jumping to its table. It requires permission `db_schema:read` and is never public — served by `webtyp.com/appkit` when the app passes `Migrations`. In the menu it lives as the second child of the «Developer tools» group.

### crudview

A CRUD controller (form left, list right) that replicates the Pa100T experience. Draws no card of its own — `Cards()` hands platformd the form as the main card and search/list/actions as the side card's bands; it owns only the state machine.

- **Preconfigure, don't assemble**: The composition root should use the high-level constructor `crudview.New(crudview.Config)` to wire the entire form↔list↔transport cycle once per module.
- **Presenter-Based**: Takes a `view.Presenter` that handles list, selection, saving, and deleting.
- **Files of a child record**: a child whose rows are files shows them as tiles with a viewer above; when its file field takes photos the camera is offered, at the size the field asks (`input.FileKind.KeepsFullQuality`) ([crudview/children.go](crudview/children.go)).
- **A child the record holds once** (`OneRowPerParent`): its fields replace the parent's (but those `KeptBesideChild`) when the parent asks for it (`model.ChildChooser`); a new parent starts the row from itself and saves both on the first change; every printable record (`view.PrintableRecord`: the record itself, and such a row) adds a tile named by the document that shows its PDF in the files' viewer (`Config.Documents`) ([crudview/onerow.go](crudview/onerow.go), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#child-tables-in-the-form)).
- **Paged and searched on the server**: The list is loaded as the module's `view.Page` declares, searched on the server, and shows «Show more results» while there are more rows; see [LIST_PAGING.md](https://github.com/webtyp/view/blob/main/docs/LIST_PAGING.md).

```go
view, err := crudview.New(crudview.Config{
    ParentID:  "my-module",
    Presenter: myPresenter,
})
```

### login

The pre-authentication screen: an elevated card centered on a full-bleed brand
backdrop (`As(Primary)`, so each app brings its own `--color-primary`), with an
optional corner mark pinned to the viewport independently of the card's height.

It is served pre-rendered from the server using `RenderHTML()`, and the supplied `Form`
component should be configured in SSR mode (e.g. `SetSSR(true)`) to support functioning
without JavaScript.

It owns none of the form's fields or validation. `Form` is built by the
composition root exactly like `platformd.Platform.Modules` are, so the package
never assumes a shape for what it centers — only that it renders.

```go
(&login.Login{
    Title:    "Demo CMS",
    Subtitle: "Ingrese sus credenciales para continuar", // optional
    Form:     myLoginForm.Render(),
    LogoMark: crestDataURI, // optional — a URL/data-URI, not an svg.Icon
}).Render()
```

`LogoMark` mirrors `platformd.Brand.BrandMark`'s contract: a crest or seal is a
full-color image, not a `currentColor` glyph this package could recolor.

### landing

The public website layout: several URLs, each with its own metadata, built from
typed data instead of session state. The other four packages are application
shells — one screen, logged in, internal navigation; this one is a site.

Sections are composed in call order and each one names its navigation anchor
explicitly with `.At(id)` — an id derived from the title breaks silently the day
someone fixes an accent in it.

```go
site := landing.New(brand,
    landing.InfoBar(contact),
    landing.Header(menu...),
    landing.Hero(headline, tagline, cta, slides...).At("home"),
    landing.Split("Our Story", photo, paragraphs...).At("about"),
    landing.Cards("Services", cards...).At("services"),
    landing.Stats(figures...).At("commitment"),
    landing.Hours("Contact", contact, schedules...).At("contact"),
    landing.MapEmbed("Location", mapURL).At("location"),
    landing.Footer(menu...),
).WithSEO(homeDoc).WithSubPages(detailPages...)

pages := site.RenderPages() // implements html.PagesProvider: home + one page per item
```

Stateless bands (`Split`, `MapEmbed`, `Footer`, `Hours`) live here; anything with behaviour comes from
`webtyp/components`. Images take base paths (`/img/foto.jpg`) and emit `srcset` variants `.S`/`.M`/`.L`. Detail pages
must not repeat another page's `Title` or `Description`: `RenderPages()` panics on a duplicate.
