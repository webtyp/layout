package crudview

import (
	. "webtyp.com/dom"
	"webtyp.com/form"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

// oneRowSection draws a child the parent holds once (model.Field.OneRowPerParent): its fields IN PLACE of the
// parent's own, while the record on screen shows it (model.ChildChooser; a parent without one shows it always). A row
// not saved yet shows already started from its parent (model.StartsFromParent: a report's indication and normal
// text), and nothing is saved until the person changes something: then a new parent is saved first (its own fields
// are hidden: the screen filled them) and the row is created right after, with what the form holds. Then the row is updated field by field like the parent
// (auto-save).
type oneRowSection struct {
	presenter view.Presenter // the child's rows of the selected parent (view.ChildViews)
	parent    view.Presenter
	child     model.Child
	form      *form.Form
	shown     *SignalBool // the record on screen shows this child
	stored    *SignalBool // the record on screen shows this child and is saved (it has an id): its row can exist
	rowID     string      // the row of the record on screen; "" while it has none
	of        model.Model // the record on screen (selected or draft): what a new row starts from
	saving    bool
	queued    bool // a change arrived while saving: saved when the save ends
	pending   bool // a change arrived on a draft parent: saved once the parent has its id
	mayCreate bool
	mayUpdate bool
	report    func(action lang.Text, err error)
	// saveParent saves the parent's draft (its fields are hidden: the screen filled them); set by crudview.
	saveParent func()
	// saved runs after the row changed on the server: the report shown in the viewer is drawn again.
	saved func()
}

// newOneRowSections builds one section per child the parent holds once, or nil when it holds none.
func newOneRowSections(parentID string, parent view.Presenter, ids model.IDGenerator, can func(model.Resource, model.Action) bool, report func(action lang.Text, err error)) ([]*oneRowSection, error) {
	p, ok := parent.Record().(model.Parent)
	if !ok {
		return nil, nil
	}
	cv, ok := parent.(view.ChildViews)
	if !ok {
		return nil, nil
	}
	var out []*oneRowSection
	for _, c := range p.Children() {
		if !c.OneRow() {
			continue
		}
		s := &oneRowSection{presenter: cv.ChildView(c), parent: parent, child: c, shown: NewBool(false), stored: NewBool(false), report: report}
		_, canSave := s.presenter.(view.Saver)
		_, canUpdate := s.presenter.(view.Updater)
		s.mayCreate = canSave && allows(can, s.presenter, model.Create)
		s.mayUpdate = canUpdate && allows(can, s.presenter, model.Update)
		f, err := form.New(parentID+"."+c.Definition.Name, s.presenter.Record(), ids)
		if err != nil {
			return nil, err
		}
		f.HideSubmit()
		f.SetLocked(!s.mayCreate && !s.mayUpdate) // the person only reads it
		f.OnFieldChange(s.commit)
		s.form = f
		out = append(out, s)
	}
	return out, nil
}

// showsChild says whether rec shows the child c: a record without model.ChildChooser shows every child.
func showsChild(rec model.Model, c model.Child) bool {
	if model.IsNil(rec) {
		return false
	}
	if chooser, ok := rec.(model.ChildChooser); ok {
		return chooser.ShowsChild(c)
	}
	return true
}

// show follows the record on screen (rec: the selected record, the new draft, or nil): shown or not, and its row.
func (s *oneRowSection) show(rec model.Model) {
	s.shown.Set(showsChild(rec, s.child))
	s.stored.Set(s.shown.Get() && s.parent.Selected() != "")
	if !s.shown.Get() {
		s.pending = false
		return
	}
	s.of = rec
	if s.parent.Selected() == "" { // a draft: its row, started from it, is saved with it on the first change
		s.rowID = ""
		s.pending = false
		_ = s.form.LoadValues(s.started())
		return
	}
	if s.pending { // the person typed on the draft: the parent now has its id, the row is created with what they typed
		s.pending = false
		s.rowID = ""
		s.save()
		return
	}
	s.presenter.Reload(func(err error) {
		if err != nil {
			s.report(actionLoad, err)
			return
		}
		s.load()
	})
}

// started is a new row as it starts from the record on screen (model.StartsFromParent); empty when the row does not
// start from anything.
func (s *oneRowSection) started() model.Model {
	rec := s.presenter.NewRecord()
	if st, ok := rec.(model.StartsFromParent); ok && !model.IsNil(s.of) {
		st.StartFrom(s.of)
	}
	return rec
}

// load puts the record's row in the fields, or the row it would start with when it has none yet.
func (s *oneRowSection) load() {
	items := s.presenter.Items()
	if len(items) == 0 {
		s.rowID = ""
		_ = s.form.LoadValues(s.started())
		return
	}
	s.rowID = items[0].ID
	_ = s.form.LoadValues(s.presenter.Select(s.rowID))
}

// commit saves a change of a field: the parent first when it is a draft.
func (s *oneRowSection) commit() {
	if s.parent.Selected() == "" {
		s.pending = true
		if s.saveParent != nil {
			s.saveParent()
		}
		return
	}
	s.save()
}

// save creates the row or updates the fields that changed.
func (s *oneRowSection) save() {
	if s.saving {
		s.queued = true
		return
	}
	if err := s.form.Validate(); err != nil {
		return // each field shows its own error; the row saves once it is valid
	}
	rec := s.presenter.NewRecord() // carries the parent's id
	key := parentKey(rec, s.child.ParentField)
	parentID := *key
	if err := s.form.SyncValues(rec); err != nil {
		s.report(actionSave, err)
		return
	}
	*key = parentID // the parent's id, never the form's copy: a row started on a draft holds the draft's empty key
	done := func(err error) {
		s.saving = false
		if err != nil {
			s.report(actionSave, err)
		} else if !s.queued {
			s.form.MarkPristine()
		}
		if s.queued {
			s.queued = false
			s.save()
			return
		}
		if err == nil && s.saved != nil {
			s.saved()
		}
	}
	if s.rowID == "" {
		saver, ok := s.presenter.(view.Saver)
		if !ok || !s.mayCreate {
			return
		}
		s.saving = true
		saver.Save([]model.Model{rec}, func(err error) {
			if err == nil { // the server answers the row it stored, with what its Create rule filled
				s.rowID = rec.Item().ID
				if !s.queued {
					_ = s.form.LoadValues(rec)
				}
			}
			done(err)
		})
		return
	}
	dirty := s.form.DirtyFields()
	updater, ok := s.presenter.(view.Updater)
	if len(dirty) == 0 || !ok || !s.mayUpdate {
		return
	}
	s.saving = true
	updater.Update([]string{s.rowID}, rec, dirty, done)
}

// row is the row on screen, as the form holds it now (what the person typed included); nil when the record has none.
func (s *oneRowSection) row() model.Model {
	rec := s.presenter.NewRecord()
	if err := s.form.SyncValues(rec); err != nil {
		return nil
	}
	return rec
}

// Render draws the child's fields while the record on screen shows it.
func (s *oneRowSection) Render() *Element {
	return Div().BindAttrBoolFunc("hidden", func() bool { return !s.shown.Get() }).Child(s.form)
}

// parentKey is the field of rec that holds its parent's id (model.Child.ParentField: a text field, as definitionc
// declares it); a name the schema lacks is a generator defect and panics.
func parentKey(rec model.Model, field string) *string {
	for i, f := range rec.Schema() {
		if f.Name == field {
			return rec.Pointers()[i].(*string)
		}
	}
	panic("crudview: " + rec.ModelName() + " has no field " + field)
}
