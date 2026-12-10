//go:build !wasm

package crudview

import (
	camera "webtyp.com/icons/camera/buildassets"
	pencil "webtyp.com/icons/pencil/buildassets"
	plus "webtyp.com/icons/plus/buildassets"
	trash "webtyp.com/icons/trash/buildassets"
	undo "webtyp.com/icons/undo/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg ships the crud glyphs: the camera of «Take photo» (children.go) and the four the footer buttons render. All come from
// webtyp/icons: plus/undo for the single toggle button, trash/pencil for the
// bulk delete/edit buttons — the same trash/pencil the row marks
// (targetlist/targetdate) draw from their own IconSvg(), so assetmin collapses
// each to one symbol and the button and the rows it acts on never drift.
//
// Method receiver (not a free function) so webtyp/ssr detects a single
// receiver type for the package and emits RenderCSS + IconSvg together.
func (v *CrudView) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		plus.Def(),
		undo.Def(),
		trash.Def(),
		pencil.Def(),
		camera.Def(),
	)
}
