package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type platformWidget struct{}

func (platformWidget) WidgetName() widget.Name { return "pd" }
func (platformWidget) WidgetKind() widget.Kind { return widget.Menu }

// RenderSheet returns the style Sheet containing the rules for platformd.
// screenFrameGutter is the frame around every screen on tablet and desktop: what separates the screen's content
// from the header and the menu. A module's own panels sit inside it.
const screenFrameGutter = widgetstyle.Space2

// cardGutter is the inset inside every card and the rhythm of the side card's bands: one tier finer than the
// frame around the cards.
const cardGutter = widgetstyle.Space1

func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(platformWidget{}).
		// The outermost frame of the application: locks to the viewport, stacks
		// header over body. HideOverflow() keeps the frame itself from ever
		// scrolling — a tall module scrolls inside its own panel instead.
		Root(
			widgetstyle.Cover(),
			widgetstyle.HideOverflow(),
			widgetstyle.As(widgetstyle.Page),
		).
		// On a phone the header is an integrated App Bar: it stays in the flow,
		// sits above the module content, and holds the brand/title and hamburger.
		// What stows it is SCROLL (via widgetstyle.AppBar and onScroll in platformd.go):
		// down stows the entire bar off-screen, up brings it back, and the top of
		// a scroller always has it. It leaves the content 100% free of floating
		// chrome collisions while keeping navigation accessible.
		//
		// A slim bar, not a banner: Space1 padding and the IconMd avatar keep
		// it near 40px — the header frames the stage, it does not compete
		// with it.
		// The primary surface at every width: the header is the app's own chrome
		// (the module name, the user, the status), and its text reads on-primary.
		Part(widget.Part("header"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.EdgeToEdge(),
		).
		// The brand slot mirrors the user menu at the other end of the header:
		// the mark is the avatar's exact box (IconMd, full round, clipped), the
		// name the trigger's text treatment.
		Part(widget.Part("brand"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("brand-mark"),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.HideOverflow(),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("brand-name"),
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		// The module's name is the header's one large thing on a desktop (the size
		// the module's own title band used to have); a phone keeps its smaller,
		// centred title.
		Part(widget.Part("header-title"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		On(css.Mobile, widget.Part("header-title"),
			widgetstyle.CenterContent(),
			widgetstyle.Fill(),
		).
		Part(widget.Part("header-title-text"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		On(css.Mobile, widget.Part("header-title-text"),
			widgetstyle.FontSize(widgetstyle.TextBase),
		).
		// The app's mark opens a small panel with its name and version. The panel
		// hangs from it like the user menu's, with a viewport backdrop that
		// catches the tap that closes it.
		Part(widget.Part("brand-menu"),
			widgetstyle.Anchor(),
			widgetstyle.KeepSize(),
		).
		// Just the mark: nothing around it. No Button() recipe — its control box
		// (the shared control height) is taller than the header bar and drew a
		// pill behind the icon; the mark sits on the header like the hamburger's
		// glyph does.
		Part(widget.Part("brand-trigger"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.KeepSize(),
		).
		Within(widget.Part("brand-menu"), widget.Part("brand-panel"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Width(widgetstyle.Content),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Flyout(widgetstyle.SideStart),
		).
		Part(widget.Part("brand-panel-name"),
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(widget.Part("brand-panel-version"),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.Glyph(widgetstyle.Inactive),
		).
		Part(widget.Part("brand-backdrop"),
			widgetstyle.Backdrop(widgetstyle.Viewport),
			widgetstyle.RevealedBy(widget.Open),
		).

		// Fill() here is what pushes header-right to the far edge: it grows to
		// take the free space between the two blocks. The slot holds nothing in
		// the flow — its messages ride msg-track, laid over it — so its size is
		// that free space and never the length of a message: a long one used to
		// widen the slot and push the header onto a second row.
		Part(widget.Part("msg-slot"),
			widgetstyle.Fill(),
			widgetstyle.Anchor(),
		).
		// The track covers the slot exactly. CenterContent() makes a message that
		// fits read in the middle of the space; one that does not wraps inside
		// it, and HideOverflow() keeps it to the two lines the header's height
		// holds.
		Within(widget.Part("msg-slot"), widget.Part("msg-track"),
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.HideOverflow(),
		).
		// No per-severity tint: every notification carries the SAME identity,
		// the system's own Primary blue — never a severity color (green/amber/
		// red) and never the plain body ink. One shared color instead of one
		// per Msg type is what closes a reported bug: the mobile rule below
		// and four variant Glyph() rules used to each declare their own
		// `color:` at equal specificity, and — because @media rules are
		// grouped and emitted after the base rules regardless of declaration
		// order — the mobile declaration always won the cascade, so a success
		// toast read green on desktop and near-black on mobile, and the
		// delete-confirmation dialog (a plain, unstyled <p>) was a third color
		// again. Three places that could each drift on their own. With one
		// color and one mechanism there is nothing left to disagree.
		//
		// Two ROLES of that one color, not two colors: Glyph(Primary) here is
		// blue TEXT with no background — a slab would compete with the
		// header's own Panel surface it sits on. Plain ColorOnSurface (body
		// ink) was tried first and read as flat against the header's grey; the
		// system's own blue reads as "this is the platform talking," not
		// ambient chrome text.
		//
		// role="status"/"alert" (see toastNodes in platformd.go) is what
		// carries severity to assistive tech; it never depended on color, so
		// dropping the four-way tint costs sighted users nothing they could
		// already rely on (a plain-text toast never had an icon to pair the
		// color with anyway — WCAG 1.4.1 wants a second channel for a
		// color-coded signal, and there wasn't one).
		// No KeepSize(): a message must be free to shrink to the space it is
		// given and wrap. Anchor() is the corner the × docks into; PadInline
		// (Space8), the same on both sides, keeps the text clear of it.
		Part(widget.Part("msg"),
			widgetstyle.As(widgetstyle.Inverse),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space8),
			widgetstyle.Anchor(),
		).
		// The small × in the top-end corner of the module's help message (the
		// only closable one), in the header and in the mobile stack. A light square
		// (Panel) around it so it reads as a control, not as part of the text.
		Within(widget.Part("msg"), widget.Part("msg-close"),
			// A 1em square at TextBase is 16px: inside one 24px line of text it
			// leaves the same Space1 above, beside and below it, so a one-line
			// message frames it exactly as a two-line one does.
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		// The × is a glyph, not the text character: a text × sits where the font's metrics put it (low), a glyph is
		// centred by the box. Smaller than the square around it, so the square keeps its 16px and the cross breathes.
		Within(widget.Part("msg-close"), widget.Part("msg-close-icon"),
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(widget.Part("header-right"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		// The rail sits at the inline-end edge; the stage takes everything else.
		// Below the stage's minimum width the two reflow into one column with no
		// media query — that is Sidebar's own behaviour, not something to add.
		Part(widget.Part("body"),
			widgetstyle.Sidebar(widgetstyle.SideEnd, widgetstyle.RailNarrow, widgetstyle.SpaceNone),
			widgetstyle.Fill(),
		).
		// Capas, no tira: los paneles se apilan y el activo entra deslizándose desde
		// el borde inicial. RevealedBy conmuta `display`, que es discreta y no puede
		// transicionar, de ahí que el movimiento venga de un transform.
		//
		// Esto NO es un scroller, y esa es la razón de ser del cambio: cuando lo era,
		// el scroll-snap horizontal de cada módulo (the cards strip, TwoCardStrip on a phone)
		// encadenaba con este al llegar a su extremo y un gesto dentro del contenido
		// arrastraba la aplicación al módulo siguiente. Un solo eje horizontal
		// desplazable por página.
		//
		// Todos los módulos siguen montados; el estado Current decide cuál se ve.
		Part(widget.Part("stage"),
			widgetstyle.SlideDeck(widgetstyle.MotionBase),
			widgetstyle.Fill(),
		).
		// Scroll(), no Fill(): un módulo más alto que el viewport tiene que
		// desplazarse dentro de su propia capa. Scroll() es Fill() más overflow-y.
		//
		// Sin Anchor(): SlideDeck ya posiciona cada capa en absoluto, lo que la
		// convierte en el bloque contenedor de su contenido — que es lo que el cromo
		// flotante de un módulo necesita para resolverse contra SU panel. Añadir
		// Anchor() aquí lo ROMPE: emite position:relative en @layer widgets, que gana
		// sobre el position:absolute que el flujo emite en @layer primitives, y las
		// capas volverían al flujo apiladas una debajo de otra.
		Part(widget.Part("panel"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Scroll(),
		).
		// The outline of every screen is the layout's, never the module's: the content changes, the frame does not.
		// The frame is exactly the panel and never scrolls, so its bottom edge is always on screen.
		Part(widget.Part("screen"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Fill(),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.Pad(screenFrameGutter),
			widgetstyle.EdgeToEdge(),
		).
		// Inside the frame, the cards: one, or two side by side. Their seam measures the frame's gutter, so the gap
		// between the cards and the margin around them read as one rhythm.
		Part(widget.Part("cards"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split"),
			widgetstyle.Split(widgetstyle.SplitTwoThirds, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-primary"),
			widgetstyle.Split(widgetstyle.SplitTwoThirds, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-half"),
			widgetstyle.Split(widgetstyle.SplitHalf, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-half-primary"),
			widgetstyle.Split(widgetstyle.SplitHalf, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-three-quarters"),
			widgetstyle.Split(widgetstyle.SplitThreeQuarters, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-three-quarters-primary"),
			widgetstyle.Split(widgetstyle.SplitThreeQuarters, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-one-third"),
			widgetstyle.Split(widgetstyle.SplitOneThird, screenFrameGutter),
			widgetstyle.Fill(),
		).
		Part(widget.Part("cards-split-one-third-primary"),
			widgetstyle.Split(widgetstyle.SplitOneThird, screenFrameGutter),
			widgetstyle.Fill(),
		).
		// A card is a surface that never scrolls or fades; what scrolls is its body (the main card) or its list
		// band (the side card), never the frame. Secondary on a phone, where the card meets the physical edge;
		// Panel (with its border) from tablet up.
		Part(widget.Part("card-main"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Secondary),
			widgetstyle.Pad(cardGutter),
			widgetstyle.Fill(),
			widgetstyle.EdgeToEdge(),
		).
		// ScrollCue: the scrollbar is an overlay that takes no room, so the edge that still hides content fades out
		// — the content, inside the card; the card's own surface and border stay whole.
		Part(widget.Part("card-body"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Scroll(),
			widgetstyle.ScrollCue(),
		).
		Part(widget.Part("card-aside"),
			widgetstyle.Stack(cardGutter),
			widgetstyle.As(widgetstyle.Secondary),
			widgetstyle.Pad(cardGutter),
			widgetstyle.Fill(),
			widgetstyle.EdgeToEdge(),
		).
		// The controls band carries no surface of its own (a search bar brings its own); it only refuses to be
		// squashed when the list below grows.
		Part(widget.Part("aside-controls"),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("aside-list"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Scroll(),
			widgetstyle.ScrollCue(),
		).
		Part(widget.Part("aside-footer"),
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		// On a phone: no frame gutter, the two cards become a strip of one card at a time (the side card on
		// arrival; Focus slides to the other), the footer floats one step off the card's corner.
		On(css.Mobile, widget.Part("screen"), widgetstyle.Pad(widgetstyle.SpaceNone)).
		On(css.Mobile, widget.Part("cards-split"), widgetstyle.TwoCardStrip(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-primary"), widgetstyle.TwoCardStripPrimary(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-half"), widgetstyle.TwoCardStrip(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-half-primary"), widgetstyle.TwoCardStripPrimary(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-three-quarters"), widgetstyle.TwoCardStrip(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-three-quarters-primary"), widgetstyle.TwoCardStripPrimary(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-one-third"), widgetstyle.TwoCardStrip(widgetstyle.Full)).
		On(css.Mobile, widget.Part("cards-split-one-third-primary"), widgetstyle.TwoCardStripPrimary(widgetstyle.Full)).
		On(css.Mobile, widget.Part("card-aside"), widgetstyle.Pad(widgetstyle.Space3)).
		On(css.Mobile, widget.Part("aside-footer"), widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.Space3)).
		On(css.Tablet, widget.Part("card-main"), widgetstyle.As(widgetstyle.Panel)).
		On(css.Desktop, widget.Part("card-main"), widgetstyle.As(widgetstyle.Panel)).
		On(css.Tablet, widget.Part("card-aside"), widgetstyle.As(widgetstyle.Panel)).
		On(css.Desktop, widget.Part("card-aside"), widgetstyle.As(widgetstyle.Panel)).
		// Grow() for its min-width:0 — without it the rail is sized by whatever
		// it contains, so revealing the labels on hover widened it and pushed
		// the stage. Its width is the Sidebar's rail token and nothing else.
		// EdgeToEdge: the rail is welded to the window frame on its right and
		// bottom, where a radius leaves two background slivers.
		//
		// Primary, not Secondary: the rail IS the primary surface. An available
		// route paints nothing of its own and reads white (ColorOnPrimary,
		// inherited) directly on this fill; only the current route commits to a
		// distinct block (AccentInverse). Under css.SetGradient the whole rail
		// carries the gradient as ONE surface — no per-item box, no seams
		// between tiles. EdgeToEdge keeps it welded and square to the window
		// frame; the mobile drawer below and the hover float both restate
		// As(Primary) so the chrome reads as one colour everywhere.
		//
		// GradientAngle: the rail sits at the inline-end, where a panel frame's
		// own gradient has run toward its light end. Re-angling the rail's copy
		// to 315° (the mirror of the common 135° theme) puts the light stop at
		// its leading edge too, so the two independently-painted gradients meet
		// light-on-light and the join reads softer. Inert until an app sets a
		// gradient — see widgetstyle.GradientAngle.
		Part(widget.Part("menu"),
			widgetstyle.Anchor(),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.GradientAngle("315deg"),
			widgetstyle.Fill(),
			widgetstyle.Grow(),
			widgetstyle.EdgeToEdge(),
		).
		// The drawer's copy of the identity exists only where there is no header
		// to hold one. Two visible at once is the redundancy this whole change
		// set out to remove.
		OnlyOn(css.Mobile, widget.Part("drawer-identity"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
		).
		// la copia del cajón existe solo en el teléfono, donde no hay cabecera (D9)
		OnlyOn(css.Mobile, widget.Part("drawer-sync"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.KeepSize(),
		).
		// Text with no icon beside it: it can only exist where the panel opens
		// wholesale, which is the phone drawer. No hover rule reveals it on a
		// wide screen, on purpose.
		OnlyOn(css.Mobile, widget.Part("app-name"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		// The drawer's copy of the brand exists only where there is no header
		// to hold one — same reasoning as drawer-identity above. On a wide
		// screen the header's own brand, top-left, is already permanently on
		OnlyOn(css.Mobile, widget.Part("drawer-brand"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		// In the mobile header, brand has no extra padding, keeping it exactly 24x24px
		// to match hamburger (24x24px) for symmetric centering of the title.
		On(css.Mobile, widget.Part("brand"),
			widgetstyle.Pad(widgetstyle.SpaceNone),
		).
		// Pad(Space1): the inset that, with navbar's own Space1 stack gap, gives
		// every nav item the SAME clearance on all four sides instead of items
		// welded to the rail edge. Mobile drops it back to flush (below) so the
		// drawer rows keep their edge-to-edge DividerBelow hairline.
		Part(widget.Part("drawer-panel"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.GradientAngle("315deg"),
			widgetstyle.Fill(),
			widgetstyle.Scroll(),
		).
		On(css.Tablet, widget.Part("drawer-panel"),
			widgetstyle.ExpandOnHover(widget.Part("menu"), widgetstyle.SideEnd, widgetstyle.RailNarrow, widgetstyle.ColumnMedium, widgetstyle.MotionBase),
		).
		On(css.Desktop, widget.Part("drawer-panel"),
			widgetstyle.ExpandOnHover(widget.Part("menu"), widgetstyle.SideEnd, widgetstyle.RailNarrow, widgetstyle.ColumnMedium, widgetstyle.MotionBase),
		).
		// Space1 gap between items (was SpaceNone): on desktop the items read as
		// a spaced list of rounded chips. Mobile restores SpaceNone (below) so
		// rows sit flush and the DividerBelow line is their separator.
		Part(widget.Part("navbar"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Fill(),
			widgetstyle.Scroll(),
			widgetstyle.ScrollCue(),
		).
		On(css.Mobile, widget.Part("navbar"), widgetstyle.Stack(widgetstyle.SpaceNone)).
		On(css.Mobile, widget.Part("drawer-panel"), widgetstyle.Pad(widgetstyle.SpaceNone)).
		// No Fill: spreading the items down the rail makes every row resize the
		// moment the panel floats out and stops being full height. A rail packed
		// from the top measures the same collapsed and expanded.
		Part(widget.Part("nav-item"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
			widgetstyle.SkipOffscreen(),
		).
		When(widget.Open, widget.Part("nav-item"),
			widgetstyle.As(widgetstyle.PrimaryInset),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		On(css.Mobile, widget.Part("nav-item"),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Part(widget.Part("submenu"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.RevealedBy(widget.Open),
		).
		On(css.Mobile, widget.Part("submenu"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.Pad(widgetstyle.SpaceNone),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("nav-parent"),
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.OneLine(),
			widgetstyle.HideOverflow(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		On(css.Mobile, widget.Part("nav-parent"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusNone),
			widgetstyle.DividerBelow(),
			widgetstyle.As(widgetstyle.Primary),
		).
		When(widget.Current, widget.Part("nav-parent"),
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Cue(widget.Hover, widget.Part("nav-parent"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		Cue(widget.Focus, widget.Part("nav-parent"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		WhenWithin(widget.Open, widget.Part("menu"), widget.Part("nav-parent"),
			widgetstyle.As(widgetstyle.Primary),
		).
		Part(widget.Part("nav-group-icon"),
			widgetstyle.IconBox(widgetstyle.IconLg),
			widgetstyle.KeepSize(),
		).
		// Parent badge only shows while the group is collapsed; once open, the
		// child items display their own badges so the count is never doubled.
		Part(widget.Part("nav-parent-badge"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
			widgetstyle.RevealedBy(widget.Open),
		).
		On(css.Mobile, widget.Part("nav-group-icon"),
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(widget.Part("nav-active-icon"),
			widgetstyle.IconBox(widgetstyle.IconLg),
			widgetstyle.Hide(),
		).
		Part(widget.Part("subnav-item"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("subnav-link"),
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.OneLine(),
			widgetstyle.HideOverflow(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		On(css.Mobile, widget.Part("subnav-link"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space4),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusNone),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.DividerBelow(),
		).
		When(widget.Current, widget.Part("subnav-link"),
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Cue(widget.Hover, widget.Part("subnav-link"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		Cue(widget.Focus, widget.Part("subnav-link"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		Part(widget.Part("subnav-icon"),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.KeepSize(),
		).
		Within(widget.Part("nav-parent"), widget.Part("chevron"),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.KeepSize(),
			widgetstyle.Rotate(widgetstyle.TurnNone),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		WhenWithin(widget.Open, widget.Part("nav-parent"), widget.Part("chevron"), widgetstyle.Rotate(widgetstyle.TurnHalf)).
		// An available route paints NOTHING of its own: transparent box, white

		// icon and label inherited (ColorOnPrimary) from the Primary rail it
		// sits on. So the rail reads as one continuous Primary surface — under
		// css.SetGradient, one gradient — instead of a column of per-item
		// boxes with seams between them. The current route (When(widget.Current)
		// → AccentInverse, below) is the only filled block; hover/focus
		// (AccentHover) is the only other fill. Both are derived surfaces that
		// emit `background-image: none` (widget/style emit_decls), so the rail's
		// gradient cannot bleed through and overpaint their amber.
		// Round(RadiusSm): every item — available, current, hovered — carries the
		// SAME rounded shape always. Hover/focus/current change only the fill
		// COLOUR, never the geometry; the items are inset (drawer-panel Pad) so
		// a rounded corner never butts the rail's welded edge. Mobile drops the
		// radius (below): there the rows are flush with a DividerBelow seam.
		Part(widget.Part("nav-link"),
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.OneLine(),
			widgetstyle.HideOverflow(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		// A bare <svg> with no box falls back to 300x150 and wrecks the rail.
		Part(widget.Part("nav-icon"),
			widgetstyle.IconBox(widgetstyle.IconLg),
			widgetstyle.KeepSize(),
		).
		On(css.Mobile, widget.Part("nav-link"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusNone),
			widgetstyle.DividerBelow(),
		).
		Part(widget.Part("link-text"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.OneLine(),
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.KeepSize(),
		).
		// The active route reads as "current", the same vocabulary the rail and
		// crudview's list rows share. It is a STATE, never a class.
		// The route you are on is the one filled block in the rail; its icon
		// rides the filled surface through currentColor. AccentInverse keeps
		// the icon white against the fully committed amber fill — the same
		// "current" language as the mobile hamburger button and crudview's
		// open action.
		//
		// No Round() here: AccentInverse's own default radius-sm is exactly what
		// the base nav-link now carries, so "current" is the SAME rounded chip
		// as every other item, only amber. The items are inset (drawer-panel
		// Pad), so a rounded corner never butts the rail's welded edge.
		When(widget.Current, widget.Part("nav-link"),
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// El control entero se ilumina, no solo el glifo: el hover habla del
		// mismo ámbar al que apunta. AccentHover, no AccentWash: AccentWash
		// diluye el ámbar al 15% -- casi el blanco de la página -- y un ícono
		// blanco encima deja de leerse. AccentHover lo diluye solo un 30%, lo
		// bastante fuerte para que el mismo blanco de AccentInverse siga
		// siendo legible, y lo bastante mas suave que el ámbar sólido de
		// Current para que las dos etapas se distingan por intensidad en vez
		// de por color de ícono.
		//
		// AccentHover no lleva borde, así que el ítem mide lo mismo con y sin
		// puntero encima sin necesitar el truco de outline que Inset requería
		// -- el rail mide exactamente --rail-narrow y el panel flotante se
		// dimensiona con width: max-content: un cambio de tamaño aquí saca el
		// ítem del puntero que lo activó, lo pierde, encoge, y el menú entero
		// entra en un bucle de parpadeo.
		Cue(widget.Hover, widget.Part("nav-link"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		// Paired with Hover above on purpose: a keyboard user tabbing through
		// the rail gets no :hover at all, so leaving Focus on its old default
		// would strand keyboard navigation on a different, unrelated color
		// from what a mouse hover now shows.
		Cue(widget.Focus, widget.Part("nav-link"),
			widgetstyle.As(widgetstyle.AccentHover),
		).
		// Desktop rail footer: pins the pushpin toggle to the bottom-start
		// corner outside the scrollable navbar so it never scrolls out of view.
		Part(widget.Part("rail-footer"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.StartContent(),
			widgetstyle.KeepSize(),
		).
		On(css.Mobile, widget.Part("rail-footer"),
			widgetstyle.Hide(),
		).
		Part(widget.Part("nav-pin"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.KeepSize(),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		When(widget.Current, widget.Part("nav-pin"),
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Part(widget.Part("nav-pin-icon"),
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.KeepSize(),
		).

		// ── mobile-only chrome ────────────────────────────────────────────────
		// Mobile top bar: the platform header is an integrated App Bar that stays
		// in the flow, holds the brand/app-name and hamburger, and smoothly slides
		// off-screen when the user scrolls down.
		On(css.Mobile, widget.Part("header"),
			widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase),
		).
		// Off a phone the mark and the user menu must not sit against the frame
		// edge: the phone's bar is padded by its AppBar, a desktop's is not.
		// The header keeps its 56px; its CONTENT moves. The frame below is the
		// same colour and has a gutter on top, so the band the eye sees is
		// header + gutter: the content is seated in the lower part of the header
		// (top pad = gutter, no bottom pad) so it centres in that whole band
		// instead of sitting half a gutter high.
		On(css.Tablet, widget.Part("header"),
			widgetstyle.Pad(widgetstyle.SpaceNone),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space3),
		).
		On(css.Desktop, widget.Part("header"),
			widgetstyle.Pad(widgetstyle.SpaceNone),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space3),
		).
		On(css.Mobile, widget.Part("header-right"),
			widgetstyle.Hide(),
		).
		On(css.Mobile, widget.Part("msg-slot"),
			widgetstyle.Hide(),
		).
		// AccentInverse, not Primary: the hamburger is the one control that is
		// always "current" -- it is how the user reaches every module, so it
		// wears the same amber-with-white-icon the rail's current nav-link and
		// crudview's open action already use. Inside the header it rides as part
		// of the App Bar with no floating shadow or fixed viewport pin.
		//
		// Exact 24px square (IconMd = 1.5em): perfectly fits inside the 48px
		// App Bar with 12px vertical clearance matching the brand mark.
		OnlyOn(css.Mobile, widget.Part("hamburger"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		OnlyOn(css.Mobile, widget.Part("hamburger-badge"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
			widgetstyle.RevealedBy(widget.Open),
		).
		On(css.Mobile, widget.Part("nav-icon"),
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		OnlyOn(css.Mobile, widget.Part("nav-overlay"),
			widgetstyle.Backdrop(widgetstyle.Viewport),
			widgetstyle.Veil(),
			widgetstyle.RevealedBy(widget.Open),
		).
		// The toast stack is the hamburger's phone home. It docks the button
		// in the top-end corner (Space3 from the edges) and lets toasts hang
		// below it.
		//
		// Stack(Space2): the wrapper's own gap lands between the button and
		// the toast block; the gap BETWEEN toasts is the slot's own Stack
		// (declared below), so both seams read the same.
		//
		// No Raise here: the wrapper is transparent, and a box-shadow follows
		// the border box even when nothing is painted inside it — a shadow
		// hugging the rectangle around button+toasts would be a visible seam
		// around an invisible box. Each toast raises itself instead.
		//
		// Stacking: a Viewport pin claims the widget's layer (LayerDropdown,
		// the same --z-dropdown the drawer and the overlay ride), so the stack
		// ties with them and DOM order breaks the tie — which is why
		// msg-stack is the ROOT'S LAST CHILD in Render(): a toast must paint
		// above the drawer's overlay when both are on screen. (The --z-toast
		// layer exists for widgets whose Kind is Alert; platformd is a Menu,
		// and switching kinds to steal the layer would change its role.)
		// The stack spans the screen and starts right where the header ends
		// (Width(Full), no gap, DockedClear(Space12) = the header's height), so
		// it never covers the header. Sized to its content (max-content) a long
		// message ran as one line wider than the phone and was cut at the start
		// edge; now it wraps and grows downwards.
		OnlyOn(css.Mobile, widget.Part("msg-stack"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.Docked(widgetstyle.Viewport, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone),
			widgetstyle.DockedClear(widgetstyle.Space12),
		).
		// The same Space3 above and on both sides of the messages. Revealed
		// only while it holds one (see platformd.go), so the padding never
		// catches taps meant for the page.
		OnlyOn(css.Mobile, widget.Part("msg-slot-mobile"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space3),
			widgetstyle.RevealedBy(widget.Open),
		).
		// The msg part is shared with the DESKTOP header slot (blue text on
		// the header's own Panel), so this is On, not OnlyOn: OnlyOn's
		// display:none off-device would switch the desktop toasts off too.
		//
		// On a phone the toast floats over CONTENT, not chrome — the rows,
		// cards and fields around it are all Page-white now (see targetlist
		// and crudview's own mobile rules), so blue TEXT with no fill (the
		// desktop treatment above) would read as one more line of pale ink
		// lost against that white, exactly the "se pierde" this replaced.
		// A filled Primary chip — blue fill, white text (ColorOnPrimary) —
		// is what actually separates "this is a message" from "this is
		// content": the same commit-to-color-not-tint move this chassis
		// already makes for every other floating mobile chip (the hamburger's
		// AccentInverse two rules up, crudview's own mobile action button),
		// none of which try to blend into a neutral panel. Primary's own
		// triplet carries no border, so the chip is a clean fill with no
		// outline to clash with Raise's shadow.
		On(css.Mobile, widget.Part("msg"),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
		).
		// On a phone the rail stops being a column and becomes a panel that
		// slides in from the inline-end edge, gated by the same Open state as
		// the overlay. Drawer(..., MotionSlow): it parks off-screen on a
		// transform and RevealedBy transitions it in AND back out, so closing
		// is the same slide as opening — not a hard cut.
		// As(Primary), like the desktop rail: the drawer is the same chrome
		// surface. The nav rows are already flush (navbar is Stack(SpaceNone)),
		// so the per-item DividerBelow hairline is their separator; this Stack
		// only spaces brand → navbar → identity.
		On(css.Mobile, widget.Part("menu"),
			widgetstyle.Drawer(widgetstyle.SideEnd, widgetstyle.TwoThirds, widgetstyle.MotionSlow),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.RevealedBy(widget.Open),
		).
		// Just the "?": nothing around it, like the brand mark and the hamburger.
		// No Button() recipe — its control box is taller than the header bar and
		// drew a stretched grey box beside the module's name; IconBox keeps the
		// glyph a square that fits the bar.
		Part(widget.Part("help-icon"),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("help-slot"),
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.OneLine(),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("help-btn"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		On(css.Mobile, widget.Part("help-btn"),
			widgetstyle.IconBox(widgetstyle.IconLg),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(widget.Part("help-panel"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("welcome-steps"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
		).
		Part(widget.Part("welcome-step"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(widget.Part("welcome-step-done"),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(widget.Part("welcome-step-check"),
			widgetstyle.Glyph(widgetstyle.Success),
		).
		Part(widget.Part("welcome-dismiss"),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.ControlBox(),
		).
		Part(widget.Part("alert-strip"),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(widget.Part("alert-row"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Inverse),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space3),
		).
		Part(widget.Part("alert-subject"),
			widgetstyle.Fill(),
		).
		Part(widget.Part("alert-action"),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.KeepSize(),
		)
}

// RenderCSS implements the visual contract for platformd using the style DSL.
func RenderCSS() *css.Stylesheet {
	return RenderSheet().Stylesheet()
}
