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

// The list and the form were one long column: everything moved together and nothing said which record was being edited.
// The drawer shows one of the two, and over the form which record is open and the way back to the list.
func TestFloatingEditor_ShowsTheListOrTheOpenRecord(t *testing.T) {
	pres := view.New(&conformance.FakeLister{Rows: []view.Record{&Device{Id: "1", Name: "Item 1"}}}, &Device{})
	main, err := New(Config{Can: everyoneCan, ParentID: "site", Presenter: pres, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	var openRecord func(id string)
	chosen := ""
	editor := FloatingEditor(main, &view.FloatingStage{
		Stage:      html.Div().Text("Live preview"),
		Open:       dom.NewBool(true),
		MainLabel:  "Sections",
		MainAdd:    "Add section",
		MainNote:   html.P().Text("Pick a section"),
		Companions: []view.FloatingCompanion{{Label: "Search engines", Card: html.Div().Text("Search panel")}},
		OnReady:    func(sel func(id string)) { openRecord = sel },
		OnChosen:   func(id string) { chosen = id },
	}, html.Div().Text("Search panel"))

	domtest.Mount(t, "floating-root")
	t.Cleanup(func() { domtest.Mount(t, "floating-root") })
	if err := dom.Render("floating-root", editor); err != nil {
		t.Fatal(err)
	}
	main.Reload(nil)

	find := func(sel string) js.Value {
		el := js.Global().Get("document").Call("querySelector", "#floating-root "+sel)
		if el.IsNull() {
			t.Fatalf("%s is not in the drawer", sel)
		}
		return el
	}
	expect := func(when, record string, formOpen bool) {
		t.Helper()
		open := func(sel string) bool { return find(sel).Call("getAttribute", "data-open").String() == "true" }
		if open(".crudview__floating-list") == formOpen || open(".crudview__floating-form") != formOpen {
			t.Errorf("%s: list shown=%v, form shown=%v", when, open(".crudview__floating-list"), open(".crudview__floating-form"))
		}
		if got := open(".crudview__floating-open"); got != (record != "") {
			t.Errorf("%s: the line of the open record shown=%v", when, got)
		}
		if got := find(".crudview__floating-name").Get("textContent").String(); record != "" && got != record {
			t.Errorf("%s: the line says %q, want %q", when, got, record)
		}
	}

	expect("at rest", "", false)
	openRecord("1") // pressed on the stage, as in the list
	expect("after opening a record", "Item 1", true)
	if chosen != "1" {
		t.Errorf("the stage was told %q is open, want 1", chosen)
	}
	if find(".sidedrawer__body").Call("contains", find("[name=cv-back]")).Bool() {
		t.Error("the way back scrolls away with the form")
	}

	find("[role=tablist] :nth-child(2)").Call("click")
	if find(".crudview__floating-open").Call("getAttribute", "data-open").String() == "true" {
		t.Error("another tab still names the open section")
	}
	find("[role=tablist] :nth-child(1)").Call("click")
	expect("after coming back to the tab", "Item 1", true)

	find("[name=cv-back]").Call("click")
	expect("after going back", "", false)
	if chosen != "" {
		t.Errorf("the stage still believes %q is open", chosen)
	}

	find("[name=cv-add]").Call("click")
	expect("while adding a record", "Add section", true)
	if find(".crudview__floating-note").Call("getAttribute", "data-open").String() == "true" {
		t.Error("while adding a record: the note still asks to pick one")
	}
}
