//go:build wasm

package crudview

import (
	"testing"

	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/html"
	"webtyp.com/js"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// Only the first tab had a list, a button to add and a way back: a second list of records showed everything at once,
// and the stage never knew which of its records was open.
func TestFloatingEditor_EveryTabOfRecordsHasItsListAndItsForm(t *testing.T) {
	view1 := func(name string) *CrudView {
		v, err := New(Config{Can: everyoneCan, ParentID: name, Presenter: view.New(&conformance.FakeLister{Rows: []view.Record{&Device{Id: name + "-1", Name: name}}}, &Device{}), IDs: testIDs})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	main, notices := view1("section"), view1("notice")
	chosen := ""
	editor := FloatingEditor(main, &view.FloatingStage{
		Stage: html.Div().Text("Live preview"), Open: dom.NewBool(true), MainLabel: "Sections", MainAdd: "Add section",
		Companions: []view.FloatingCompanion{{Label: "Notices", Presenter: notices.Presenter, Add: "Add notice",
			Note: html.P().Text("Closed days"), OnChosen: func(id string) { chosen = id }}},
	}, notices)

	const root = "floating-companion"
	domtest.Mount(t, root)
	t.Cleanup(func() { domtest.Mount(t, root) })
	if err := dom.Render(root, editor); err != nil {
		t.Fatal(err)
	}
	main.Reload(nil)
	notices.Reload(nil)

	all := func(sel string) js.Value {
		return js.Global().Get("document").Call("querySelectorAll", "#"+root+" "+sel)
	}
	// The second of each: the first is the main tab's.
	open := func(sel string) bool {
		found := all(sel)
		if found.Get("length").Int() != 2 {
			t.Fatalf("%s: %d in the drawer, want one per tab", sel, found.Get("length").Int())
		}
		return found.Index(1).Call("getAttribute", "data-open").String() == "true"
	}
	all("[role=tablist] :nth-child(2)").Index(0).Call("click")
	if !open(".crudview__floating-list") || open(".crudview__floating-form") {
		t.Error("the tab does not open at its list")
	}

	notices.SelectID("notice-1")
	if open(".crudview__floating-list") || !open(".crudview__floating-form") || !open(".crudview__floating-open") {
		t.Error("an open record does not show its form alone, under its line")
	}
	if chosen != "notice-1" {
		t.Errorf("the stage was told %q is open, want notice-1", chosen)
	}
	all("[name=cv-back]").Index(1).Call("click")
	if !open(".crudview__floating-list") || chosen != "" {
		t.Errorf("going back: list shown=%v, the stage believes %q is open", open(".crudview__floating-list"), chosen)
	}
	if note := all(".crudview__floating-note"); note.Get("length").Int() != 1 {
		t.Errorf("%d notes, want the one of the tab that declares it", note.Get("length").Int())
	}

	all("[name=cv-add]").Index(1).Call("click")
	if !open(".crudview__floating-form") {
		t.Error("adding a record does not open its form")
	}
}
