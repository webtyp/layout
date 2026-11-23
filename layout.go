// Package layout provides pre-built, consistent, reusable UI layout skeletons for
// webtyp modules. A layout defines WHERE elements are placed (structure, grid, spacing)
// but NOT what those elements contain — that is the consumer's responsibility.
package layout

import (
	"webtyp.com/dom"
	"webtyp.com/svg"
	"webtyp.com/view"
)

// Module is the identity contract for the ecosystem.
// Any component that can be identified by a slug (for routing or keys)
// implements this interface.
type Module interface {
	ModelName() string
}

// Cards is what a screen shows: the main card's content and, optionally, the side card's three bands. The chassis
// draws the frame and the cards; each card scrolls inside itself. Focus lets the screen choose which card a phone
// shows. The same three fields a module declares in view.Screen.
//
//	layout.Cards{Main: form, Aside: view.Aside{Controls: search, List: list, Footer: actions}, Focus: focus}
type Cards struct {
	Main  dom.Component
	Aside view.Aside
	Focus *view.CardFocus
}

// HasAside reports whether the screen has a side card.
func (c Cards) HasAside() bool {
	return c.Aside.Controls != nil || c.Aside.List != nil || c.Aside.Footer != nil
}

// UIModule is a module that provides its UI to any layout chassis.
// The chassis takes id/hash/route from ModelName() and the rest of the
// presentation from these methods.
type UIModule interface {
	Module          // identity: ModelName() → used as ID
	Label() string  // text in the nav rail
	Icon() svg.Icon // chassis renders via the sprite
	Cards() Cards   // what the screen shows: the chassis draws the cards around it
	Activate()      // called by chassis when the module is activated (on-demand loading)
}
