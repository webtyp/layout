package app

import (
	"webtyp.com/components/actionbutton"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/crudview"
	"webtyp.com/view"
)

var (
	textRecordFormDone   = lang.Text("Done")
	textRecordFormCancel = lang.Text("Cancel")
)

var _ view.RecordForms = (*appLayout)(nil)

// NewRecordForm draws the form of the screen whose presenter is f.Presenter — the same crudview form its menu screen
// shows — to create a record with f.Start already written (ARCHITECTURE D96) or, with f.ID, to edit that record
// (D98). The form saves itself like any crudview form; once the record exists «Done» hands back its id and label,
// and «Cancel» leaves before creating it.
//
//	d.OpenForm(clientdirectory.Definition.Name, []fmt.KeyValue{{Key: clientdirectory.Client_.Rut, Value: rut}}, picked, closed)
func (l *appLayout) NewRecordForm(f view.RecordForm) Component {
	v, err := crudview.New(crudview.Config{
		ParentID:  "record-form-" + f.IDs.NewID(),
		Presenter: f.Presenter,
		IDs:       f.IDs,
		Can:       f.Can,
		Documents: f.Documents,
	})
	if err == nil && l.platform != nil {
		v.UseNotifier(l.platform) // «saved» and errors reach the person, as on the menu screen
	}
	if err == nil && f.ID == "" {
		err = v.NewWith(f.Start)
	}
	if err != nil {
		Log("layout/app: NewRecordForm:", err.Error())
		return &recordForm{failed: err}
	}
	created := NewBool(f.ID != "") // an existing record: each field saves itself, so only «Done» is offered
	problem := NewString("")
	if f.ID != "" {
		v.EditID(f.ID, func(err error) {
			if err != nil {
				Log("layout/app: NewRecordForm:", err.Error())
				problem.Set(err.Error())
			}
		})
	}
	v.OnSaved = func(err error) {
		if err == nil && f.Presenter.Selected() != "" {
			created.Set(true) // the draft became a record: what the person types next updates it
		}
	}
	return &recordForm{view: v, created: created, problem: problem, form: f}
}

// recordForm is the form plus its two exits.
type recordForm struct {
	Element
	view    *crudview.CrudView
	created *SignalBool
	problem *SignalString // why the record to edit did not open; "" when it did
	form    view.RecordForm
	failed  error
}

func (r *recordForm) Render() *Element {
	if r.failed != nil {
		return Div().Child(P().Text(r.failed.Error()))
	}
	done := &actionbutton.ActionButton{Text: textRecordFormDone, Variant: actionbutton.Primary, OnClick: func(Event) {
		id := r.form.Presenter.Selected()
		label := ""
		if rec := r.form.Presenter.Select(id); rec != nil {
			label = rec.Item().Label
		}
		if r.form.OnSaved != nil {
			r.form.OnSaved(view.RecordResult{ID: id, Label: label})
		}
	}}
	cancel := &actionbutton.ActionButton{Text: textRecordFormCancel, Variant: actionbutton.Secondary, OnClick: func(Event) {
		if r.form.OnCancel != nil {
			r.form.OnCancel()
		}
	}}
	notCreated := DeriveBool(func() bool { return !r.created.Get() })
	return Div().Child(
		P().Attr("role", "alert").BindText(r.problem),
		r.view.Render(),
		Div().Child(
			Show(notCreated, func() *Element { return cancel.Render() }),
			Show(r.created, func() *Element { return done.Render() }),
		),
	)
}
