package crudview

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"

	"webtyp.com/components/modaldialog"
	"webtyp.com/components/targetlist"
	"webtyp.com/fmt"
	"webtyp.com/form"
	"webtyp.com/icons/pencil"
	"webtyp.com/icons/plus"
	"webtyp.com/icons/trash"
	"webtyp.com/icons/undo"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/rpc"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const NameCrudView widget.Name = "crudview"

var (
	clsBoxContent          = NameCrudView.Class("fields")
	clsBtnCrud             = NameCrudView.Class("action")
	clsBtnCrudDelete       = NameCrudView.Class("action-delete")
	clsBtnCrudEdit         = NameCrudView.Class("action-edit")
	clsBtnCrudDeleteIcon   = NameCrudView.Class("action-delete-icon")
	clsBtnCrudEditIcon     = NameCrudView.Class("action-edit-icon")
	clsFooter              = NameCrudView.Class("footer")
	clsListaBox            = NameCrudView.Class("list")
	clsMoreBtn             = NameCrudView.Class("more-btn")
	clsNoMoreText          = NameCrudView.Class("no-more-text")
	clsDelConfirmBody      = NameCrudView.Class("delconfirm-body")
	clsDelConfirmActions   = NameCrudView.Class("delconfirm-actions")
	clsDelConfirmBtn       = NameCrudView.Class("delconfirm-btn")
	clsDelConfirmBtnDanger = NameCrudView.Class("delconfirm-btn-danger")
	clsDelConfirmMount     = NameCrudView.Class("delconfirm-mount")
	clsControls            = NameCrudView.Class("control-stack")
	clsActions             = NameCrudView.Class("action-bar")
	clsActionBtn           = NameCrudView.Class("action-bar-btn")
	clsChild               = NameCrudView.Class("child")
	clsChildHint           = NameCrudView.Class("child-hint")
	clsChildCamera         = NameCrudView.Class("child-camera")
	clsChildCameraIcon     = NameCrudView.Class("child-camera-icon")
	clsChildViewer         = NameCrudView.Class("child-viewer")
	clsChildTiles          = NameCrudView.Class("child-tiles")
	clsChildCameraFace     = NameCrudView.Class("child-camera-face")
	clsChildViewerPane     = NameCrudView.Class("child-viewer-pane")
)

// actionNamePrefix names each action button "cv-action-<module>.<entity>.<verb>", so a host or a
// test can find the control of one action without depending on its label.
const actionNamePrefix = "cv-action-"

const (
	textShowMore   lang.Text = "Show more results"
	textNoMore     lang.Text = "No more results for this search"
	textPressEnter lang.Text = "Press Enter to search"
)

const (
	// The single toggle button swaps between these two glyphs reactively — see
	// the "toggle" block in Render(). All four crud glyphs come from
	// webtyp/icons; trash/pencil are also drawn by the list marks
	// (targetlist/targetdate) from the same package, so the buttons and the
	// rows they act on can never draw a different shape.
	iconCrudNew    = plus.Ref // "+"  — nothing selected
	iconCrudCancel = undo.Ref // "↺" — a row is selected / draft in progress (undo)
)

// crudMode is the single source of truth for which chrome the footer shows and
// what a tap on a row means. A closed set, in one signal: three booleans would
// make "menu open AND selecting" representable, and it is not a state — it is
// a bug waiting for a race between two clicks.
type crudMode string

const (
	modeNormal   crudMode = ""       // "+" plus the two bulk entries, 🗑 and ✏
	modeDeleting crudMode = "delete" // ↺ + 🗑 N, rows show checks
	modeEditing  crudMode = "edit"   // ↺ + ✏ N, rows show checks
)

// ListView is the row-rendering half of a CrudView. targetlist.TargetList
// (plain label rows) and targetdate.TargetDate (a leading date/time badge
// instead of a plain label — see the item's Badge) both
// satisfy it, so Config.List can swap one for the other without CrudView
// ever knowing which it got.
type ListView interface {
	Component
	SetItems(items []model.Item)
	Items() []model.Item
	Count() int
	// Selection mode — targetlist and targetdate both implement it by
	// assembling the components/listselect lego piece.
	SetSelectMode(on bool)
	// Danger tone — the list paints checked rows red instead of blue while
	// armed. CrudView arms it exactly in delete mode; a plain list that
	// never hears it keeps its single Accent language.
	SetDanger(on bool)
	CheckedIDs() []string
	OnCheckedChange(fn func(n int))
}

func (v *CrudView) WidgetName() widget.Name { return NameCrudView }
func (v *CrudView) WidgetKind() widget.Kind { return widget.Disclosure }

type CrudView struct {
	Element // value embed — NEVER *dom.Element

	Form     Component        // what Render paints (may stay nil in standalone mode)
	children []*childSection  // child tables drawn under the fields (children.go)
	oneRows  []*oneRowSection // children the record holds once, drawn in place of its fields (onerow.go)
	reports  []*reportPreview // the tile of each document the record or a one-row child prints (report.go)
	// recordStored says the record on screen is saved (not a draft): its own document can be drawn.
	recordStored *SignalBool
	afterSave    []func()    // told after each save of the record succeeds: its document is drawn again
	draft        model.Model // the record a new draft started from: it decides which one-row children it shows
	Presenter    view.Presenter
	can          func(model.Resource, model.Action) bool // Config.Can: what the signed-in person may do

	// Filter is the control that narrows the list — a searchbar.SearchBar, a
	// calendar, a select. nil paints no controls band at all. If it implements
	// widget.Filterable, crudview wires it to the list filter in Init.
	//
	// The type is Component, not widget.Filterable, on purpose: a control with
	// no live output (a static legend, a chip strip that navigates elsewhere) is
	// a legitimate occupant and must not be forced to implement a callback it
	// would never fire.
	Filter Component

	// Scope is a selector that decides which records the list shows ("which
	// professional"). nil paints nothing. Set by New from Config.Scope.
	//
	// Deliberately NOT auto-wired to the list filter: changing the scope
	// re-scopes the data (the composing module calls its presenter +
	// Reload), it does not write a search term. crudview only renders it.
	Scope Component

	// List builds the row-rendering widget, given the Selected signal and the
	// OnSelect/OnDelete callbacks CrudView owns — Init calls it once. Set by
	// New from Config.List; nil there resolves to a targetlist.TargetList
	// factory, same "ergonomic default, not a decision imposed" as Filter.
	List func(selected *SignalString, onSelect func(model.Item)) ListView

	// NewRecord returns the record a NEW draft starts from — the "+" button's
	// seed. nil (the default) starts from an empty form.
	NewRecord func() model.Model

	// Additive user hooks — called AFTER the built-in behavior. Assigning them
	// can never disable list→form fill, save or delete wiring.
	OnSelect func(it model.Item)
	OnNew    func()
	OnSaved  func(err error)
	// OnDeleted fires after both the single-record delete (row → ⋮ → Eliminar)
	// and the bulk delete (selection mode → 🗑 N). ids mirrors view.Deleter's
	// own variadic shape rather than staying a lone string: one string could
	// never have named 3 deleted records, and a second callback just for the
	// bulk case would have been two events for what is, to a host, the same
	// thing happening at a different N.
	OnDeleted func(ids []string, err error)
	// OnUpdated fires after a bulk field patch (selection mode → ✏ N). Same
	// [ids]+err shape as OnDeleted, for the same reason. There is no
	// single-record counterpart: editing one loaded record persists through
	// OnSaved (autoSaveAction → Saver.Save), by design — see the master plan's
	// "edición de un registro vs. edición masiva".
	OnUpdated func(ids []string, err error)
	OnCancel  func()

	// OnAfterReload se invoca al final de Reload(), justo después de que la lista
	// se re-llena con los items del presenter (list.SetItems). Recibe el list
	// concreto ya pintado, para que el consumidor acomode detalles que el widget no
	// puede derivar — p. ej. type-assert a *targetdate.TargetDate / *targethour.
	// TargetHour y setear sus campos (FreeSlots). nil = hook ausente.
	//
	// Un solo argumento a propósito: items[] no viajan (list.Items() /
	// Presenter.Items() ya los dan); lo único que NO se puede conseguir de otro
	// lado es el list concrete que Config.List construyó.
	OnAfterReload func(list ListView)

	// OnLoadError reports a Reload failure to the host — the List-side sibling of OnSaved/
	// OnDeleted. The person always sees the failure (an error message, "Could not load: …")
	// whether or not it is set; this is an ADDITIONAL signal for the host.
	OnLoadError func(err error)

	// SecondFactor verifies or enrolls a second factor when a load returns ChallengeMFARequired.
	SecondFactor view.SecondFactor

	// OnAction reports the outcome of a view.Action (a command on the whole
	// list, such as "Apply") — the sibling of OnSaved. Fired exactly once per
	// run, with the op that ran; on success the list has already been reloaded.
	// nil disables it silently; failures are Logged regardless.
	OnAction func(op router.Operation, err error)

	// internal
	form  *form.Form      // typed handle set by New; nil when standalone
	list  ListView        // owns the row rendering + ⋮ menu
	focus *view.CardFocus // which card a phone shows: the form when a record opens, the list when it closes
	// The side card's bands, built by Render (after Init) and handed to the chassis by Cards; nil = no band.
	asideControls          Component
	asideList, asideFooter *Element
	confirmDelete          *modaldialog.ModalDialog
	selected               *SignalString
	search                 *SignalString
	searchHinted           bool // the "Press Enter to search" hint was shown (once per screen)
	canDelete              *SignalBool
	deleteID               *SignalString // record pending confirmation (⋮ → Eliminar)
	deleteLabel            *SignalString // its label, for the confirmation message
	deleteRun              func()        // what the confirmation's «Delete» does (askDelete); nil when nothing pends
	composing              *SignalBool   // "+" was pressed and nothing saved/cancelled yet (see active())
	mfaRequired            *SignalBool   // true when the last load failed with ChallengeMFARequired
	saving                 bool          // a create or single-record update is in flight
	saveQueued             bool          // another field committed while saving: run autoSaveAction again on finish
	saveWaiters            []func()      // whenSaved's functions waiting for the save in flight to end
	pendingClosed          *closedEdit   // the queued edit of a form closed while saving (see closed_edit.go)
	mode                   *SignalString // single source of truth for mode (crudMode)
	// hasChecked and hasEdits are what the commit buttons READ. The count
	// itself has no display here — listselect.Header's "k / N" strip is the
	// one place it's shown; a second count on the footer button (a
	// countbadge bubble) duplicated it for no reason.
	hasChecked *SignalBool
	hasEdits   *SignalBool
	// hasRows mirrors "the list currently shows at least one record", set in
	// filter() on every reload/search. The footer's 🗑/✏ read it: on an empty
	// list there is nothing to delete or bulk-edit, so only "+" shows.
	hasRows *SignalBool
	hasMore *SignalBool
	// hasMultiRows is hasRows' sibling for the ONE affordance that is
	// meaningless below N=2: the bulk-edit ✏. Delete (🗑) reads hasRows —
	// it is variadic and a single-row delete is a real case; ✏ patches a
	// SET by one delta, so a lone row would just be a worse single edit
	// (which the form already does — master plan §4).
	hasMultiRows *SignalBool
	loaded       bool

	// Actions (view.Actioner). itemsLoaded mirrors "the presenter has at least
	// one item" — NOT hasRows, which is the FILTERED list: a search term that
	// hides every row must not disable an action over the whole list.
	itemsLoaded     *SignalBool
	actionRunning   *SignalString // op currently running ("" = none)
	pendingAction   view.Action   // the action whose confirmation is open
	pendingChosen   *view.ChosenButton
	chosenFields    []chosenField
	confirmQuestion *SignalString // its translated Confirm text
	confirmLabel    *SignalString // its translated Label, on the confirm button
	confirmAction   *modaldialog.ModalDialog
	notifier        view.Notifier
}

// UseNotifier satisfies view.UsesNotifier so the chassis automatically
// wires toast notifications to this CRUD controller.
func (v *CrudView) UseNotifier(n view.Notifier) {
	v.notifier = n
}

var _ view.UsesNotifier = (*CrudView)(nil)

// active reports whether the toggle button should show "↺" (cancel/undo):
// either an existing row is selected, or the user is mid-composing a new one
// (pressed "+", hasn't saved or cancelled). Nothing else should read
// v.selected/v.composing directly to decide the icon/branch — this is the
// single place that combines them.
func (v *CrudView) active() bool {
	return v.selected.Get() != "" || v.composing.Get()
}

type noopCtx struct{}

func (noopCtx) OnCleanup(func()) {}

// Activate loads the presenter records on first activation (lazy load).
// Safe to call multiple times; subsequent calls are no-ops.
func (v *CrudView) Activate() {
	if v.selected == nil {
		v.Init(noopCtx{})
	}
	if !v.loaded && v.Presenter != nil {
		v.loaded = true
		v.Reload(nil)
	}
}

func (v *CrudView) Init(ctx Ctx) {
	if v.selected != nil {
		return
	}
	v.selected = NewString("")
	v.search = NewString("")
	v.canDelete = NewBool(false)
	v.deleteID = NewString("")
	v.deleteLabel = NewString("")
	v.composing = NewBool(false)
	v.mode = NewString(string(modeNormal))
	v.hasChecked = NewBool(false)
	v.hasEdits = NewBool(false)
	v.hasRows = NewBool(false)
	v.hasMore = NewBool(false)
	v.hasMultiRows = NewBool(false)
	v.itemsLoaded = NewBool(false)
	v.actionRunning = NewString("")
	v.confirmQuestion = NewString("")
	v.confirmLabel = NewString("")

	// The list owns row rendering + the ⋮ menu and shares the selected signal
	// so its highlight follows the form. New resolves Config.List's default
	// before this runs, but Init must not assume it always went through
	// New — direct struct construction (&CrudView{...}; v.Init(ctx)) is an
	// established pattern in this package's own tests, same as Filter being
	// left nil is fine. Default here mirrors New's own default exactly.
	buildList := v.List
	if buildList == nil {
		buildList = func(selected *SignalString, onSelect func(model.Item)) ListView {
			return &targetlist.TargetList{Selected: selected, OnSelect: onSelect}
		}
	}
	v.list = buildList(v.selected, v.selectAction)
	v.list.OnCheckedChange(func(n int) {
		v.hasChecked.Set(n > 0)
	})

	// The filter control reports terms; crudview owns what a term means.
	// Assigned here, not in Render, so it survives a re-render and so a host
	// that never renders — the conformance driver — still filters.
	if src, ok := v.Filter.(widget.Filterable); ok {
		src.OnFilterChange(func(term string) {
			v.search.Set(term)
			v.filter()
		})
	}

	// A bar that searches on Enter says so once per screen, the first time the
	// person types. notifier is set after Init, so it is read at typing time.
	if src, ok := v.Filter.(widget.TypingAware); ok {
		src.OnFilterTyping(func() {
			if v.searchHinted || v.notifier == nil {
				return
			}
			v.searchHinted = true
			v.notifier.Notify(msgtype.Info, lang.Translate(textPressEnter).String(), view.Auto())
		})
	}

	v.initChosenDetail()
	v.initModals()
}

// initModals builds fresh delete/action confirmation modals. Called in Init (so
// headless tests have them ready) and again in Render (so remounting a CrudView
// via layout.Deck never re-attaches a Content *dom.Element from a previous mount).
func (v *CrudView) initModals() {
	v.confirmDelete = &modaldialog.ModalDialog{
		Title:     "Confirm",
		HideClose: true,
		Content:   v.renderDeleteConfirm(),
	}
	v.confirmAction = &modaldialog.ModalDialog{
		Title:     "Confirm",
		HideClose: true,
		Content:   v.renderActionConfirm(),
	}
}

// renderActionConfirm builds the action confirmation's body: the action's
// question plus Cancel / <action label>. Built once in Init; its texts react
// to confirmQuestion / confirmLabel.
func (v *CrudView) renderActionConfirm() *Element {
	msg := P().BindTextFunc(func() string { return v.confirmQuestion.Get() })

	cancel := Button().Set(clsDelConfirmBtn.AsAttr()).Text(lang.Translate("Cancel").String()).
		OnClick(func(Event) { v.confirmAction.Close() })

	confirm := Button().Set(clsDelConfirmBtn.AsAttr()).
		BindTextFunc(func() string { return v.confirmLabel.Get() }).
		OnClick(func(Event) { v.confirmActionRun() })

	actions := Div().Set(clsDelConfirmActions.AsAttr()).Child(cancel, confirm)
	return Div().Set(clsDelConfirmBody.AsAttr()).Child(msg, actions)
}

// actionEnabled is the single condition an action button is enabled by: the
// presenter has items (an action runs over the list) and this action is not
// already running (no double submit). The DOM binding and the conformance
// driver both read it.
func (v *CrudView) actionEnabled(op router.Operation) bool {
	return v.Presenter != nil && v.itemsLoaded != nil && v.itemsLoaded.Get() && v.actionRunning.Get() != op.String()
}

// actionRequest is an action button's click: with a Confirm question it opens
// the confirmation; otherwise it runs right away.
func (v *CrudView) actionRequest(a view.Action) {
	if !v.actionEnabled(a.Operation) {
		return
	}
	if a.Confirm != "" {
		v.pendingChosen = nil
		v.pendingAction = a
		v.confirmQuestion.Set(lang.Translate(a.Confirm).String())
		v.confirmLabel.Set(lang.Translate(a.Label).String())
		v.confirmAction.Open()
		return
	}
	v.runAction(a.Operation)
}

// confirmActionRun is the confirmation's accept button: closes the dialog and
// runs the pending action. A no-op when no confirmation is pending.
func (v *CrudView) confirmActionRun() {
	chosen := v.pendingChosen
	op := v.pendingAction.Operation
	v.pendingChosen = nil
	v.pendingAction = view.Action{}
	v.confirmAction.Close()
	if chosen != nil {
		v.runChosenButton(*chosen)
		return
	}
	if op.Valid() {
		v.runAction(op)
	}
}

// runAction asks the presenter to run op. Presenter.Run reloads it on
// success, so the list repaints from the fresh items here.
func (v *CrudView) runAction(op router.Operation) {
	actioner, ok := v.Presenter.(view.Actioner)
	if !ok {
		return
	}
	v.actionRunning.Set(op.String())
	actioner.Run(op, func(err error) {
		v.actionRunning.Set("")
		if err == nil {
			if v.itemsLoaded != nil {
				v.itemsLoaded.Set(len(v.Presenter.Items()) > 0)
			}
			v.paint()
		}
		v.reportAction(op, err)
	})
}

// reportAction funnels every action outcome through one place, exactly once
// per run: Log on error, then the OnAction hook.
func (v *CrudView) reportAction(op router.Operation, err error) {
	if err != nil {
		Log(err.Error())
	}
	if v.OnAction != nil {
		v.OnAction(op, err)
	}
}

// renderActions builds the actions band: one text button per action the
// presenter declares. ok=false when there are none — no empty band in the DOM.
func (v *CrudView) renderActions() (*Element, bool) {
	actioner, ok := v.Presenter.(view.Actioner)
	if !ok || len(actioner.Actions()) == 0 {
		return nil, false
	}
	band := Div().Set(clsActions.AsAttr())
	for _, a := range actioner.Actions() {
		a := a
		btn := Button().Set(clsActionBtn.AsAttr()).
			Attr("name", actionNamePrefix+a.Operation.String()).
			Text(lang.Translate(a.Label).String()).
			BindAttrBool("disabled", DeriveBool(func() bool {
				// itemsLoaded is read so the binding re-evaluates on every
				// reload; the decision itself is actionEnabled.
				_ = v.itemsLoaded.Get()
				return !v.actionEnabled(a.Operation)
			}))
		btn.OnClick(func(Event) { v.actionRequest(a) })
		band.Child(btn)
	}
	return band, true
}

// renderDeleteConfirm builds the confirmation modal's body: a message naming
// the record, plus Cancelar/Eliminar actions. Built once in Init and reused —
// see the confirmDelete field.
func (v *CrudView) renderDeleteConfirm() *Element {
	// The question names the action and the record. "¿Desea continuar?" would
	// read as safe and be signed without thought — what makes someone stop is
	// seeing the verb and the name of the thing it is about to happen to. Each
	// word is an independent dictionary key — joined with spaces at read time —
	// so consumers reuse the same entries ("Delete" is already the confirm
	// button's key).
	msg := P().BindTextFunc(func() string {
		tmpl := lang.Translate("Delete", "%s?", "This", "action", "cannot", "be", "undone.").String()
		return fmt.Sprintf(tmpl, "«"+v.deleteLabel.Get()+"»")
	})

	cancel := Button().Set(clsDelConfirmBtn.AsAttr()).Text(lang.Translate("Cancel").String()).
		OnClick(func(Event) { v.confirmDelete.Close() })

	confirm := Button().Set(clsDelConfirmBtn.AsAttr(), clsDelConfirmBtnDanger.AsAttr()).Text(lang.Translate("Delete").String()).
		OnClick(func(Event) { v.confirmDeleteAction() })

	actions := Div().Set(clsDelConfirmActions.AsAttr()).Child(cancel, confirm)

	// Classed so the gap between the message and the actions is declared, and
	// declared as the same step the dialog puts between its header and its
	// body — otherwise the question sits far from the title and right on top of
	// the buttons.
	return Div().Set(clsDelConfirmBody.AsAttr()).Child(msg, actions)
}

// deleteRequest (⋮ → Eliminar): opens the confirmation modal instead of
// deleting immediately. confirmDeleteAction performs the actual delete.
func (v *CrudView) deleteRequest(id string) {
	if _, ok := v.deleter(); !ok || id == "" {
		return
	}
	label := id
	for _, it := range v.list.Items() {
		if it.ID == id {
			label = it.Label
			break
		}
	}
	v.deleteID.Set(id)
	v.askDelete(label, func() {
		if deleter, ok := v.deleter(); ok {
			v.deleteAction(deleter, id)
		}
	})
}

// askDelete is the one delete confirmation of the screen: it opens the modal naming label («Delete «label»?») and
// only its «Delete» runs run. Every delete goes through it — a record (⋮ → Delete), the marked rows, a child's row
// (the ✕ of a file) — so nothing is ever deleted by a single tap.
func (v *CrudView) askDelete(label string, run func()) {
	v.deleteLabel.Set(label)
	v.deleteRun = run
	v.confirmDelete.Open()
}

// confirmDeleteAction: the modal's "Eliminar" button. Closes the modal and runs what askDelete left pending. The
// outcome arrives asynchronously through the deleter's done callback; the modal closes immediately so a slow
// transport cannot leave the user staring at a dead dialog.
func (v *CrudView) confirmDeleteAction() {
	run := v.deleteRun
	v.deleteRun = nil
	v.confirmDelete.Close()
	if run != nil {
		run()
	}
}

// deleteMarked removes the rows marked in delete mode, in one call (view.Deleter is variadic: never a half-applied
// loop).
func (v *CrudView) deleteMarked() {
	deleter, ok := v.deleter()
	if !ok || v.list == nil {
		return
	}
	ids := v.list.CheckedIDs()
	if len(ids) == 0 {
		return
	}
	deleter.Delete(ids, func(err error) {
		if err != nil {
			Log(err.Error())
			if v.notifier != nil {
				v.notifyError(actionDelete, err)
			}
		} else {
			v.setMode(modeNormal)
			v.Reload(nil)
			if v.notifier != nil {
				v.notifier.Notify(msgtype.Success, "Eliminado con éxito", view.Auto())
			}
		}
		if v.OnDeleted != nil {
			v.OnDeleted(ids, err)
		}
	})
}

// SetOptions sets the choices of the form's select, radio group or datalist
// named fieldName — the field's schema name, e.g. "floor_id". Call it when the
// choices arrive (usually from a Caller, after the view is on screen): the
// live control repaints. A no-op in standalone mode, where there is no form.
func (v *CrudView) SetOptions(fieldName string, opts ...fmt.KeyValue) {
	if v.form != nil {
		v.form.SetOptions(fieldName, opts...)
	}
}

// Reload asks the presenter for the records and, when they arrive, repopulates
// the list and enforces the list-detail invariant (filter() drops a selection
// the fresh list no longer shows). The result is asynchronous: done runs once,
// after the list is painted, and is optional — nil is a no-op.
func (v *CrudView) Reload(done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if v.Presenter == nil {
		done(nil)
		return
	}
	v.Presenter.Reload(func(err error) {
		if v.mfaRequired != nil {
			v.mfaRequired.Set(isMFAChallenge(err))
		}
		if err != nil {
			Log(err.Error())
			v.notifyError(actionLoad, err) // a list that could not be read says so, never an empty list in silence
			if v.OnLoadError != nil {
				v.OnLoadError(err)
			}
			done(err)
			return
		}
		if v.mfaRequired != nil {
			v.mfaRequired.Set(false)
		}
		if v.itemsLoaded != nil {
			v.itemsLoaded.Set(len(v.Presenter.Items()) > 0)
		}
		v.paint()
		if v.OnAfterReload != nil && v.list != nil {
			v.OnAfterReload(v.list)
		}
		done(nil)
	})
}

// changeMarker is the optional capability a ListView may implement to highlight externally
// changed rows for 1.5 s (D14).
type changeMarker interface {
	MarkChanged(id string)
}

// ReloadExternal reloads the list after a change made outside this person's form save
// (another session or the AI assistant, D14) and highlights every newly added or modified row.
func (v *CrudView) ReloadExternal(done func(error)) {
	var prev []model.Item
	if v.Presenter != nil {
		orig := v.Presenter.Items()
		prev = make([]model.Item, len(orig))
		copy(prev, orig)
	}
	v.Reload(func(err error) {
		if err == nil && v.Presenter != nil && v.list != nil {
			if marker, ok := v.list.(changeMarker); ok {
				for _, cur := range v.Presenter.Items() {
					if itemChanged(prev, cur) {
						marker.MarkChanged(cur.ID)
					}
				}
			}
		}
		if done != nil {
			done(err)
		}
	})
}

func itemChanged(prev []model.Item, cur model.Item) bool {
	for _, old := range prev {
		if old.ID == cur.ID {
			return old.Label != cur.Label || old.Description != cur.Description || old.Tone != cur.Tone
		}
	}
	return true // newly created record
}

// New starts a new record in the form, as the «+» button does (Config.NewRecord fills it): a screen that knows the
// person is about to write one opens it for them, such as a booking with no visit yet.
func (v *CrudView) New() {
	v.newAction()
}

// SelectID opens the record matching id in the form (used by the D14 result card's "View" button).
func (v *CrudView) SelectID(id string) {
	if v.Presenter == nil || id == "" {
		return
	}
	for _, it := range v.Presenter.Items() {
		if it.ID == id {
			v.selectAction(it)
			return
		}
	}
}

// selectAction: card click / driver Select. Selecting an existing row loads it
// into the form — immediately editable, because the form lock is gone: there
// is no Save button, every field commit persists on its own (autoSaveAction),
// so nothing needs protecting from edits. On mobile (horizontal scroll-snap
// strip) it also snaps the viewport to the form panel; a no-op on desktop,
// where both columns are already visible.
func (v *CrudView) selectAction(it model.Item) {
	v.selected.Set(it.ID)
	v.canDelete.Set(it.ID != "")
	if it.ID != "" {
		v.composing.Set(false) // picking an existing row abandons any new-record draft
		v.draft = nil
	}
	rec := v.Presenter.Select(it.ID)
	v.loadChosenDetail(rec)
	if v.form != nil {
		_ = v.form.LoadValues(rec) // nil record → LoadValues resets; not an error
	}
	if it.ID != "" {
		v.cardFocus().ShowPrimary()
	}
	v.showChildren()
	if v.OnSelect != nil {
		v.OnSelect(it)
	}
}

// newAction: the toggle button in its "+" state (nothing selected). Idempotent —
// safe to call even when already in the "new" state. Focuses the first field —
// standard behavior, see the view/conformance "new_focuses_first_field" clause.
// Marks composing=true: the button switches to "↺" for the rest of the draft
// (until saved-and-cancelled or explicitly undone), the same as selecting an
// existing row does — see active().
func (v *CrudView) newAction() {
	v.selected.Set("")
	v.canDelete.Set(false)
	v.Presenter.Deselect()
	v.draft = v.Presenter.Record()
	if v.NewRecord != nil {
		v.draft = v.NewRecord()
	}
	v.showChildren()
	if v.form != nil {
		if v.NewRecord != nil {
			_ = v.form.LoadValues(v.draft)
		} else {
			v.form.Reset()
		}
		v.form.Focus()
	}
	v.composing.Set(true)
	// Focus before ShowPrimary, both synchronous, is deliberate: iOS Safari only
	// opens the keyboard for a focus() that happens inside the call stack of
	// the user gesture, so deferring it by any amount (tried at several
	// delays) moves DOM focus but leaves the keyboard shut. Order matters too
	// — Focus must not be the last scroll-affecting thing to run, which is why
	// ShowPrimary follows it and dom's Focus suppresses the browser's own
	// focus-scroll (see elementWasm.Focus): otherwise the two scrolls race and
	// the strip lands between snap points.
	v.cardFocus().ShowPrimary()
	if v.OnNew != nil {
		v.OnNew()
	}
}

// undoAction: the toggle button in its "↺" state (active() — a row is
// selected, or a new-record draft is in progress). Undoes everything —
// deselects, clears the form, drops the draft — and returns the button to
// "+". Deliberately does NOT call Form.Focus(): cancelling must leave nothing
// selected/focused (standard behavior, see the view/conformance
// "cancel_clears_focus" clause) — unlike newAction, which enters an
// editable state and focus the first field on purpose.
func (v *CrudView) undoAction() {
	v.clearSelection()
	if v.OnCancel != nil {
		v.OnCancel()
	}
}

// clearSelection puts the controller back in its resting state: nothing
// selected, no draft, no delete armed, an empty form, and — on a phone, where
// the two columns are a scroll-snap strip — the list back on screen instead of
// a form with nothing left in it.
//
// Two callers, deliberately: undoAction (the user pressed "↺") and
// dropSelectionOutOfScope (the filter moved and took the record with it). They
// are the same state change; only undoAction is a user-initiated cancel, so
// only undoAction fires OnCancel.
func (v *CrudView) setMode(m crudMode) {
	if crudMode(v.mode.Get()) == m {
		return
	}
	v.mode.Set(string(m))
	if m == modeDeleting || m == modeEditing {
		if v.list != nil {
			v.list.SetSelectMode(true)
			// Red is the delete mode's own tone: checked rows (and the
			// delete button, via its Invalid state) lean toward danger.
			// Edit mode keeps the plain Accent marks — red there would lie.
			v.list.SetDanger(m == modeDeleting)
		}
		if m == modeEditing && v.form != nil {
			v.form.Reset()
			v.form.MarkPristine()
			v.hasEdits.Set(false) // a blank form has nothing to apply yet
		}
	} else {
		if v.list != nil {
			v.list.SetSelectMode(false)
			v.list.SetDanger(false)
		}
		v.hasEdits.Set(false)
	}
}

func (v *CrudView) clearSelection() {
	v.draft = nil
	v.setMode(modeNormal)
	v.selected.Set("")
	v.canDelete.Set(false)
	v.composing.Set(false)
	if v.saving && v.saveQueued && v.form != nil {
		v.keepQueuedEdit()
	}
	v.saveQueued = false
	if v.Presenter != nil {
		v.Presenter.Deselect()
	}
	v.loadChosenDetail(nil)
	v.showChildren()
	if v.form != nil {
		v.form.Reset() // also clears the tracked FocusedFieldID()
	}
	v.cardFocus().ShowSecondary()
}

func zeroRecord(rec model.Model) {
	if rec == nil {
		return
	}
	for _, ptr := range rec.Pointers() {
		switch p := ptr.(type) {
		case *string:
			*p = ""
		case *int64:
			*p = 0
		case *int:
			*p = 0
		case *bool:
			*p = false
		case *float64:
			*p = 0
		case *float32:
			*p = 0
		case *[]string:
			*p = nil
		case *[]int:
			*p = nil
		case *[]int64:
			*p = nil
		case *[]float64:
			*p = nil
		case *[]byte:
			*p = nil
		}
	}
}

// toggleAction: the single crud button's click handler. "↺"→undo whenever
// active() (a row is selected, or a new-record draft is in progress);
// "+"→create otherwise — but only when the presenter can actually save. A
// view without view.Saver has nothing to create, so the "+" is a no-op there
// (and the button renders disabled in that state — see Render); this guard is
// the belt for a driver that calls the action directly.
func (v *CrudView) toggleAction() {
	if v.active() {
		v.undoAction()
		return
	}
	if _, ok := v.saver(); !ok {
		return
	}
	v.newAction()
}

// saveAction persists the current form values. Only reachable when saver != nil.
// A silent no-op when the form isn't dirty (see Form.IsDirty) — moving focus
// through a field without changing it must never persist or fire OnSaved
// (a host's "Guardado" toast on an untouched field would be pure noise, and
// on mobile — where the module fills the screen — actively in the way).
//
// The outcome is asynchronous: validation and sync errors are reported through
// OnSaved immediately, while a transport error arrives when the saver's done
// callback runs. Only a successful save marks the form pristine and turns a
// new-record draft into the edit of the record it created (when the presenter
// can update; otherwise the form starts a fresh record).
func (v *CrudView) saveAction(saver view.Saver) {
	if !v.form.IsDirty() && !v.oneRowWaits() {
		return
	}
	record := v.Presenter.Record()
	if err := v.form.Validate(); err != nil {
		if v.OnSaved != nil {
			v.OnSaved(err)
		}
		return
	}
	if v.composing.Get() {
		// Clear stale ServerOnly fields (id, updated_at, revision) left in the shared record from a prior create/edit.
		zeroRecord(record)
	}
	if err := v.form.SyncValues(record); err != nil {
		v.reportSave(err)
		return
	}
	v.saving = true
	saver.Save([]model.Model{record}, func(err error) {
		v.saving = false
		defer v.runSaveWaiters()
		queued := v.saveQueued
		v.saveQueued = false
		if v.pendingClosed != nil {
			v.applyClosedEdit(err)
			if err != nil {
				v.reportSave(err)
			}
			return
		}
		if err != nil {
			v.reportSave(err)
			if queued {
				v.autoSaveAction()
			}
			return
		}
		if !queued {
			v.form.MarkPristine() // a later untouched commit isn't dirty again
		}
		if v.composing.Get() {
			v.composing.Set(false)
			// The record now exists (Save filled its id): what the person types next updates IT. Without an
			// Updater there is no way to change it, so the form starts a fresh record as before.
			_, canUpdate := v.updater()
			if id := record.Item().ID; canUpdate && id != "" {
				v.selected.Set(id)
				v.Presenter.Select(id) // the presenter edits the record it just created: its children hang from it
				v.showChildren()
				v.canDelete.Set(true)
			} else {
				v.selected.Set("")
				v.canDelete.Set(false)
				v.Presenter.Deselect()
				v.form.Reset()
			}
		}
		v.reportSave(nil)
		if queued {
			v.autoSaveAction()
		}
	})
}

// whenSaved runs fn once the save in flight ends, whatever its outcome, and at once when nothing is saving: a file
// chosen on a child table while the new record is being created waits for the record's id instead of being turned
// away. A new record with fields not saved yet is saved first.
func (v *CrudView) whenSaved(fn func()) {
	if !v.saving && v.composing.Get() && v.form != nil && v.form.IsDirty() {
		v.autoSaveAction() // a draft with unsaved fields is created first: the file then hangs from it
	}
	if v.saving {
		v.saveWaiters = append(v.saveWaiters, fn)
		return
	}
	fn()
}

func (v *CrudView) runSaveWaiters() {
	waiting := v.saveWaiters
	v.saveWaiters = nil
	for _, fn := range waiting {
		fn()
	}
}

// notifyError tells the person what failed, then why: the bare cause
// ("tenant_id required") names a field and no action, so it is prefixed with
// the action that did not happen. Errors stay on screen until dismissed
// (platformd.Notify), and an identical one is not stacked again.
func (v *CrudView) updateOneAction(updater view.Updater, id string) {
	dirty := v.form.DirtyFields()
	if len(dirty) == 0 {
		return
	}
	if err := v.form.Validate(); err != nil {
		if v.OnSaved != nil {
			v.OnSaved(err)
		}
		return
	}
	record := v.Presenter.Record()
	if err := v.form.SyncValues(record); err != nil {
		v.reportSave(err)
		return
	}
	v.saving = true
	updater.Update([]string{id}, record, dirty, func(err error) {
		v.saving = false
		defer v.runSaveWaiters()
		queued := v.saveQueued
		v.saveQueued = false
		if v.pendingClosed != nil {
			v.applyClosedEdit(err)
			if err != nil {
				v.reportSave(err)
			}
			return
		}
		if err != nil {
			v.reportSave(err)
			if queued {
				v.autoSaveAction()
			}
			return
		}
		if !queued {
			v.form.MarkPristine()
		}
		v.Presenter.Reload(func(error) {})
		v.reportSave(nil)
		if queued {
			v.autoSaveAction()
		}
	})
}

const textMFARequired lang.Text = "This section requires a second factor"
const textVerifySecondFactor lang.Text = "Verify with passkey"

func isMFAChallenge(err error) bool {
	if e, ok := err.(*rpc.Error); ok {
		return e.Challenge == router.ChallengeMFARequired
	}
	return false
}

func (v *CrudView) notifyError(action lang.Text, err error) {
	if v.notifier == nil {
		return
	}
	if isMFAChallenge(err) {
		v.notifier.Notify(msgtype.Error, lang.Translate(textMFARequired).String(), view.Auto())
		return
	}
	v.notifier.Notify(msgtype.Error, lang.Translate("Could not", action).String()+": "+view.ErrorMessage(err), view.Auto())
}

// reportSave funnels every save outcome through one place: a non-nil err is
// logged and handed to OnSaved; nil reports success. Called exactly once per
// save attempt — from the synchronous validation path or the async done
// callback.
func (v *CrudView) reportSave(err error) {
	if err != nil {
		Log(err.Error())
		if v.notifier != nil {
			v.notifyError(lang.Text("save"), err)
		}
	} else {
		view.NotifySaved(v.notifier)
		for _, f := range v.afterSave {
			f()
		}
	}
	if v.OnSaved != nil {
		v.OnSaved(err)
	}
}

// autoSaveAction is the Form.OnFieldChange hook: every field commit (blur/change)
// persists immediately — there is no explicit Save button. A no-op when the
// presenter cannot save (standalone/read-only views) or when in bulk editing mode.
//
// This is where editing ONE loaded record persists — through view.Saver, with
// the whole record. It deliberately does NOT route through view.Updater even
// when the presenter has it: Updater / the ✏ button is the BULK path (patch N
// rows with a delta). The split is the master plan's, §4 — "editar un registro
// vs. editar en lote".
func (v *CrudView) autoSaveAction() {
	if v.mode != nil && v.mode.Get() == string(modeEditing) {
		// Bulk edit: nothing is persisted per field. What a commit DOES change
		// is whether there is anything to apply, so the apply button can be
		// dead until the user actually edits something. TouchedFields includes
		// one-tap controls toggled back to false (e.g. bulk-deactivating active rows).
		if v.form != nil && v.hasEdits != nil {
			touched := v.form.TouchedFields()
			v.hasEdits.Set(len(touched) > 0)
			if len(touched) > 0 && v.notifier != nil && v.list != nil {
				n := len(v.list.CheckedIDs())
				if n > 0 {
					v.notifier.Notify(msgtype.Info, fmt.Sprintf("%d campo(s) listo(s) para aplicar a %d registro(s) — pulsa ✏ para guardar", len(touched), n), view.Auto())
				}
			}
		}
		return
	}
	if v.form == nil {
		return
	}
	if err := v.form.Validate(); err != nil {
		// A new draft that is not complete yet is not a failed save: it saves itself once valid, and a field holding a
		// wrong value already shows its own error. Only a saved record that turns invalid gets the notice.
		if v.notifier != nil && v.selected.Get() != "" {
			v.notifyError(lang.Text("save"), err)
		}
		if v.OnSaved != nil {
			v.OnSaved(err)
		}
		return
	}
	if v.saving {
		v.saveQueued = true
		return
	}
	if id := v.selected.Get(); id != "" && !v.composing.Get() {
		if updater, ok := v.updater(); ok {
			v.updateOneAction(updater, id)
			return
		}
	}
	if saver, ok := v.saver(); ok {
		v.saveAction(saver)
	}
}

// deleteAction: delete button / driver Delete. Only reachable when deleter !=
// nil. The outcome arrives asynchronously through done: only a successful
// delete clears the selection and reloads the list; OnDeleted fires either way.
func (v *CrudView) deleteAction(deleter view.Deleter, id string) {
	deleter.Delete([]string{id}, func(err error) {
		if err != nil {
			Log(err.Error())
			if v.notifier != nil {
				v.notifyError(actionDelete, err)
			}
		} else {
			v.selected.Set("")
			v.canDelete.Set(false)
			v.Presenter.Deselect()
			v.showChildren()
			if v.notifier != nil {
				v.notifier.Notify(msgtype.Success, "Eliminado con éxito", view.Auto())
			}
		}
		if v.OnDeleted != nil {
			v.OnDeleted([]string{id}, err)
		}
	})
}

func (v *CrudView) isSearchFirst() bool {
	if v.Presenter == nil || v.Presenter.Record() == nil {
		return false
	}
	sf, ok := v.Presenter.Record().(model.SearchFirst)
	return ok && sf.ListsOnlyAfterSearch()
}

func itemMatches(it model.Item, needle string) bool {
	if needle == "" {
		return true
	}
	return fmt.Contains(fmt.Convert(it.Label).ToLower().String(), needle) ||
		fmt.Contains(fmt.Convert(it.Description).ToLower().String(), needle) ||
		fmt.Contains(fmt.Convert(it.Badge).ToLower().String(), needle)
}

// filter narrows the list: when the full dataset is already loaded in memory
// (not search-first and no more server pages), filter locally on every keystroke;
// otherwise ask the server via Presenter.Search.
func (v *CrudView) filter() {
	if !v.isSearchFirst() && !v.Presenter.HasMore() && v.itemsLoaded != nil && v.itemsLoaded.Get() {
		v.paint()
		v.dropDraftOfOldScope()
		return
	}
	v.Presenter.Search(v.search.Get(), func(err error) {
		if err != nil {
			Log(err.Error())
			v.notifyError(actionLoad, err) // a list that could not be read says so, never an empty list in silence
			if v.OnLoadError != nil {
				v.OnLoadError(err)
			}
			return
		}
		v.paint()
		v.dropDraftOfOldScope()
	})
}

// dropDraftOfOldScope drops a new-record draft when the scope changed (a filter): it belongs to the scope that just
// left. A plain repaint (a reload, a live update from another session) keeps it: the person is still typing it.
func (v *CrudView) dropDraftOfOldScope() {
	if v.selected.Get() == "" && v.composing.Get() {
		v.clearSelection()
	}
}

// paint repopulates the list from the presenter and keeps the invariants filter() kept before.
func (v *CrudView) paint() {
	items := v.Presenter.Items()
	term := ""
	if v.search != nil {
		term = v.search.Get()
	}
	if term != "" && !v.isSearchFirst() && !v.Presenter.HasMore() {
		needle := fmt.Convert(term).ToLower().String()
		filtered := make([]model.Item, 0, len(items))
		for _, it := range items {
			if itemMatches(it, needle) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	v.list.SetItems(items)
	if v.hasMore != nil {
		v.hasMore.Set(v.Presenter.HasMore())
	}
	if v.hasRows != nil {
		v.hasRows.Set(v.list.Count() > 0)
	}
	if v.hasMultiRows != nil {
		v.hasMultiRows.Set(v.list.Count() > 1)
	}
	if v.itemsLoaded != nil && v.search.Get() == "" {
		v.itemsLoaded.Set(len(v.Presenter.Items()) > 0)
	}
	v.dropSelectionOutOfScope()
}

// deleteEntryAction: the 🗑 button's click handler. A loaded record deletes
// directly — deleteRequest opens that record's own confirmation, no
// selection mode. With nothing loaded it enters delete mode instead; an
// unsaved draft (composing, no id) does nothing, and the button is disabled
// for it anyway (see Render).
func (v *CrudView) deleteEntryAction() {
	if v.mode.Get() == string(modeNormal) {
		if id := v.selected.Get(); id != "" {
			v.deleteRequest(id)
		} else if !v.active() {
			v.setMode(modeDeleting)
		}
	} else if v.mode.Get() == string(modeDeleting) {
		v.bulkDeleteAction()
	}
}

// bulkDeleteAction commits the marked rows. One call, not a loop: view.Deleter
// is variadic precisely so the whole batch is one statement, and a loop would
// bring back the half-applied failure the plural contract exists to prevent.
func (v *CrudView) bulkDeleteAction() {
	if v.list == nil {
		return
	}
	ids := v.list.CheckedIDs()
	if len(ids) == 0 {
		return
	}
	var label string
	if len(ids) == 1 {
		label = ids[0]
		for _, it := range v.list.Items() {
			if it.ID == ids[0] {
				label = it.Label
				break
			}
		}
	} else {
		// "3 records" / "3 registros", never a bare "3": the modal reads
		// "Delete %s?", and a lone number there names nothing.
		label = fmt.Sprintf("%d %s", len(ids), lang.Translate("records").String())
	}
	v.deleteID.Set("")
	v.askDelete(label, v.deleteMarked)
}

// bulkEditAction patches the marked rows with ONLY the fields the user
// touched. Sending whole records instead would silently revert every column
// someone else changed since this client last reloaded — see the master plan's
// "por qué ids + delta".
func (v *CrudView) bulkEditAction() {
	if v.list == nil || v.form == nil {
		return
	}
	ids := v.list.CheckedIDs()
	if len(ids) == 0 {
		return
	}
	fields := v.form.TouchedFields()
	if len(fields) == 0 {
		// Unreachable through the UI — the apply button is disabled until
		// hasEdits is true — so this is a belt, not a mode. Loud rather than
		// silent: an empty change set here means a caller bypassed the button.
		Log("crudview: bulk edit with no changed fields")
		return
	}
	updater, ok := v.updater()
	if !ok {
		return
	}
	record := v.Presenter.Record()
	if err := v.form.SyncValues(record); err != nil {
		Log(err.Error())
		if v.notifier != nil {
			v.notifyError(lang.Text("update"), err)
		}
		return
	}
	updater.Update(ids, record, fields, func(err error) {
		if err != nil {
			Log(err.Error())
			if v.notifier != nil {
				v.notifyError(lang.Text("update"), err)
			}
		} else {
			v.setMode(modeNormal)
			v.form.Reset()
			v.Reload(nil)
			if v.notifier != nil {
				v.notifier.Notify(msgtype.Success, fmt.Sprintf("Actualizados %d registro(s) (%d campo(s))", len(ids), len(fields)), view.Auto())
			}
		}
		if v.OnUpdated != nil {
			v.OnUpdated(ids, err)
		}
	})
}

// dropSelectionOutOfScope clears the selection when the freshly filtered list
// no longer contains it. A picker that changes the SCOPE (a patient selector
// narrowing to that patient's records) leaves the previously loaded record
// orphaned: still in the form, still editable, still saveable — against a list
// that no longer shows it. That is a data-corruption path, not a cosmetic one.
//
// Unconditional, with no config flag to turn it off: a form holding a record
// outside the visible list is an illegal state, not a preference. A new-record
// draft is not orphaned by a repaint: only a scope change drops it
// (dropDraftOfOldScope, from filter).
func (v *CrudView) dropSelectionOutOfScope() {
	id := v.selected.Get()
	if id == "" {
		return // nothing loaded, or a new-record draft: nothing to orphan
	}
	if id != "" && v.list != nil {
		for _, it := range v.list.Items() {
			if it.ID == id {
				return // still in scope
			}
		}
	}
	v.clearSelection()
}

func (v *CrudView) Render() *Element {
	hasSource := v.Presenter != nil

	// The form's inset. The card around it is the chassis's main card (platformd
	// card-main) — crudview paints no card, so the form area is exactly one layer,
	// not a card nested in a card.
	// The module's description is not drawn here: it opens from the header's
	// help (i) as a message (platformd), so the form starts at its first field.
	boxContent := Div().Set(clsBoxContent.AsAttr())
	if v.mfaRequired != nil {
		boxContent.Child(Show(v.mfaRequired, func() *Element {
			msg := P().Text(lang.Translate(textMFARequired).String())
			if v.SecondFactor == nil {
				return Div().Set(clsActions.AsAttr()).Child(msg)
			}
			btn := Button().Attr("type", "button").Set(clsActionBtn.AsAttr()).
				Text(lang.Translate(textVerifySecondFactor).String()).
				OnClick(func(Event) {
					v.SecondFactor.Verify(func(err error) {
						if err == nil {
							v.Reload(nil)
						}
					})
				})
			return Div().Set(clsActions.AsAttr()).Child(msg, btn)
		}))
	}
	if detail, ok := v.renderChosenDetail(); ok {
		boxContent.Child(detail)
	}
	if v.Form != nil {
		if v.isChosenOnly() {
			boxContent.Child(
				Div().Set(clsChosenForm.AsAttr()).
					BindStateFunc(widget.Open, func() bool { return v.selected.Get() != "" }).
					Child(v.Form),
			)
		} else {
			// A child the record holds once takes the place of its fields (but those KeptBesideChild): its fields come
			// first, the kept ones after them.
			for _, r := range v.oneRows {
				boxContent.Child(r.Render())
			}
			boxContent.Child(v.Form)
		}
	} else {
		for _, r := range v.oneRows {
			boxContent.Child(r.Render())
		}
	}
	for _, r := range v.reports {
		if own := r.Render(); own != nil {
			boxContent.Child(own)
		}
	}
	if bar, ok := v.renderChosenActions(); ok {
		boxContent.Child(bar)
	}
	for _, c := range v.children {
		boxContent.Child(c.Render())
	}

	v.asideControls, v.asideList, v.asideFooter = nil, nil, nil

	if hasSource {
		// The list — its own inset card inside the aside's content band.
		asideContent := Div().Set(clsListaBox.AsAttr()).
			Child(v.list)

		// A search-first record (model.SearchFirst) opens with nothing listed: until the person searches,
		// suppress the empty message so it does not falsely claim there are no records. The search bar
		// itself already invites typing.
		searchFirst := false
		if sf, ok := v.Presenter.Record().(model.SearchFirst); ok {
			searchFirst = sf.ListsOnlyAfterSearch()
		}
		waitingForText := func() bool { return searchFirst && v.search.Get() == "" }
		if emptyMsg := v.Presenter.EmptyMessage(); emptyMsg != "" {
			asideContent.Child(
				P().Set(clsNoMoreText.AsAttr()).Text(lang.Translate(emptyMsg).String()).
					BindStateFunc(widget.Open, func() bool {
						waiting := waitingForText()
						hasRows := v.hasRows.Get()
						return !waiting && !hasRows
					}),
			)
		}

		moreBtn := Button().Set(clsMoreBtn.AsAttr()).Text(lang.Translate(textShowMore).String()).
			BindStateFunc(widget.Open, func() bool { return v.hasMore.Get() })
		moreBtn.OnClick(func(Event) {
			v.Presenter.More(func(err error) {
				if err != nil {
					Log(err.Error())
					return
				}
				v.paint()
			})
		})
		asideContent.Child(moreBtn)

		asideContent.Child(
			P().Set(clsNoMoreText.AsAttr()).Text(lang.Translate(textNoMore).String()).
				BindStateFunc(widget.Open, func() bool {
					term := v.search.Get()
					hasRows := v.hasRows.Get()
					hasMore := v.hasMore.Get()
					return term != "" && hasRows && !hasMore
				}),
		)

		v.asideList = asideContent

		// The list header: the scope selector (which records), then the filter
		// (which of them), then the actions band. crudview supplies no card
		// around the consumer's controls: the chassis's controls band already
		// keeps its size, and a second frame around a control that has one
		// reads as a box in a box. One control alone is passed as is; several
		// are stacked; the band keeps its size so the list below keeps its Fill.
		var controls []Component
		if v.Scope != nil {
			controls = append(controls, v.Scope)
		}
		if v.Filter != nil {
			controls = append(controls, v.Filter)
		}
		if band, ok := v.renderActions(); ok {
			controls = append(controls, band)
		}
		switch len(controls) {
		case 0:
		case 1:
			v.asideControls = controls[0]
		default:
			v.asideControls = Div().Set(clsControls.AsAttr()).Child(controls...)
		}

		// The create action ("+") needs view.Saver; 🗑 needs view.Deleter; ✏
		// (bulk patch) needs view.Updater. 🗑/✏ already gate their own render
		// below. The toggle button always renders — it is also the "↺" that
		// leaves selection mode — but its "+" state goes disabled without a
		// Saver (see its disabled bind). Editing ONE loaded record is not
		// gated: it rides Saver via autoSaveAction.
		_, hasSaver := v.saver()
		_, hasDeleter := v.deleter()
		_, hasUpdater := v.updater()
		canBulkEdit := hasUpdater && !v.isChosenOnly()
		readOnly := !hasSaver && !hasDeleter && !canBulkEdit

		toggle := Button().Set(clsBtnCrud.AsAttr()).
			Attr("name", "cv-crudtoggle").
			BindStateFunc(widget.Open, func() bool { return v.mode.Get() != string(modeNormal) || v.active() }).
			// Dead in normal mode when there is nothing to create: a Deleter-
			// or Updater-only view still needs this button as the "↺" that
			// leaves selection mode, so it stays — just disabled while it
			// would only mean "+".
			BindAttrBool("disabled", DeriveBool(func() bool {
				return !hasSaver && v.mode.Get() == string(modeNormal) && !v.active()
			})).
			Child(
				iconCrudNew.Render(string(NameCrudView.Class("action-new"))).
					BindStateFunc(widget.Open, func() bool { return v.mode.Get() != string(modeNormal) || v.active() }),
				iconCrudCancel.Render(string(NameCrudView.Class("action-cancel"))).
					BindStateFunc(widget.Open, func() bool { return v.mode.Get() != string(modeNormal) || v.active() }),
			)
		toggle.OnClick(func(Event) {
			if v.mode.Get() != string(modeNormal) {
				v.setMode(modeNormal)
			} else {
				v.toggleAction()
			}
		})

		// The footer's Open state is the delete-mode tone: WhenWithin
		// paints the delete button red only while it holds (see css.go).
		// Footer order is [delete][toggle][edit]: delete sits at the leading
		// edge of add, every button sharing the same box (see css.go).
		footer := Div().Set(clsFooter.AsAttr()).
			BindStateFunc(widget.Open, func() bool { return v.mode.Get() == string(modeDeleting) })

		if _, ok := v.deleter(); ok {
			btnDelete := Button().Set(clsBtnCrudDelete.AsAttr()).
				Attr("name", "cv-cruddelete").
				// Shown while deleting (the commit button) OR, in normal mode,
				// only when there is a record to act on: rows exist and we are
				// not mid-drafting a new one. Composing collapses the footer to
				// just "↺" (nothing to delete yet, the only exits are finish or
				// cancel), and an empty list shows only "+" — same spirit as
				// the two selection modes, which already hide the button they
				// are not.
				BindStateFunc(widget.Open, func() bool {
					mode := v.mode.Get()
					composing := v.composing.Get()
					hasRows := v.hasRows.Get()
					if mode == string(modeDeleting) {
						return true
					}
					return mode == string(modeNormal) && !composing && hasRows
				}).
				// In delete mode the button leans red with the rows it will
				// act on (see css.go); everywhere else it stays Primary.
				// The tone rides the FOOTER's Open state, not the button's:
				// this sheet's Disclosure kind admits no other state, and
				// the button's own Open already means "visible", which is
				// true in normal mode too.
				BindAttrBool("disabled", DeriveBool(func() bool {
					mode := v.mode.Get()
					composing := v.composing.Get()
					hasChecked := v.hasChecked.Get()
					if mode == string(modeNormal) {
						// A loaded record deletes directly (its own confirm
						// dialog); only an unsaved draft — nothing to name
						// in the dialog — keeps the button dead.
						return composing
					}
					return !hasChecked
				})).
				// No count badge here: listselect.Header's "k / N" strip
				// already shows how many are marked, right above the list —
				// a second count bubble on this button duplicated it.
				Child(trash.Ref.Render(string(clsBtnCrudDeleteIcon)))
			btnDelete.OnClick(func(Event) { v.deleteEntryAction() })
			footer.Child(btnDelete)
		}

		if !readOnly {
			footer.Child(toggle)
		}

		if canBulkEdit {
			btnEdit := Button().Set(clsBtnCrudEdit.AsAttr()).
				Attr("name", "cv-crudedit").
				// Shown while editing (the apply button) OR, in normal mode,
				// only when a bulk edit could start: rows exist and nothing is
				// loaded or being drafted (active()), since entering selection
				// mode would discard the form. Empty list → hidden (nothing to
				// patch); composing/loaded → hidden (was a dead disabled
				// button).
				BindStateFunc(widget.Open, func() bool {
					mode := v.mode.Get()
					active := v.active()
					hasMulti := v.hasMultiRows.Get()
					if mode == string(modeEditing) {
						return true
					}
					// ✏ is always a bulk patch — hidden below 2 rows (a single
					// row is edited by tapping it + the form, master plan §4).
					return mode == string(modeNormal) && !active && hasMulti
				}).
				BindAttrBool("disabled", DeriveBool(func() bool {
					mode := v.mode.Get()
					active := v.active()
					hasChecked := v.hasChecked.Get()
					hasEdits := v.hasEdits.Get()
					if mode == string(modeNormal) {
						return active
					}
					// Marked rows AND something to write. Without the second
					// half, pressing apply with an untouched form called
					// nothing and reported nothing — a dead button that looked
					// alive. An unpressable button needs no error message.
					return !hasChecked || !hasEdits
				})).
				// No count badge here either — see btnDelete above.
				Child(pencil.Ref.Render(string(clsBtnCrudEditIcon)))
			btnEdit.OnClick(func(Event) {
				if v.mode.Get() == string(modeNormal) {
					if !v.active() {
						v.setMode(modeEditing)
					}
				} else if v.mode.Get() == string(modeEditing) {
					v.bulkEditAction()
				}
			})
			footer.Child(btnEdit)
		}

		v.asideFooter = footer
	}

	root := boxContent

	if hasSource {
		// Rebuild fresh modal instances on each Render so layout.Deck remounts
		// never re-attach a Content *dom.Element that already had a parent.
		v.initModals()
		root.Child(Div().Set(clsDelConfirmMount.AsAttr()).Child(v.confirmDelete))
		root.Child(Div().Set(clsDelConfirmMount.AsAttr()).Child(v.confirmAction))
	}

	return root
}

// Cards is the screen as the chassis draws it: the form in the main card and, with a Presenter, the side card's
// bands — the scope/filter/actions on top (only when there is one), the list, the create/delete/edit footer. The
// bands are built by Render, which the chassis runs first (the main card comes before the side card), so they exist
// when they are drawn.
//
//	layout.NewUIModule(id, label, icon, v.Cards(), activate)
func (v *CrudView) Cards() layout.Cards {
	c := layout.Cards{PrimaryCard: v, Focus: v.cardFocus()}
	if v.Presenter == nil {
		return c
	}
	c.SecondaryCard = view.SecondaryCard{
		List:   layout.BuildWhenDrawn(func() Component { return v.asideList }),
		Footer: layout.BuildWhenDrawn(func() Component { return v.asideFooter }),
	}
	if v.hasControls() {
		c.SecondaryCard.Controls = layout.BuildWhenDrawn(func() Component { return v.asideControls })
	}
	return c
}

// cardFocus is the one focus the chassis connects (through Cards) and the controller moves (ShowPrimary when a
// record opens, ShowSecondary when it closes); created on first use, so both always share it.
func (v *CrudView) cardFocus() *view.CardFocus {
	if v.focus == nil {
		v.focus = view.NewCardFocus()
	}
	return v.focus
}

// hasControls reports whether the side card has a controls band: a scope, a filter or the presenter's actions.
func (v *CrudView) hasControls() bool {
	if v.Scope != nil || v.Filter != nil {
		return true
	}
	actioner, ok := v.Presenter.(view.Actioner)
	return ok && len(actioner.Actions()) > 0
}

// showChildren makes every child table follow the presenter's selected record (or the new draft).
func (v *CrudView) showChildren() {
	if v.recordStored != nil {
		v.recordStored.Set(v.Presenter.Selected() != "")
	}
	var rec model.Model = v.draft
	if id := v.Presenter.Selected(); id != "" {
		rec = v.Presenter.Select(id)
	}
	for _, c := range v.children {
		c.show(rec)
	}
	for _, r := range v.oneRows {
		r.show(rec)
	}
}

// oneRowWaits says whether a child the record holds once was changed on the draft: the draft is saved untouched, its
// fields being the ones the screen filled.
func (v *CrudView) oneRowWaits() bool {
	for _, r := range v.oneRows {
		if r.pending {
			return true
		}
	}
	return false
}

// showsOneRow says whether the record on screen shows a child it holds once: its own fields are hidden then.
func (v *CrudView) showsOneRow() bool {
	for _, r := range v.oneRows {
		if r.shown.Get() {
			return true
		}
	}
	return false
}
