package landing

import (
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/icons/pencil"
	"webtyp.com/image"
	"webtyp.com/widget"

	"webtyp.com/components/contentcard"
	"webtyp.com/components/herobanner"
	"webtyp.com/components/infobar"
	"webtyp.com/components/sitenav"
	"webtyp.com/components/statgrid"
)

const NameLanding = widget.Name("landing")

const (
	// SizesSplit: Split tiene dos hijos y auto-fit colapsa las pistas
	// vacias, asi que nunca pasa de dos columnas. El quiebre sale de
	// --column-medium (20rem = 320px) + gap (1rem = 16px) + el padding de
	// la seccion (1.5rem = 24px por lado): dos pistas entran a partir de 704px.
	// Nota: este valor se deriva de los tokens de webtyp/css (--column-medium,
	// --space-4, --space-6). Si esos tokens cambian en css.go, este valor debe actualizarse.
	SizesSplit = "(max-width: 703px) 100vw, 50vw"

	// SizesCard: la grilla es intrinseca (auto-fit + minmax), no tiene
	// media queries. Suma una columna cada vez que entra otra pista de
	// 320px mas su gap de 16px (y 48px de padding de seccion): 704, 1040 y 1376px.
	// Nota: este valor se deriva de los tokens de webtyp/css (--column-medium,
	// --space-4, --space-6). Si esos tokens cambian en css.go, este valor debe actualizarse.
	SizesCard = "(max-width: 703px) 100vw, (max-width: 1039px) 50vw, (max-width: 1375px) 33vw, 25vw"
)

// The band (<header>/<section>/<footer>) owns the outer rhythm — padding and
// vertical stacking. The parts below it own only their internal arrangement, so
// no element ever carries the band class twice.
var (
	clsLanding = NameLanding.Root()

	partHeader    = widget.Part("header")
	partSection   = widget.Part("section")
	partFooter    = widget.Part("footer")
	partSplit     = widget.Part("split")
	partCards     = widget.Part("cards")
	partForm      = widget.Part("form")
	partHours     = widget.Part("hours")
	partMap       = widget.Part("map")
	partTitle     = widget.Part("title")
	partCardTitle = widget.Part("card-title")
	partSubtitle  = widget.Part("subtitle")
	partBody      = widget.Part("body")
	partMedia     = widget.Part("media")
	partGrid      = widget.Part("grid")
	// partGridCompact: a grid of text-only cards (a team without photos) packs
	// narrower columns, so five names read as a roster instead of five
	// full-width slabs.
	partGridCompact = widget.Part("grid-compact")
	// partSectionTinted: every other content band after the hero, on the page
	// surface instead of the secondary one, so the eye sees where one section
	// ends and the next begins.
	partSectionTinted = widget.Part("section-tinted")
	partBadge         = widget.Part("badge")
	partBrand         = widget.Part("brand")
	partBrandTagline  = widget.Part("brand-tagline")
	partFooterNav     = widget.Part("footer-nav")
	partFooterLink    = widget.Part("footer-link")
	// partCardIcon: the round chip a card's own drawing sits in (a specialty's icon), above its title.
	partCardIcon = widget.Part("card-icon")
	partCardHead = widget.Part("card-head")
	// partPerson, partAvatar, partPersonName, partPersonRole: one member of a Team section — a round avatar (photo or
	// initials) beside the name and role.
	partPerson     = widget.Part("person")
	partAvatar     = widget.Part("avatar")
	partPersonName = widget.Part("person-name")
	partPersonRole = widget.Part("person-role")
	partRoster     = widget.Part("roster")
	// partContact, partContactItem, partContactIcon: the contact column of an Hours section, one row per way in.
	partContact     = widget.Part("contact")
	partContactItem = widget.Part("contact-item")
	partContactIcon = widget.Part("contact-icon")
	// partSchedule, partScheduleRow, partScheduleDays, partScheduleHours: the opening hours as a two-column table, the
	// days at the start edge and the hours at the end edge of the same row.
	partSchedule      = widget.Part("schedule")
	partScheduleRow   = widget.Part("schedule-row")
	partScheduleDays  = widget.Part("schedule-days")
	partScheduleHours = widget.Part("schedule-hours")
	partLead          = widget.Part("lead")
	partHoursGrid     = widget.Part("hours-grid")
	partFooterBody    = widget.Part("footer-body")
	partFooterContact = widget.Part("footer-contact")
	// partEdit, partEditIcon, partEditFrame: the pencil of a section shown in an editor (Section.OnEdit) and the frame
	// drawn over the one being edited.
	partEdit      = widget.Part("edit")
	partEditIcon  = widget.Part("edit-icon")
	partEditFrame = widget.Part("edit-frame")

	clsEdit          = NameLanding.Class(partEdit)
	clsEditIcon      = NameLanding.Class(partEditIcon)
	clsEditFrame     = NameLanding.Class(partEditFrame)
	clsHeader        = NameLanding.Class(partHeader)
	clsSection       = NameLanding.Class(partSection)
	clsFooter        = NameLanding.Class(partFooter)
	clsSplit         = NameLanding.Class(partSplit)
	clsCards         = NameLanding.Class(partCards)
	clsForm          = NameLanding.Class(partForm)
	clsHours         = NameLanding.Class(partHours)
	clsMap           = NameLanding.Class(partMap)
	clsTitle         = NameLanding.Class(partTitle)
	clsCardTitle     = NameLanding.Class(partCardTitle)
	clsSubtitle      = NameLanding.Class(partSubtitle)
	clsBody          = NameLanding.Class(partBody)
	clsMedia         = NameLanding.Class(partMedia)
	clsGrid          = NameLanding.Class(partGrid)
	clsGridCompact   = NameLanding.Class(partGridCompact)
	clsSectionTinted = NameLanding.Class(partSectionTinted)
	clsBadge         = NameLanding.Class(partBadge)
	clsBrand         = NameLanding.Class(partBrand)
	clsBrandTagline  = NameLanding.Class(partBrandTagline)
	clsFooterNav     = NameLanding.Class(partFooterNav)
	clsFooterLink    = NameLanding.Class(partFooterLink)
	clsCardIcon      = NameLanding.Class(partCardIcon)
	clsCardHead      = NameLanding.Class(partCardHead)
	clsPerson        = NameLanding.Class(partPerson)
	clsAvatar        = NameLanding.Class(partAvatar)
	clsPersonName    = NameLanding.Class(partPersonName)
	clsPersonRole    = NameLanding.Class(partPersonRole)
	clsRoster        = NameLanding.Class(partRoster)
	clsContact       = NameLanding.Class(partContact)
	clsContactItem   = NameLanding.Class(partContactItem)
	clsContactIcon   = NameLanding.Class(partContactIcon)
	clsSchedule      = NameLanding.Class(partSchedule)
	clsScheduleRow   = NameLanding.Class(partScheduleRow)
	clsScheduleDays  = NameLanding.Class(partScheduleDays)
	clsScheduleHours = NameLanding.Class(partScheduleHours)
	clsLead          = NameLanding.Class(partLead)
	clsHoursGrid     = NameLanding.Class(partHoursGrid)
	clsFooterBody    = NameLanding.Class(partFooterBody)
	clsFooterContact = NameLanding.Class(partFooterContact)
)

// Brand defines the site identity parameters for headers and footers.
type Brand struct {
	Name string
	// Tagline is another name the place is known by, drawn under the brand in the header.
	Tagline        string
	WideLogoSrc    string
	CompactLogoSrc string
	LogoAlt        string
	Href           string
}

// Link represents a site navigation link entry.
type Link struct {
	Label  string
	Href   string
	Active bool
}

// Contact holds business contact information.
type Contact struct {
	Phone   string
	Email   string
	Address string
	Hours   string
}

// Schedule holds operational time intervals for a range of days.
type Schedule struct {
	Days  string
	Hours string
	// Shown limits the row to some days (a holiday, only as it comes); the zero value shows it always. The page's
	// script reads it (buildassets.RenderJS), as it does with a Notice.
	Shown Period
}

// Card defines a content item used in card grid sections.
type Card struct {
	Title       string
	Description string
	Image       string
	Href        string
	Badge       string

	// Icon is the address of a small drawing shown in a round chip above the title — a specialty's own icon. It is
	// drawn as an <img>, so an SVG there never runs anything; a data: URL is accepted.
	Icon string

	// LinkLabel is what the footer link reads. It defaults to Title, which
	// is the shape a card catalogue usually wants — but a card whose heading
	// is already the first thing in the box then repeats itself two lines
	// later ("Medicina General … Medicina General"), which reads as a
	// templating slip rather than as a call to action.
	LinkLabel string
}

// Person is one member of a Team section. Photo is optional: without one the avatar shows the initials of Name.
type Person struct {
	Name  string
	Role  string
	Photo string
}

// Stat represents a numerical metric and its descriptive label.
type Stat struct {
	Value string
	Label string
}

// Slide represents a hero gallery slide. It carries only the image because
// that is all herobanner renders today: a caption field here would be accepted
// and silently dropped. Captions are added when herobanner grows them upstream.
type Slide struct {
	Image string
	Alt   string // what the photo shows; the hero reads the first one for its whole set
}

// SubPage represents a detail page in a multi-page site.
type SubPage struct {
	Path      string
	Doc       html.DocumentOptions
	Sections  []*Section
	Component dom.Component
}

// sectionKind selects the band element and class a section renders into.
type sectionKind string

const (
	kindChrome  sectionKind = "chrome" // infobar and header: top strips, no band padding
	kindContent sectionKind = "content"
	kindFooter  sectionKind = "footer"
)

// Section is an explicit page section with optional navigation anchor ID.
// It is built by the section functions (Hero, Split, Cards, …); the only thing
// a consumer does with one is chain .At(id).
//
// A section holds a builder, not an element: header and footer sections are
// rendered once per page of a multi-page site, and a dom element has exactly
// one parent — sharing it across pages panics.
type Section struct {
	id    string
	kind  sectionKind
	build func(brand Brand) dom.Component
	edit  *sectionEdit
	draft bool         // AsDraft
	drawn *dom.Element // the band Render drew, for Reveal
	// bare renders the component straight into the page column, without a
	// band around it. The site header needs it: StickyGlass pins an element
	// only inside its own parent, and a band exactly as tall as the bar would
	// give it nowhere to stick.
	bare bool
}

// At sets the navigation anchor ID explicitly for this section.
func (s *Section) At(id string) *Section {
	s.id = id
	return s
}

// sectionEdit is what OnEdit declares for a section.
type sectionEdit struct {
	label  string
	chosen func() bool
	open   func()
}

// OnEdit lets an app that shows the page in its editor choose the section by pressing it: open runs on every press, and
// a link inside does not leave the page being edited. The page looks as its visitors see it, with no mark of the
// editor, except on the section chosen says is being edited (a signal read inside keeps it up to date): that one is
// framed and carries a pencil named by label ("Edit: Our story").
//
//	landing.Split("Our story", "", text).OnEdit("Edit: Our story", isChosen, openEditor)
func (s *Section) OnEdit(label string, chosen func() bool, open func()) *Section {
	s.edit = &sectionEdit{label: label, chosen: chosen, open: open}
	return s
}

// AsDraft marks a section the published page does not carry yet: the editor shows it, in its place, only while it is
// the one being edited. Call it after OnEdit.
func (s *Section) AsDraft() *Section {
	s.draft = true
	return s
}

// Reveal scrolls the page to the section. It does nothing before the page is on screen.
func (s *Section) Reveal() {
	if s.drawn == nil {
		return
	}
	if ref, ok := s.drawn.Ref(); ok {
		ref.ScrollToTop()
	}
}

// InfoBar wraps infobar.InfoBar component into a page section.
func InfoBar(contact Contact) *Section {
	items := contactItems(contact)

	// Components are embedded through Render(): a component handed to Child()
	// as itself serializes from its zero embedded Element — an empty <></>.
	return &Section{
		kind: kindChrome,
		build: func(Brand) dom.Component {
			return (&infobar.InfoBar{Items: items}).Render()
		},
	}
}

// Header wraps sitenav.SiteNav component into a header navigation section.
func Header(menu ...Link) *Section {
	var navItems []sitenav.NavItem
	for _, m := range menu {
		navItems = append(navItems, sitenav.NavItem{
			Label:  m.Label,
			Href:   m.Href,
			Active: m.Active,
		})
	}

	return &Section{
		kind: kindChrome,
		bare: true,
		build: func(brand Brand) dom.Component {
			return (&sitenav.SiteNav{
				Links:          navItems,
				WideLogoSrc:    brand.WideLogoSrc,
				CompactLogoSrc: brand.CompactLogoSrc,
				LogoAlt:        brand.LogoAlt,
				Tagline:        brand.Tagline,
			}).Render()
		},
	}
}

// Hero wraps herobanner.HeroBanner into a hero section. ctas is a slice, not a
// variadic tail, because slides already occupies that position — and a hero
// carries more than one call to action often enough to be the normal case, not
// an exception: "see what we offer" next to "join us" is the shape of nearly
// every landing page. Pass nil for a hero with no buttons.
func Hero(title, subtitle string, ctas []Link, slides ...Slide) *Section {
	var images []string
	alt := ""
	for _, slide := range slides {
		if slide.Image != "" {
			images = append(images, slide.Image)
			if alt == "" {
				alt = slide.Alt
			}
		}
	}

	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			var actions []dom.Component
			for i, cta := range ctas {
				if cta.Label == "" && cta.Href == "" {
					continue
				}
				if i == 0 {
					actions = append(actions, herobanner.PrimaryAction(cta.Label, cta.Href))
				} else {
					actions = append(actions, herobanner.SecondaryAction(cta.Label, cta.Href))
				}
			}
			return (&herobanner.HeroBanner{
				Title:    title,
				Subtitle: subtitle,
				Images:   images,
				ImageAlt: alt,
				Actions:  actions,
			}).Render()
		},
	}
}

// Split creates a two-column story/content section with title, image, and plain-text paragraphs.
func Split(title string, imageSrc string, paragraphs ...string) *Section {
	blocks := make([]*dom.Element, 0, len(paragraphs))
	for _, p := range paragraphs {
		if p != "" {
			blocks = append(blocks, html.P().Text(p))
		}
	}
	return SplitLed(title, "", imageSrc, blocks...)
}

// SplitLed is Split with a lead sentence under the title and rich block elements (e.g. from webtyp/markdowntext).
func SplitLed(title, lead, imageSrc string, blocks ...*dom.Element) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsSplit.AsAttr())

			content := html.Div().Set(clsBody.AsAttr())
			titled(content, title, lead)
			for _, b := range blocks {
				if b != nil {
					content.Child(b)
				}
			}
			container.Child(content)

			if imageSrc != "" {
				media := html.Div().Set(clsMedia.AsAttr())
				media.Child(image.Responsive(imageSrc, title).Sizes(SizesSplit).Lazy().AsElement())
				container.Child(media)
			}
			return container
		},
	}
}

// Cards wraps contentcard.ContentCard instances in a responsive card grid section.
func Cards(title string, cards ...Card) *Section {
	return CardsLed(title, "", cards...)
}

// CardsLed is Cards with a lead: one sentence under the title that says what the cards are.
func CardsLed(title, lead string, cards ...Card) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsCards.AsAttr())
			titled(container, title, lead)

			gridCls := clsGridCompact
			for _, c := range cards {
				if c.Image != "" {
					gridCls = clsGrid
					break
				}
			}
			grid := html.Div().Set(gridCls.AsAttr())
			for _, c := range cards {
				var head dom.Component
				if c.Image != "" {
					head = image.Responsive(c.Image, c.Title).Sizes(SizesCard).Lazy().AsElement()
				}

				body := html.Div().Set(clsBody.AsAttr())
				if c.Badge != "" {
					body.Child(html.Span().Set(clsBadge.AsAttr()).Text(c.Badge))
				}
				if c.Icon != "" {
					// The chip sits in a row of its own: a flex row never stretches it across the card the way the
					// card's column would.
					body.Child(html.Div().Set(clsCardHead.AsAttr()).
						Child(html.Span().Set(clsCardIcon.AsAttr()).
							Child(dom.NewElement("img").Attr("src", c.Icon).Attr("alt", "").Attr("width", "24").Attr("height", "24"))))
				}
				if c.Title != "" {
					body.Child(html.H3().Set(clsCardTitle.AsAttr()).Text(c.Title))
				}
				if c.Description != "" {
					body.Child(html.P().Text(c.Description))
				}

				var foot dom.Component
				if c.Href != "" {
					label := c.LinkLabel
					if label == "" {
						label = c.Title
					}
					foot = html.A(c.Href).Text(label)
				}

				grid.Child((&contentcard.ContentCard{
					Header: head,
					Body:   body,
					Footer: foot,
				}).Render())
			}
			container.Child(grid)
			return container
		},
	}
}

// titled adds a section's heading and, when there is one, its lead sentence.
func titled(container *dom.Element, title, lead string) {
	if title != "" {
		container.Child(html.H2().Set(clsTitle.AsAttr()).Text(title))
	}
	if lead != "" {
		container.Child(html.P().Set(clsLead.AsAttr()).Text(lead))
	}
}

// Team draws the people of an organization as a roster: a round avatar — the photo, or the initials of the name —
// beside the name and the role. Names are shown as given: format them for display before (input.FormatName).
func Team(title, lead string, people ...Person) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsCards.AsAttr())
			titled(container, title, lead)
			roster := html.Ul().Set(clsRoster.AsAttr())
			for _, p := range people {
				avatar := html.Span().Set(clsAvatar.AsAttr())
				if p.Photo != "" {
					avatar.Child(dom.NewElement("img").Attr("src", p.Photo).Attr("alt", "").Attr("loading", "lazy"))
				} else {
					avatar.Attr("aria-hidden", "true").Text(Initials(p.Name))
				}
				text := html.Div().Set(clsBody.AsAttr())
				text.Child(html.P().Set(clsPersonName.AsAttr()).Text(p.Name))
				if p.Role != "" {
					text.Child(html.P().Set(clsPersonRole.AsAttr()).Text(p.Role))
				}
				roster.Child(html.Li().Set(clsPerson.AsAttr()).Child(avatar).Child(text))
			}
			container.Child(roster)
			return container
		},
	}
}

// Initials is what an avatar without a photo shows: the first letter of the first two words of name that are not a
// title ("Dr.", "Dra."), upper-cased. "dr. luis nunez" → "LN".
func Initials(name string) string {
	var out []rune
	word := []rune{}
	flush := func() {
		if len(word) == 0 || len(out) == 2 {
			word = word[:0]
			return
		}
		if word[len(word)-1] == '.' { // a title or an abbreviation, not a name
			word = word[:0]
			return
		}
		out = append(out, upper(word[0]))
		word = word[:0]
	}
	for _, r := range name {
		if r == ' ' {
			flush()
			continue
		}
		word = append(word, r)
	}
	flush()
	return string(out)
}

// upper upper-cases one letter of the alphabets a name in Spanish uses, without the unicode tables in the bundle.
func upper(r rune) rune {
	switch {
	case r >= 'a' && r <= 'z':
		return r - 'a' + 'A'
	case r == 'á':
		return 'Á'
	case r == 'é':
		return 'É'
	case r == 'í':
		return 'Í'
	case r == 'ó':
		return 'Ó'
	case r == 'ú':
		return 'Ú'
	case r == 'ñ':
		return 'Ñ'
	}
	return r
}

// Stats wraps statgrid.StatGrid component into a metric grid section.
func Stats(stats ...Stat) *Section {
	var items []statgrid.StatItem
	for _, s := range stats {
		items = append(items, statgrid.StatItem{
			Value: s.Value,
			Label: s.Label,
		})
	}

	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			return (&statgrid.StatGrid{Items: items}).Render()
		},
	}
}

// Form creates a form section embedding intro text and form component. The form
// itself is a single element the consumer built, so this section belongs to one
// page — a form placed on two pages is the same element with two parents.
func Form(title string, intro string, formComp dom.Component) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsForm.AsAttr())
			if title != "" {
				container.Child(html.H2().Set(clsTitle.AsAttr()).Text(title))
			}
			if intro != "" {
				container.Child(html.P().Set(clsSubtitle.AsAttr()).Text(intro))
			}
			if formComp != nil {
				container.Child(formComp)
			}
			return container
		},
	}
}

// MapEmbed creates a map iframe embed section.
func MapEmbed(title string, mapURL string) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsMap.AsAttr())
			if title != "" {
				container.Child(html.H2().Set(clsTitle.AsAttr()).Text(title))
			}
			if mapURL != "" {
				container.Child(dom.NewElement("iframe").
					Attr("src", mapURL).
					Attr("loading", "lazy"))
			}
			return container
		},
	}
}

// Hours creates an operational hours and contact section: the ways to reach the place, each with its icon, beside
// the opening hours as a two-column table (days at the start, hours at the end of the same row). A column with
// nothing to show is left out, so hours alone fill the band instead of sitting beside an empty half.
func Hours(title string, contact Contact, schedules ...Schedule) *Section {
	return HoursLed(title, "", contact, schedules...)
}

// HoursLed is Hours with a lead sentence under the title.
func HoursLed(title, lead string, contact Contact, schedules ...Schedule) *Section {
	return &Section{
		kind: kindContent,
		build: func(Brand) dom.Component {
			container := html.Div().Set(clsHours.AsAttr())
			titled(container, title, lead)

			grid := html.Div().Set(clsHoursGrid.AsAttr())
			if items := contactItems(contact); len(items) > 0 {
				col := html.Ul().Set(clsContact.AsAttr())
				for _, it := range items {
					li := html.Li().Set(clsContactItem.AsAttr()).Child(it.Icon.Render(string(clsContactIcon)))
					if it.Href != "" {
						li.Child(html.A(it.Href).Text(it.Text))
					} else {
						li.Child(html.Span().Text(it.Text))
					}
					col.Child(li)
				}
				grid.Child(col)
			}

			if len(schedules) > 0 {
				table := dom.NewElement("dl").Set(clsSchedule.AsAttr())
				for _, s := range schedules {
					row := html.Div().Set(clsScheduleRow.AsAttr()).
						Child(dom.NewElement("dt").Set(clsScheduleDays.AsAttr()).Text(s.Days)).
						Child(dom.NewElement("dd").Set(clsScheduleHours.AsAttr()).Text(s.Hours))
					if s.Shown != (Period{}) {
						dated(row, s.Shown)
					}
					table.Child(row)
				}
				grid.Child(table)
			}

			container.Child(grid)
			return container
		},
	}
}

// telHref is the tel: link of a phone shown with spaces ("+56 9 3544 2203"): "+" and digits only.
func telHref(phone string) string {
	out := []byte("tel:")
	for i := 0; i < len(phone); i++ {
		if c := phone[i]; c == '+' || (c >= '0' && c <= '9') {
			out = append(out, c)
		}
	}
	return string(out)
}

// contactItems lists the ways to reach the place, in the order a visitor looks for them.
func contactItems(c Contact) []infobar.InfoItem {
	var items []infobar.InfoItem
	if c.Address != "" {
		items = append(items, infobar.InfoItem{Icon: infobar.IconPin, Text: c.Address})
	}
	if c.Phone != "" {
		items = append(items, infobar.InfoItem{Icon: infobar.IconPhone, Text: c.Phone, Href: telHref(c.Phone)})
	}
	if c.Email != "" {
		items = append(items, infobar.InfoItem{Icon: infobar.IconMail, Text: c.Email, Href: "mailto:" + c.Email})
	}
	if c.Hours != "" {
		items = append(items, infobar.InfoItem{Icon: infobar.IconClock, Text: c.Hours})
	}
	return items
}

// Footer creates a site footer section with navigation menu links. The brand
// line is added by the page, which is the only place that knows the Brand.
func Footer(menu ...Link) *Section {
	return FooterContact(Contact{}, menu...)
}

// FooterContact is Footer with the ways to reach the place under the brand line, so the bottom of the page answers
// "where and how" without scrolling back up.
func FooterContact(contact Contact, menu ...Link) *Section {
	return &Section{
		kind: kindFooter,
		build: func(Brand) dom.Component {
			wrap := html.Div().Set(clsFooterBody.AsAttr())
			if items := contactItems(contact); len(items) > 0 {
				row := html.Ul().Set(clsFooterContact.AsAttr())
				for _, it := range items {
					li := html.Li().Set(clsContactItem.AsAttr()).Child(it.Icon.Render(string(clsContactIcon)))
					if it.Href != "" {
						li.Child(html.A(it.Href).Text(it.Text))
					} else {
						li.Child(html.Span().Text(it.Text))
					}
					row.Child(li)
				}
				wrap.Child(row)
			}
			nav := html.Nav().Set(clsFooterNav.AsAttr())
			for _, item := range menu {
				a := html.A(item.Href).Set(clsFooterLink.AsAttr()).Text(item.Label)
				if item.Active {
					a.Attr("aria-current", "page")
				}
				nav.Child(a)
			}
			return wrap.Child(nav)
		},
	}
}

// Page is the landing layout root structure.
type Page struct {
	dom.Element
	Brand    Brand
	Sections []*Section
	Doc      html.DocumentOptions
	SubPages []SubPage

	board Board
}

// New constructs a landing Page root.
func New(brand Brand, sections ...*Section) *Page {
	return &Page{
		Brand:    brand,
		Sections: sections,
		Doc: html.DocumentOptions{
			Lang: "en",
		},
	}
}

// WidgetName implements widget.Widget.
func (p *Page) WidgetName() widget.Name { return NameLanding }

// WidgetKind implements widget.Widget.
func (p *Page) WidgetKind() widget.Kind { return widget.Region }

// WithSEO configures the root page head metadata.
func (p *Page) WithSEO(doc html.DocumentOptions) *Page {
	p.Doc = doc
	return p
}

// WithSubPages attaches additional pages for multi-page site output.
func (p *Page) WithSubPages(subpages ...SubPage) *Page {
	p.SubPages = append(p.SubPages, subpages...)
	return p
}

// AddSubPage adds a single detail subpage.
func (p *Page) AddSubPage(subpage SubPage) *Page {
	p.SubPages = append(p.SubPages, subpage)
	return p
}

// brandMark renders the site identity shown in the footer: the name, linked to
// Brand.Href when the site declares a home URL, and the tagline under it.
// Returns nil when unnamed.
func (p *Page) brandMark() *dom.Element {
	if p.Brand.Name == "" {
		return nil
	}
	mark := html.Div().Set(clsBrand.AsAttr())
	if p.Brand.Href != "" {
		mark.Child(html.A(p.Brand.Href).Text(p.Brand.Name))
	} else {
		mark.Child(html.Span().Text(p.Brand.Name))
	}
	if p.Brand.Tagline != "" {
		mark.Child(html.Span().Set(clsBrandTagline.AsAttr()).Text(p.Brand.Tagline))
	}
	return mark
}

// Render compiles the Page DOM structure.
func (p *Page) Render() *dom.Element {
	root := html.Div().Set(clsLanding.AsAttr())
	noticeLine, noticeWindow := p.board.draw()
	if noticeLine != nil {
		root.Child(noticeLine)
	}

	contentIndex := 0
	for _, s := range p.Sections {
		if s == nil {
			continue
		}

		var content dom.Component
		if s.build != nil {
			content = s.build(p.Brand)
		}

		if s.bare {
			if content != nil {
				root.Child(content)
			}
			continue
		}

		// The band owns the rhythm; the section content owns its own class, so
		// the same class never lands twice on nested elements. Chrome bands
		// stay a div because infobar and sitenav bring their own <header>.
		cls, tag := clsSection, "section"
		if s.kind == kindContent {
			// The first content band is the hero and is covered by its photo;
			// tinting starts with the one after it and alternates.
			if contentIndex%2 == 1 {
				cls = clsSectionTinted
			}
			if !s.draft { // the bands around a draft alternate as they do once published
				contentIndex++
			}
		}
		switch s.kind {
		case kindChrome:
			cls, tag = clsHeader, "div"
		case kindFooter:
			cls, tag = clsFooter, "footer"
		}

		secEl := dom.NewElement(tag).Set(cls.AsAttr())
		if s.id != "" {
			secEl.Attr("id", s.id)
		}

		if s.kind == kindFooter {
			if brand := p.brandMark(); brand != nil {
				secEl.Child(brand)
			}
		}

		if content != nil {
			secEl.Child(content)
		}
		if edit := s.edit; edit != nil {
			// The frame goes after the content, or a full-bleed photo covers it. The pencil has no handler of its own:
			// its press reaches the section's.
			secEl.Child(
				html.Div().Set(clsEditFrame.AsAttr()).BindStateFunc(widget.Current, edit.chosen),
				dom.Show(dom.DeriveBool(edit.chosen), func() *dom.Element {
					return html.Button().Set(clsEdit.AsAttr()).
						Attr("type", "button").Attr("aria-label", edit.label).Attr("title", edit.label).
						Child(pencil.Ref.Render(string(clsEditIcon)))
				}),
			).OnClick(func(ev dom.Event) {
				ev.PreventDefault()
				edit.open()
			})
			if s.draft {
				secEl.BindStateFunc(widget.Hidden, func() bool { return !edit.chosen() })
			}
		}
		s.drawn = secEl
		root.Child(secEl)
	}
	if noticeWindow != nil {
		root.Child(noticeWindow)
	}

	return root
}

// String serializes the Page to HTML string.
func (p *Page) String() string {
	return p.Render().String()
}

// RenderPages implements html.PagesProvider for multi-page static site emission.
//
// sitec's extraction probes a producer by instantiating a zero-value &Page{}
// to discover the method; without this guard that probe would itself emit a
// homepage at "/", colliding with the real page's route.
func (p *Page) RenderPages() []html.Page {
	if p.Brand.Name == "" && len(p.SubPages) == 0 {
		return nil
	}

	var pages []html.Page

	homeDoc := p.Doc
	if homeDoc.Title == "" {
		homeDoc.Title = p.Brand.Name
	}

	homePage := html.Page{
		Path: "/",
		Doc:  homeDoc,
		Body: p.String(),
	}
	pages = append(pages, homePage)

	for _, sp := range p.SubPages {
		subPath := sp.Path
		if subPath == "" {
			subPath = "/"
		}
		body := p.renderSubPage(sp)
		pages = append(pages, html.Page{
			Path: subPath,
			Doc:  sp.Doc,
			Body: body,
		})
	}

	// Two pages sharing a Title or a Description is the most common way to lose
	// per-page ranking, so it fails loudly at emission time. Compared pairwise
	// on the slice: a map would ship map machinery into the wasm binary for a
	// handful of pages.
	for i, page := range pages {
		for _, prev := range pages[:i] {
			if page.Doc.Title != "" && page.Doc.Title == prev.Doc.Title {
				panic("landing: duplicate page Title '" + page.Doc.Title + "' found on paths '" + prev.Path + "' and '" + page.Path + "'")
			}
			if page.Doc.Description != "" && page.Doc.Description == prev.Doc.Description {
				panic("landing: duplicate page Description '" + page.Doc.Description + "' found on paths '" + prev.Path + "' and '" + page.Path + "'")
			}
		}
	}

	return pages
}

// renderSubPage wraps the detail page content in the same chrome as the home
// page — a detail page that loses the header and footer is a different site.
func (p *Page) renderSubPage(sp SubPage) string {
	var body []*Section
	body = append(body, sp.Sections...)
	if sp.Component != nil {
		body = append(body, &Section{
			kind:  kindContent,
			build: func(Brand) dom.Component { return sp.Component },
		})
	}
	if len(body) == 0 {
		return ""
	}

	var subSections []*Section
	for _, s := range p.Sections {
		if s != nil && s.kind == kindChrome {
			subSections = append(subSections, s)
		}
	}
	subSections = append(subSections, body...)
	for _, s := range p.Sections {
		if s != nil && s.kind == kindFooter {
			subSections = append(subSections, s)
		}
	}

	return New(p.Brand, subSections...).String()
}
