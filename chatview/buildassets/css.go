package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/chatview"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

const (
	partHeader widget.Part = "header"
	partWork   widget.Part = "work"
	partThread widget.Part = "thread"
	partAside  widget.Part = "aside"
	partTabs   widget.Part = "tabs"
	partTab    widget.Part = "tab"
	partDeck   widget.Part = "deck"
	partPanel  widget.Part = "panel"
)

// RenderSheet returns the style Sheet containing the rules for chatview.
func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(&chatview.ChatView{}).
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
func RenderCSS() *css.Stylesheet {
	return RenderSheet().Stylesheet()
}
