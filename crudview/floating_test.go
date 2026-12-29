package crudview

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// floatingEditorHTML draws a FloatingEditor with its companion tab, the drawer open.
func floatingEditorHTML(t *testing.T) string {
	t.Helper()
	mainPres := view.New(&conformance.FakeLister{}, &Device{}) // it can create: the drawer has its «Add» button
	compPres := view.New(&listSaveDeleteBackend{}, &Device{})
	mainView, err := New(Config{Can: everyoneCan, ParentID: "site", Presenter: mainPres, IDs: testIDs})
	if err != nil {
		t.Fatalf("main crudview: %v", err)
	}
	compView, err := New(Config{Can: everyoneCan, ParentID: "site.companion", Presenter: compPres, IDs: testIDs})
	if err != nil {
		t.Fatalf("companion crudview: %v", err)
	}
	editor := FloatingEditor(mainView, &view.FloatingStage{
		Stage:     html.Div().Text("Live preview"),
		TabLabel:  "Edit",
		MainLabel: "Sections",
		MainNote:  html.P().Text("Pick a section"),
		Open:      dom.NewBool(true),
		Companions: []view.FloatingCompanion{
			{Label: "Site settings", Presenter: compPres},
			{Label: "Search engines", Card: html.Div().Text("Search panel")},
		},
	}, compView, html.Div().Text("Search panel"))
	editor.(interface{ Init(dom.Ctx) }).Init(nil)
	return editor.(interface{ Render() *dom.Element }).Render().String()
}

// Regression: FloatingEditor places main's list in the drawer, so it must render main before reading asideList/asideFooter
// and initialize both main and companion controllers without panicking.
func TestFloatingEditor_RendersStageListFormAndCompanion(t *testing.T) {
	out := floatingEditorHTML(t)
	for _, want := range []string{"Live preview", "Search panel", "Pick a section", "sidedrawer__panel", "crudview__floating-list"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in rendered floating editor", want)
		}
	}
}
