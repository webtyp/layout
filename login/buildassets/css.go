package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/login"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the login screen's visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&login.Login{}).
		// Calm neutral surface backdrop (Panel): in ui-consistency Primary is
		// reserved for the brand mark and the primary action button ("Entrar"),
		// never a full-viewport saturated gradient behind the form.
		Root(
			widgetstyle.Cover(),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.Backdrop(widgetstyle.Viewport),
		).
		// Elevated white card (Field = ColorBackground + ColorOnSurface +
		// 1px ColorOutline) over the Panel backdrop, with Popover shadow and
		// generous Space8 inset so the credentials form reads as a clean,
		// focused card.
		Part(login.PartCard,
			widgetstyle.Stack(widgetstyle.Space6),
			widgetstyle.Width(widgetstyle.Compact),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Raise(widgetstyle.Popover),
			widgetstyle.Pad(widgetstyle.Space8),
		).
		Part(login.PartHeader,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		// PartMark is the <img> element itself. KeepSize() prevents flexbox from
		// shrinking the image along the column's main axis (which previously
		// cropped the top and bottom of the crest when MediaBox emitted
		// display:flex + overflow:hidden directly on the <img>).
		Part(login.PartMark,
			widgetstyle.Width(widgetstyle.Third),
			widgetstyle.KeepSize(),
		).
		Part(login.PartTitle,
			widgetstyle.FontSize(widgetstyle.TextXl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(login.PartSubtitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.As(widgetstyle.Subtle),
		).
		// DangerWash, no Danger: un error de login es una nota dentro de la
		// tarjeta, no un bloque de alarma que compita con el formulario que
		// la persona tiene que volver a usar.
		Part(login.PartMessage,
			widgetstyle.As(widgetstyle.DangerWash),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		// Secondary sign-in modes inside the same card: a top hairline separates
		// each additional mode from the primary form above it.
		Part(login.PartEntry,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space4),
		).
		Part(login.PartDivider,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
