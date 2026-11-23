//go:build wasm

package platformd

import (
	"testing"
	"time"

	"webtyp.com/msgtype"

	. "webtyp.com/html"
)

// The timers of the platform (a toast that dismisses itself, the idle lock) run only in the browser, on the
// interface's thread (dom.AfterFunc): the server draws one page and never runs them.

func TestPlatform_Notify_Dismiss(t *testing.T) {
	p := &Platform{
		CanView: func(string) bool { return true },
		Element: *Div()}
	p.Init(NilCtx())
	p.Notify(msgtype.Info, "hi", For(10)) // 10ms

	if p.notificationCount() != 1 {
		t.Fatalf("expected 1 notification, got %d", p.notificationCount())
	}

	// Wait for dismissal
	time.Sleep(100 * time.Millisecond)

	if p.notificationCount() != 0 {
		t.Errorf("expected 0 notifications after dismissal, got %d", p.notificationCount())
	}
}

func TestPlatform_Notify_PauseResume(t *testing.T) {
	// Hovering/focusing a toast pauses it; leaving resumes with the time
	// remaining on the original deadline. A deadline that passes entirely
	// while paused stays — the user is still reading it, which is the whole
	// point of pausing.
	p := &Platform{
		CanView: func(string) bool { return true },
		Element: *Div()}
	p.Init(NilCtx())

	p.Notify(msgtype.Info, "linger", For(60))
	id := p.rawNotifications[0].ID
	p.pauseToast(id)
	time.Sleep(150 * time.Millisecond) // well past the original 60ms window
	if p.notificationCount() != 1 {
		t.Fatalf("paused toast must not dismiss, got %d", p.notificationCount())
	}

	// A pause inside the window is a true pause: resume re-arms with the
	// remaining time, so the toast still goes away shortly after. The linger
	// toast above stays by design, so exactly one must remain at the end.
	p.Notify(msgtype.Info, "resume", For(100))
	id = p.rawNotifications[1].ID
	p.pauseToast(id)
	time.Sleep(30 * time.Millisecond)
	p.resumeToast(id)
	time.Sleep(200 * time.Millisecond) // ~70ms remaining, comfortably under
	if p.notificationCount() != 1 {
		t.Errorf("resumed toast must dismiss after its remaining window (linger stays), got %d", p.notificationCount())
	}
	if p.rawNotifications[0].Msg != "linger" {
		t.Errorf("the surviving toast must be the paused-past-deadline one, got %q", p.rawNotifications[0].Msg)
	}
}

func TestPlatform_IdleLock_FiresOnce(t *testing.T) {
	// OnIdle runs on the interface's thread (dom.AfterFunc), the same one as the test: a plain counter.
	firedCount := 0
	p := &Platform{
		CanView: func(string) bool { return true },

		Element:     *Div(),
		IdleTimeout: 1, // 1 second timeout
		OnIdle: func() {
			firedCount++
		},
	}
	p.Init(NilCtx()) // arms the idle timer via dom.OnUserActivity + activity()

	if got := firedCount; got != 0 {
		t.Fatalf("expected OnIdle not to have fired immediately, got %d", got)
	}

	time.Sleep(1500 * time.Millisecond)

	if got := firedCount; got != 1 {
		t.Errorf("expected OnIdle to fire once within 1.5s, got %d", got)
	}

	// Wait another second to ensure it does not fire a second time without activity
	time.Sleep(1200 * time.Millisecond)

	if got := firedCount; got != 1 {
		t.Errorf("expected OnIdle NOT to fire a second time without new activity, got %d", got)
	}
}
