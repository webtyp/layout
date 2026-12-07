package crudview

import "webtyp.com/dom"

// In the browser a file's bytes become a URL an <img> shows (see fileURL in children.go).
func init() {
	fileURL = dom.FileURL
	releaseFileURL = dom.ReleaseFileURL
}
