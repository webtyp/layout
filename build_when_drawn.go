package layout

import "webtyp.com/dom"

// BuildWhenDrawn is a card's content that does not exist yet when the screen is declared: build runs when the
// chassis draws the card. A controller that builds its side card's bands in its own Render (crudview, chatview) hands
// them over this way — the main card is drawn first, so its Render has run when build is called.
//
//	view.SecondaryCard{List: layout.BuildWhenDrawn(func() dom.Component { return v.list })}
func BuildWhenDrawn(build func() dom.Component) dom.Component { return &builtWhenDrawn{build: build} }

type builtWhenDrawn struct {
	dom.Element
	build func() dom.Component
}

// Render returns the built element itself, so it is a direct child of the card's band and a Fill on it reaches the
// band. Content that is a component of its own goes in a <slot>, which takes no box (display: contents).
func (b *builtWhenDrawn) Render() *dom.Element {
	c := b.build()
	if el, ok := c.(*dom.Element); ok {
		return el
	}
	return dom.NewElement(noBoxTag).Child(c)
}

// noBoxTag wraps without a box: a <slot> outside a shadow tree is display: contents.
const noBoxTag = "slot"
