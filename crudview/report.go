package crudview

import (
	"webtyp.com/components/mediaviewer"
	"webtyp.com/document"
	. "webtyp.com/dom"
	"webtyp.com/filetype"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/media"
	"webtyp.com/model"
	"webtyp.com/time"
	"webtyp.com/view"
)

// actionPrint names what failed while drawing a document ("Could not print: …").
const actionPrint lang.Text = "print"

// redrawAfterMs is how long a document waits after the last change before it is drawn again: typing does not
// reload the viewer at each key.
const redrawAfterMs = 500

// errNoDocumentEngines is New's answer when a record prints a document and the screen got no engines to draw it.
var errNoDocumentEngines = fmt.Errf("crudview: the record prints a document (view.PrintableRecord): pass Config.Documents (view.BrowserDeps.Documents)")

// printSource is a record on screen that prints its document (view.PrintableRecord): the record itself, or a one-row
// child of it. One preview code serves both.
type printSource struct {
	key    string                                              // tells the documents apart in the viewer: never a row id
	name   lang.Text                                           // the tile and the viewer's title: «Prescription», «Report»
	stored *SignalBool                                         // the record is saved: its document can be drawn
	record func(id string) (view.PrintableRecord, model.Model) // the printable record of the record on screen id, and its parent (nil for the record itself)
}

// recordSource is the record on screen itself when it prints a document, its form's values as last saved.
func recordSource(v *CrudView, stored *SignalBool) (printSource, bool) {
	printable, ok := v.Presenter.Record().(view.PrintableRecord)
	if !ok {
		return printSource{}, false
	}
	return printSource{
		key:    "document:" + v.Presenter.Record().ModelName(),
		name:   printable.DocumentName(),
		stored: stored,
		record: func(id string) (view.PrintableRecord, model.Model) {
			rec := v.Presenter.Select(id)
			if model.IsNil(rec) {
				return nil, nil
			}
			p, _ := rec.(view.PrintableRecord)
			return p, nil
		},
	}, true
}

// rowSource is a one-row child that prints a document, as its form holds it.
func rowSource(row *oneRowSection) (printSource, bool) {
	printable, ok := row.presenter.Record().(view.PrintableRecord)
	if !ok {
		return printSource{}, false
	}
	return printSource{
		key:    "document:" + row.child.Definition.Name,
		name:   printable.DocumentName(),
		stored: row.stored,
		record: func(id string) (view.PrintableRecord, model.Model) {
			parent, rec := row.parent.Select(id), row.row()
			if model.IsNil(parent) || model.IsNil(rec) {
				return nil, nil
			}
			p, _ := rec.(view.PrintableRecord)
			return p, parent
		},
	}, true
}

// reportPreview is the tile of a document a record prints (printSource): a tap draws the document in the viewer with
// the record's pictures, and while it is on screen every change of the record or of the pictures draws it again. It
// shares the viewer and the tiles of the record's files when the record has them (files); otherwise it has its own.
type reportPreview struct {
	source    printSource
	selected  func() string // the id of the record on screen; "" for a draft
	files     *childSection // the record's files: their viewer, their tiles and their pictures; nil when none
	viewer    *fileViewer
	documents *document.Catalog
	report    func(action lang.Text, err error)
	timer     time.Timer
	drawn     int         // counts the draws, so a slower earlier draw never replaces a newer one
	photos    []photoFile // the pictures of photosOf read so far, by row id: a picture is read once
	photosOf  string      // the record the pictures belong to
}

// photoFile is one picture of the record, as the document receives it.
type photoFile struct {
	id   string
	file document.DocFile
}

// newReportPreview builds the preview of source; its tile joins the tiles of the first of files that has them.
func newReportPreview(source printSource, selected func() string, files []*childSection, documents *document.Catalog, report func(lang.Text, error)) (*reportPreview, error) {
	if documents == nil {
		return nil, errNoDocumentEngines
	}
	p := &reportPreview{source: source, selected: selected, documents: documents, report: report}
	for _, f := range files {
		if f.strip != nil {
			p.files = f
			break
		}
	}
	if p.files != nil {
		p.viewer = p.files.viewer
		p.files.extraTiles = append(p.files.extraTiles, p.tile)
		p.files.afterPaint = append(p.files.afterPaint, p.changed)
	} else {
		p.viewer = newFileViewer(media.SmallerPhoto)
	}
	// The organisation's letterhead arrives from the database after the screen may have drawn the document.
	documents.OnLetterheadChange(p.changed)
	return p, nil
}

// tile is the document's tile: shown while the record is saved; a tap draws the document in the viewer.
func (p *reportPreview) tile() *Element {
	tile := Button().Set(clsChildCamera.AsAttr()).Attr("type", "button").
		BindAttrFunc("aria-pressed", func() string {
			if p.viewer.open.Get() && p.viewer.shown == p.source.key {
				return "true"
			}
			return "false"
		}).
		Child(Span().Set(clsChildCameraFace.AsAttr()).Child(Span().Text(lang.Translate(p.source.name).String()))).
		OnClick(func(Event) { p.draw(true) })
	return Show(p.source.stored, func() *Element { return tile })
}

// changed is told of every change of the record, of its pictures or of the letterhead: the document on screen is drawn again a
// moment after the last one.
func (p *reportPreview) changed() {
	if !p.viewer.open.Get() || p.viewer.shown != p.source.key {
		return
	}
	if p.timer != nil {
		p.timer.Stop()
	}
	p.timer, _ = AfterFunc(redrawAfterMs, func() { p.draw(false) })
}

// draw reads the pictures not read yet and draws the document; reveal brings the viewer into view (a tap, not a
// redraw while typing).
func (p *reportPreview) draw(reveal bool) {
	parentID := p.selected()
	if parentID == "" {
		return
	}
	if p.photosOf != parentID {
		p.photos, p.photosOf = nil, parentID
	}
	p.drawn++
	draw := p.drawn
	var ids []string // the record's pictures in the order they were taken (the server lists rows oldest first)
	if p.files != nil {
		for _, it := range p.files.presenter.Items() {
			ids = append(ids, it.ID)
		}
	}
	missing := 0
	for _, id := range ids {
		if _, ok := p.photo(id); !ok {
			missing++
		}
	}
	finish := func() {
		if draw != p.drawn {
			return
		}
		p.render(parentID, ids, reveal)
	}
	if missing == 0 {
		finish()
		return
	}
	for _, id := range ids {
		if _, ok := p.photo(id); ok {
			continue
		}
		id := id
		p.files.files.ReadFile(id, func(file []byte, _ string, err error) {
			if err == nil {
				if t, err := filetype.Images.Validate(file); err == nil {
					p.photos = append(p.photos, photoFile{id: id, file: document.DocFile{Path: parentID + "/" + id + t.Ext, Data: file}})
				} else {
					p.photos = append(p.photos, photoFile{id: id}) // not a picture (a PDF): not in the report
				}
			} else {
				p.report(actionOpen, err)
				p.photos = append(p.photos, photoFile{id: id})
			}
			missing--
			if missing == 0 {
				finish()
			}
		})
	}
}

func (p *reportPreview) photo(id string) (photoFile, bool) {
	for _, ph := range p.photos {
		if ph.id == id {
			return ph, true
		}
	}
	return photoFile{}, false
}

// render builds the document from the record as the screen holds it, and shows it in the viewer.
func (p *reportPreview) render(parentID string, ids []string, reveal bool) {
	printable, parent := p.source.record(parentID)
	if printable == nil {
		return
	}
	var paths []string
	var files []document.DocFile
	for _, id := range ids {
		if ph, ok := p.photo(id); ok && ph.file.Path != "" {
			paths = append(paths, ph.file.Path)
			files = append(files, ph.file)
		}
	}
	doc := printable.Document(parent, paths)
	if doc == nil {
		return
	}
	doc.Files = append(doc.Files, files...)
	r, err := p.documents.For(document.Retention(doc.Keeps), document.Paper(doc.Paper))
	if err != nil {
		p.report(actionPrint, err)
		return
	}
	draw := p.drawn
	r.Render(doc, func(out document.Rendered, err error) {
		if draw != p.drawn {
			return
		}
		if err != nil {
			p.report(actionPrint, err)
			return
		}
		p.viewer.showDocument(p.source.key, mediaviewer.PDF(p.source.name, out.Bytes), reveal)
	})
}

// Render draws the preview's own viewer and tile when the record has no files to share them with.
func (p *reportPreview) Render() *Element {
	if p.files != nil {
		return nil
	}
	return Div().Set(clsChild.AsAttr()).Child(p.viewer.Render()).Child(Div().Set(clsChildTiles.AsAttr()).Child(p.tile()))
}
