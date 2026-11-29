package crudview

import . "webtyp.com/dom"

// Markers screenHTML writes before each band of the side card, so a test can tell where a control landed.
const (
	markControls = "[aside-controls]"
	markList     = "[aside-list]"
	markFooter   = "[aside-footer]"
)

// screenHTML is the screen as the chassis draws it: the main card (the form, crudview's Render) and then each band
// of the side card that Cards hands over, in order.
func screenHTML(v *CrudView) string {
	out := v.Render().String()
	c := v.Cards()
	for _, band := range []struct {
		mark string
		part Component
	}{{markControls, c.SecondaryCard.Controls}, {markList, c.SecondaryCard.List}, {markFooter, c.SecondaryCard.Footer}} {
		if band.part == nil {
			continue
		}
		out += band.mark + band.part.(interface{ Render() *Element }).Render().String()
	}
	return out
}
