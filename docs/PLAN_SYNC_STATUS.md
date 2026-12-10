---
PLAN: "feat: platformd shows this device's offline work — status bubble, tray of refused changes, where a save landed"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark it 🟢 local in the F3b row of
> `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` and stop. Never push, tag or publish (skill `master-plan`
> «Local execution»). `layout` has local work of other waves (`crudview`, `apiexplorer`, `app`…): keep it.

# layout — the offline state in the chassis (offline-first F3b, part 3 of 4)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D6, D9, D10, D12, D13, D15). Before:
`view/docs/PLAN_SYNC_STATUS.md` (`view.Sync`, `Session.Sync`, `NotifySaved`) and
`components/docs/PLAN_STATUS_BUTTON.md` (`statusbutton`). Next: `appkit/docs/PLAN_SYNC_STATUS.md` fills `Session.Sync`.

`go.mod` gains `replace webtyp.com/view => ../view` and `replace webtyp.com/components => ../components` (local wave,
skill `codejob` «gopush and local `replace`»), then `go mod tidy`.

**Sides:** every new file has no build tag. The only tagged file this plan touches is `app/browser.go` (one line);
`layout`'s 17 old tagged files (`css.go`/`svg.go`/`js.go` → `buildassets/`, `app/*.go`, `web/client.go`) leave with
their own plan, recorded in the master. This plan adds no CSS: what it draws is `statusbutton`, `countbadge`,
`inboxlist`, `modaldialog` and `actionbutton`, each with its own stylesheet.

## Why

- **D6/D9** One bubble for this device's offline work, in the header (desktop) and in the drawer (phone): amber with
  the count of changes kept only here while they wait (a dot with no number when offline and nothing waits), red with
  the count of refused changes; nothing when all is well. Tapping it opens the tray.
- **D9 phone** The menu button's bubble sums the modules' bubbles and this one (`layout.SumOf`).
- **D10** After a save: «Saved» or «Saved on this device»; when the connection returns: «Syncing 2 changes…» and
  then «All synced».
- **D12** The bubble's words: «Offline since 10:42» (the last time everything was sent, on this machine's clock).
- **D13** When the browser did not promise to keep the device's data, the tray says so and asks to install the app.
- **D15** The tray lists each refused change: when, the operation, the server's reason, and «Dismiss». (The booking
  actions «Reschedule», «Cancel», «Overbook» are F6, in `appointment_booking/ui`.)

## Design gate

1. **Prior art:** `Platform.Status` (the header slot), `layout.SumBadges`, the deleted `dbsync/ui` indicator and tray.
2. **Novice-name test:** `platformd.Platform.Sync`, `layout.SumOf`.
3. **Complexity ledger:** +1 `Platform` field, +1 exported func; 1 new file `platformd/sync.go`.
4. **Where it belongs:** the chassis (D6); the data comes through `view.Sync`, never `dbsync`.
5. **What it deletes:** the literal «Guardado con éxito» in `crudview`.

## Stage 1 — `layout.SumOf` (apply exactly)

`factory.go`: `SumBadges` keeps its doc comment and becomes:

```go
func SumBadges(modules []UIModule) *countbadge.CountBadge {
	var childBadges []*countbadge.CountBadge
	for _, ch := range modules {
		if b, ok := ch.(Badged); ok {
			if cb := b.Badge(); cb != nil {
				childBadges = append(childBadges, cb)
			}
		}
	}
	return SumOf(childBadges)
}

// SumOf combines badges into one reactive badge: the most urgent level among the visible ones and the sum of the
// counts at that level. Returns nil when badges is empty.
func SumOf(badges []*countbadge.CountBadge) *countbadge.CountBadge {
	if len(badges) == 0 {
		return nil
	}
```

followed by the rest of today's `SumBadges` body unchanged (from `count := func(…)` to the final `return`), with
`childBadges` renamed `badges`.

## Stage 2 — `platformd` (apply exactly)

`platformd.go`, in `type Platform struct`, after the `Status func() Component` field:

```go
	// Sync is this device's offline work (view.Session.Sync): the chassis shows its bubble in the header and the
	// drawer, its tray of refused changes, and says where each save landed. nil = every change goes straight to the
	// server and nothing is shown.
	Sync view.Sync
	syncView *syncView
```

`platformd.go`, in `Init`, after `p.alertStrip = NewNodes()`:

```go
	if p.Sync != nil && p.syncView == nil { // once: the subscription lives as long as the page
		p.syncView = newSyncView(p.Sync, func(t msgtype.Type, msg string) { p.Notify(t, msg, Auto()) })
	}
```

`platformd.go`, in `Render`, the header's right group: before `if p.Status != nil {`:

```go
	if p.syncView != nil {
		right.Child(p.syncView.button())
		header.Child(p.syncView.dialog) // in the header, not the right group: the right group is hidden on a phone
	}
```

the mobile badge: `if badge := layout.SumBadges(p.Modules); badge != nil {` becomes `if badge := p.menuBadge(); badge != nil {`;
and in the drawer, before `if p.User != nil {` that adds `clsDrawerIdentity`:

```go
	if p.syncView != nil {
		drawerPanel.Child(p.syncView.button())
	}
```

New `platformd/sync.go`:

```go
package platformd

import (
	"sync"

	"webtyp.com/components/actionbutton"
	"webtyp.com/components/countbadge"
	"webtyp.com/components/inboxlist"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/statusbutton"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/view"
)

const (
	textOffline          = lang.Text("Offline")
	textOfflineSince     = lang.Text("Offline since")
	textSyncing          = lang.Text("Syncing")
	textAllSynced        = lang.Text("All synced")
	textSaved            = lang.Text("Saved")
	textSavedHere        = lang.Text("Saved on this device")
	textChange           = lang.Text("change")
	textChanges          = lang.Text("changes")
	textChangeSavedHere  = lang.Text("change saved on this device")
	textChangesSavedHere = lang.Text("changes saved on this device")
	textChangeRefused    = lang.Text("change refused")
	textChangesRefused   = lang.Text("changes refused")
	textRefusedTitle     = lang.Text("Refused changes")
	textNoRefused        = lang.Text("No refused changes")
	textDismiss          = lang.Text("Dismiss")
	textMayErase         = lang.Text("This browser may erase what is saved on this device when the disk runs short: install the app.")
)

// syncView is this device's offline work in the chassis (D6, D9, D10, D12, D13, D15): a status button for the header
// and one for the drawer over the same signals, the tray of refused changes, and the messages when the connection
// comes back. Its signals change from the sync goroutine.
type syncView struct {
	src    view.Sync
	notify func(t msgtype.Type, msg string)

	label, detail, count *SignalString
	shown, refusedNow    *SignalBool
	reason               *SignalString // the selected refused change's whole reason
	keeps                *SignalBool   // the browser promised to keep the device's data (D13)

	tray   *inboxlist.InboxList
	dialog *modaldialog.ModalDialog

	mu       sync.Mutex
	last     view.SyncStatus
	syncing  bool // «Syncing…» was said: «All synced» follows
	refused  []view.RefusedWrite
	selected string
}

func newSyncView(src view.Sync, notify func(msgtype.Type, string)) *syncView {
	v := &syncView{src: src, notify: notify,
		label: NewString(""), detail: NewString(""), count: NewString(""),
		shown: NewBool(false), refusedNow: NewBool(false), reason: NewString(""), keeps: NewBool(true)}
	v.tray = &inboxlist.InboxList{Empty: textNoRefused, OnSelect: v.choose}
	dismiss := &actionbutton.ActionButton{Text: textDismiss, Variant: actionbutton.Secondary, OnClick: func(Event) { go v.dismiss() }}
	v.dialog = &modaldialog.ModalDialog{Title: textRefusedTitle, Content: Div().
		Child(P().Text(lang.Translate(textMayErase).String()).BindAttrBoolFunc("hidden", func() bool { return v.keeps.Get() })).
		Child(v.tray).
		Child(P().BindText(v.reason)).
		Child(dismiss)}
	first := src.Status()
	v.mu.Lock()
	v.last = first
	v.mu.Unlock()
	v.show(first)
	src.OnStatus(v.changed)
	return v
}

// button is one status button over the shared signals: the header and the drawer each draw their own.
func (v *syncView) button() *statusbutton.StatusButton {
	return &statusbutton.StatusButton{Label: v.label, Detail: v.detail, Badge: v.badge(), OnClick: v.open}
}

// badge is the bubble: red with the refused count while the server refused something, amber otherwise.
func (v *syncView) badge() *countbadge.CountBadge {
	return &countbadge.CountBadge{Count: v.count, Visible: v.shown, Level: func() countbadge.Level {
		if v.refusedNow.Get() {
			return countbadge.Error
		}
		return countbadge.Warning
	}}
}

func (v *syncView) changed(s view.SyncStatus) {
	v.mu.Lock()
	prev := v.last
	v.last = s
	announce := ""
	kind := msgtype.Info
	switch {
	case s.Online && !prev.Online && s.Pending > 0: // the connection came back with work to send (D10)
		v.syncing = true
		announce = lang.Translate(textSyncing, s.Pending, plural(s.Pending, textChange, textChanges)).String() + "…"
	case v.syncing && s.Online && s.Pending == 0:
		v.syncing = false
		kind, announce = msgtype.Success, lang.Translate(textAllSynced).String()
	}
	reload := s.Refused != prev.Refused
	v.mu.Unlock()
	v.show(s)
	if announce != "" {
		v.notify(kind, announce)
	}
	if reload {
		v.reload()
	}
}

// show puts s in words (D9, D12): refused changes first, then offline, then waiting; nothing when all is well.
func (v *syncView) show(s view.SyncStatus) {
	v.keeps.Set(s.Persisted)
	waiting := ""
	if s.Pending > 0 {
		waiting = lang.Translate(s.Pending, plural(s.Pending, textChangeSavedHere, textChangesSavedHere)).String()
	}
	switch {
	case s.Refused > 0:
		label := lang.Translate(s.Refused, plural(s.Refused, textChangeRefused, textChangesRefused)).String()
		v.set(label, label, fmt.Sprint(s.Refused), true, true)
	case !s.Online:
		label := lang.Translate(textOffline).String()
		if s.LastSync > 0 {
			label = lang.Translate(textOfflineSince, time.MachineZone().Clock(s.LastSync.Unix())).String()
		}
		detail, count := label, ""
		if waiting != "" {
			detail, count = label+": "+waiting, fmt.Sprint(s.Pending)
		}
		v.set(label, detail, count, true, false)
	case s.Pending > 0:
		label := lang.Translate(textSyncing).String()
		v.set(label, label+": "+waiting, fmt.Sprint(s.Pending), true, false)
	default:
		v.set("", "", "", false, false)
	}
}

func (v *syncView) set(label, detail, count string, shown, refused bool) {
	v.label.Set(label)
	v.detail.Set(detail)
	v.count.Set(count)
	v.shown.Set(shown)
	v.refusedNow.Set(refused)
}

func (v *syncView) open() {
	v.dialog.Open()
	go v.reload()
}

// reload reads the refused changes (it blocks: never on a JavaScript event).
func (v *syncView) reload() {
	refused, err := v.src.Refused()
	if err != nil {
		v.notify(msgtype.Error, err.Error())
		return
	}
	rows := make([]inboxlist.Row, 0, len(refused))
	for _, r := range refused {
		rows = append(rows, inboxlist.Row{ID: r.ID, Title: r.Op, Preview: r.Reason, Time: time.MachineZone().DateTime(r.At.Unix())})
	}
	v.mu.Lock()
	v.refused, v.selected = refused, ""
	v.mu.Unlock()
	v.reason.Set("")
	v.tray.SetRows(rows)
}

func (v *syncView) choose(id string) {
	v.mu.Lock()
	v.selected = id
	reason := ""
	for _, r := range v.refused {
		if r.ID == id {
			reason = r.Reason
		}
	}
	v.mu.Unlock()
	v.reason.Set(reason)
}

func (v *syncView) dismiss() {
	v.mu.Lock()
	id := v.selected
	v.mu.Unlock()
	if id == "" {
		return
	}
	if err := v.src.Dismiss(id); err != nil {
		v.notify(msgtype.Error, err.Error())
		return
	}
	v.reload()
}

func plural(n int, one, many lang.Text) lang.Text {
	if n == 1 {
		return one
	}
	return many
}

// NotifySaved says where a save landed (D10): only on this device while it cannot reach the server.
func (p *Platform) NotifySaved() {
	if p.Sync != nil && !p.Sync.Status().Online {
		p.Notify(msgtype.Success, lang.Translate(textSavedHere).String(), Auto())
		return
	}
	p.Notify(msgtype.Success, lang.Translate(textSaved).String(), Auto())
}

// menuBadge is the phone's menu button bubble: the modules' and this device's offline work, the most urgent wins.
func (p *Platform) menuBadge() *countbadge.CountBadge {
	var badges []*countbadge.CountBadge
	if b := layout.SumBadges(p.Modules); b != nil {
		badges = append(badges, b)
	}
	if p.syncView != nil {
		badges = append(badges, p.syncView.badge())
	}
	return layout.SumOf(badges)
}

var _ view.SaveNotifier = (*Platform)(nil)
```

## Stage 3 — `crudview` and `app` (apply exactly)

`crudview/crudview.go`, in `reportSave`:

```go
		if v.notifier != nil {
			v.notifier.Notify(msgtype.Success, "Guardado con éxito", view.Auto())
		}
```

becomes `view.NotifySaved(v.notifier)` (it does nothing with a nil notifier).

`app/browser.go`, in the `platformd.Platform{…}` literal of `buildSession`, after `Modules: menu.Modules,`:

```go
		Sync:      s.Sync,
```

## Stage 4 — tests

New `platformd/sync_test.go` — `platformd` already tests internals in the package (`platformd_test.go`), and the
words and transitions are unexported:

```go
package platformd

import (
	"testing"

	"webtyp.com/msgtype"
	"webtyp.com/view"
)

type fakeSync struct {
	st      view.SyncStatus
	fns     []func(view.SyncStatus)
	refused []view.RefusedWrite
}

func (f *fakeSync) Status() view.SyncStatus                 { return f.st }
func (f *fakeSync) OnStatus(fn func(view.SyncStatus))       { f.fns = append(f.fns, fn) }
func (f *fakeSync) Refused() ([]view.RefusedWrite, error)   { return f.refused, nil }
func (f *fakeSync) Dismiss(id string) error                 { return nil }
func (f *fakeSync) set(s view.SyncStatus) {
	f.st = s
	for _, fn := range f.fns {
		fn(s)
	}
}

// Nothing to say when all is well; offline the bubble is amber with what waits here; a refused change turns it red.
func TestSyncBubbleFollowsTheDevice(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: true, Persisted: true}}
	v := newSyncView(src, func(msgtype.Type, string) {})
	if v.shown.Get() {
		t.Fatal("online with nothing waiting: no bubble")
	}
	src.set(view.SyncStatus{Online: false, Pending: 2, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "2" || v.refusedNow.Get() || v.label.Get() == "" {
		t.Fatalf("offline with 2 waiting: shown=%v count=%q refused=%v label=%q", v.shown.Get(), v.count.Get(), v.refusedNow.Get(), v.label.Get())
	}
	src.set(view.SyncStatus{Online: false, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "" {
		t.Fatalf("offline with nothing waiting: a dot, got shown=%v count=%q", v.shown.Get(), v.count.Get())
	}
	src.set(view.SyncStatus{Online: true, Refused: 1, Persisted: true})
	if !v.refusedNow.Get() || v.count.Get() != "1" {
		t.Fatalf("one refused: red with 1, got refused=%v count=%q", v.refusedNow.Get(), v.count.Get())
	}
}

// Coming back with work to send says «Syncing…», and «All synced» once nothing waits (D10).
func TestSyncSaysWhenTheConnectionComesBack(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: false, Pending: 2}}
	var said []msgtype.Type
	newSyncView(src, func(kind msgtype.Type, _ string) { said = append(said, kind) })
	src.set(view.SyncStatus{Online: true, Pending: 2})
	src.set(view.SyncStatus{Online: true, Pending: 0})
	if len(said) != 2 || said[0] != msgtype.Info || said[1] != msgtype.Success {
		t.Fatalf("messages = %v, want Syncing (Info) then All synced (Success)", said)
	}
}
```

## Stage 5 — translations and documentation

- `langc sync .`, then fill every empty value it reports (the 16 texts of `sync.go`). Spanish, as the master writes
  them: «Sin conexión», «Sin conexión desde las», «Sincronizando», «Todo sincronizado», «Guardado», «Guardado en este
  equipo», «cambio»/«cambios», «cambio guardado en este equipo»/«cambios guardados en este equipo», «cambio
  rechazado»/«cambios rechazados», «Cambios rechazados», «No hay cambios rechazados», «Descartar», «Este navegador
  puede borrar lo guardado en este equipo si falta espacio en disco: instala la app.» Zero untranslated, zero reuse
  warnings.
- `platformd/README.md`, table «Fields»: the `Sync` row. `README.md` of the repo: `layout.SumOf`.

## Delivery check

```bash
go mod tidy && gotest   # in layout/ ✅
langc sync .            # 0 untranslated, 0 reuse warnings
grep -rn "Guardado con éxito" crudview/   # → empty
grep -n "^//go:build" platformd/sync.go platformd/sync_test.go   # → empty
```
