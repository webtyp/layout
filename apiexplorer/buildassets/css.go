package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/apiexplorer"
	"webtyp.com/widgetstyle"
)

func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(&apiexplorer.Explorer{}).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		// Stack, not Row: the search bar is the header's only child and a Stack
		// gives it the full width; a Row left it at its intrinsic 120px.
		// KeepSize: the header stays put while the table scrolls under it.
		Part("header",
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		// The table is the scroll region. The root fills the stage, so without
		// a scroller the rows had nowhere to overflow but into each other.
		Part("table",
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Scroll(),
		).
		// KeepSize: a Stack emits min-height: 0, so inside the fixed-height
		// table a row shrank below its content and the text overlapped.
		Part("row",
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Page), // instead of generic Surface type
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Interactive(widgetstyle.Page),
		).
		Part("row-header",
			widgetstyle.Row(widgetstyle.Space3),
		).
		Part("row-expanded",
			widgetstyle.As(widgetstyle.Highlight),
		).
		Part("orphan",
			widgetstyle.As(widgetstyle.Danger),
		).
		Part("public",
			widgetstyle.As(widgetstyle.Secondary),
		).
		Part("col-method", widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part("col-path", widgetstyle.Grow()).
		Part("error",
			widgetstyle.As(widgetstyle.Danger),
		).
		Part("try-form",
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part("path-form",
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part("body-form",
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part("result-panel",
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.HideOverflow(),
		)
}

func RenderCSS() *css.Stylesheet {
	return RenderSheet().Stylesheet()
}
