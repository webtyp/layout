package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/layout/landing"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

const (
	partHeader        = widget.Part("header")
	partSection       = widget.Part("section")
	partFooter        = widget.Part("footer")
	partSplit         = widget.Part("split")
	partCards         = widget.Part("cards")
	partForm          = widget.Part("form")
	partHours         = widget.Part("hours")
	partMap           = widget.Part("map")
	partTitle         = widget.Part("title")
	partCardTitle     = widget.Part("card-title")
	partSubtitle      = widget.Part("subtitle")
	partBody          = widget.Part("body")
	partMedia         = widget.Part("media")
	partGrid          = widget.Part("grid")
	partGridCompact   = widget.Part("grid-compact")
	partSectionTinted = widget.Part("section-tinted")
	partBadge         = widget.Part("badge")
	partBrand         = widget.Part("brand")
	partBrandTagline  = widget.Part("brand-tagline")
	partFooterNav     = widget.Part("footer-nav")
	partFooterLink    = widget.Part("footer-link")
	partCardIcon      = widget.Part("card-icon")
	partCardHead      = widget.Part("card-head")
	partPerson        = widget.Part("person")
	partAvatar        = widget.Part("avatar")
	partPersonName    = widget.Part("person-name")
	partPersonRole    = widget.Part("person-role")
	partRoster        = widget.Part("roster")
	partContact       = widget.Part("contact")
	partContactItem   = widget.Part("contact-item")
	partContactIcon   = widget.Part("contact-icon")
	partSchedule      = widget.Part("schedule")
	partScheduleRow   = widget.Part("schedule-row")
	partScheduleDays  = widget.Part("schedule-days")
	partScheduleHours = widget.Part("schedule-hours")
	partLead          = widget.Part("lead")
	partHoursGrid     = widget.Part("hours-grid")
	partFooterBody    = widget.Part("footer-body")
	partFooterContact = widget.Part("footer-contact")
	partEdit          = widget.Part("edit")
	partEditIcon      = widget.Part("edit-icon")
	partEditFrame     = widget.Part("edit-frame")
)

// sectionBand is the rhythm every content band shares, plain or tinted.
//
// Anchor(): a section can hold an arbitrary component — herobanner, among
// others — that uses Backdrop(Parent) to go full-bleed. Backdrop resolves
// against the nearest POSITIONED ancestor; without Anchor() here, that search
// finds nothing between the section and the viewport, so the "full-bleed hero"
// covers the ENTIRE page — header included — instead of just its own section.
// landing is the one composing arbitrary parts into a section, so it owns
// establishing that positioning context; the embedded component can't know it.
func sectionBand(extra ...widgetstyle.Option) []widgetstyle.Option {
	return append([]widgetstyle.Option{
		widgetstyle.Stack(widgetstyle.Space6),
		widgetstyle.Pad(widgetstyle.Space12),
		widgetstyle.KeepSize(),
		widgetstyle.Anchor(),
		// Reached from the sticky menu, the section stops below the bar instead of under it: the bar is two rows high
		// where the menu does not fit beside the brand.
		widgetstyle.ScrollClear(widgetstyle.Space12, widgetstyle.Space12, widgetstyle.Space6),
	}, extra...)
}

// RenderSheet returns the style Sheet containing the rules for landing.
func RenderSheet() *widgetstyle.Sheet {
	return widgetstyle.For(&landing.Page{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FillAndGrow(),
			widgetstyle.As(widgetstyle.Secondary),
			// A menu link glides to its section instead of cutting to it.
			widgetstyle.SmoothScroll(),
		).
		Part(partHeader,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.KeepSize(),
		).
		// The band: one padded, stacked strip per section. Everything below it
		// arranges content inside that strip and never re-pads it. Space12:
		// generous air between sections is what separates a designed page from
		// a stack of boxes.
		Part(partSection, sectionBand()...).
		Part(partSectionTinted, sectionBand(widgetstyle.As(widgetstyle.Page))...).
		On(css.Mobile, partSection,
			widgetstyle.Pad(widgetstyle.Space6),
		).
		On(css.Mobile, partSectionTinted,
			widgetstyle.Pad(widgetstyle.Space6),
		).
		Part(partFooter,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space8),
			widgetstyle.KeepSize(),
			widgetstyle.CenterContent(),
			widgetstyle.TextCenter(),
			widgetstyle.As(widgetstyle.Inverse),
		).
		Part(partFooterBody,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.CenterContent(),
		).
		Part(partFooterContact,
			widgetstyle.Row(widgetstyle.Space6),
			widgetstyle.CenterContent(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(partFooterNav,
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.CenterContent(),
		).
		Part(partFooterLink,
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		// Two children (text + image): two columns at most.
		Part(partSplit,
			widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space6),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.Raise(widgetstyle.Raised),
			widgetstyle.AppearOnScroll(),
		).
		On(css.Mobile, partSplit,
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Part(partCards,
			widgetstyle.Stack(widgetstyle.Space6),
		).
		Part(partForm,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partHours,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.Raise(widgetstyle.Raised),
			widgetstyle.AppearOnScroll(),
		).
		On(css.Mobile, partHours,
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Part(partMap,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		// Section titles and cards rise into place as they enter the screen.
		Part(partTitle,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.AppearOnScroll(),
		).
		Part(partCardTitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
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
			widgetstyle.Round(widgetstyle.RadiusLg),
		).
		// Four: what fits a 1440px viewport at ColumnMedium, kept as the cap.
		Part(partGrid,
			widgetstyle.Grid(4, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		Part(partGridCompact,
			widgetstyle.Grid(4, widgetstyle.ColumnNarrow, widgetstyle.Space4),
		).
		Part(partBadge,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
			widgetstyle.Glyph(widgetstyle.Primary),
		).
		Part(partBrand,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		// The second name the place is known by, under the brand in the footer.
		Part(partBrandTagline,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightRegular),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		// The sentence under a section title: what the section is, in the subdued voice.
		Part(partLead,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.AppearOnScroll(),
		).
		// A card's own drawing sits in a round chip of the brand tint above its title, so a grid of specialties
		// reads by shape before it reads by word. The row keeps the chip its own size inside the card's column.
		Part(partCardHead,
			widgetstyle.Row(widgetstyle.SpaceNone),
		).
		Part(partCardIcon,
			widgetstyle.IconCap(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Highlight),
			widgetstyle.KeepSize(),
		).
		// The team: a roster of compact rows — avatar, name, role — that lift under the pointer like the cards do.
		Part(partRoster,
			widgetstyle.Grid(4, widgetstyle.ColumnMedium, widgetstyle.Space3),
		).
		Part(partPerson,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Raise(widgetstyle.Raised),
			widgetstyle.SurfaceMotion(),
			widgetstyle.AppearOnScroll(),
		).
		Cue(widget.Hover, partPerson,
			widgetstyle.Lift(),
			widgetstyle.Raise(widgetstyle.Popover),
		).
		Part(partAvatar,
			widgetstyle.IconCap(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.HideOverflow(),
			widgetstyle.KeepSize(),
		).
		Part(partPersonName,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(partPersonRole,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		// Hours: the contact column beside the timetable; either one alone fills the band.
		Part(partHoursGrid,
			widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space8),
		).
		Part(partContact,
			widgetstyle.Stack(widgetstyle.Space4),
		).
		Part(partContactItem,
			widgetstyle.Row(widgetstyle.Space3),
		).
		Part(partContactIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Glyph(widgetstyle.Primary),
			widgetstyle.KeepSize(),
		).
		// The timetable: one row per day, the day at the start and its hours at the end, a hairline between rows —
		// the eye runs down two straight columns instead of a ragged list of "day: hours".
		Part(partSchedule,
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(partScheduleRow,
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
			widgetstyle.DividerBelow(),
		).
		Part(partScheduleDays,
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(partScheduleHours,
			widgetstyle.PushEnd(),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		// The editor's own marks: a frame over the section being edited and a pencil in its corner.
		Part(partEdit,
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space3),
			widgetstyle.Button(widgetstyle.Editing),
			widgetstyle.IconCap(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.KeepSize(),
		).
		Part(partEditIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(partEditFrame,
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.PassThrough(),
		).
		When(widget.Current, partEditFrame, widgetstyle.As(widgetstyle.EditingOutline)).
		// A draft (Section.AsDraft) that is not being edited.
		When(widget.Hidden, partSection, widgetstyle.Hide()).
		When(widget.Hidden, partSectionTinted, widgetstyle.Hide())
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
