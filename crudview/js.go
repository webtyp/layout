//go:build !wasm

package crudview

import "webtyp.com/js"

// RenderJS declares that CrudView shows in-memory blob: pictures (the files of a child table, read with
// view.FileReader and shown with dom.FileURL), so sitec enables img-src blob: in the app's csp.json. Without it the
// page's Content-Security-Policy blocks every picture.
func (v *CrudView) RenderJS() []*js.Script {
	return []*js.Script{{BlobMedia: true}}
}
