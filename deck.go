package layout

import (
	. "webtyp.com/dom"
	"webtyp.com/time"
)

// leaveMillis is how long a view that is leaving stays mounted: the change animation, css.DurationBase.
// webtyp.com/css does not compile to wasm, so leave_millis_test.go fails if the two drift apart.
const leaveMillis = 250

// Deck keeps mounted only the view that is current and, for the change animation, the one leaving: the others
// have no DOM, signals or subscriptions. When a view comes back, dom runs its Init again, then Render.
// Screens (platformd) and steps inside a screen use the same Deck, so no component decides this by hand.
//
// Example:
//
//	deck := layout.NewDeck(active)
//	page.Child(deck.Show("plan", planView.Render), deck.Show("spaces", spacesView.Render))
//	deck.Open("spaces")
type Deck struct {
	current *SignalString
	leaving *SignalString
	leaveMs int // 0: the previous view goes at once (steps without animation)
	timer   time.Timer // dom.AfterFunc: runs on the interface's thread, so no lock guards the signals
}

// NewDeck builds a Deck over the signal that holds the current view's id, for views that slide in and out (the
// screens of platformd): the one leaving stays mounted while the animation lasts.
func NewDeck(current *SignalString) *Deck {
	return &Deck{current: current, leaving: NewString(""), leaveMs: leaveMillis}
}

// NewStepDeck is a Deck for the steps inside a screen, which change at once with no animation: the previous step
// is released immediately, so two steps never show stacked.
func NewStepDeck(current *SignalString) *Deck {
	return &Deck{current: current, leaving: NewString("")}
}

// Show mounts build only while id is current or leaving.
func (d *Deck) Show(id string, build func() *Element) *Element {
	shown := DeriveBool(func() bool { return d.current.Get() == id || d.leaving.Get() == id })
	return Show(shown, build)
}

// Open makes id current; the previous view stays until its animation ends, then it is released. On the server,
// which draws one page and animates nothing, it is released at once.
func (d *Deck) Open(id string) {
	prev := d.current.Get()
	if prev == id {
		return
	}
	if prev == "" || d.leaveMs == 0 {
		d.current.Set(id)
		return
	}
	if d.timer != nil {
		d.timer.Stop()
	}
	timer, willRun := AfterFunc(d.leaveMs, func() {
		if d.leaving.Get() == prev {
			d.leaving.Set("")
		}
	})
	if !willRun { // no live interface (the server draws one page): no animation to wait for
		d.leaving.Set("")
		d.current.Set(id)
		return
	}
	// Mark prev as leaving BEFORE switching current so prev's shown signal stays true (never flickers true->false->true
	// and never re-mounts prev for its leave animation).
	d.leaving.Set(prev)
	d.timer = timer
	d.current.Set(id)
}
