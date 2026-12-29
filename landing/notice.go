package landing

import (
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/image"
	"webtyp.com/widget"
)

var (
	partNoticeWindow  = widget.Part("notice-window")  // the wash over the page
	partNoticePreview = widget.Part("notice-preview") // the same panel in the flow of an editor
	partNoticePanel   = widget.Part("notice-panel")
	partNoticeList    = widget.Part("notice-list")
	partNotice        = widget.Part("notice")
	partNoticeHead    = widget.Part("notice-head") // the day, over the colours of the site
	partNoticeEyebrow = widget.Part("notice-eyebrow")
	partNoticeDate    = widget.Part("notice-date")
	partNoticeDay     = widget.Part("notice-day")
	partNoticeWhen    = widget.Part("notice-when")
	partNoticeImage   = widget.Part("notice-image")
	partNoticeBody    = widget.Part("notice-body")
	partNoticeTitle   = widget.Part("notice-title")
	partNoticeText    = widget.Part("notice-text")
	partNoticeFoot    = widget.Part("notice-foot")
	partNoticeAccept  = widget.Part("notice-accept")
	partNoticeLink    = widget.Part("notice-link")
	partNoticeClose   = widget.Part("notice-close")
	partNoticeLine    = widget.Part("notice-line") // what stays at the top once the window is closed
	partNoticeAgain   = widget.Part("notice-again")

	clsNoticeWindow  = NameLanding.Class(partNoticeWindow)
	clsNoticePreview = NameLanding.Class(partNoticePreview)
	clsNoticePanel   = NameLanding.Class(partNoticePanel)
	clsNoticeList    = NameLanding.Class(partNoticeList)
	clsNotice        = NameLanding.Class(partNotice)
	clsNoticeHead    = NameLanding.Class(partNoticeHead)
	clsNoticeEyebrow = NameLanding.Class(partNoticeEyebrow)
	clsNoticeDate    = NameLanding.Class(partNoticeDate)
	clsNoticeDay     = NameLanding.Class(partNoticeDay)
	clsNoticeWhen    = NameLanding.Class(partNoticeWhen)
	clsNoticeImage   = NameLanding.Class(partNoticeImage)
	clsNoticeBody    = NameLanding.Class(partNoticeBody)
	clsNoticeTitle   = NameLanding.Class(partNoticeTitle)
	clsNoticeText    = NameLanding.Class(partNoticeText)
	clsNoticeFoot    = NameLanding.Class(partNoticeFoot)
	clsNoticeAccept  = NameLanding.Class(partNoticeAccept)
	clsNoticeLink    = NameLanding.Class(partNoticeLink)
	clsNoticeClose   = NameLanding.Class(partNoticeClose)
	clsNoticeLine    = NameLanding.Class(partNoticeLine)
	clsNoticeAgain   = NameLanding.Class(partNoticeAgain)
)

// What the page's script (buildassets.RenderJS) reads. A dated element is hidden until the script finds its day.
const (
	attrNotices = "data-notices"      // on the window and on the line: this page has notices
	attrNotice  = "data-notice"       // the id of a notice, on its article
	attrPress   = "data-notice-press" // what a button does: close or open
	attrFrom    = "data-from"         // first day it shows, "2026-12-24"
	attrUntil   = "data-until"        // last day it shows
	attrOnly    = "data-only-first"   // of the ones that show today, only the first does
	attrHidden  = "hidden"
	pressClose  = "close"
	pressOpen   = "open"
)

// SizesNotice is the width of the photo of a notice: the window's column, or the phone's screen.
const SizesNotice = "(max-width: 703px) 100vw, 30rem"

// Period is the days something shows on the page, first and last included ("2026-12-24"); empty = no limit.
type Period struct {
	From, Until string
}

// Includes reports whether day ("2026-12-30") is in the period.
func (p Period) Includes(day string) bool {
	return (p.From == "" || p.From <= day) && (p.Until == "" || day <= p.Until)
}

// Notice is something a visitor must know before anything else: a day the place does not open, a campaign.
type Notice struct {
	ID    string // unique in the page
	Shown Period
	// The day the notice is about, drawn large over the colours of the site. Empty Day = it is not about one day.
	Day, Month, Weekday string // "30", "diciembre", "miércoles"
	Image               string // a photo at the top, instead of the day
	Title               string
	Text                string // a line break is drawn as one
	Line                string // the notice in one line, for the top of the page: "Miércoles 30 de diciembre: cerrado"
	Link                Link   // optional: where to read more, beside the button that closes
}

// Board is every notice of the page and the words around them. The page opens one window with the notices of the day
// as the visitor enters; closed, a line at the top keeps them at hand. The visitor's own browser picks the ones of the
// day (buildassets.RenderJS), so a page published once announces each notice on its days and drops it afterwards.
//
//	page.WithNotices(landing.Board{Notices: notices, Eyebrow: "Aviso", Accept: "Entendido", Close: "Cerrar", Again: "Ver aviso"})
type Board struct {
	Notices []Notice
	Eyebrow string // over the day: "Aviso"
	Accept  string // the button that closes the window
	Close   string // the accessible name of the ×
	Again   string // the button of the line, that opens the window again
	// Today makes the page draw only the notices of that day, without its script and without opening the window by
	// itself: an editor's page. Empty in a published page.
	Today string
}

// WithNotices puts the notices of board on the page.
func (p *Page) WithNotices(board Board) *Page {
	p.board = board
	return p
}

// today keeps only the notices of Board.Today, when the board has one.
func (b Board) today() Board {
	if b.Today == "" {
		return b
	}
	var kept []Notice
	for _, n := range b.Notices {
		if n.Shown.Includes(b.Today) {
			kept = append(kept, n)
		}
	}
	b.Notices = kept
	return b
}

// dated marks el with the days it shows. In a published page it stays hidden until the script reads them.
func (b Board) dated(el *dom.Element, shown Period) *dom.Element {
	if b.Today != "" {
		return el
	}
	return dated(el, shown)
}

func dated(el *dom.Element, shown Period) *dom.Element {
	return el.Attr(attrFrom, shown.From).Attr(attrUntil, shown.Until).Attr(attrHidden, "")
}

// draw returns the line for the top of the page and the window; nil when there is nothing to announce.
func (b Board) draw() (line, window *dom.Element) {
	b = b.today()
	if len(b.Notices) == 0 {
		return nil, nil
	}
	window = dom.NewElement("dialog").Set(clsNoticeWindow.AsAttr()).Attr("aria-label", b.Eyebrow)
	again := html.Button().Set(clsNoticeAgain.AsAttr()).Attr("type", "button").Text(b.Again)
	line = html.Div().Set(clsNoticeLine.AsAttr())
	for i, n := range b.Notices {
		if b.Today != "" && i > 0 {
			break // one line: the window has the others
		}
		line.Child(b.dated(html.Span().Text(n.Line), n.Shown).Attr(attrOnly, "line"))
	}
	line.Child(again)
	if b.Today == "" {
		window.Attr(attrNotices, "window").Child(b.panel(nil))
		line.Attr(attrNotices, "line").Attr(attrHidden, "")
		again.Attr(attrPress, pressOpen)
		return line, window
	}
	show := func(on bool) {
		if ref, ok := window.Ref(); ok {
			ref.Modal(on)
		}
	}
	open := dom.NewBool(false)
	closed := func() { show(false); open.Set(false) }
	window.BindState(widget.Open, open).
		OnClick(func(dom.Event) { closed() }). // the panel keeps its own presses: this one was on the wash
		OnModalClosed(func() { open.Set(false) }).
		Child(b.panel(closed).OnClick(func(ev dom.Event) { ev.StopPropagation() }))
	again.OnClick(func(ev dom.Event) {
		ev.StopPropagation() // the page of an editor listens to presses too
		open.Set(true)
		show(true)
	})
	return line, window
}

// Preview draws one notice as its window shows it, in the flow of the page of an editor.
func (b Board) Preview(n Notice) *dom.Element {
	b.Notices, b.Today = []Notice{n}, "-"
	return html.Div().Set(clsNoticePreview.AsAttr()).Child(b.panel(nil))
}

// panel is the window itself: every notice and the ways to close it. close runs in an editor's page; in a published one
// the script closes.
func (b Board) panel(close func()) *dom.Element {
	list := html.Div().Set(clsNoticeList.AsAttr())
	foot := html.Div().Set(clsNoticeFoot.AsAttr()).Child(
		b.closes(close, html.Button().Set(clsNoticeAccept.AsAttr()).Attr("type", "button").Attr("autofocus", "").Text(b.Accept)))
	linked := false
	for _, n := range b.Notices {
		list.Child(b.dated(b.notice(n), n.Shown).Attr(attrNotice, n.ID))
		if n.Link.Href == "" || (b.Today != "" && linked) {
			continue
		}
		linked = true
		foot.Child(b.closes(close, b.dated(html.A(n.Link.Href).Set(clsNoticeLink.AsAttr()).Text(n.Link.Label), n.Shown).Attr(attrOnly, "link")))
	}
	return html.Div().Set(clsNoticePanel.AsAttr()).Child(
		list,
		foot,
		b.closes(close, html.Button().Set(clsNoticeClose.AsAttr()).Attr("type", "button").Attr("aria-label", b.Close).Text("×")),
	)
}

func (b Board) closes(close func(), el *dom.Element) *dom.Element {
	switch {
	case close != nil:
		return el.OnClick(func(dom.Event) { close() })
	case b.Today == "":
		return el.Attr(attrPress, pressClose)
	}
	return el
}

func (b Board) notice(n Notice) *dom.Element {
	art := dom.NewElement("article").Set(clsNotice.AsAttr())
	switch {
	case n.Image != "":
		art.Child(image.Responsive(n.Image, n.Title).Sizes(SizesNotice).AsElement().Set(clsNoticeImage.AsAttr()))
	case n.Day != "":
		art.Child(html.Div().Set(clsNoticeHead.AsAttr()).Child(
			html.Span().Set(clsNoticeEyebrow.AsAttr()).Text(b.Eyebrow),
			html.Div().Set(clsNoticeDate.AsAttr()).Child(
				html.Span().Set(clsNoticeDay.AsAttr()).Text(n.Day),
				html.Div().Set(clsNoticeWhen.AsAttr()).Child(html.Span().Text(n.Month), html.Span().Text(n.Weekday)),
			),
		))
	default:
		art.Child(html.Div().Set(clsNoticeHead.AsAttr()).Child(html.Span().Set(clsNoticeEyebrow.AsAttr()).Text(b.Eyebrow)))
	}
	body := html.Div().Set(clsNoticeBody.AsAttr()).Child(html.H2().Set(clsNoticeTitle.AsAttr()).Text(n.Title))
	for _, line := range lines(n.Text) {
		body.Child(html.P().Set(clsNoticeText.AsAttr()).Text(line))
	}
	return art.Child(body)
}

// lines splits text at its line breaks, without the empty ones.
func lines(text string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(text); i++ {
		if i == len(text) || text[i] == '\n' {
			if i > start {
				out = append(out, text[start:i])
			}
			start = i + 1
		}
	}
	return out
}
