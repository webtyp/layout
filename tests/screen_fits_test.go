//go:build !wasm

package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"webtyp.com/css"
	"webtyp.com/devbrowser/chromedp"
	"webtyp.com/html"
	"webtyp.com/layout"
	"webtyp.com/layout/platformd"
	platformdassets "webtyp.com/layout/platformd/buildassets"
	"webtyp.com/svg"
	"webtyp.com/view"
)

// The roots a module may give its main card, each written the way real modules write it, and a two-card screen
// whose list is taller than the window. Whatever a module writes, the frame is the window and only a card scrolls.
const (
	rootTallPercent  = "root-tall-percent"  // height: 100% and content taller than the window (room_layout's map)
	rootShortFlex    = "root-short-flex"    // flex: 1 and little content
	rootShortPercent = "root-short-percent" // height: 100% and little content
	twoCardsTallList = "two-cards-tall-list"
	tallContentPx    = "2000px"
)

// moduleCSS is what the modules under test write on their own elements; it is not the layout's.
const moduleCSS = `.` + rootTallPercent + `{height:100%;min-height:0;flex-grow:1}` +
	`.` + rootTallPercent + `>div{height:` + tallContentPx + `}` +
	`.` + rootShortFlex + `{flex:1 1 auto}` +
	`.` + rootShortPercent + `{height:100%;min-height:0;flex-grow:1}` +
	`.` + twoCardsTallList + `-list>div{height:` + tallContentPx + `}`

// fitsModule is a screen whose main card holds a root carrying one of the classes above; the two-card screen adds a
// side card whose list is taller than the window.
type fitsModule struct{ id string }

func (m fitsModule) ModelName() string { return m.id }
func (m fitsModule) Label() string     { return m.id }
func (m fitsModule) Icon() svg.Icon    { return svg.Icon(m.id) }
func (m fitsModule) Activate()         {}
func (m fitsModule) Cards() layout.Cards {
	c := layout.Cards{PrimaryCard: html.Div().Class(m.id).Child(html.Div().Text(m.id))}
	if m.id == twoCardsTallList {
		c.SecondaryCard = view.SecondaryCard{
			Controls: html.Div().Text("search"),
			List:     html.Div().Class(m.id + "-list").Child(html.Div().Text("rows")),
			Footer:   html.Div().Text("actions"),
		}
	}
	return c
}

// noCleanup is the drawing context of a page drawn once: nothing to clean up.
type noCleanup struct{}

func (noCleanup) OnCleanup(func()) {}

// screenPage is the platform drawn with screen id open, under the platform's real stylesheet.
func screenPage(id string) string {
	p := &platformd.Platform{
		CanView:   func(string) bool { return true },
		AppName:   "acme",
		DefaultID: id, // the screen the page opens on: no screen change, so no leaving animation is in flight
		Modules: []platformd.UIModule{fitsModule{rootTallPercent}, fitsModule{rootShortFlex},
			fitsModule{rootShortPercent}, fitsModule{twoCardsTallList}},
	}
	p.Init(noCleanup{})
	sheet := css.RootCSS().String() + css.RenderCSS().String() + platformdassets.RenderCSS().String()
	return "<!doctype html><html><head><style>" + sheet + moduleCSS + "</style></head><body>" +
		p.Render().String() + "</body></html>"
}

// screenSizes are the measures, in px, of the open screen: the panel, the frame the layout draws, the main card, the
// module's root in it, and — on a two-card screen — the side card and the band holding its list.
type screenSizes struct {
	PanelTop, PanelBottom, PanelLeft, PanelRight float64
	FrameTop, FrameBottom, FrameLeft, FrameRight float64
	FrameHeight, FrameScroll                     float64
	FramePadBottom                               float64
	CardBottom, CardHeight, CardScroll           float64
	CardInnerHeight                              float64
	RootHeight                                   float64
	AsideBottom, ListHeight, ListScroll          float64
}

// measureJS reads the sizes of the screen whose main-card root has class id. From the root outwards: the main card's
// body (what scrolls), the main card (the surface), the cards box, the frame; the side card is the main card's next
// sibling and its list band holds the list.
func measureJS(id string) string {
	return `(function(){
	var root=document.querySelector('.` + id + `');
	var body=root.parentElement, card=body.parentElement, frame=card.parentElement.parentElement, panel=root.closest('[data-id]');
	var p=panel.getBoundingClientRect(), f=frame.getBoundingClientRect(), c=card.getBoundingClientRect();
	var cs=getComputedStyle(card), fs=getComputedStyle(frame);
	var out={PanelTop:p.top, PanelBottom:p.bottom, PanelLeft:p.left, PanelRight:p.right,
		FrameTop:f.top, FrameBottom:f.bottom, FrameLeft:f.left, FrameRight:f.right,
		FrameHeight:frame.clientHeight, FrameScroll:frame.scrollHeight, FramePadBottom:parseFloat(fs.paddingBottom),
		CardBottom:c.bottom, CardHeight:body.clientHeight, CardScroll:body.scrollHeight,
		CardInnerHeight:card.clientHeight-parseFloat(cs.paddingTop)-parseFloat(cs.paddingBottom),
		RootHeight:root.getBoundingClientRect().height};
	var aside=card.nextElementSibling;
	if(aside){var list=document.querySelector('.` + id + `-list').parentElement;
		out.AsideBottom=aside.getBoundingClientRect().bottom; out.ListHeight=list.clientHeight; out.ListScroll=list.scrollHeight;}
	return out;
})()`
}

// openScreen serves the page of screen id and opens it in headless Chrome, 1024×700; everything is closed when
// the test ends.
func openScreen(t *testing.T, id string) context.Context {
	t.Helper()
	page := screenPage(id)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(srv.Close)

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Headless, chromedp.NoSandbox, chromedp.WindowSize(1024, 700))
	alloc, stopAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	t.Cleanup(stopAlloc)
	ctx, stop := chromedp.NewContext(alloc)
	t.Cleanup(stop)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	t.Cleanup(cancel)
	if err := chromedp.Run(ctx, chromedp.Navigate(srv.URL), chromedp.WaitVisible("."+id, chromedp.ByQuery)); err != nil {
		t.Fatalf("could not draw the screen %s in Chrome: %v", id, err)
	}
	return ctx
}

func measureScreen(t *testing.T, id string) screenSizes {
	t.Helper()
	var got screenSizes
	if err := chromedp.Run(openScreen(t, id), chromedp.Evaluate(measureJS(id), &got)); err != nil {
		t.Fatalf("could not measure the screen %s: %v", id, err)
	}
	return got
}

// near is a pixel comparison that forgives sub-pixel rounding.
func near(a, b float64) bool { return a-b < 1 && b-a < 1 }

// The outline of a screen is the layout's and never changes: whatever the module draws and however tall its content
// is, the frame is exactly the panel and never scrolls, so its bottom edge is always on screen.
func TestScreen_FrameIsAlwaysThePanelAndNeverScrolls(t *testing.T) {
	for _, id := range []string{rootTallPercent, rootShortFlex, rootShortPercent, twoCardsTallList} {
		s := measureScreen(t, id)
		if !near(s.FrameTop, s.PanelTop) || !near(s.FrameBottom, s.PanelBottom) || !near(s.FrameLeft, s.PanelLeft) || !near(s.FrameRight, s.PanelRight) {
			t.Errorf("%s: the frame (%.0f,%.0f)-(%.0f,%.0f) is not the panel (%.0f,%.0f)-(%.0f,%.0f): the outline changes with the module",
				id, s.FrameLeft, s.FrameTop, s.FrameRight, s.FrameBottom, s.PanelLeft, s.PanelTop, s.PanelRight, s.PanelBottom)
		}
		if s.FrameScroll > s.FrameHeight+1 {
			t.Errorf("%s: the frame scrolls (content %.0f, height %.0f): only a card may scroll", id, s.FrameScroll, s.FrameHeight)
		}
	}
}

// A main card taller than the window scrolls inside itself, even when the module wrote height: 100% on its root,
// and the card ends at the frame's bottom edge.
func TestScreen_TallMainCardScrollsInsideItself(t *testing.T) {
	s := measureScreen(t, rootTallPercent)
	if s.CardScroll <= s.CardHeight {
		t.Errorf("the main card does not scroll (content %.0f, height %.0f): the rest of the screen cannot be reached", s.CardScroll, s.CardHeight)
	}
	if !near(s.CardBottom, s.FrameBottom-s.FramePadBottom) {
		t.Errorf("the main card ends at %.0fpx, not at the frame's inner bottom (%.0fpx)", s.CardBottom, s.FrameBottom-s.FramePadBottom)
	}
}

// A short screen fills its main card, whether its root fills with flex: 1 or with height: 100%.
func TestScreen_ShortContentFillsItsCard(t *testing.T) {
	for _, id := range []string{rootShortFlex, rootShortPercent} {
		s := measureScreen(t, id)
		if !near(s.RootHeight, s.CardInnerHeight) {
			t.Errorf("%s: its root is %.0fpx tall, the card's inside %.0fpx: the screen stops short of the card's bottom", id, s.RootHeight, s.CardInnerHeight)
		}
		if !near(s.CardBottom, s.FrameBottom-s.FramePadBottom) {
			t.Errorf("%s: the main card ends at %.0fpx, not at the frame's inner bottom (%.0fpx)", id, s.CardBottom, s.FrameBottom-s.FramePadBottom)
		}
	}
}

// With two cards, a list taller than the window scrolls inside its band, and both cards end at the frame's bottom.
func TestScreen_TallListScrollsInsideTheSideCard(t *testing.T) {
	s := measureScreen(t, twoCardsTallList)
	if s.ListScroll <= s.ListHeight {
		t.Errorf("the list band does not scroll (content %.0f, height %.0f)", s.ListScroll, s.ListHeight)
	}
	inner := s.FrameBottom - s.FramePadBottom
	if !near(s.CardBottom, inner) || !near(s.AsideBottom, inner) {
		t.Errorf("the cards end at %.0fpx (main) and %.0fpx (side), not at the frame's inner bottom (%.0fpx)", s.CardBottom, s.AsideBottom, inner)
	}
}

// scrollCueEnd is the length widget/style's ScrollCue() animates to fade the bottom edge of a scroll area: above
// 0px while there is more content below, 0px at the very bottom.
const scrollCueEnd = "--scroll-cue-end"

// The fade that says "more below" is on the content inside the card that overflows — never on the card's own
// surface and border, never over the frame: it shows at the top of a tall card and is gone once scrolled to the end.
func TestScreen_FadeIsInsideTheCardNotOnTheFrame(t *testing.T) {
	ctx := openScreen(t, rootTallPercent)
	body := `document.querySelector('.` + rootTallPercent + `').parentElement`
	fade := func(el string) string { return `getComputedStyle(` + el + `).getPropertyValue('` + scrollCueEnd + `').trim()` }
	var cardTop, cardBottom, surfaceFade, frameFade string
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(fade(body), &cardTop),
		chromedp.Evaluate(fade(body+`.parentElement`), &surfaceFade),
		chromedp.Evaluate(fade(body+`.parentElement.parentElement.parentElement`), &frameFade),
		chromedp.Evaluate(`(function(){var c=`+body+`;c.scrollTop=c.scrollHeight;return true})()`, nil),
		chromedp.Sleep(100*time.Millisecond),
		chromedp.Evaluate(fade(body), &cardBottom)); err != nil {
		t.Fatalf("could not read the card's fade: %v", err)
	}
	if cardTop == "" || cardTop == "0px" {
		t.Errorf("at the top the card's bottom edge does not fade (%s = %q): nothing tells the reader there is more below", scrollCueEnd, cardTop)
	}
	if cardBottom != "0px" {
		t.Errorf("scrolled to the end the card still fades (%s = %q): the last row looks covered", scrollCueEnd, cardBottom)
	}
	if surfaceFade != "" && surfaceFade != "0px" {
		t.Errorf("the card's own surface fades (%s = %q): its border would vanish over the frame", scrollCueEnd, surfaceFade)
	}
	if frameFade != "" && frameFade != "0px" {
		t.Errorf("the frame fades (%s = %q): the fade belongs inside the card, never over the frame", scrollCueEnd, frameFade)
	}
}
