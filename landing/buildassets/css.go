package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/landing"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

const (
	partHeader   = widget.Part("header")
	partSection  = widget.Part("section")
	partFooter   = widget.Part("footer")
	partSplit    = widget.Part("split")
	partCards    = widget.Part("cards")
	partForm     = widget.Part("form")
	partHours    = widget.Part("hours")
	partMap      = widget.Part("map")
	partTitle    = widget.Part("title")
	partSubtitle = widget.Part("subtitle")
	partBody     = widget.Part("body")
	partMedia    = widget.Part("media")
	partGrid     = widget.Part("grid")
	partBadge    = widget.Part("badge")
	partBrand    = widget.Part("brand")
)

// RenderSheet returns the style Sheet containing the rules for landing.
func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(&landing.Page{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Fill(),
			widgetstyle.As(widgetstyle.Secondary),
		).
		Part(partHeader,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
		).
		// The band: one padded, stacked strip per section. Everything below it
		// arranges content inside that strip and never re-pads it.
		//
		// Anchor(): a section can hold an arbitrary component — herobanner,
		// among others — that uses Backdrop(Parent) to go full-bleed. Backdrop
		// resolves against the nearest POSITIONED ancestor; without Anchor()
		// here, that search finds nothing between the section and the
		// viewport, so the "full-bleed hero" covers the ENTIRE page — header
		// included — instead of just its own section. landing is the one
		// composing arbitrary parts into a section, so it owns establishing
		// that positioning context; the embedded component can't know it.
		Part(partSection,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.Anchor(),
			widgetstyle.SkipOffscreen(),
		).
		Part(partFooter,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.As(widgetstyle.Primary),
		).
		// Two children (text + image): two columns at most.
		Part(partSplit,
			widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		Part(partCards,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partForm,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partHours,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partMap,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partTitle,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(partSubtitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(partBody,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(partMedia,
			widgetstyle.MediaBox(widgetstyle.Aspect16x9),
		).
		// Four: what fits a 1440px viewport at ColumnMedium, kept as the cap.
		Part(partGrid,
			widgetstyle.Grid(4, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		Part(partBadge,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(partBrand,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		)
}

// RenderCSS implements visual contract for landing layout.
func RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(
		css.Raw(RenderSheet().Stylesheet().String()),
		css.Raw(sectionHeightFix),
	)
}

// sectionHeightFix: a section that directly wraps a full-bleed component
// (herobanner, via widgetstyle.Backdrop(Parent) on its root) has that component
// removed from normal flow — position:absolute, sized by min-height alone.
// With nothing else in flow, the SECTION collapses to its own padding, and
// the visually 75vh-tall herobanner overflows past that collapsed box,
// painting over whatever comes after it in the document (the next section,
// or — before Part(partSection, ...Anchor()) existed — the page header,
// since Backdrop(Parent) had no positioned ancestor to stop at).
//
// :has() scopes this to exactly the sections that need it — Cards, Split,
// Stats and friends size normally from their own in-flow content and are
// untouched. The 75vh figure matches herobanner's own min-height, wherever
// a consumer declares it — this just gives the SECTION the same floor so
// document flow matches what's visually painted, instead of collapsing to
// its own padding while the hero overflows past it uncounted.
const sectionHeightFix = `.landing__section:has(> .herobanner){min-height:75vh}`
