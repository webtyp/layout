package crudview

import (
	"webtyp.com/components/mediaviewer"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/media"
)

// The files of a child table open in a viewer that sits in the record, above their tiles, at a fixed place: a new
// tile is added below it, so the viewer never moves. Tapping a tile shows the file (a PDF its pages, a picture
// itself); the «Camera» tile shows the live camera there, and the photo taken replaces it. Closed, the viewer takes no
// room. Nothing in it is configured by the module.

// newCamera builds the live camera, which takes photos of the size the file field asks (its ShrinksPhotos), hands
// each to photoTaken and runs closeIt on the ✕ in its corner; the «Camera» tile turns it off too
// (photocapture/frontend, browser only: set by viewer_wasm.go). nil on the server: no field offers the camera.
var newCamera func(size media.PhotoSize, photoTaken func(photo []byte), closeIt func()) Component

// findCamera tells found whether the device has a camera (a webcam or a capture card), without asking the person for
// permission (viewer_wasm.go). Set wherever newCamera is.
var findCamera func(found func(bool))

// fileViewer shows one file of a child table, or the live camera while a photo is being taken.
type fileViewer struct {
	viewer  *mediaviewer.MediaViewer
	capture Component   // the live camera; nil on the server (newCamera)
	camera  *SignalBool // the camera is on screen: mounted only then, so its light is off the rest of the time
	file    *SignalBool // a file is on screen; never together with camera
	open    *SignalBool // the viewer shows a file or the camera
	shown   string      // the id of the file shown; "" for none, or a photo whose row is not listed yet
	url     string      // the picture URL shown, freed when another is shown
	keep    func(photo []byte)
	box     *Element // the viewer on screen, brought into view when it opens; nil while closed
	below   *Element // the first tile under the viewer, kept in view with it so the files are not cut off
}

// newFileViewer builds the viewer of a section whose camera takes photos of size.
func newFileViewer(size media.PhotoSize) *fileViewer {
	f := &fileViewer{viewer: mediaviewer.New(), camera: NewBool(false), file: NewBool(false), open: NewBool(false)}
	if newCamera != nil {
		f.capture = newCamera(size, func(photo []byte) {
			if f.keep != nil {
				f.keep(photo)
			}
		}, f.close)
	}
	f.viewer.Close = f.close
	return f
}

// show opens the file id; url is the picture URL item shows ("" for a PDF), freed when another is shown.
func (f *fileViewer) show(id string, item mediaviewer.Item, url string) {
	f.closeCamera()
	f.release()
	f.url, f.shown = url, id
	f.viewer.Show(item)
	f.file.Set(true)
	f.open.Set(true)
	f.reveal()
}

// showDocument shows a document drawn on the screen (a report) under id; reveal brings it into view, which a redraw
// while the person types does not.
func (f *fileViewer) showDocument(id string, item mediaviewer.Item, reveal bool) {
	f.closeCamera()
	f.release()
	f.shown = id
	f.viewer.Show(item)
	f.file.Set(true)
	f.open.Set(true)
	if reveal {
		f.reveal()
	}
}

// openCamera shows the live camera; keep receives the photo taken.
func (f *fileViewer) openCamera(keep func(photo []byte)) {
	f.release()
	f.shown = ""
	f.viewer.Clear()
	f.keep = keep
	f.file.Set(false)
	// The viewer opens first and the camera then mounts in it once: the other order mounted it twice, and the second
	// camera request got a picture element that was already gone.
	f.open.Set(true)
	f.camera.Set(true)
	f.reveal()
}

// reveal scrolls the viewer into view: what was just opened is seen without the person scrolling to find it.
func (f *fileViewer) reveal() {
	if f.box == nil {
		return
	}
	ref, ok := f.box.Ref()
	if !ok {
		return
	}
	// The viewer is at most half the screen, so its first row of tiles fits under it: bring that row in too. The
	// viewer jumps first and the row follows smoothly: a second smooth scroll would cancel the first.
	if f.below == nil {
		ref.ScrollIntoView()
		return
	}
	ref.ScrollIntoViewInstant()
	if ref, ok := f.below.Ref(); ok {
		ref.ScrollIntoView()
	}
}

// closeCamera takes the camera off screen: it turns off.
func (f *fileViewer) closeCamera() {
	f.camera.Set(false)
	f.keep = nil
}

// close empties the viewer and takes it off screen (✕, the «Camera» tile, another record).
func (f *fileViewer) close() {
	f.closeCamera()
	f.release()
	f.shown = ""
	f.viewer.Clear()
	f.file.Set(false)
	f.open.Set(false)
}

// forget closes the viewer when it shows the file id, which was removed: a removed file is not left on screen.
func (f *fileViewer) forget(id string) {
	if f.shown == id {
		f.close()
	}
}

func (f *fileViewer) release() {
	if f.url != "" && releaseFileURL != nil {
		releaseFileURL(f.url)
	}
	f.url = ""
}

// Render draws the viewer while it shows something: the file, or the camera in its place. Each carries its own ✕ in
// its top-right corner (the file viewer's toolbar, the camera's picture), so what closes the viewer is seen as part of
// it.
func (f *fileViewer) Render() *Element {
	return Show(f.open, func() *Element {
		f.box = Div().Set(clsChildViewer.AsAttr())
		return f.box.
			Child(Show(f.file, func() *Element { return Div().Set(clsChildViewerPane.AsAttr()).Child(f.viewer) })).
			Child(Show(f.camera, func() *Element { return Div().Child(f.capture) }))
	})
}
