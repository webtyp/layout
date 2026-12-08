//go:build wasm

package crudview

import (
	"syscall/js"
	"testing"
	gotime "time"

	"webtyp.com/components/thumbstrip"
	"webtyp.com/model"
	"webtyp.com/view"
)

// dropFile drops a PDF on the first file field under root.
func dropFile(t *testing.T, root string) {
	t.Helper()
	native := js.Global().Get("document").Call("querySelector", "#"+root+" input[type='file']")
	if native.IsNull() {
		t.Fatal("the child's file field was not rendered")
	}
	dt := js.Global().Get("DataTransfer").New()
	dt.Get("items").Call("add", js.Global().Get("File").New(js.Global().Get("Array").New("%PDF-1.7 informe"), "informe.pdf"))
	opts := js.Global().Get("Object").New()
	opts.Set("bubbles", true)
	opts.Set("cancelable", true)
	opts.Set("dataTransfer", dt)
	native.Get("parentElement").Call("dispatchEvent", js.Global().Get("DragEvent").New("drop", opts))
}

// A record whose definition shows a child table (ShownInParentForm) draws that table under its fields: the rows of
// the selected record, and a file dropped there becomes a child row of that record. A draft with no id yet uploads
// nothing.
func TestChildren_FileDroppedBecomesARowOfTheSelectedRecord(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-child-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &clinicCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{ParentID: "cv-child", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-child-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}

	dropFile(t, "cv-child-root")
	gotime.Sleep(200 * gotime.Millisecond)
	if caller.sentFile != nil {
		t.Fatal("a draft with no id must upload nothing")
	}

	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	if len(caller.photoReads) != 1 || caller.photoReads[0] != "v7" {
		t.Fatalf("selecting v7 must read its photos, got reads %v", caller.photoReads)
	}

	dropFile(t, "cv-child-root")
	deadline := gotime.Now().Add(2 * gotime.Second)
	for caller.sentFile == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if string(caller.sentFile) != "%PDF-1.7 informe" {
		t.Fatalf("the dropped file must be uploaded, got %q", caller.sentFile)
	}
	if caller.sentVisit != "v7" {
		t.Errorf("the new photo belongs to the selected visit, got visit_id %q", caller.sentVisit)
	}
}

// The rows of a child whose rows are files show as tiles: a picture shows itself (its type read from its bytes), any
// other file its name, and the ✕ of a tile deletes that row.
func TestChildren_FileRowsShowAsTilesAndTheirCrossDeletes(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-tiles-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	caller := &clinicCaller{
		photos: []Photo{{Id: "p1", VisitId: "v7", File: "p1.png"}, {Id: "p2", VisitId: "v7", File: "p2.pdf"}},
		files:  [][]byte{png, []byte("%PDF-1.7 informe")},
	}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{ParentID: "cv-tiles", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-tiles-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)

	tiles := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile).String())
	if tiles.Length() != 2 {
		t.Fatalf("each photo of v7 must be a tile, got %d", tiles.Length())
	}
	img := tiles.Index(0).Call("querySelector", "img")
	if img.Get("hidden").Bool() || img.Get("src").String()[:5] != "blob:" {
		t.Error("a picture must show itself")
	}
	pdfImg := tiles.Index(1).Call("querySelector", "img")
	pdfName := tiles.Index(1).Call("querySelector", "span")
	if !pdfImg.Get("hidden").Bool() || pdfName.Get("hidden").Bool() || pdfName.Get("textContent").String() != "PDF" {
		t.Errorf("a file that is not a picture shows its type, got %q", pdfName.Get("textContent").String())
	}

	tiles.Index(1).Call("querySelector", "button[aria-label]").Call("click")
	if len(caller.deleted) != 1 || caller.deleted[0] != "p2" {
		t.Fatalf("the ✕ of p2 must delete p2, got %v", caller.deleted)
	}
}
