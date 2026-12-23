package tests

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/fmt"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/model"
	"webtyp.com/view"
)

type rendered interface{ Render() *dom.Element }

func newSpecialtyForm(t *testing.T, start []fmt.KeyValue) string {
	t.Helper()
	forms, ok := layoutapp.New(layoutapp.Tools{}).(view.RecordForms)
	if !ok {
		t.Fatal("the framework's layout draws creation forms (view.RecordForms): BrowserDeps.OpenForm depends on it (D96)")
	}
	p := view.New(&localSavingLister{records: view.NewRecords()}, &testSpecialty{})
	c := forms.NewRecordForm(view.RecordForm{
		Presenter: p, Start: start, IDs: testIDGen{},
		Can: func(model.Resource, model.Action) bool { return true },
	})
	r, ok := c.(rendered)
	if !ok {
		t.Fatalf("the form is a component that renders, got %T", c)
	}
	return r.Render().String()
}

// The creation form opens with what the other screen already knew written in its field (ARCHITECTURE D96).
func TestRecordForm_OpensWithTheStartFieldWritten(t *testing.T) {
	html := newSpecialtyForm(t, []fmt.KeyValue{{Key: "name", Value: "Cardiología"}})
	if !strings.Contains(html, "Cardiología") {
		t.Errorf("the start value is in the form, got:\n%s", html)
	}
}

// A start field the entity does not have is shown, never a form that silently drops it.
func TestRecordForm_UnknownStartFieldIsShown(t *testing.T) {
	html := newSpecialtyForm(t, []fmt.KeyValue{{Key: "rut", Value: "1-9"}})
	if !strings.Contains(html, "has no field") {
		t.Errorf("a wrong start field must be shown, got:\n%s", html)
	}
}

func editSpecialtyForm(t *testing.T, id string) string {
	t.Helper()
	forms := layoutapp.New(layoutapp.Tools{}).(view.RecordForms)
	records := view.NewRecords()
	records.Put(&testSpecialty{Id: "s1", Name: "Pediatría"})
	p := view.New(&localSavingLister{records: records}, &testSpecialty{})
	c := forms.NewRecordForm(view.RecordForm{
		Presenter: p, ID: id, IDs: testIDGen{},
		Can: func(model.Resource, model.Action) bool { return true },
	})
	return c.(rendered).Render().String()
}

// Another screen opens a record it knows in the same form (BrowserDeps.OpenRecord, ARCHITECTURE D98): its values are
// loaded, and the form offers «Done», never «Cancel», because each field is saved as it is written.
func TestRecordForm_EditsTheRecordItWasOpenedOn(t *testing.T) {
	html := editSpecialtyForm(t, "s1")
	if !strings.Contains(html, "Pediatría") {
		t.Errorf("the record's values are in the form, got:\n%s", html)
	}
	if !strings.Contains(html, "Done") || strings.Contains(html, ">Cancel<") {
		t.Errorf("editing offers Done and no Cancel, got:\n%s", html)
	}
}

// A record that is not there is said in the form, never an empty form that would look like a new record.
func TestRecordForm_MissingRecordIsShown(t *testing.T) {
	html := editSpecialtyForm(t, "nobody")
	if !strings.Contains(html, "not found") {
		t.Errorf("a missing record must be shown, got:\n%s", html)
	}
}
