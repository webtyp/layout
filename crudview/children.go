package crudview

import (
	"webtyp.com/components/targetlist"
	"webtyp.com/components/thumbstrip"
	. "webtyp.com/dom"
	"webtyp.com/filetype"
	"webtyp.com/form"
	. "webtyp.com/html"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

// textSaveRecordFirst is shown on a child table while the parent is a new draft: a child row needs the parent's id.
const textSaveRecordFirst lang.Text = "Save the record first"

// actionOpen, actionDelete and actionLoad name what failed ("Could not open: …").
const (
	actionOpen   lang.Text = "open"
	actionDelete lang.Text = "delete"
	actionLoad   lang.Text = "load"
)

// errSaveRecordFirst answers a file dropped on a child table of a draft that has no id yet.
const errSaveRecordFirst childError = childError(textSaveRecordFirst)

type childError string

func (e childError) Error() string { return lang.Translate(lang.Text(e)).String() }

// childSection draws, under the parent's form, one child table of the record being edited (model.Child, from the
// record's generated Children()): its form — a file field there is the drop zone, and each file a new row — and the
// list of its rows. Nothing in it is configured by the module: the child's definition says it all.
type childSection struct {
	presenter view.Presenter
	form      *form.Form
	list      *targetlist.TargetList
	parent    view.Presenter
	waiting   *SignalBool // the parent is a draft without id: the zone waits for the first save
	hasRows   *SignalBool // the list is drawn only when there is a row: an empty list only adds noise
	report    func(action lang.Text, err error)

	// A child whose rows are files (an input.FileKind field) shows them as tiles instead of the list: a picture
	// shows itself, any other file its name. nil strip: the rows are not files, or the presenter cannot read them.
	strip   *thumbstrip.ThumbStrip
	files   view.FileReader
	urls    []string // the picture URLs the strip shows, freed when it shows others
	painted int      // counts the paints, so a picture read for an earlier paint is dropped
}

// fileURL and releaseFileURL show a file's bytes in the browser (dom.FileURL, set by children_wasm.go). nil on the
// server: the tiles show the file's name, and no file is read.
var fileURL func(data []byte, mime string) string
var releaseFileURL func(url string)

// newChildSections builds one section per child the parent's record shows, or nil when it shows none. report shows
// what failed in a tile (opening or removing a file).
func newChildSections(parentID string, parent view.Presenter, ids model.IDGenerator, report func(action lang.Text, err error)) ([]*childSection, error) {
	p, ok := parent.Record().(model.Parent)
	if !ok {
		return nil, nil
	}
	cv, ok := parent.(view.ChildViews)
	if !ok {
		return nil, nil
	}
	var out []*childSection
	for _, c := range p.Children() {
		s := &childSection{presenter: cv.ChildView(c), parent: parent, list: &targetlist.TargetList{}, waiting: NewBool(true), hasRows: NewBool(false), report: report}
		s.showFiles(c.Definition)
		f, err := form.New(parentID+"."+c.Definition.Name, s.presenter.Record(), ids)
		if err != nil {
			return nil, err
		}
		f.HideSubmit()
		if fs, ok := s.presenter.(view.FileSaver); ok {
			f.OnFileChosen(func(_ string, file []byte, done func(error)) {
				if parent.Selected() == "" {
					done(errSaveRecordFirst)
					return
				}
				fs.SaveFile(s.presenter.NewRecord(), file, done)
			})
		}
		s.form = f
		s.presenter.OnChange(s.paint)
		out = append(out, s)
	}
	return out, nil
}

// showFiles makes the section draw its rows as tiles when the child's rows are files the presenter can read; ✕
// removes one when the presenter can delete.
func (s *childSection) showFiles(def *model.Definition) {
	files, ok := s.presenter.(view.FileReader)
	if !ok || !holdsFile(def) {
		return
	}
	s.files = files
	s.strip = &thumbstrip.ThumbStrip{}
	if d, ok := s.presenter.(view.Deleter); ok {
		s.strip.OnRemove = func(id string) {
			d.Delete([]string{id}, func(err error) {
				if err != nil {
					s.report(actionDelete, err)
				}
			})
		}
	}
}

// holdsFile says whether a row of def is a file: one of its fields is an input.FileKind.
func holdsFile(def *model.Definition) bool {
	for _, f := range def.Fields {
		if _, ok := f.Type.(input.FileKind); ok {
			return true
		}
	}
	return false
}

// show follows the parent's selection: the rows of the selected record, or an empty, waiting zone for a draft.
func (s *childSection) show() {
	if s.parent.Selected() == "" {
		s.waiting.Set(true)
		s.paintItems(nil)
		return
	}
	s.waiting.Set(false)
	s.presenter.Reload(func(error) { s.paint() })
}

// paint shows the child's current rows.
func (s *childSection) paint() { s.paintItems(s.presenter.Items()) }

func (s *childSection) paintItems(items []model.Item) {
	s.hasRows.Set(len(items) > 0)
	if s.strip == nil {
		s.list.SetItems(items)
		return
	}
	s.painted++
	for _, u := range s.urls {
		releaseFileURL(u)
	}
	s.urls = nil
	thumbs := make([]thumbstrip.Thumb, len(items))
	for i, it := range items {
		thumbs[i] = thumbstrip.Thumb{ID: it.ID, Label: fileLabel(it.Label)}
	}
	s.strip.SetThumbs(thumbs)
	if fileURL == nil {
		return
	}
	for _, t := range thumbs {
		s.readPicture(t.ID, s.painted)
	}
}

// fileLabel is what a tile shows for a file that is not a picture: its type ("PDF"), which a person recognises,
// instead of the key the server minted for it ("1796….pdf"). An unknown extension keeps the key.
func fileLabel(key string) string {
	if t, ok := filetype.ByKey(key); ok {
		return t.String()
	}
	return key
}

// readPicture reads the file id and, when its bytes are a picture, shows it in its tile. The type comes from the
// bytes (filetype.Images: raster only, nothing scriptable), never from what the server declared.
func (s *childSection) readPicture(id string, paint int) {
	s.files.ReadFile(id, func(file []byte, _ string, err error) {
		if paint != s.painted {
			return
		}
		if err != nil {
			s.report(actionOpen, err)
			return
		}
		t, err := filetype.Images.Validate(file)
		if err != nil {
			return // not a picture: the tile keeps the file's name
		}
		url := fileURL(file, t.MIME)
		s.urls = append(s.urls, url)
		s.strip.SetImage(id, url)
	})
}

// Render is the section's markup; crudview adds it under the fields as an element, so the server draws it too.
func (s *childSection) Render() *Element {
	hint := func() *Element {
		return P().Set(clsChildHint.AsAttr()).Text(lang.Translate(textSaveRecordFirst).String())
	}
	return Div().Set(clsChild.AsAttr()).
		Child(s.form).
		Child(Show(s.waiting, hint)).
		Child(Show(s.hasRows, func() *Element {
			if s.strip != nil {
				return Div().Child(s.strip)
			}
			return Div().Child(s.list)
		}))
}
