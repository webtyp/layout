//go:build !wasm

package chatview

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderSheet returns the style Sheet containing the rules for chatview.
func (v *ChatView) RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(v).
		Root(
			widgetstyle.Fill(),
			widgetstyle.HideOverflow(),
		).
		Part(partHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.DividerBelow(),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(partWork,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Fill(),
			widgetstyle.HideOverflow(),
		).
		Part(partThread,
			widgetstyle.Grow(),
			widgetstyle.Fill(),
			widgetstyle.HideOverflow(),
		).
		// The list column: tab strip above a deck that takes the rest.
		Part(partAside,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Fill(),
		).
		Part(partTabs,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.DividerBelow(),
		).
		Part(partTab,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		When(widget.Current, partTab,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// Layers, not a strip: a horizontal scroller would chain with the one a
		// panel's own content may have.
		Part(partDeck,
			widgetstyle.SlideDeck(widgetstyle.MotionBase),
			widgetstyle.Fill(),
		).
		Part(partPanel,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Scroll(),
		)
}

// RenderCSS implements the visual contract for chatview using the style DSL.
func (v *ChatView) RenderCSS() *css.Stylesheet {
	return v.RenderSheet().Stylesheet()
}
