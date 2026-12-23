//go:build wasm

package crudview

import (
	"testing"
	gotime "time"
	"webtyp.com/js"

	"webtyp.com/input"
	"webtyp.com/model"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

var scanModel = model.Definition{
	Name: "scan",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "visit_id", Type: input.Text(), Label: "Visit"},
		{Name: "file", Type: input.ScanFile(1 << 20), Label: "File"},
	},
}

type Scan struct{ Id, VisitId, File string }

func (r *Scan) ModelName() string     { return "scan" }
func (r *Scan) Schema() []model.Field { return scanModel.Fields }
func (r *Scan) Pointers() []any       { return []any{&r.Id, &r.VisitId, &r.File} }
func (r *Scan) IsNil() bool           { return r == nil }
func (r *Scan) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("visit_id", r.VisitId)
	w.String("file", r.File)
}
func (r *Scan) DecodeFields(rd model.FieldReader) {
	r.Id, _ = rd.String("id")
	r.VisitId, _ = rd.String("visit_id")
	r.File, _ = rd.String("file")
}
func (r *Scan) Item() model.Item { return model.Item{ID: r.Id, Label: r.Id} }

// scanLister saves records and files; it keeps the last file it was given.
type scanLister struct {
	conformance.FakeLister
	visit string
	file  []byte
}

func (l *scanLister) SaveFile(rec model.Model, file []byte, done func(error)) {
	l.visit, l.file = rec.(*Scan).VisitId, file
	done(nil)
}

// A file dropped on the file field of a crud screen becomes a record of the entity: the presenter's FileSaver
// receives the form's other fields and the file.
func TestFileUpload_DroppedFileGoesToTheFileSaver(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-file-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	lister := &scanLister{}
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-file", Presenter: view.New(lister, &Scan{VisitId: "v7"}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-file-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.form.SetValues("visit_id", "v7")

	native := doc.Call("querySelector", "#cv-file-root input[type='file']")
	if native.IsNull() {
		t.Fatal("the file field was not rendered")
	}
	dt := js.Global().Get("DataTransfer").New()
	dt.Get("items").Call("add", js.Global().Get("File").New(js.Global().Get("Array").New("%PDF-1.7 scan"), "scan.pdf"))
	opts := js.Global().Get("Object").New()
	opts.Set("bubbles", true)
	opts.Set("cancelable", true)
	opts.Set("dataTransfer", dt)
	native.Get("parentElement").Call("dispatchEvent", js.Global().Get("DragEvent").New("drop", opts))

	deadline := gotime.Now().Add(2 * gotime.Second)
	for lister.file == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if string(lister.file) != "%PDF-1.7 scan" {
		t.Fatalf("the dropped file must reach the presenter's FileSaver, got %q", lister.file)
	}
	if lister.visit != "v7" {
		t.Errorf("the form's other fields go with the file, got visit %q", lister.visit)
	}
}
