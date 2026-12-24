package crudview

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"

	"webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// chosenActionNamePrefix names each chosen-record button "cv-chosen-<module>.<entity>.<verb>",
// matching actionNamePrefix for whole-list actions.
const chosenActionNamePrefix = "cv-chosen-"

var (
	clsChosenDetail    = NameCrudView.Class("chosen-detail")
	clsChosenField     = NameCrudView.Class("chosen-field")
	clsChosenLabel     = NameCrudView.Class("chosen-label")
	clsChosenValue     = NameCrudView.Class("chosen-value")
	clsChosenForm      = NameCrudView.Class("chosen-form")
	clsChosenActions   = NameCrudView.Class("chosen-actions")
	clsChosenActionBtn = NameCrudView.Class("chosen-action-btn")
)

type chosenField struct {
	schemaIndex int
	label       string
	value       *SignalString
}

func (v *CrudView) chosenButtons() []view.ChosenButton {
	if ca, ok := v.Presenter.(view.ChosenActioner); ok {
		return ca.ChosenButtons()
	}
	return nil
}

func (v *CrudView) hasChosenButtons() bool {
	return len(v.chosenButtons()) > 0
}

// isChosenOnly reports whether this screen only acts on the chosen record (no create/auto-save form):
// people pick a row, see its read-only fields plus any widget inputs, and click a declared button.
func (v *CrudView) isChosenOnly() bool {
	if !v.hasChosenButtons() || v.Presenter == nil {
		return false
	}
	_, canSave := v.Presenter.(view.Saver)
	return !canSave
}

// initChosenDetail prepares one reactive signal per non-widget, non-PK, non-tenant_id field of the
// presenter's record, so picking a row or reloading after a button click paints its values in place.
func (v *CrudView) initChosenDetail() {
	if !v.isChosenOnly() || v.Presenter == nil || v.Presenter.Record() == nil {
		return
	}
	schema := v.Presenter.Record().Schema()
	fields := make([]chosenField, 0, len(schema))
	for i, f := range schema {
		if f.IsPK() || f.Name == "tenant_id" {
			continue
		}
		if _, hasWidget := f.Type.(input.Input); hasWidget {
			continue
		}
		lbl := f.Label
		if lbl == "" {
			lbl = fmt.Convert(f.Name).Replace("_", " ").String()
		}
		fields = append(fields, chosenField{
			schemaIndex: i,
			label:       lbl,
			value:       NewString(""),
		})
	}
	v.chosenFields = fields
}

func (v *CrudView) loadChosenDetail(rec view.Record) {
	if len(v.chosenFields) == 0 {
		return
	}
	if rec == nil {
		for _, f := range v.chosenFields {
			f.value.Set("")
		}
		return
	}
	vals := model.ReadValues(rec.Schema(), rec.Pointers())
	for _, f := range v.chosenFields {
		if f.schemaIndex < len(vals) {
			f.value.Set(fmt.Convert(vals[f.schemaIndex]).String())
		}
	}
}

func (v *CrudView) renderChosenDetail() (*Element, bool) {
	if len(v.chosenFields) == 0 {
		return nil, false
	}
	box := Div().Set(clsChosenDetail.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return v.selected.Get() != "" })
	for _, f := range v.chosenFields {
		sig := f.value
		box.Child(
			Div().Set(clsChosenField.AsAttr()).Child(
				Span().Set(clsChosenLabel.AsAttr()).Text(lang.Translate(f.label).String()),
				Div().Set(clsChosenValue.AsAttr()).BindTextFunc(func() string { return sig.Get() }),
			),
		)
	}
	return box, true
}

func (v *CrudView) chosenButtonEnabled(op router.Operation) bool {
	return v.Presenter != nil && v.selected != nil && v.selected.Get() != "" && v.actionRunning.Get() != op.String()
}

func (v *CrudView) chosenButtonRequest(b view.ChosenButton) {
	if !v.chosenButtonEnabled(b.Operation) {
		return
	}
	if b.Confirm != "" {
		v.pendingAction = view.Action{}
		v.pendingChosen = &b
		v.confirmQuestion.Set(lang.Translate(b.Confirm).String())
		v.confirmLabel.Set(lang.Translate(b.Label).String())
		v.confirmAction.Open()
		return
	}
	v.runChosenButton(b)
}

func (v *CrudView) runChosenButton(b view.ChosenButton) {
	ca, ok := v.Presenter.(view.ChosenActioner)
	if !ok {
		return
	}
	id := v.selected.Get()
	if id == "" {
		return
	}
	rec := v.Presenter.Select(id)
	if rec == nil {
		return
	}
	var target model.Model = rec
	if v.form != nil {
		if err := v.form.Validate(); err != nil {
			v.NotifyError(b.Label, err)
			v.reportAction(b.Operation, err)
			return
		}
		scratch := v.Presenter.Record()
		model.WriteValues(rec.Schema(), scratch.Pointers(), model.ReadValues(rec.Schema(), rec.Pointers()))
		if err := v.form.SyncValues(scratch); err != nil {
			v.NotifyError(b.Label, err)
			v.reportAction(b.Operation, err)
			return
		}
		keepKey(rec, scratch)
		target = scratch
	}
	v.actionRunning.Set(b.Operation.String())
	v.tell(msgtype.Info, b.WhileRunning)
	ca.RunForChosen(b.Operation, target, func(err error) {
		v.actionRunning.Set("")
		if err != nil {
			v.NotifyError(b.Label, err)
		} else {
			v.tell(msgtype.Success, b.WhenDone)
			if v.itemsLoaded != nil {
				v.itemsLoaded.Set(len(v.Presenter.Items()) > 0)
			}
			v.paint()
			if cur := v.selected.Get(); cur != "" {
				if fresh := v.Presenter.Select(cur); fresh != nil {
					v.loadChosenDetail(fresh)
					if v.form != nil {
						_ = v.form.LoadValues(fresh)
					}
				}
			}
		}
		v.reportAction(b.Operation, err)
	})
}

// tell says text to the person through the chassis notifier; an empty text says nothing.
func (v *CrudView) tell(t msgtype.Type, text lang.Text) {
	if text == "" || v.notifier == nil {
		return
	}
	v.notifier.Notify(t, lang.Translate(text).String(), view.Auto())
}

// keepKey copies the key of the chosen record into the synced copy: a form drops the key it never sends (a
// server-only id), but a button acts on that record and its Args need to say which one.
func keepKey(chosen, synced model.Model) {
	schema := chosen.Schema()
	from, to := model.ReadValues(schema, chosen.Pointers()), model.ReadValues(schema, synced.Pointers())
	for i, f := range schema {
		if f.IsPK() {
			to[i] = from[i]
		}
	}
	model.WriteValues(schema, synced.Pointers(), to)
}

func (v *CrudView) renderChosenActions() (*Element, bool) {
	buttons := v.chosenButtons()
	if len(buttons) == 0 {
		return nil, false
	}
	bar := Div().Set(clsChosenActions.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return v.selected.Get() != "" })
	for _, b := range buttons {
		b := b
		btn := Button().Set(clsChosenActionBtn.AsAttr()).
			Attr("name", chosenActionNamePrefix+b.Operation.String()).
			Text(lang.Translate(b.Label).String()).
			BindAttrBool("disabled", DeriveBool(func() bool {
				_ = v.selected.Get()
				_ = v.actionRunning.Get()
				return !v.chosenButtonEnabled(b.Operation)
			})).
			BindStateFunc(widget.Busy, func() bool { return v.actionRunning.Get() == b.Operation.String() })
		btn.OnClick(func(Event) { v.chosenButtonRequest(b) })
		bar.Child(btn)
	}
	return bar, true
}
