package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/schemaview"
	"webtyp.com/widgetstyle"
)

func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(&schemaview.View{}).
		Root(widgetstyle.Fill(), widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Pad(widgetstyle.Space3)).
		Part("header", widgetstyle.Stack(widgetstyle.Space2), widgetstyle.KeepSize()).
		Part("error", widgetstyle.As(widgetstyle.Danger)).
		Part("body", widgetstyle.Sidebar(widgetstyle.SideEnd, widgetstyle.RailWide, widgetstyle.Space3), widgetstyle.Fill()).
		Part("findings", widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Scroll()).
		Part("summary", widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.KeepSize()).
		Part("finding", widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.As(widgetstyle.Panel), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.KeepSize()).
		Part("finding-error", widgetstyle.As(widgetstyle.DangerWash)).
		Part("finding-where", widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part("finding-why", widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.As(widgetstyle.Subtle)).
		Part("canvas", widgetstyle.Scroll())
}

func RenderCSS() *css.Stylesheet { return RenderSheet().Stylesheet() }
