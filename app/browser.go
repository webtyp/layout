package app

import (
	"webtyp.com/components/usermenu"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/login"
	"webtyp.com/layout/platformd"
	"webtyp.com/pwa"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

var (
	textLogOut          = lang.Text("Log out")
	textRegisterPasskey = lang.Text("Register passkey")
	textServerDown      = lang.Text("The server did not answer. Check the connection and reload the page.")
	textCouldNotStart   = lang.Text("The app could not start on this device. Reload the page; if it happens again, tell the administrator.")
)

// defaultIdleSeconds locks an idle session when the Session does not say.
const defaultIdleSeconds = 30 * 60

// New is the layout an app hands to browser.Run: it draws the Session that appkit built.
//
//	func main() { browser.Run(config.App, config.Browser, layoutapp.New(devtools.Menu())) }
func New(tools Tools) view.Layout { return &appLayout{tools: tools} }

type appLayout struct {
	tools    Tools
	platform *platformd.Platform // the chassis once Show drew it: NewRecordForm tells the person through it
}

// Show draws the Session: the server-down notice, the entry screens of the sign-in modes, or the chassis with the
// screens the user may open. It never asks the server who the user is: appkit already did (D75).
func (l *appLayout) Show(s view.Session) {
	st := buildSession(s, l.tools)
	st.platform.Init(nil)
	l.platform = st.platform
	Render("app", st)
}

// logoPath is the app's logo as the server serves it: sitec derives it from docs/logo/logo.png.
const logoPath = "/icon-192.png"

func entryScreen(title lang.Text, entries []view.Entry) *Element {
	var valid []view.Entry
	for _, e := range entries {
		if e.Form != nil {
			valid = append(valid, e)
		}
	}
	if len(valid) == 0 {
		return Div()
	}
	l := &login.Login{Title: title, Entries: valid, LogoMark: logoPath}
	return l.Render()
}

// session is one of three exclusive screens, chosen once from the Session.
type session struct {
	Element
	name     string
	blocked  view.Blocked
	signedIn bool
	entries  []view.Entry
	platform *platformd.Platform
	check    *peripheralCheck // nil when no screen offers the camera
}

func (s *session) Render() *Element {
	switch {
	case s.blocked == view.ServerDidNotAnswer:
		return Div().Class("spa-root").Child(P().Text(lang.Translate(textServerDown).String()))
	case s.blocked == view.CouldNotStart:
		return Div().Class("spa-root").Child(P().Text(lang.Translate(textCouldNotStart).String()))
	case !s.signedIn:
		return Div().Class("spa-root").Child(entryScreen(lang.Text(s.name), s.entries))
	}
	root := Div().Class("spa-root").Child(s.platform.Render())
	if s.check != nil {
		root.Child(s.check.dialog)
	}
	return root
}

// appBrand is the app's name and logo as the chassis' header and drawer read them.
type appBrand struct{ name string }

func (b appBrand) BrandName() string { return b.name }
func (b appBrand) BrandMark() string { return logoPath }

// userIdentity is the signed-in user as the chassis' user menu reads it.
type userIdentity struct{ user view.User }

func (i userIdentity) UserName() string    { return i.user.Name }
func (i userIdentity) UserAvatar() string  { return i.user.Avatar }
func (i userIdentity) UserRoles() []string { return nil }

func buildSession(s view.Session, tools Tools) *session {
	ids, err := unixid.NewUnixID()
	if err != nil {
		panic(err) // NewUnixID never fails in the browser
	}
	user := s.User
	menu, err := buildMenu(
		s.Screens,
		ids,
		user.Can,
		tools,
		s.Notices,
	)
	if err != nil {
		panic(err)
	}

	signOut := s.SignOut
	idle := 0
	if user.ID != "" && signOut != nil {
		idle = s.IdleSeconds
		if idle <= 0 {
			idle = defaultIdleSeconds
		}
	}
	if tools.Assistant != nil && menu.OpenRecord != nil {
		tools.Assistant.BindOpenRecord(menu.OpenRecord)
	}

	if s.ServerConnection != nil {
		// Installing a new version restarts the server, so the connection coming back is when there may be one.
		s.ServerConnection.OnConnectionChange(func(connected bool) {
			if connected {
				pwa.LookForUpdate()
			}
		})
	}

	check := newPeripheralCheck(menu)
	p := &platformd.Platform{
		Brand:            appBrand{name: s.Name},
		Modules:          menu.Modules,
		Sync:             s.Sync,
		ServerConnection: s.ServerConnection,
		Status:           pwa.UpdatePrompt,
		User:             userIdentity{user: user},
		Assistant:        tools.Assistant,
		UserRows:         check.rows,
		UserActions: func() Component {
			out := Button().Text(lang.Translate(textLogOut).String()).
				Set(usermenu.NameUserMenu.Class(usermenu.PartAction).AsAttr()).
				OnClick(func(Event) {
					if signOut != nil {
						signOut()
					}
				})
			if s.SecondFactor == nil {
				return out
			}
			code := NewString("")
			enroll := Div().Child(
				NewElement("input").Attr("type", "text").Attr("placeholder", "00000-00000").Bind(code).
					OnInput(func(e Event) { code.Set(e.TargetValue()) }),
				Button().Text(lang.Translate(textRegisterPasskey).String()).
					Set(usermenu.NameUserMenu.Class(usermenu.PartAction).AsAttr()).
					OnClick(func(Event) {
						s.SecondFactor.Enroll(code.Get(), func(err error) {
							if err == nil {
								Navigate("")
							}
						})
					}),
				out,
			)
			return enroll
		},
		CanView:       menu.CanView,
		OnScreenShown: tellScreenWatchers(s.Screens, tools.ScreenWatchers),
		IdleTimeout:   idle,
		KeepAlive:     s.KeepAlive,
		OnIdle: func() {
			if signOut != nil {
				signOut()
			}
		},
	}

	return &session{
		name: s.Name, blocked: s.Blocked, signedIn: user.ID != "",
		entries: s.Entries, platform: p, check: check,
	}
}
