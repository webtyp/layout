//go:build wasm

package crudview

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
)

// screenUnderTest mounts the screen as the chassis draws it: crudview (the main card) first, then the side card's
// bands Cards hands over, in order.
type screenUnderTest struct {
	Element
	v *CrudView
}

func (s *screenUnderTest) Render() *Element {
	c := s.v.Cards()
	root := Div().Child(s.v)
	for _, band := range []Component{c.SecondaryCard.Controls, c.SecondaryCard.List, c.SecondaryCard.Footer} {
		if band != nil {
			root.Child(band)
		}
	}
	return root
}

// renderScreen mounts v's whole screen (main card and side-card bands) into the element with this id.
func renderScreen(id string, v *CrudView) error { return Render(id, &screenUnderTest{v: v}) }
