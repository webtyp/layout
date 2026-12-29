//go:build wasm

package tests

import (
	"strings"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/dom"
	"webtyp.com/html"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/model"
	"webtyp.com/pwa"
	wtime "webtyp.com/time"
	"webtyp.com/view"
)

// screenBody is the leaf the menu offers: a component that shows a marker text.
type screenBody struct{ dom.Element }

func (s *screenBody) Render() *dom.Element { return html.Div().Text("screen body marker") }

// loginForm is the form of an entry screen a sign-in mode gives.
type loginForm struct{ dom.Element }

func (f *loginForm) Render() *dom.Element { return html.Div().Text("login form marker") }

// freshAppRoot puts an empty #app element in the page; the layout renders into it.
func freshAppRoot(t *testing.T) js.Value {
	t.Helper()
	doc := js.Global().Get("document")
	if old := doc.Call("getElementById", "app"); !old.IsNull() {
		old.Call("remove")
	}
	root := doc.Call("createElement", "div")
	root.Set("id", "app")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Call("remove") })
	return root
}

// waitForText polls the visible page text until it contains want, or fails the test after two seconds.
func waitForText(t *testing.T, want string) string {
	t.Helper()
	return waitForAnyText(t, want)
}

// waitForAnyText polls the visible page text until it contains one of wants and returns that text.
func waitForAnyText(t *testing.T, wants ...string) string {
	t.Helper()
	body := js.Global().Get("document").Get("body")
	deadline := time.Now().Add(2 * time.Second)
	for {
		text := body.Get("innerText").String()
		for _, want := range wants {
			if strings.Contains(text, want) {
				return text
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("page shows none of %q; visible text = %q", wants, text)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestLayout_IsAViewLayout(t *testing.T) {
	var _ view.Layout = layoutapp.New(layoutapp.Tools{})
}

func TestShow_DrawsTheSessionItIsGiven(t *testing.T) {
	freshAppRoot(t)
	zone, err := wtime.LoadZone("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	s := view.Session{
		Name: "acme",
		User: view.User{ID: "u1", Name: "Ana", Grants: []model.Grant{{Resource: "demo", Actions: model.Read}}},
		Zone: zone,
		Screens: []view.Screen{{
			ID: "inventory", Label: "Inventario", Icon: "inventory", Help: "Shows the inventory.", Permission: "demo", PrimaryCard: &screenBody{},
		}},
		Log: func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)

	text := waitForText(t, "acme")
	if !strings.Contains(text, "Inventario") {
		t.Errorf("the screen the session gave is not in the menu; text = %q", text)
	}
	img := js.Global().Get("document").Call("querySelector", "header img.pd__brand-mark")
	if img.IsNull() || img.IsUndefined() {
		t.Fatalf("header must render the app logo (<img class=\"pd__brand-mark\">), got fallback glyph instead")
	}
	if src := img.Call("getAttribute", "src").String(); src != "/icon-192.png" {
		t.Errorf("brand mark src = %q, want %q", src, "/icon-192.png")
	}
}

// serverLink is the connection to the server, that the test cuts and restores.
type serverLink struct {
	connected bool
	listeners []func(bool)
}

func (l *serverLink) IsConnected() bool                { return l.connected }
func (l *serverLink) OnConnectionChange(fn func(bool)) { l.listeners = append(l.listeners, fn) }
func (l *serverLink) change(connected bool) {
	l.connected = connected
	for _, fn := range l.listeners {
		fn(connected)
	}
}

// H-DEPLOY: a new version was installed while the person had the app open. The server restarted, so the page asks for
// a new version when the connection returns, and says so once it is ready. The app declares nothing for it.
func TestShow_TellsOfANewVersionAfterTheServerRestarts(t *testing.T) {
	freshAppRoot(t)
	link := &serverLink{connected: true}
	win := js.Global()
	asked := 0
	look := js.FuncOf(func(js.Value, []js.Value) any { asked++; return nil })
	win.Call("addEventListener", pwa.EventLookForUpdate, look)
	t.Cleanup(func() { win.Call("removeEventListener", pwa.EventLookForUpdate, look); look.Release() })

	go layoutapp.New(layoutapp.Tools{}).Show(view.Session{
		Name: "acme",
		User: view.User{ID: "u1", Name: "Ana", Grants: []model.Grant{{Resource: "demo", Actions: model.Read}}},
		Screens: []view.Screen{{
			ID: "inventory", Label: "Inventario", Icon: "inventory", Help: "Shows the inventory.", Permission: "demo", PrimaryCard: &screenBody{},
		}},
		ServerConnection: link,
		Log:              func(...any) {},
	})
	if text := waitForText(t, "acme"); strings.Contains(text, "New version") {
		t.Fatalf("the notice shows with no new version; text = %q", text)
	}
	link.change(false)
	if asked != 0 {
		t.Fatal("asked for a new version while the server was down")
	}
	link.change(true)
	if asked != 1 {
		t.Fatalf("asked %d times when the server came back, want 1", asked)
	}
	win.Call("dispatchEvent", win.Get("Event").New(pwa.EventUpdateReady))
	waitForText(t, "New version")
}

// Nobody signed in: the layout draws the entry screens the Session brings (one per sign-in mode open at this
// door), never the chassis, and never asks the server itself.
func TestShow_NobodySignedInShowsTheEntryScreens(t *testing.T) {
	freshAppRoot(t)
	s := view.Session{
		Name:    "acme",
		Entries: []view.Entry{{Subtitle: "Sign in to continue", Form: &loginForm{}, Message: dom.NewString("")}},
		Log:     func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)

	waitForText(t, "login form marker")
}

// The server did not answer who is signed in: the layout says so instead of showing the entry screens (D76).
func TestShow_ServerDownSaysSo(t *testing.T) {
	freshAppRoot(t)
	s := view.Session{
		Name:    "acme",
		Blocked: view.ServerDidNotAnswer,
		Entries: []view.Entry{{Subtitle: "Sign in to continue", Form: &loginForm{}, Message: dom.NewString("")}},
		Log:     func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)

	text := waitForText(t, "The server did not answer")
	if strings.Contains(text, "login form marker") {
		t.Errorf("a server that did not answer must not show the entry screens; text = %q", text)
	}
}

// The session could not start on this device: the layout says so instead of showing the entry screens.
func TestSession_CouldNotStartShowsMessage(t *testing.T) {
	freshAppRoot(t)
	s := view.Session{
		Name:    "acme",
		Blocked: view.CouldNotStart,
		Entries: []view.Entry{{Subtitle: "Sign in to continue", Form: &loginForm{}, Message: dom.NewString("")}},
		Log:     func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)

	text := waitForText(t, "The app could not start on this device")
	if strings.Contains(text, "login form marker") {
		t.Errorf("a failed start must not show the entry screens; text = %q", text)
	}
}

// shownScreens remembers each screen the chassis said the person opened.
type shownScreens struct{ ids, permissions []string }

func (w *shownScreens) ScreenShown(s view.Screen) {
	w.ids = append(w.ids, s.ID)
	w.permissions = append(w.permissions, string(s.Permission))
}

// The chassis tells the app's ScreenWatchers each screen the person opens, with the screen the app declared.
func TestShow_TellsScreenWatchersTheScreenShown(t *testing.T) {
	freshAppRoot(t)
	zone, err := wtime.LoadZone("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	watcher := &shownScreens{}
	s := view.Session{
		Name: "acme",
		User: view.User{ID: "u1", Name: "Ana", Grants: []model.Grant{{Resource: "demo", Actions: model.Read}}},
		Zone: zone,
		Screens: []view.Screen{{
			ID: "inventory", Label: "Inventario", Icon: "inventory", Help: "Shows the inventory.", Permission: "demo", PrimaryCard: &screenBody{},
		}},
		Log: func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{ScreenWatchers: []view.ScreenWatcher{watcher}}).Show(s)
	waitForText(t, "Inventario")
	deadline := time.Now().Add(3 * time.Second)
	for len(watcher.ids) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if len(watcher.ids) == 0 || watcher.ids[0] != "inventory" || watcher.permissions[0] != "demo" {
		t.Fatalf("the watcher must hear the inventory screen with its permission, got %v %v", watcher.ids, watcher.permissions)
	}
}
