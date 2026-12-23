package crudview

import (
	"testing"

	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/view"
)

// Another screen opens the creation form with what it already knows (view.BrowserDeps.OpenForm, ARCHITECTURE D96):
// the field is written, the form is composing a new record, and the value counts as typed so the first save carries it.
func TestNewWith_WritesTheStartFieldsIntoANewDraft(t *testing.T) {
	lister := view.NewCallerLister(view.NewRecords().Caller(&examCaller{}), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-newwith", Presenter: view.New(lister, &Exam{}), IDs: testIDs,
		Documents: document.NewCatalog(document.Letterhead{}, &printEngine{})})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := v.NewWith([]fmt.KeyValue{{Key: "notes", Value: "Panendoscopy"}}); err != nil {
		t.Fatalf("NewWith: %v", err)
	}
	if !v.composing.Get() {
		t.Error("NewWith starts a new record")
	}
	if !v.form.IsDirty() {
		t.Error("a start field counts as typed: the first save must carry it")
	}
	rec := &Exam{}
	if err := v.form.SyncValues(rec); err != nil || rec.Notes != "Panendoscopy" {
		t.Errorf("the form holds the start value, got %q (%v)", rec.Notes, err)
	}
}

// A field name the entity does not have is a mistake of the caller: it is reported and nothing is written.
func TestNewWith_UnknownFieldIsAnError(t *testing.T) {
	lister := view.NewCallerLister(view.NewRecords().Caller(&examCaller{}), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-newwith-bad", Presenter: view.New(lister, &Exam{}), IDs: testIDs,
		Documents: document.NewCatalog(document.Letterhead{}, &printEngine{})})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := v.NewWith([]fmt.KeyValue{{Key: "rut", Value: "1-9"}}); err == nil {
		t.Fatal("a field the form does not have must be an error")
	}
	if v.composing.Get() {
		t.Error("nothing starts when a start field is wrong")
	}
}
