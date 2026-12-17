package platformd

import (
	"webtyp.com/layout"
	"webtyp.com/view"
	"webtyp.com/widget"

	. "webtyp.com/dom"
	. "webtyp.com/html"
)

// The cards inside a screen's frame. A module declares what goes in each card (view.Screen: PrimaryCard, SecondaryCard, Focus);
// only the chassis draws them, so every screen has the same cards, the same surfaces and the same inner scroll.
var (
	clsCards                     = NamePlatform.Class("cards")                              // one card: the main card takes the whole frame
	clsCardsSplit                = NamePlatform.Class("cards-split")                        // 2/3 - 1/3; phone rests on secondary card
	clsCardsSplitPrimary         = NamePlatform.Class("cards-split-primary")                // 2/3 - 1/3; phone rests on primary card
	clsCardsSplitHalf            = NamePlatform.Class("cards-split-half")                   // 1/2 - 1/2; phone rests on secondary card
	clsCardsSplitHalfPrimary     = NamePlatform.Class("cards-split-half-primary")           // 1/2 - 1/2; phone rests on primary card
	clsCardsSplitThreeQ          = NamePlatform.Class("cards-split-three-quarters")         // 3/4 - 1/4; phone rests on secondary card
	clsCardsSplitThreeQPrimary   = NamePlatform.Class("cards-split-three-quarters-primary") // 3/4 - 1/4; phone rests on primary card
	clsCardsSplitOneThird        = NamePlatform.Class("cards-split-one-third")              // 1/3 - 2/3; phone rests on secondary card
	clsCardsSplitOneThirdPrimary = NamePlatform.Class("cards-split-one-third-primary")      // 1/3 - 2/3; phone rests on primary card
	clsCardMain                  = NamePlatform.Class("card-main")                          // the main card: its surface and border, never faded
	clsCardBody                  = NamePlatform.Class("card-body")                          // inside the main card: scrolls, and only it fades
	clsCardAside                 = NamePlatform.Class("card-aside")                         // the side card: controls, list, footer
	clsAsideControls             = NamePlatform.Class("aside-controls")                     // on top of the side card, keeps its size
	clsAsideList                 = NamePlatform.Class("aside-list")                         // the middle of the side card: takes the rest and scrolls inside
	clsAsideFooter               = NamePlatform.Class("aside-footer")                       // at the bottom of the side card, keeps its size
)

func cardsSplitClass(split view.CardSplit, startsOnPrimary bool) widget.Class {
	switch split {
	case view.SplitHalf:
		if startsOnPrimary {
			return clsCardsSplitHalfPrimary
		}
		return clsCardsSplitHalf
	case view.SplitThreeQuarters:
		if startsOnPrimary {
			return clsCardsSplitThreeQPrimary
		}
		return clsCardsSplitThreeQ
	case view.SplitOneThird:
		if startsOnPrimary {
			return clsCardsSplitOneThirdPrimary
		}
		return clsCardsSplitOneThird
	default:
		if startsOnPrimary {
			return clsCardsSplitPrimary
		}
		return clsCardsSplit
	}
}

// screenCards draws the cards of one screen and connects its Focus, so the module can choose which card a phone
// shows.
func screenCards(c layout.Cards) *Element {
	primary := Section().Set(clsCardMain.AsAttr()).Key("main").Child(Div().Set(clsCardBody.AsAttr()).Child(c.PrimaryCard))
	if !c.HasSecondary() {
		return Div().Set(clsCards.AsAttr()).Child(primary)
	}
	secondary := Aside().Set(clsCardAside.AsAttr()).Key("aside")
	if c.SecondaryCard.Controls != nil {
		secondary.Child(Div().Set(clsAsideControls.AsAttr()).Child(c.SecondaryCard.Controls))
	}
	if c.SecondaryCard.List != nil {
		secondary.Child(Div().Set(clsAsideList.AsAttr()).Child(c.SecondaryCard.List))
	}
	if c.SecondaryCard.Footer != nil {
		secondary.Child(Div().Set(clsAsideFooter.AsAttr()).Child(c.SecondaryCard.Footer))
	}
	stripCls := cardsSplitClass(c.SecondaryCard.Split, c.Focus != nil && c.Focus.StartsOnPrimary())
	strip := Div().Set(stripCls.AsAttr()).Key("strip").Child(primary, secondary)
	if c.Focus != nil {
		c.Focus.ConnectCards(func() { showCard(strip, primary) }, func() { showCard(strip, secondary) })
	}
	return strip
}

// showCard brings a card into view on a phone. It does nothing on a wide screen, and that guard is the whole
// point: ScrollIntoView walks EVERY scrollable ancestor, so side by side, where the strip does not scroll, an
// unguarded call reached the screen deck and slid the whole application to the next screen.
func showCard(strip, card *Element) {
	s, ok := strip.Ref()
	if !ok || !s.ScrollsX() {
		return
	}
	if el, ok := card.Ref(); ok {
		el.ScrollIntoView()
	}
}
