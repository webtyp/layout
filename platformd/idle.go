package platformd

import (
	"webtyp.com/components/actionbutton"
	"webtyp.com/components/modaldialog"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/time"
)

// idleWarningSeconds is how far ahead of IdleTimeout the "Are you still there?" dialog appears.
const idleWarningSeconds = 120

var (
	textIdleTitle    = lang.Text("Are you still there?")
	textIdleBody     = lang.Text("Your session will close due to inactivity in")
	textStaySignedIn = lang.Text("Stay signed in")
	textIdleLogOut   = lang.Text("Log out")
)

// idleGuard owns the idle countdown, the 2-minute warning modal, and periodic server keep-alive
// while the user is genuinely active (DOM events, peripherals via dom.ReportUserActivity, or another tab).
type idleGuard struct {
	timeout       int
	warnSec       int
	onIdle        func()
	keepAlive     func()
	lastKeepAlive time.Unix

	timer     time.Timer
	tickTimer time.Timer
	remaining int
	warnOpen  bool

	countdown *SignalString
	dialog    *modaldialog.ModalDialog
}

func newIdleGuard(timeout int, onIdle, keepAlive func()) *idleGuard {
	warnSec := idleWarningSeconds
	if timeout <= warnSec {
		warnSec = 0
	}
	g := &idleGuard{
		timeout:   timeout,
		warnSec:   warnSec,
		onIdle:    onIdle,
		keepAlive: keepAlive,
		countdown: NewString(""),
	}
	if warnSec > 0 {
		stayBtn := &actionbutton.ActionButton{
			Text:    textStaySignedIn,
			Variant: actionbutton.Primary,
			OnClick: func(Event) { g.stay() },
		}
		outBtn := &actionbutton.ActionButton{
			Text:    textIdleLogOut,
			Variant: actionbutton.Secondary,
			OnClick: func(Event) { g.fireIdle() },
		}
		g.dialog = &modaldialog.ModalDialog{
			Title: textIdleTitle,
			Content: Div().
				Child(P().Text(lang.Translate(textIdleBody).String() + " ").Child(Strong().BindText(g.countdown))).
				Child(Div().Child(stayBtn).Child(outBtn)),
		}
	}
	return g
}

func (g *idleGuard) activity() {
	if g == nil || g.timeout <= 0 {
		return
	}
	now := time.NowUnix()
	if g.warnOpen {
		g.closeWarning()
		if g.keepAlive != nil {
			g.lastKeepAlive = now
			g.keepAlive()
		}
	} else if g.keepAlive != nil {
		if g.lastKeepAlive == 0 {
			g.lastKeepAlive = now
		} else if step := g.timeout / 3; step > 0 && int(now-g.lastKeepAlive) >= step {
			g.lastKeepAlive = now
			g.keepAlive()
		}
	}

	if g.timer != nil {
		g.timer.Stop()
	}
	if g.warnSec > 0 {
		g.timer, _ = AfterFunc((g.timeout-g.warnSec)*1000, func() {
			g.timer = nil
			g.openWarning()
		})
		return
	}
	g.timer, _ = AfterFunc(g.timeout*1000, func() {
		g.timer = nil
		g.fireIdle()
	})
}

func (g *idleGuard) stay() {
	g.activity()
}

func (g *idleGuard) openWarning() {
	g.warnOpen = true
	g.remaining = g.warnSec
	g.countdown.Set(formatCountdown(g.remaining))
	if g.dialog != nil {
		g.dialog.Open()
	}
	g.tickTimer, _ = AfterFunc(1000, g.tick)
}

func (g *idleGuard) tick() {
	if !g.warnOpen {
		return
	}
	g.remaining--
	if g.remaining <= 0 {
		g.fireIdle()
		return
	}
	g.countdown.Set(formatCountdown(g.remaining))
	g.tickTimer, _ = AfterFunc(1000, g.tick)
}

func (g *idleGuard) closeWarning() {
	g.warnOpen = false
	if g.tickTimer != nil {
		g.tickTimer.Stop()
		g.tickTimer = nil
	}
	if g.dialog != nil {
		g.dialog.Close()
	}
}

func (g *idleGuard) fireIdle() {
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
	g.closeWarning()
	if g.onIdle != nil {
		g.onIdle()
	}
}

func formatCountdown(sec int) string {
	if sec < 0 {
		sec = 0
	}
	m := sec / 60
	s := sec % 60
	if s < 10 {
		return fmt.Sprint(m) + ":0" + fmt.Sprint(s)
	}
	return fmt.Sprint(m) + ":" + fmt.Sprint(s)
}
