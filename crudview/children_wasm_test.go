//go:build wasm

package crudview

import (
	"testing"
	gotime "time"
	"webtyp.com/js"
	"webtyp.com/media"

	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/thumbstrip"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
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
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-child", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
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
		photos: []Photo{{Id: "p1", VisitId: "v7", File: "p1.png"}, {Id: "p2", VisitId: "v7", File: "p2.pdf", Number: "2"}},
		files:  [][]byte{png, []byte("%PDF-1.7 informe")},
	}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-tiles", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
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
	// Newest first: p2 (the PDF, added last) leads, p1 (the picture) follows.
	img := tiles.Index(1).Call("querySelector", "img")
	if img.Get("hidden").Bool() || img.Get("src").String()[:5] != "blob:" {
		t.Error("a picture must show itself")
	}
	pdfImg := tiles.Index(0).Call("querySelector", "img")
	pdfName := tiles.Index(0).Call("querySelector", "span")
	if !pdfImg.Get("hidden").Bool() || pdfName.Get("hidden").Bool() || pdfName.Get("textContent").String() != "PDF" {
		t.Errorf("a file that is not a picture shows its type, got %q", pdfName.Get("textContent").String())
	}

	tiles.Index(0).Call("querySelector", "button[aria-label]").Call("click")
	if len(caller.deleted) != 0 {
		t.Fatalf("the ✕ only asks: nothing is deleted before the confirmation, got %v", caller.deleted)
	}
	if v.deleteLabel.Get() != "PDF 2" {
		t.Fatalf("the ✕ of p2 opens the screen's delete confirmation naming it by type and number, got %q", v.deleteLabel.Get())
	}
	confirm := root.Call("querySelector", "."+clsDelConfirmBtnDanger.String())
	if confirm.IsNull() {
		t.Fatal("the ✕ of p2 opens the screen's delete confirmation")
	}
	confirm.Call("click")
	if len(caller.deleted) != 1 || caller.deleted[0] != "p2" {
		t.Fatalf("«Delete» in the confirmation deletes p2, got %v", caller.deleted)
	}
}

// A person who may only read a child's rows sees them, with no ✕ to delete one and no zone to add one: the screen
// offers only what the server would allow (Config.Can).
func TestChildren_ReadOnlyPersonGetsNoCrossAndNoZone(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-ro-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &clinicCaller{
		photos: []Photo{{Id: "p1", VisitId: "v7", File: "p1.pdf"}},
		files:  [][]byte{[]byte("%PDF-1.7 informe")},
	}
	photo := model.Resource((&Photo{}).ModelName())
	readsPhotos := func(r model.Resource, a model.Action) bool { return r != photo || a == model.Read }
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: readsPhotos, ParentID: "cv-ro", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-ro-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)

	tiles := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile).String())
	if tiles.Length() != 1 {
		t.Fatalf("the person still sees the file, got %d tiles", tiles.Length())
	}
	if n := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartRemove).String()).Length(); n != 0 {
		t.Errorf("no ✕ without Delete, got %d", n)
	}
	if n := root.Call("querySelectorAll", `input[type="file"]`).Length(); n != 0 {
		t.Errorf("no zone to add files without Create, got %d", n)
	}
}

// Tapping a file's tile opens it in the viewer of the record, fixed above the tiles (a PDF its pages, a picture
// itself); the list of records stays where it is; ✕ closes the viewer and another record closes it too.
func TestChildren_TappedTileOpensInTheViewerAboveTheTiles(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-viewer-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	caller := &clinicCaller{
		photos: []Photo{{Id: "p1", VisitId: "v7", File: "p1.png"}, {Id: "p2", VisitId: "v7", File: "p2.pdf"}},
		files:  [][]byte{png, []byte("%PDF-1.7 informe")},
	}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-viewer", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-viewer-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)

	box := func() js.Value { return root.Call("querySelector", "."+string(clsChildViewer)) }
	if !box().IsNull() {
		t.Fatal("with no file open the viewer takes no space")
	}

	tiles := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String())
	// Newest first: p2 (the PDF, added last) leads the strip, p1 (the picture) follows.
	tiles.Index(0).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	if box().IsNull() {
		t.Fatal("a tapped tile must open the viewer")
	}
	strip := root.Call("querySelector", "."+string(thumbstrip.NameThumbStrip.Root()))
	if box().Call("getBoundingClientRect").Get("bottom").Float() > strip.Call("getBoundingClientRect").Get("top").Float() {
		t.Error("the viewer sits above the tiles, so a new tile never moves it")
	}
	if root.Call("querySelector", "."+string(clsListaBox)).Call("getClientRects").Get("length").Int() == 0 {
		t.Error("the list of records stays on screen beside the record")
	}
	if box().Call("querySelector", "iframe, ."+mediaviewer.NameMediaViewer.Class(mediaviewer.PartFallback).String()).IsNull() {
		t.Error("a PDF must open as a document")
	}

	tiles.Index(1).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	img := box().Call("querySelector", "img")
	if img.IsNull() || img.Get("src").String()[:5] != "blob:" {
		t.Error("a picture must open as itself")
	}

	// Removing the file the viewer shows closes it: a removed file is not left on screen.
	root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartRemove).String()).Index(1).Call("click")
	root.Call("querySelector", "."+clsDelConfirmBtnDanger.String()).Call("click") // the ✕ asks first
	gotime.Sleep(50 * gotime.Millisecond)
	if !box().IsNull() {
		t.Error("the viewer must close when the file it shows is removed")
	}

	root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String()).Index(0).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	root.Call("querySelector", "."+mediaviewer.NameMediaViewer.Class(mediaviewer.PartClose).String()).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	if !box().IsNull() {
		t.Error("✕ closes the viewer")
	}

	root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String()).Index(0).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	v.selectAction(model.Item{ID: "v8"})
	gotime.Sleep(50 * gotime.Millisecond)
	if !box().IsNull() {
		t.Error("another record closes the viewer: it showed a file of the record left")
	}
}

// fakeCamera stands in for the live camera: its «Shoot» hands a JPEG to PhotoTaken.
type fakeCamera struct {
	Element
	photoTaken func(photo []byte)
	closeIt    func()
	mounts     int // each mount asks the browser for the camera once
}

func (c *fakeCamera) Init(Ctx) { c.mounts++ }

var jpegPhoto = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}

func (c *fakeCamera) Render() *Element {
	return Div().ID("fake-camera").
		Child(Button().ID("fake-shoot").OnClick(func(Event) { c.photoTaken(jpegPhoto) }))
}

// «Take photo» shows the camera in the viewer of the record; each photo is uploaded as a row of the record open, like a
// dropped file, its tile is marked as the last one and the camera stays on for the next; a second tap on «Camera» takes
// it off screen.
func TestChildren_TakePhotoKeepsTheCameraOnAndMarksTheLastPhoto(t *testing.T) {
	real := newCamera
	t.Cleanup(func() { newCamera = real })
	var camera *fakeCamera
	var size media.PhotoSize
	newCamera = func(photoSize media.PhotoSize, photoTaken func(photo []byte), closeIt func()) Component {
		size = photoSize
		camera = &fakeCamera{photoTaken: photoTaken, closeIt: closeIt}
		return camera
	}
	realFind := findCamera
	t.Cleanup(func() { findCamera = realFind })
	findCamera = func(found func(bool)) { found(true) }

	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-camera-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &clinicCaller{photos: []Photo{{Id: "p2", VisitId: "v7", File: "p2.pdf"}}, files: [][]byte{[]byte("%PDF-1.7 informe")}}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-camera", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-camera-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	takePhoto := func() js.Value { return root.Call("querySelector", "."+string(clsChildCamera)) }
	if !takePhoto().IsNull() {
		t.Fatal("a draft offers no «Take photo»: the photo needs a record to hang from")
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)

	if takePhoto().IsNull() {
		t.Fatal("a saved record whose attachments take photos offers «Take photo»")
	}
	pdfTitle := root.Call("querySelector", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String()).Call("getAttribute", "title").String()
	takePhoto().Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	box := root.Call("querySelector", "."+string(clsChildViewer))
	if box.IsNull() || box.Call("querySelector", "#fake-camera").IsNull() {
		t.Fatal("«Take photo» must show the camera in the viewer of the record")
	}
	if size != media.FullQualityPhoto {
		t.Errorf("the camera takes photos of size %d, want media.FullQualityPhoto: the file field KeepsFullQuality", size)
	}
	if camera.mounts != 1 {
		t.Errorf("opening the camera mounted it %d times, want 1: each mount asks the browser for the camera again", camera.mounts)
	}
	if !box.Call("querySelector", "."+string(mediaviewer.NameMediaViewer.Root())).IsNull() {
		t.Error("the camera takes the viewer's place: no empty file viewer above it")
	}

	doc.Call("getElementById", "fake-shoot").Call("click")
	deadline := gotime.Now().Add(2 * gotime.Second)
	for caller.sentFile == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if string(caller.sentFile) != string(jpegPhoto) {
		t.Fatalf("each photo must be uploaded as a row of the record, got %v", caller.sentFile)
	}
	gotime.Sleep(50 * gotime.Millisecond)
	if doc.Call("getElementById", "fake-camera").IsNull() {
		t.Error("the camera stays on after a shot: a panendoscopy takes many photos in a row")
	}
	selected := root.Call("querySelector", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String()+"["+widget.Selected.Key()+`="`+widget.Selected.Value()+`"]`)
	if selected.IsNull() {
		t.Fatal("the tile of the photo just taken must be marked as the one shown")
	}
	tiles := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String())
	if tiles.Length() != 2 {
		t.Fatalf("the photo became a second tile, got %d tiles", tiles.Length())
	}
	if got, pdf := selected.Call("getAttribute", "title").String(), pdfTitle; got == pdf {
		t.Errorf("the marked tile is the new photo's, not the PDF %q", pdf)
	}
	if !selected.Call("isSameNode", tiles.Index(0)).Bool() {
		t.Error("the photo just taken leads the strip, so it is always in view")
	}

	if got := takePhoto().Call("getAttribute", "aria-pressed").String(); got != "true" {
		t.Errorf("«Camera» says it is on while the camera is on, got aria-pressed=%q", got)
	}
	takePhoto().Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	if !doc.Call("getElementById", "fake-camera").IsNull() {
		t.Error("a second tap on «Camera» turns it off")
	}
	if got := takePhoto().Call("getAttribute", "aria-pressed").String(); got != "false" {
		t.Errorf("«Camera» says it is off again, got aria-pressed=%q", got)
	}

	// The camera's own ✕ closes the viewer too: what closes it is drawn on it.
	takePhoto().Call("click")
	gotime.Sleep(50 * gotime.Millisecond)
	camera.closeIt()
	gotime.Sleep(50 * gotime.Millisecond)
	if !root.Call("querySelector", "."+string(clsChildViewer)).IsNull() {
		t.Error("the camera's ✕ closes the viewer")
	}
	if got := takePhoto().Call("getAttribute", "aria-pressed").String(); got != "false" {
		t.Errorf("after the camera's ✕, «Camera» says it is off, got aria-pressed=%q", got)
	}
}

// A device with no camera is not offered «Take photo»: the files are still added from the zone.
func TestChildren_NoCameraOnTheDeviceOffersNoTakePhoto(t *testing.T) {
	realFind := findCamera
	t.Cleanup(func() { findCamera = realFind })
	findCamera = func(found func(bool)) { found(false) }

	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-nocamera-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &clinicCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-nocamera", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-nocamera-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)

	if !root.Call("querySelector", "."+string(clsChildCamera)).IsNull() {
		t.Error("without a camera on the device there is no «Take photo»")
	}
	if root.Call("querySelector", `input[type="file"]`).IsNull() {
		t.Error("files are still added from the zone")
	}
}

// A photo on its way shows at once as a busy tile first among the files, and gives way to its own tile when the server
// has it: the person sees each shot leave, even on a slow line.
func TestChildren_APhotoOnItsWayIsABusyTileUntilTheServerHasIt(t *testing.T) {
	real := newCamera
	t.Cleanup(func() { newCamera = real })
	newCamera = func(_ media.PhotoSize, photoTaken func(photo []byte), closeIt func()) Component {
		return &fakeCamera{photoTaken: photoTaken, closeIt: closeIt}
	}
	realFind := findCamera
	t.Cleanup(func() { findCamera = realFind })
	findCamera = func(found func(bool)) { found(true) }

	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-upload-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	var answer func()
	caller := &clinicCaller{hold: func(a func()) { answer = a }}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-upload", Presenter: view.New(lister, &Visit{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-upload-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	v.selectAction(model.Item{ID: "v7"})
	gotime.Sleep(100 * gotime.Millisecond)
	root.Call("querySelector", "."+string(clsChildCamera)).Call("click")
	gotime.Sleep(50 * gotime.Millisecond)

	upload := "." + thumbstrip.NameThumbStrip.Class(thumbstrip.PartUpload).String()
	doc.Call("getElementById", "fake-shoot").Call("click")
	deadline := gotime.Now().Add(2 * gotime.Second)
	for answer == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if answer == nil {
		t.Fatal("the photo never reached the server")
	}
	busy := root.Call("querySelector", upload)
	if busy.IsNull() || busy.Call("getAttribute", widget.Busy.Key()).String() != widget.Busy.Value() {
		t.Fatal("a photo on its way is a busy tile")
	}

	answer()
	gotime.Sleep(50 * gotime.Millisecond)
	if !root.Call("querySelector", upload).IsNull() {
		t.Error("the busy tile gives way once the server has the photo")
	}
	if n := root.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen).String()).Length(); n != 1 {
		t.Errorf("the photo the server has is its own tile, got %d tiles", n)
	}
}

// A child of text rows shows only on the record whose ChildChooser allows it, and «Add» creates one row of the
// selected record with what was typed (an addendum on a completed visit, D28).
func TestChildren_TextRowIsAddedToTheSelectedRecord(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-note-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &chartCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &chartList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-note", Presenter: view.New(lister, &Chart{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-note-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	if len(v.children) != 1 || v.children[0].form == nil {
		t.Fatal("the notes must have a section with a form that adds a row")
	}
	notes := v.children[0]

	v.selectAction(model.Item{ID: "c1"})
	if notes.shown.Get() {
		t.Fatal("an open chart must not show its notes (ChildChooser)")
	}
	v.selectAction(model.Item{ID: "c2"})
	if !notes.shown.Get() {
		t.Fatal("a done chart shows its notes")
	}

	notes.form.SetValues("text", "Control en 7 días")
	if err := notes.form.Submit(); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	deadline := gotime.Now().Add(2 * gotime.Second)
	for caller.created == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if caller.created == nil || caller.created.ChartId != "c2" || caller.created.Text != "Control en 7 días" {
		t.Fatalf("«Add» must create a note of c2 with the text, got %+v", caller.created)
	}
}

// chartList and chartCaller serve only the page tests of this file.
type chartList []*Chart

func (l *chartList) Allow() model.Action            { return chartModel.Allow }
func (l *chartList) IsNil() bool                    { return l == nil }
func (l *chartList) Len() int                       { return len(*l) }
func (l *chartList) At(i int) model.Fielder         { return (*l)[i] }
func (l *chartList) Append() model.Fielder          { r := &Chart{}; *l = append(*l, r); return r }
func (l *chartList) EncodeFields(model.FieldWriter) {}
func (l *chartList) DecodeFields(model.FieldReader) {}

// chartCaller lists an open chart and a done one, and keeps the note it is asked to create.
type chartCaller struct{ created *Note }

func (c *chartCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Read {
		if l, ok := into.(*chartList); ok {
			*l.Append().(*Chart) = Chart{Id: "c1", Reason: "open", Status: "open"}
			*l.Append().(*Chart) = Chart{Id: "c2", Reason: "done", Status: "done"}
		}
	}
	if op.Action == model.Create {
		c.created = args.(*crud.CreateArgs).Records[0].(*Note)
	}
	done(nil)
}
func (c *chartCaller) Dispatch(router.Operation, model.Encodable) {}
