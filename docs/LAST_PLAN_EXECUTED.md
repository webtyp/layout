# PLAN — a screen declares its cards; the layout draws every card

Status: executed locally on 2026-11-23 (owner's choice), all four stages.

## Problem

The outline of every screen is now `platformd`'s (`pd__screen`), but the **cards** inside it are not:

| Screen | Cards today | What the user sees |
|---|---|---|
| Presenter screens (Horario, Feriados…) | `crudview` builds `twocolumns`: form card + list card | light cards on the frame's gradient; form and list scroll inside — **the reference look** |
| Historial clínico, agenda, chat | the module builds `twocolumns` by hand inside a `Component` | same cards, but inside `pd__screen-content`, which grows: the form stops scrolling inside and the whole screen scrolls, with the fade over the frame's bottom edge |
| Reserva, mapa, access | a bare `Component`, no card | content sits straight on the gradient: contrast lost |

Two ways to get cards (crudview, a module composing `twocolumns`) and a third with none: the look depends on the module.

## The rule

The frame is exactly the window and never scrolls. Inside it, content lives only in **cards the layout draws**:
one card (Main) or two (Main + Aside). Each card scrolls inside itself with its own fade. A module never draws a
card, a frame or a scroll area; it declares what goes in each card.

```go
view.Screen{ID: "appointment_booking", Label: …, Permission: …,
	Main: bookingFlow,                     // one card, full width
}
view.Screen{ID: "clinical_encounter", Label: …, Permission: …,
	Main:  encounterForm,                  // two cards
	Aside: view.Aside{Controls: patientPicker, List: todayList},
}
```

Presenter screens keep `Presenter`: `crudview` gives its form as Main and its search/list/actions as the Aside
bands; it no longer builds `twocolumns`.

## Ecosystem search

`twocolumns` (layout) is the only card skeleton; `crudview` and `chatview` compose it; `appointment_booking/ui/
scheduleview.go` composes it from a module. `view.Screen` (webtyp/view) is the contract every module writes.
Decision: **extend** `view.Screen`, **move** `twocolumns`'s rendering into `platformd`, **delete** `twocolumns`.

## 1. Prior art

- Ionic `ion-content` — <https://ionicframework.com/docs/api/content> (read 2026-11-23): one content per view, sized
  by the shell; the page fills it.
- Jetpack Compose `Scaffold` — <https://developer.android.com/develop/ui/compose/components/scaffold> (read
  2026-11-23): the shell owns the slots (top bar, content, FAB…); the screen fills slots, it never draws the shell.
- Material list–detail (canonical layout) — unverified (m3.material.io returned 404 this session): two panes, the
  detail pane replaces the list on a phone.

Same family as Scaffold: the shell owns the slots, the screen declares their content.

## 2. Names

- `view.Screen.Main dom.Component` — the main card. Replaces `Component`.
- `view.Screen.Aside view.Aside` — the side card; zero value = no side card.
- `view.Aside{Controls, List, Footer dom.Component}` — the side card's three bands: what sits on top (search, a
  picker), what scrolls (the list), what stays at the bottom (actions).

## 3. Complexity ledger

```
Concepts the developer must learn   +1 (Aside bands) / −2 (twocolumns, "draw your own card")
Files they must touch to do X        0 / −1  (no layout import in a module)
Lines at the call site              ~0
Ways to do the same thing           −2  (crudview's twocolumns, module's twocolumns)
```

## 4. Where it belongs

`webtyp/view`: the declaration (`Main`, `Aside`). `webtyp/layout/platformd`: drawing the cards, their scroll and fade,
the phone strip. `webtyp/layout/app.BuildMenu`: hands Main/Aside to `platformd`. Modules: declare only.

## 5. What it deletes

`view.Screen.Component`; `layout/twocolumns` (package, css, tests); `pd__screen-scroll`/`pd__screen-content`
(the grow box: cards scroll, the frame does not); the hand-built `twocolumns` in `chatview` and
`appointment_booking/ui/scheduleview.go`; `crudview`'s `panel` field.

## Stages (one repo each, in order)

1. `webtyp/view`: `Main`, `Aside`, `view.Aside`; `Validate` rules (a leaf has Presenter xor Main; Aside needs Main);
   delete `Component`.
2. `webtyp/layout`: `platformd` draws frame → cards (Main, Aside bands), each card `Scroll`+`ScrollCue`; phone strip;
   `BuildMenu` passes Main/Aside; `crudview` returns its parts instead of building `twocolumns`; `chatview` the same;
   delete `twocolumns`; `tests/screen_fits_test.go` rewritten: frame = panel, cards scroll inside, no fade on the
   frame, fade inside a card that overflows.
3. Modules: `appointment_booking`, `clinical_encounter`, `room_layout`, `chat_room`, `webtyp/access` move from
   `Component` to `Main`/`Aside`.
4. `mjosefa-cms`: check every screen in the browser.

## Owner's answers (2026-11-23)

- **Q1 — the phone:** a typed value. `view.NewCardFocus()` in `Screen.Focus`; the module calls `ShowMain`/`ShowAside`;
  `platformd` connects it (`ConnectCards`); a call made before drawing is kept and applied on connect.
- **Q2 — execution:** locally, all stages in one go.

## Found while executing

- The main card's fade first masked the whole card, so its own surface and border faded over the frame. The card is
  now a surface (`pd__card-main`) holding a body (`pd__card-body`) that scrolls and fades; the side card already
  worked that way (`pd__card-aside` holding `pd__aside-list`). `tests/screen_fits_test.go` asserts the surface never fades.
- `crudview` and `chatview` build their side-card bands in their own Render; `layout.BuildWhenDrawn` hands them over
  (one implementation, both use it).
- `veltylabs/iam` and `veltylabs/misitio` call `platformd.NewUIModule` with a bare component on `layout v0.3.137`: they
  are unaffected until they upgrade, and then the compiler points at the change (`layout.Cards{Main: …}`).
