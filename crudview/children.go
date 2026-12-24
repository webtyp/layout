package crudview

import (
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/thumbstrip"
	. "webtyp.com/dom"
	"webtyp.com/filetype"
	"webtyp.com/form"
	. "webtyp.com/html"
	"webtyp.com/icons/camera"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/media"
	"webtyp.com/model"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// textSaveRecordFirst is shown on a child table while the parent is a new draft: a child row needs the parent's id.
const (
	textSaveRecordFirst lang.Text = "Save the record first"
	textCamera          lang.Text = "Camera"
	textCloseCamera     lang.Text = "Close camera"
	textAddRow          lang.Text = "Add"
)

// actionOpen, actionDelete, ActionLoad and actionSave name what failed ("Could not open: …").
// ActionLoad is exported for a screen's own reads (NotifyError).
const (
	actionOpen   lang.Text = "open"
	actionDelete lang.Text = "delete"
	ActionLoad   lang.Text = "load"
	actionSave   lang.Text = "save"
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
	// viewer shows a tapped file, or the camera, above the tiles (viewer.go); nil when the rows are not files.
	viewer *fileViewer
	// takesPhotos: the section offers the camera (its file field takes the JPEG a camera gives, the person may add
	// rows, and there is a camera: never on the server).
	takesPhotos bool
	hasCamera   *SignalBool // the device has a camera: without one the «Camera» tile is not offered
	listed      []string    // the ids of the rows shown, to find the row a photo just taken became
	newPhoto    bool        // a photo was taken: the next new row is it, and it is marked open

	// A child whose rows are files (an input.FileKind field) shows them as tiles instead of the list: a picture
	// shows itself, any other file its name. nil strip: the rows are not files, or the presenter cannot read them.
	strip   *thumbstrip.ThumbStrip
	files   view.FileReader
	urls    []string       // the picture URLs the strip shows, freed when it shows others
	painted int            // counts the paints, so a picture read for an earlier paint is dropped
	save    view.FileSaver // keeps each photo the camera takes as a new row, like a dropped file

	extraTiles []func() *Element // tiles other sections add after «File» (the «Report» of a printable row, report.go); built again each time the zone is laid out: an element has one parent
	afterPaint []func()          // told after each paint of the rows: the report shown in the viewer is drawn again
	// askDelete is the screen's delete confirmation (CrudView.askDelete): a row is removed only after it.
	askDelete func(label string, run func())
	// whenSaved runs its function once the parent's save in flight ends (CrudView.whenSaved): a file chosen while
	// the record is being created is kept until the record has its id.
	whenSaved func(run func())
	child     model.Child // the table it draws
	shown     *SignalBool // the record on screen shows this child (model.ChildChooser)
}

// fileURL and releaseFileURL show a file's bytes in the browser (dom.FileURL, set by children_wasm.go). nil on the
// server: the tiles show the file's name, and no file is read.
var fileURL func(data []byte, mime string) string
var releaseFileURL func(url string)

// newChildSections builds one section per child the parent's record shows, or nil when it shows none. report shows
// what failed in a tile (opening or removing a file); open shows a tapped file in the viewer.
func newChildSections(parentID string, parent view.Presenter, ids model.IDGenerator, can func(model.Resource, model.Action) bool, report func(action lang.Text, err error)) ([]*childSection, error) {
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
		if c.OneRow() {
			continue // drawn in place of the parent's fields (onerow.go)
		}
		s := &childSection{presenter: cv.ChildView(c), parent: parent, list: &targetlist.TargetList{}, waiting: NewBool(true), hasRows: NewBool(false), report: report, child: c, shown: NewBool(true)}
		s.showFiles(c.Definition, allows(can, s.presenter, model.Delete))
		s.presenter.OnChange(s.paint)
		out = append(out, s)
		if !allows(can, s.presenter, model.Create) {
			continue // the person cannot add rows: the section only shows them
		}
		f, err := form.New(parentID+"."+c.Definition.Name, s.presenter.Record(), ids)
		if err != nil {
			return nil, err
		}
		if save, ok := s.presenter.(view.Saver); ok && !holdsFile(c.Definition) {
			// rows of text: the form adds one row of the selected record (an addendum, D28)
			f.SubmitLabel(lang.Translate(textAddRow).String())
			f.OnSubmit(func(typed model.Fielder, done func(error)) { s.add(save, typed, done) })
		} else {
			f.HideSubmit()
		}
		if fs, ok := s.presenter.(view.FileSaver); ok {
			f.OnFileChosen(func(_ string, file []byte, done func(error)) {
				s.afterParentSave(func() {
					if parent.Selected() == "" {
						done(errSaveRecordFirst)
						return
					}
					s.upload(fs, file, done)
				})
			})
			if s.strip != nil && newCamera != nil && takesPhoto(c.Definition) {
				s.takesPhotos = true
				s.hasCamera = NewBool(false)
				findCamera(s.hasCamera.Set)
				s.save = fs
			}
		}
		if s.strip != nil { // one box: «Camera», «File», then the record's files
			f.ArrangeFileTiles(fileField(c.Definition), s.arrangeTiles)
		}
		s.form = f
	}
	return out, nil
}

// showFiles makes the section draw its rows as tiles when the child's rows are files the presenter can read; ✕
// removes one when the presenter can delete and the person may (mayDelete).
func (s *childSection) showFiles(def *model.Definition, mayDelete bool) {
	files, ok := s.presenter.(view.FileReader)
	if !ok || !holdsFile(def) {
		return
	}
	s.files = files
	s.strip = &thumbstrip.ThumbStrip{OnOpen: s.openFile}
	s.viewer = newFileViewer(photoSizeOf(def))
	if d, ok := s.presenter.(view.Deleter); ok && mayDelete {
		s.strip.OnRemove = func(id string) {
			s.askDelete(s.labelOf(id), func() {
				d.Delete([]string{id}, func(err error) {
					if err != nil {
						s.report(actionDelete, err)
						return
					}
					s.viewer.forget(id)
				})
			})
		}
	}
}

// labelOf is how the confirmation names the row id: as its tile does (its type and number, «PDF 3», never the key the
// server minted for it), or the id when it is not listed.
func (s *childSection) labelOf(id string) string {
	for _, it := range s.presenter.Items() {
		if it.ID == id && it.Label != "" {
			return thumbOf(it).Name()
		}
	}
	return id
}

// thumbOf is the tile of a listed file: its type for a label and its Badge (the number the module gives each file of
// a record) in the corner.
func thumbOf(it model.Item) thumbstrip.Thumb {
	return thumbstrip.Thumb{ID: it.ID, Label: fileLabel(it.Label), Number: it.Badge}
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

// photoSizeOf is the size of the photos def's file field keeps: every pixel when it KeepsFullQuality.
func photoSizeOf(def *model.Definition) media.PhotoSize {
	for _, f := range def.Fields {
		if k, ok := f.Type.(input.FileKind); ok && !k.ShrinksPhotos() {
			return media.FullQualityPhoto
		}
	}
	return media.SmallerPhoto
}

// fileField is the name of def's file field ("" when it holds none: holdsFile is false then).
func fileField(def *model.Definition) string {
	for _, f := range def.Fields {
		if _, ok := f.Type.(input.FileKind); ok {
			return f.Name
		}
	}
	return ""
}

// arrangeTiles lays out the zone of the file field: «Camera» (when the device has one), the field's own «File» tile,
// then the record's files, newest first; the zone around them still takes dropped files.
func (s *childSection) arrangeTiles(picker *Element) *Element {
	picker.GetID() // the viewer finds it on screen by id (fileViewer.reveal)
	s.viewer.below = picker
	if s.takesPhotos {
		s.strip.TilesBefore = []*Element{s.cameraTile(), picker}
	} else {
		s.strip.TilesBefore = []*Element{picker}
	}
	for _, build := range s.extraTiles {
		s.strip.TilesBefore = append(s.strip.TilesBefore, build())
	}
	return Div().Set(clsChildTiles.AsAttr()).Child(s.strip)
}

// OffersCamera reports whether the view offers the camera: its record shows a child (model.Parent, view.ChildViews)
// whose file field takes the JPEG a camera gives. layout/app adds the «Peripherals» row to the person's menu when
// one view of the app does, whether a list screen or a card a module builds with crudview.New.
//
//	if v.OffersCamera() { /* the app uses the camera */ }
func (v *CrudView) OffersCamera() bool { return offersCamera(v.Presenter) }

// offersCamera is OffersCamera for the view that lists p.
func offersCamera(p view.Presenter) bool {
	parent, ok := p.Record().(model.Parent)
	if !ok {
		return false
	}
	if _, ok := p.(view.ChildViews); !ok {
		return false
	}
	for _, c := range parent.Children() {
		if takesPhoto(c.Definition) {
			return true
		}
	}
	return false
}

// takesPhoto says whether a row of def can be a photo: its file field accepts the JPEG a camera gives.
func takesPhoto(def *model.Definition) bool {
	for _, f := range def.Fields {
		if k, ok := f.Type.(input.FileKind); ok && k.Accepts(filetype.JPEG) {
			return true
		}
	}
	return false
}

// takePhoto opens the camera in the viewer; the photo taken becomes a row of the record open, like a file dropped on
// the zone, and the viewer shows it in place of the camera.
// afterParentSave runs fn at once when the parent record exists; a new record being created first gets its id.
func (s *childSection) afterParentSave(fn func()) {
	if s.whenSaved == nil || s.parent.Selected() != "" {
		fn()
		return
	}
	s.whenSaved(fn)
}

func (s *childSection) takePhoto() {
	if s.parent.Selected() == "" {
		s.report(actionSave, errSaveRecordFirst)
		return
	}
	// The camera stays on: a panendoscopy takes many photos in a row; each one becomes a tile, marked as the last.
	s.viewer.openCamera(func(photo []byte) {
		s.newPhoto = true
		s.upload(s.save, photo, func(err error) {
			if err != nil {
				s.newPhoto = false
			}
		})
	})
}

// upload saves file as a row of the record open. With tiles, the file shows at once as a tile on its way, busy until
// the server answers: it gives way to the file's own tile, or says why it failed (a dropped file and a photo alike).
// done hears the answer too.
func (s *childSection) upload(save view.FileSaver, file []byte, done func(error)) {
	if s.strip == nil {
		save.SaveFile(s.presenter.NewRecord(), file, done)
		return
	}
	label, picture := "", ""
	if t, ok := filetype.Detect(file); ok {
		label = t.String()
		if fileURL != nil && filetype.Images.Allows(t) {
			picture = fileURL(file, t.MIME)
		}
	}
	shown := s.strip.Upload(label, picture)
	save.SaveFile(s.presenter.NewRecord(), file, func(err error) {
		if picture != "" {
			releaseFileURL(picture)
		}
		shown(err)
		done(err)
	})
}

// markNewPhoto marks the tile of the photo just taken (the camera stays on in the viewer): the first of items not listed before.
func (s *childSection) markNewPhoto(items []model.Item) {
	for _, it := range items {
		if !containsID(s.listed, it.ID) {
			s.newPhoto = false
			s.strip.Selected.Set(it.ID)
			return
		}
	}
}

func containsID(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// cameraTile is «Camera»: one tile with two states. Off, a tap opens the camera in the viewer; on, it is marked and
// says «Close camera», and a tap turns the camera off. Offered once the record exists and when the device has one.
func (s *childSection) cameraTile() *Element {
	on := func() bool { return s.viewer.camera.Get() }
	tile := Button().Set(clsChildCamera.AsAttr()).Attr("type", "button").
		BindStateFunc(widget.Open, on).
		BindAttrFunc("aria-pressed", func() string {
			if on() {
				return "true"
			}
			return "false"
		}).
		Child(Span().Set(clsChildCameraFace.AsAttr()).
			Child(camera.Ref.Render(string(clsChildCameraIcon))).
			Child(Span().BindTextFunc(func() string {
				if on() {
					return lang.Translate(textCloseCamera).String()
				}
				return lang.Translate(textCamera).String()
			}))).
		OnClick(func(Event) {
			if on() {
				s.viewer.close()
				return
			}
			s.takePhoto()
		})
	return Show(DeriveBool(func() bool { return !s.waiting.Get() && s.hasCamera.Get() }), func() *Element { return tile })
}

// show follows the parent's selection: the rows of the selected record, or an empty, waiting zone for a draft. The
// viewer closes: it showed a file of the record left.
func (s *childSection) show(rec model.Model) {
	s.shown.Set(model.IsNil(rec) || showsChild(rec, s.child))
	if s.viewer != nil {
		s.viewer.close()
	}
	s.listed = s.listed[:0] // another record: its files are ordered afresh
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
	defer func() {
		for _, fn := range s.afterPaint {
			fn()
		}
	}()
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
	items = s.newestFirst(items)
	thumbs := make([]thumbstrip.Thumb, len(items))
	for i, it := range items {
		thumbs[i] = thumbOf(it)
	}
	s.strip.SetThumbs(thumbs)
	if s.newPhoto {
		s.markNewPhoto(items)
	}
	s.listed = s.listed[:0]
	for _, it := range items {
		s.listed = append(s.listed, it.ID)
	}
	if fileURL == nil {
		return
	}
	for _, t := range thumbs {
		s.readPicture(t.ID, s.painted)
	}
}

// newestFirst orders the files newest first, so the last one added (a photo just taken) is always in view at the
// start of the strip. The server reads rows oldest first (keyset by id, crud.ReadArgs.After): the first paint of a
// record reverses them; later, a file not listed before goes in front and the rest keep their place.
func (s *childSection) newestFirst(items []model.Item) []model.Item {
	out := make([]model.Item, 0, len(items))
	if len(s.listed) == 0 {
		for i := len(items) - 1; i >= 0; i-- {
			out = append(out, items[i])
		}
		return out
	}
	for i := len(items) - 1; i >= 0; i-- {
		if !containsID(s.listed, items[i].ID) {
			out = append(out, items[i])
		}
	}
	for _, id := range s.listed {
		for _, it := range items {
			if it.ID == id {
				out = append(out, it)
				break
			}
		}
	}
	return out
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

// openFile reads the tapped file and shows it in the viewer: a PDF its pages, a picture itself. The type comes from
// the bytes (filetype.Scans), never from what the server declared; any other file cannot be shown and says so.
func (s *childSection) openFile(id string) {
	if fileURL == nil {
		return
	}
	s.files.ReadFile(id, func(file []byte, _ string, err error) {
		if err != nil {
			s.report(actionOpen, err)
			return
		}
		t, err := filetype.Scans.Validate(file)
		if err != nil {
			s.report(actionOpen, err)
			return
		}
		if t == filetype.PDF {
			s.viewer.show(id, mediaviewer.PDF("", file), "")
			return
		}
		url := fileURL(file, t.MIME)
		s.viewer.show(id, mediaviewer.Image("", url), url)
	})
}

// Render is the section's markup; crudview adds it under the fields as an element, so the server draws it too.
func (s *childSection) Render() *Element { return Show(s.shown, s.body) }

func (s *childSection) body() *Element {
	hint := func() *Element {
		return P().Set(clsChildHint.AsAttr()).Text(lang.Translate(textSaveRecordFirst).String())
	}
	root := Div().Set(clsChild.AsAttr())
	if s.viewer != nil { // fixed above the box: a new tile never moves it
		root.Child(s.viewer.Render())
	}
	if s.form != nil { // the person may add rows
		if s.strip == nil && !holdsFile(s.child.Definition) { // rows of text: the rows, then the form that adds one
			return root.Child(Show(s.hasRows, func() *Element { return Div().Child(s.list) })).
				Child(s.form).Child(Show(s.waiting, hint))
		}
		return root.Child(s.form).Child(Show(s.waiting, hint)) // files: one box with the ways to add and the files
	}
	return root.
		Child(Show(s.hasRows, func() *Element {
			if s.strip != nil {
				return Div().Child(s.strip)
			}
			return Div().Child(s.list)
		}))
}

// add creates the row typed in the section's form as a row of the selected record: the key and the parent's id come
// from the presenter's new record, the rest from what was typed. The form clears itself once saved.
func (s *childSection) add(save view.Saver, typed model.Fielder, done func(error)) {
	if s.parent.Selected() == "" {
		done(errSaveRecordFirst)
		return
	}
	rec := s.presenter.NewRecord()
	schema := rec.Schema()
	vals := model.ReadValues(schema, typed.Pointers())
	for i, f := range schema {
		if f.IsPK() || f.Name == s.child.ParentField {
			vals[i] = nil // WriteValues leaves them as NewRecord set them
		}
	}
	model.WriteValues(schema, rec.Pointers(), vals)
	save.Save([]model.Model{rec}, done)
}
