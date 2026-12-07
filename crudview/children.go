package crudview

import (
	"webtyp.com/components/targetlist"
	. "webtyp.com/dom"
	"webtyp.com/form"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

// textSaveRecordFirst is shown on a child table while the parent is a new draft: a child row needs the parent's id.
const textSaveRecordFirst lang.Text = "Save the record first"

// errSaveRecordFirst answers a file dropped on a child table of a draft that has no id yet.
const errSaveRecordFirst childError = childError(textSaveRecordFirst)

type childError string

func (e childError) Error() string { return lang.Translate(lang.Text(e)).String() }

// childSection draws, under the parent's form, one child table of the record being edited (model.Child, from the
// record's generated Children()): its form — a file field there is the drop zone, and each file a new row — and the
// list of its rows. Nothing in it is configured by the module: the child's definition says it all.
type childSection struct {
	presenter view.Presenter
	form      *form.Form
	list      *targetlist.TargetList
	parent    view.Presenter
	waiting   *SignalBool // the parent is a draft without id: the zone waits for the first save
	hasRows   *SignalBool // the list is drawn only when there is a row: an empty list only adds noise
}

// newChildSections builds one section per child the parent's record shows, or nil when it shows none.
func newChildSections(parentID string, parent view.Presenter, ids model.IDGenerator) ([]*childSection, error) {
	p, ok := parent.Record().(model.Parent)
	if !ok {
		return nil, nil
	}
	cv, ok := parent.(view.ChildViews)
	if !ok {
		return nil, nil
	}
	var out []*childSection
	for _, c := range p.Children() {
		s := &childSection{presenter: cv.ChildView(c), parent: parent, list: &targetlist.TargetList{}, waiting: NewBool(true), hasRows: NewBool(false)}
		f, err := form.New(parentID+"."+c.Definition.Name, s.presenter.Record(), ids)
		if err != nil {
			return nil, err
		}
		f.HideSubmit()
		if fs, ok := s.presenter.(view.FileSaver); ok {
			f.OnFileChosen(func(_ string, file []byte, done func(error)) {
				if parent.Selected() == "" {
					done(errSaveRecordFirst)
					return
				}
				fs.SaveFile(s.presenter.NewRecord(), file, done)
			})
		}
		s.form = f
		s.presenter.OnChange(s.paint)
		out = append(out, s)
	}
	return out, nil
}

// show follows the parent's selection: the rows of the selected record, or an empty, waiting zone for a draft.
func (s *childSection) show() {
	if s.parent.Selected() == "" {
		s.waiting.Set(true)
		s.list.SetItems(nil)
		s.hasRows.Set(false)
		return
	}
	s.waiting.Set(false)
	s.presenter.Reload(func(error) { s.paint() })
}

// paint shows the child's current rows.
func (s *childSection) paint() {
	items := s.presenter.Items()
	s.list.SetItems(items)
	s.hasRows.Set(len(items) > 0)
}

// Render is the section's markup; crudview adds it under the fields as an element, so the server draws it too.
func (s *childSection) Render() *Element {
	hint := func() *Element {
		return P().Set(clsChildHint.AsAttr()).Text(lang.Translate(textSaveRecordFirst).String())
	}
	return Div().Set(clsChild.AsAttr()).
		Child(s.form).
		Child(Show(s.waiting, hint)).
		Child(Show(s.hasRows, func() *Element { return Div().Child(s.list) }))
}
