//go:build wasm

package landing_test

import (
	"testing"

	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/js"
	"webtyp.com/layout/landing"
	"webtyp.com/layout/landing/buildassets"
	"webtyp.com/time"
)

const noticeRoot = "notice-root"

// visit opens the published page as a visitor's browser does, in a document of its own: its markup, then its script.
func visit(t *testing.T, notices ...landing.Notice) (find func(sel string) js.Value) {
	t.Helper()
	page := landing.New(landing.Brand{Name: "Demo"}, landing.SplitLed("Our story", "", "").At("about")).
		WithNotices(landing.Board{Notices: notices, Eyebrow: "Notice", Accept: "Got it", Close: "Close", Again: "See notice"})
	domtest.Mount(t, noticeRoot)
	t.Cleanup(func() { domtest.Mount(t, noticeRoot) })
	if err := dom.Render(noticeRoot, page); err != nil {
		t.Fatal(err)
	}
	document := js.Global().Get("document")
	root := document.Call("getElementById", noticeRoot)
	markup := root.Get("innerHTML").String()
	frame := document.Call("createElement", "iframe")
	root.Call("replaceChildren", frame)
	inside := frame.Get("contentDocument")
	inside.Call("open")
	inside.Call("write", "<!DOCTYPE html><body>"+markup+"<script>"+buildassets.RenderJS()[0].Content+"</script>")
	inside.Call("close")
	return func(sel string) js.Value { return inside.Call("querySelector", sel) }
}

// around is a notice shown from today+from to today+until.
func around(id string, from, until int) landing.Notice {
	day := func(n int) string {
		return time.MachineZone().Date(time.NowUnix() + time.Unix(n)*time.Unix(time.Day))
	}
	return landing.Notice{ID: id, Title: id, Line: "line of " + id, Shown: landing.Period{From: day(from), Until: day(until)}}
}

// Pages are published once and read for weeks: the visitor's browser announces each notice on its days, and only then.
func TestNotices_OpenOncePerVisitWithTheOnesOfTheDay(t *testing.T) {
	storage := js.Global().Get("sessionStorage")
	storage.Call("clear")
	t.Cleanup(func() { storage.Call("clear") })
	notices := []landing.Notice{around("gone", -9, -1), around("today", 0, 0), around("coming", 1, 9)}

	find := visit(t, notices...)
	open := func() bool { return find("dialog").Get("open").Bool() }
	hidden := func(sel string) bool { return find(sel).Get("hidden").Bool() }
	if !open() {
		t.Fatal("the visitor enters and the window does not open")
	}
	if hidden("[data-notice=today]") || !hidden("[data-notice=gone]") || !hidden("[data-notice=coming]") {
		t.Error("the window must show the notice of today and no other")
	}

	find("[data-notice-press=close]").Call("click")
	if open() {
		t.Fatal("the button does not close the window")
	}
}

// The line keeps a notice at hand after its window is closed, and moving between pages does not open it again.
func TestNotices_TheLineOpensTheWindowAgain(t *testing.T) {
	storage := js.Global().Get("sessionStorage")
	storage.Call("clear")
	t.Cleanup(func() { storage.Call("clear") })
	visit(t, around("today", 0, 0))("dialog").Call("close")

	find := visit(t, around("today", 0, 0)) // another page of the same visit
	if find("dialog").Get("open").Bool() {
		t.Error("the window opens again on the next page")
	}
	if find("[data-notices=line]").Get("hidden").Bool() {
		t.Fatal("the line is not at the top of the next page")
	}
	find("[data-notice-press=open]").Call("click")
	if !find("dialog").Get("open").Bool() {
		t.Error("«See notice» does not open the window")
	}

	if find := visit(t, around("today", 0, 0), around("new", 0, 3)); !find("dialog").Get("open").Bool() {
		t.Error("a notice the visitor has not seen must open the window")
	}
}

// A page whose notices are all over looks as if it never had any.
func TestNotices_OnceOverNothingIsLeft(t *testing.T) {
	js.Global().Get("sessionStorage").Call("clear")
	find := visit(t, around("gone", -9, -1))
	if find("dialog").Get("open").Bool() || !find("[data-notices=line]").Get("hidden").Bool() {
		t.Error("a notice that is over still shows")
	}
}
