package buildassets

import (
	pencilsvg "webtyp.com/icons/pencil/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the build the glyph of the section pencil (landing.Section.OnEdit).
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(pencilsvg.Def())
}
