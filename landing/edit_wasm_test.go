//go:build wasm

package landing_test

import (
	"testing"

	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/js"
	"webtyp.com/layout/landing"
)

// A page shown in its editor: pressing a section, its pencil or a link inside it opens that section, once, and the
// page stays where it is. No mark of the editor is on the page until a section is chosen. The section has an anchor, and that anchor used to silence its handler.
func TestOnEdit_PressingTheSectionOpensIt(t *testing.T) {
	chosen := dom.NewString("")
	opened := 0
	page := landing.New(landing.Brand{Name: "Demo"},
		landing.SplitLed("Our story", "", "", dom.NewElement("a").Attr("href", "#elsewhere").Text("More")).At("about").
			OnEdit("Edit: Our story",
				func() bool { return chosen.Get() == "about" },
				func() { opened++; chosen.Set("about") }))
	domtest.Mount(t, "landing-root")
	t.Cleanup(func() { domtest.Mount(t, "landing-root") })
	if err := dom.Render("landing-root", page); err != nil {
		t.Fatal(err)
	}
	doc := js.Global().Get("document")
	framed := func() bool {
		return !doc.Call("querySelector", "#about > .landing__edit-frame[data-current='true']").IsNull()
	}
	pencil := func() bool { return !doc.Call("querySelector", "#about button").IsNull() }
	if framed() || pencil() {
		t.Error("no section is chosen yet: the page must look as its visitors see it")
	}
	for i, target := range []string{"#about", "#about button", "#about a[href='#elsewhere']"} {
		doc.Call("querySelector", target).Call("click")
		if opened != i+1 {
			t.Errorf("after pressing %s: opened %d times, want %d", target, opened, i+1)
		}
	}
	if !framed() || !pencil() {
		t.Error("the section being edited must be framed and carry its pencil")
	}
	chosen.Set("")
	if framed() || pencil() {
		t.Error("with no section being edited the marks must go")
	}
	if hash := js.Global().Get("location").Get("hash").String(); hash == "#elsewhere" {
		t.Error("a link inside a section being edited must not navigate")
	}
}

// A draft is not on the published page, so its editor shows it only while it is the one being edited.
func TestAsDraft_ShowsOnlyWhileItIsEdited(t *testing.T) {
	chosen := dom.NewString("")
	page := landing.New(landing.Brand{Name: "Demo"},
		landing.SplitLed("Winter campaign", "", "").At("draft").
			OnEdit("Edit: Winter campaign", func() bool { return chosen.Get() == "draft" }, func() {}).AsDraft())
	domtest.Mount(t, "landing-root")
	t.Cleanup(func() { domtest.Mount(t, "landing-root") })
	if err := dom.Render("landing-root", page); err != nil {
		t.Fatal(err)
	}
	hidden := func() bool {
		return !js.Global().Get("document").Call("querySelector", "#draft[data-hidden]").IsNull()
	}
	if !hidden() {
		t.Error("a draft nobody is editing must stay out of the page")
	}
	chosen.Set("draft")
	if hidden() {
		t.Error("the draft being edited must be on screen")
	}
}
