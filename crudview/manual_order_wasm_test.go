//go:build wasm

package crudview

import (
	"testing"

	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/js"
)

// People move a record up or down and read where it is; nobody types a number.
func TestManualOrder_ButtonsMoveTheOpenRecord(t *testing.T) {
	v := newRooms(t)
	domtest.Mount(t, "order-root")
	t.Cleanup(func() { domtest.Mount(t, "order-root") })
	if err := dom.Render("order-root", v); err != nil {
		t.Fatal(err)
	}
	v.Reload(nil)

	find := func(sel string) js.Value {
		return js.Global().Get("document").Call("querySelector", "#order-root "+sel)
	}
	up, down := find("[name=cv-move-up]"), find("[name=cv-move-down]")
	shown := func() bool { return find("[role=status]").Get("parentNode").Call("hasAttribute", "data-open").Bool() }
	place := func() string { return find("[role=status]").Get("textContent").String() }

	if shown() {
		t.Fatal("with no record open there is nothing to move")
	}
	v.SelectID("Centre")
	if !shown() || place() != "Position 2 / 3" {
		t.Fatalf("shown=%v place=%q, want Position 2 / 3", shown(), place())
	}
	up.Call("click")
	if place() != "Position 1 / 3" || !up.Get("disabled").Bool() || down.Get("disabled").Bool() {
		t.Fatalf("after moving up: %q up.disabled=%v down.disabled=%v", place(), up.Get("disabled").Bool(), down.Get("disabled").Bool())
	}
	if items := v.Presenter.Items(); items[0].ID != "Centre" || items[1].ID != "North" {
		t.Fatalf("the list must follow: %v", items)
	}
	down.Call("click")
	down.Call("click")
	if place() != "Position 3 / 3" || !down.Get("disabled").Bool() {
		t.Fatalf("at the end: %q down.disabled=%v", place(), down.Get("disabled").Bool())
	}
	v.newAction()
	if shown() {
		t.Error("a record being created has no place yet: it goes last when it is saved")
	}
}
