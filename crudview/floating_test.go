package crudview

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/view"
)

// floatingEditorHTML draws a FloatingEditor with its companion tab, the drawer open.
func floatingEditorHTML(t *testing.T) string {
	t.Helper()
	mainPres := view.New(&listSaveDeleteBackend{}, &Device{})
	compPres := view.New(&listSaveDeleteBackend{}, &Device{})
	mainView, err := New(Config{ParentID: "site", Presenter: mainPres, IDs: testIDs})
	if err != nil {
		t.Fatalf("main crudview: %v", err)
	}
	compView, err := New(Config{ParentID: "site.companion", Presenter: compPres, IDs: testIDs})
	if err != nil {
		t.Fatalf("companion crudview: %v", err)
	}
	editor := FloatingEditor(mainView, &view.FloatingStage{
		Stage:     html.Div().Text("Live preview"),
		TabLabel:  "Edit",
		MainLabel: "Sections",
		Open:      dom.NewBool(true),
		Companion: &view.FloatingCompanion{Label: "Site settings", Presenter: compPres},
	}, compView)
	editor.(interface{ Init(dom.Ctx) }).Init(nil)
	return editor.(interface{ Render() *dom.Element }).Render().String()
}

// Regression: FloatingEditor places the list above the form, so it must render main before reading asideList/asideFooter
// and initialize both main and companion controllers without panicking.
func TestFloatingEditor_RendersStageListFormAndCompanion(t *testing.T) {
	out := floatingEditorHTML(t)
	for _, want := range []string{"Live preview", "sidedrawer__panel", "crudview__floating-list"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in rendered floating editor", want)
		}
	}
}
