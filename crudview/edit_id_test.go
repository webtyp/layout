package crudview

import (
	"errors"
	"testing"

	"webtyp.com/document"
	"webtyp.com/model"
	"webtyp.com/view"
)

func newEditView(t *testing.T, parent string) *CrudView {
	t.Helper()
	lister := view.NewCallerLister(view.NewRecords().Caller(&examCaller{}), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: parent, Presenter: view.New(lister, &Exam{}), IDs: testIDs,
		Documents: document.NewCatalog(document.Letterhead{}, &printEngine{})})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return v
}

// Another screen opens this form on a record no list holds yet (view.BrowserDeps.OpenRecord, ARCHITECTURE D98):
// the record is brought from the server and loaded in the form, ready to edit.
func TestEditID_BringsTheRecordAndLoadsItInTheForm(t *testing.T) {
	v := newEditView(t, "cv-editid")
	got := errors.New("done not called")
	v.EditID("e2", func(err error) { got = err })
	if got != nil {
		t.Fatalf("EditID: %v", got)
	}
	if v.selected.Get() != "e2" {
		t.Fatalf("selected = %q, want e2", v.selected.Get())
	}
	rec := &Exam{}
	if err := v.form.SyncValues(rec); err != nil || rec.Notes != "Control" {
		t.Errorf("the form holds e2, got %q (%v)", rec.Notes, err)
	}
}

// A record that is not there is reported, and the form stays without a record.
func TestEditID_MissingRecordIsNotFound(t *testing.T) {
	v := newEditView(t, "cv-editid-missing")
	var got error
	v.EditID("nobody", func(err error) { got = err })
	if !errors.Is(got, view.ErrRecordNotFound) {
		t.Fatalf("EditID(nobody) = %v, want ErrRecordNotFound", got)
	}
	if v.selected.Get() != "" {
		t.Errorf("selected = %q, want none", v.selected.Get())
	}
}
