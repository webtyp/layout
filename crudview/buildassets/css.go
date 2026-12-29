package buildassets

import (
	"webtyp.com/components/crudfooter"
	crudfooterbuildassets "webtyp.com/components/crudfooter/buildassets"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type crudviewWidget struct{}

func (crudviewWidget) WidgetName() widget.Name { return "crudview" }
func (crudviewWidget) WidgetKind() widget.Kind { return widget.Disclosure }

// cardInset is the gap between a card's own border and its content, on the
// axis where both panels agree: the inline sides of fields and list. The
// fields card takes a larger BLOCK inset (formGap) because the form inside it
// carries legend chips that seat half a chip-height above each input — the
// list has no such overhang, so its block inset stays cardInset too.
const cardInset = widgetstyle.Space1

// contentInset is the distance from a card's border to its content, the same on
// the form and on the list. The list reaches it in two steps (cardInset on the
// card + targetlist's own list pad, one Space1 each); the form has no inner
// step, so it takes the sum in one. Declaring it here is what keeps the inputs
// and the rows the same distance from their panel edge.
const contentInset = widgetstyle.Space2

// formGap is the one spacing value inside the fields card: the block inset from
// the card border, AND the gap between consecutive fields (fieldset puts it on
// the <form> container). Every visible gap in the form — card edge to first
// chip, card edge to the sides and bottom of the inputs, one field to the next
// — lands on this value.
const formGap = widgetstyle.Space3

// RenderSheet returns the style Sheet containing the rules for crudview.
func RenderSheet() *widgetstyle.Sheet {
	s := widgetstyle.For(crudviewWidget{}).
		// crudview paints no frame: platformd owns the frame, the cards and
		// the mobile strip. What remains here are the widgets this controller
		// puts INTO those slots.
		// Fill: the fields are the article's whole content now — platformd's card-main is
		// a plain block (page surface, pad, scroll), not a flex column, so a
		// content-height child would collapse to the form's natural height and
		// leave the column floating at the top of the card.
		Part(widget.Part("fields"),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(formGap),
			widgetstyle.PadInline(contentInset),
			widgetstyle.Scroll(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Fill(),
		).
		// A child table of the record (children.go): its drop zone, the waiting hint and its rows, under the fields.
		Part(widget.Part("child"),
			widgetstyle.Stack(widgetstyle.Space2),
			// The fields box is a block, not a stack: the child table keeps the form's own gap from the last field.
			widgetstyle.PadEdge(widgetstyle.EdgeTop, formGap),
		).
		Part(widget.Part("child-hint"),
			widgetstyle.As(widgetstyle.Subtle),
		).
		// The tiles of a child's file field (children.go arrangeTiles): a whole row of the zone's grid, holding the
		// strip (whose grid takes «Camera», «File» and the files). «Camera» is a tile like «File»; on, it is filled
		// amber (open), the way a pressed toggle reads.
		Part(widget.Part("child-tiles"),
			widgetstyle.SpanFull(),
		).
		Part(widget.Part("child-camera"),
			widgetstyle.Button(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.CenterContent(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Open, widget.Part("child-camera"), widgetstyle.As(widgetstyle.Accent)).
		Part(widget.Part("child-camera-face"),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.CenterContent(),
		).
		Part(widget.Part("child-camera-icon"),
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		// The viewer of the record's files (viewer.go): a fixed box above the tiles, so a new photo or an open
		// file never moves the form; its ✕ is the file viewer's or the camera's own, in their top-right corner.
		// A file's pane is at most half the screen, so the first row of tiles stays in view under it (the camera
		// caps its own picture the same way).
		Part(widget.Part("child-viewer"),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(widget.Part("child-viewer-pane"),
			widgetstyle.MediaBox(widgetstyle.Aspect4x3),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.Capped(widgetstyle.ExtentHalf),
			widgetstyle.CenterSelf(),
		).
		Part(widget.Part("list"),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(cardInset),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.HideOverflow(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Fill(),
		).
		Part(widget.Part("more-btn"),
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.KeepSize(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("no-more-text"),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.RevealedBy(widget.Open),
		).
		// Bare, not Inset, on a phone: the grey card + border of fields/list
		// adds nothing over the panel's own page surface, and the list is
		// where the user first wants whitespace to breathe. Bare strips
		// background and border without touching the text color — Subtle
		// would also fix the grey but would silently mute inherited text,
		// which is a different statement than "this is not a card".
		// The rows (targetlist, white Page) and the inputs (fieldset, framed
		// Panel) each declare their own surfaces, so nothing loses contrast.
		On(css.Mobile, widget.Part("fields"),
			widgetstyle.As(widgetstyle.Bare),
		).
		On(css.Mobile, widget.Part("list"),
			widgetstyle.As(widgetstyle.Bare),
		).
		// cardInset even on mobile: fields and list keep the same pad between
		// the panel border and the content on every breakpoint, because the
		// list no longer has to buy space for the ⋮ menu in the sliver
		// TwoCardStrip(Most) leaves visible of it — the ⋮ is unreachable from
		// the sliver now (see targetlist/css.go's PartList comment), so the
		// indent budget is simply the form's: the card 4 + cardInset 4 +
		// targetlist's own 8 = 16px on both columns. The old flush was a
		// deliberate mobile exception to cardInset's promise; it is retired
		// with the premise that justified it.
		//
		// FloatingChrome(EdgeBottom, IconMd, Space4): the footer row floats over
		// content this Part contains — platformd docks the aside-footer band
		// to THIS panel's corner. The icons (IconMd, matching every footer
		// icon's own size) plus the docked gap, doubled,
		// is the footprint the scroller must clear. This Part is not itself what scrolls — targetlist's
		// own Fill()+Scroll() two levels in is — but --floating-bottom is an
		// inherited custom property, so it reaches that descendant without
		// either package knowing the other's class name. Whoever changes the
		// footer icons' size or the slot's docked gap must update this call to
		// match; nothing enforces the two staying in sync beyond that they are
		// three lines apart.
		On(css.Mobile, widget.Part("list"),
			widgetstyle.Pad(cardInset),
			widgetstyle.FloatingChrome(widgetstyle.EdgeBottom, widgetstyle.IconMd, widgetstyle.Space4),
		).
		// third of the width (the split's `.pd__cards-split > *` grow beats this sheet's
		// KeepSize across sheets). Pinning it fixed to the viewport corner takes
		// it out of the flow entirely; it is 0x0 while the modal is closed, and
		// the modal's own Backdrop(Viewport) covers the screen when it opens.
		Part(widget.Part("delconfirm-mount"),
			widgetstyle.Docked(widgetstyle.Viewport, widgetstyle.EdgeTop, widgetstyle.SideStart, widgetstyle.SpaceNone),
		).
		// Space2: the same step modaldialog's panel puts between its header and
		// its body, so title→question and question→buttons read as one rhythm.
		Part(widget.Part("delconfirm-body"),
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(widget.Part("delconfirm-actions"),
			widgetstyle.Row(widgetstyle.Space1),
		).
		// Button(), not a hand-composed As+Round+Pad: these two were the last
		// place in this sheet that spelled a button out by hand, and they drifted
		// exactly the way Button's doc warns about — RadiusSm and Space1 where
		// every other button in the app uses the surface's own radius and the
		// control box, so the confirm modal read as if it came from a different
		// product. Panel also dragged an outline in (it is a panel surface, and
		// panels carry a border); Secondary is the same fill with no border,
		// which is what a button wants. Danger keeps the destructive colour and
		// now gets the press/focus treatment derived from it instead of none.
		Part(widget.Part("delconfirm-btn"),
			widgetstyle.Button(widgetstyle.Secondary),
		).
		Part(widget.Part("delconfirm-btn-danger"),
			widgetstyle.Button(widgetstyle.Danger),
		).
		// Filter above, actions below, inside the aside's controls band (which
		// keeps its size — so the list below keeps its Fill).
		Part(widget.Part("control-stack"),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		// One text button per view.Action. Row already wraps when the buttons do
		// not fit (there is no separate Wrap option).
		Part(widget.Part("action-bar"),
			widgetstyle.Row(widgetstyle.Space1),
		).
		// The same Secondary button the confirmation dialogs use: an action is a
		// command, not the footer's Primary create/delete bar.
		Part(widget.Part("action-bar-btn"),
			widgetstyle.Button(widgetstyle.Secondary),
		).
		// The open record's place and the buttons that move it (manual_order.go), over its form.
		Part(widget.Part("ordered"),
			widgetstyle.Stack(formGap),
		).
		Part(widget.Part("order"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("order-place"),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Grow(),
		).
		Part(widget.Part("order-btn"),
			widgetstyle.Button(widgetstyle.Secondary),
		).
		// Chosen-record detail, optional widget form and action buttons (chosen.go).
		Part(widget.Part("chosen-detail"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("chosen-field"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(widget.Part("chosen-label"),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(widget.Part("chosen-value"),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(widget.Part("chosen-form"),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("chosen-actions"),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, formGap),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("chosen-action-btn"),
			widgetstyle.Button(widgetstyle.Primary),
		).
		When(widget.Busy, widget.Part("chosen-action-btn"), widgetstyle.Pulse()). // its operation is running
		// Floating SideDrawer (floating.go): the list or the form, one at a time. Each keeps its natural height: the
		// drawer's body is the one scroller, and what stays in sight is in the drawer's top.
		Part(widget.Part("floating"),
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-pane"),
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.ScrollClear(widgetstyle.Space3), // brought to the top, it keeps the air the drawer's body gives it
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-list"),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-form"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-note"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-foot"),
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-add"),
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("floating-top"),
			widgetstyle.Stack(widgetstyle.Space3),
		).
		// The open record wears the colour its row had in the list: the row became the title.
		Part(widget.Part("floating-open"),
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.OneLine(),
			widgetstyle.As(widgetstyle.Accent),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(widget.Part("floating-back"),
			widgetstyle.Button(widgetstyle.Field),
			widgetstyle.KeepSize(),
		).
		Part(widget.Part("floating-name"),
			widgetstyle.Truncate(),
			widgetstyle.Grow(),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		)
	// The footer fills the chassis band it is drawn in.
	return crudfooterbuildassets.Apply(s).Part(crudfooter.PartFooter, widgetstyle.Fill())
}

// RenderCSS implements the visual contract for crudview using the style DSL.
func RenderCSS() *css.Stylesheet {
	return RenderSheet().Stylesheet()
}
