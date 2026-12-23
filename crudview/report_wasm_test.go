//go:build wasm

package crudview

import (
	"testing"
	"webtyp.com/js"

	"webtyp.com/document"
	"webtyp.com/model"
	"webtyp.com/view"
)

func TestReport_RenderTwiceDoesNotPanic(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-report-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &examCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{
		Can:       everyoneCan,
		ParentID:  "cv-report",
		Presenter: view.New(lister, &Exam{}),
		IDs:       testIDs,
		Documents: document.NewCatalog(document.Letterhead{}, &printEngine{}),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-report-root", v); err != nil {
		t.Fatalf("first Render: %v", err)
	}
	if err := renderScreen("cv-report-root", v); err != nil {
		t.Fatalf("second Render: %v", err)
	}
}
