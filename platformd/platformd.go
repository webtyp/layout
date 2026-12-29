package platformd

import (
	"webtyp.com/msgtype"
	"webtyp.com/rpc"

	"webtyp.com/components/busybar"
	"webtyp.com/components/languagepicker"
	"webtyp.com/components/themetoggle"
	"webtyp.com/components/usermenu"
	"webtyp.com/icons/circleinfo"
	"webtyp.com/icons/close"
	"webtyp.com/icons/pushpin"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/preferences"
	"webtyp.com/svg"
	"webtyp.com/widget"

	. "webtyp.com/dom"
	. "webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/time"
	"webtyp.com/view"
)

const NamePlatform widget.Name = "pd"

var (
	clsRoot             = NamePlatform.Root()
	clsHeader           = NamePlatform.Class("header")
	clsDrawerPanel      = NamePlatform.Class("drawer-panel")
	clsAppName          = NamePlatform.Class("app-name")
	clsDrawerIdentity   = NamePlatform.Class("drawer-identity")
	clsDrawerSync       = NamePlatform.Class("drawer-sync")
	clsDrawerBrand      = NamePlatform.Class("drawer-brand")
	clsBrand            = NamePlatform.Class("brand")
	clsBrandMark        = NamePlatform.Class("brand-mark")
	clsBrandName        = NamePlatform.Class("brand-name")
	clsBrandMenu        = NamePlatform.Class("brand-menu")
	clsBrandTrigger     = NamePlatform.Class("brand-trigger")
	clsBrandPanel       = NamePlatform.Class("brand-panel")
	clsBrandPanelName   = NamePlatform.Class("brand-panel-name")
	clsBrandPanelVer    = NamePlatform.Class("brand-panel-version")
	clsBrandBackdrop    = NamePlatform.Class("brand-backdrop")
	clsHeaderTitle      = NamePlatform.Class("header-title")
	clsHeaderTitleText  = NamePlatform.Class("header-title-text")
	clsMsgSlot          = NamePlatform.Class("msg-slot")
	clsMsgTrack         = NamePlatform.Class("msg-track")
	clsMsg              = NamePlatform.Class("msg")
	clsMsgClose         = NamePlatform.Class("msg-close")
	clsMsgCloseIcon     = NamePlatform.Class("msg-close-icon")
	clsHeaderRight      = NamePlatform.Class("header-right")
	clsBody             = NamePlatform.Class("body")
	clsStage            = NamePlatform.Class("stage")
	clsPanel            = NamePlatform.Class("panel")
	clsScreen           = NamePlatform.Class("screen") // the frame of every screen: the same outline for all, always the panel's size
	clsMenu             = NamePlatform.Class("menu")
	clsNavbar           = NamePlatform.Class("navbar")
	ClsNavItem          = NamePlatform.Class("nav-item") // one entry of the menu: what a story counts to see the menu
	clsNavLink          = NamePlatform.Class("nav-link")
	clsLinkText         = NamePlatform.Class("link-text")
	ClsNavIcon          = NamePlatform.Class("nav-icon")
	clsHamburger        = NamePlatform.Class("hamburger")
	clsHamburgerBadge   = NamePlatform.Class("hamburger-badge")
	clsNavOverlay       = NamePlatform.Class("nav-overlay")
	clsMsgStack         = NamePlatform.Class("msg-stack")
	clsMsgSlotMobile    = NamePlatform.Class("msg-slot-mobile")
	clsSubmenu          = NamePlatform.Class("submenu")
	clsSubnavItem       = NamePlatform.Class("subnav-item")
	clsSubnavLink       = NamePlatform.Class("subnav-link")
	clsSubnavIcon       = NamePlatform.Class("subnav-icon")
	clsChevron          = NamePlatform.Class("chevron")
	clsNavParent        = NamePlatform.Class("nav-parent")
	clsNavGroupIcon     = NamePlatform.Class("nav-group-icon")
	clsNavParentBadge   = NamePlatform.Class("nav-parent-badge")
	clsNavActiveIcon    = NamePlatform.Class("nav-active-icon")
	clsHelpSlot         = NamePlatform.Class("help-slot")
	clsHelpBtn          = NamePlatform.Class("help-btn")
	clsHelpIcon         = NamePlatform.Class("help-icon")
	clsHelpPanel        = NamePlatform.Class("help-panel")
	clsWelcomeSteps     = NamePlatform.Class("welcome-steps")
	clsWelcomeStep      = NamePlatform.Class("welcome-step")
	clsWelcomeStepDone  = NamePlatform.Class("welcome-step-done")
	clsWelcomeStepCheck = NamePlatform.Class("welcome-step-check")
	clsWelcomeDismiss   = NamePlatform.Class("welcome-dismiss")
	clsAlertStrip       = NamePlatform.Class("alert-strip")
	clsAlertRow         = NamePlatform.Class("alert-row")
	clsAlertSubject     = NamePlatform.Class("alert-subject")
	clsAlertAction      = NamePlatform.Class("alert-action")
	clsRailFooter       = NamePlatform.Class("rail-footer")
	clsNavPin           = NamePlatform.Class("nav-pin")
	clsNavPinIcon       = NamePlatform.Class("nav-pin-icon")
)

const (
	textHelp           = "What is this module?"
	textMsgClose       = "Close"
	textWelcomeDismiss = "Got it"
	textGettingStarted = "Getting started"
	textAlertView      = "View"
	textAlertSeen      = "Mark as seen"
	textNavPin         = "Pin menu"
	textNavUnpin       = "Unpin menu"
)

// menuPinned keeps the menu pinned open on this screen; welcomeSeen, per screen, that the person already
// dismissed its getting-started steps (webtyp/preferences).
var (
	menuPinned  = preferences.OfThisDevice("menu-pinned")
	welcomeSeen = preferences.OfThePerson("welcome-seen")
)

const (
	IconUser        = svg.Icon("pd-user")
	IconBrand       = svg.Icon("pd-brand")
	iconMenu        = svg.Icon("pd-menu")
	iconChevronDown = svg.Icon("pd-chevron-down")
)

// UIModule is a module that provides its UI to the platform chassis.
// The chassis takes id/hash/route from ModelName() and the rest of the
// presentation from these methods.
type UIModule = layout.UIModule

func (p *Platform) WidgetName() widget.Name { return NamePlatform }
func (p *Platform) WidgetKind() widget.Kind { return widget.Menu }

// Platform is the typed skeleton root.
type Platform struct {
	Element

	// AppName titles the drawer on a phone when there is no Brand to lead it —
	// the panel opens wholesale there and there is room for a line of text. The
	// collapsed rail never shows it: text with no icon beside it would have to
	// appear from nowhere when the rail expands.
	//
	// It is a fallback for a missing Brand, not a second header: a Brand
	// supersedes it in the drawer, since showing both would say the app's own
	// name twice in the same panel. A platform with neither renders no head at
	// all above the drawer's nav.
	AppName string

	// AppVersion is shown with the app's name in the panel the header's mark
	// opens (what a support request asks for). Optional: empty shows the name
	// alone.
	AppVersion string

	// Brand is what the platform calls itself: the mark and the name at the
	// header's leading slot, mirrored at the head of the phone drawer where
	// there is no header to hold it. Tapping it — either surface — is the "go
	// home" control, landing on DefaultID (or the first viewable module).
	// Optional — a platform without a logo renders no brand slot, AppName
	// takes the drawer's head instead, and the header's message block stays
	// centred between nothing and the menu.
	Brand Brand

	// User is the logged-in identity. Required: the header's outer thirds and
	// the drawer's first entry are built from it.
	User Identity

	// UserActions slot — the app's own actions inside the user menu panel
	// (sign-out, site picker). The theme control is NOT one of them: the shell
	// always renders it in the same menu. Optional.
	// A factory, not a Component: the shell renders one menu per surface and a
	// single element cannot have two parents. Passing one instance put the same
	// element in both menus, which rendered twice with one id and left the copy
	// in the drawer inert.
	UserActions func() Component

	// UserRows are the app's rows of the user menu, between the theme and language controls and UserActions: each an
	// icon, a label, a detail and what choosing it does (the peripheral check, the demo case in effect). Optional.
	// A factory, like UserActions.
	UserRows func() []usermenu.Row

	// Status slot — shown at the header RIGHT, before the user menu: what the app
	// says about itself right now (connection state, a new version waiting).
	// Optional. A factory, like UserActions.
	Status func() Component

	// Sync is this device's offline work (view.Session.Sync): the chassis shows its bubble in the header and the
	// drawer, its tray of refused changes, and says where each save landed. nil = every change goes straight to the
	// server and nothing is shown.
	Sync             view.Sync
	ServerConnection view.ServerConnection // whether the server answers now (D23); nil = never shown
	connStatus       *connectionStatus

	// Assistant — optional in-browser AI assistant handed in already built (D5, api-harness rule 9).
	// Trigger renders immediately to the left of "(i)" in the header; Panel renders beside the stage.
	Assistant layout.Assistant

	// Modules registered in order — appearance order in the nav rail.
	Modules []UIModule

	// CanView decides which modules the shell presents. nil = none (closed by default):
	// pass layout/app's Menu.CanView, or your own rule.
	CanView func(resource string) bool

	// DefaultID is the ModelName() of the module to show initially.
	// If empty, the first module is used.
	DefaultID string

	// IdleTimeout is the number of seconds without user activity anywhere on
	// the page before OnIdle fires once. Activity is whatever
	// dom.OnUserActivity reports (pointer movement/press, keypress, wheel,
	// scroll) — see Init. 0 — the default — disables the idle lock entirely:
	// nothing is armed, no listener changes behavior.
	IdleTimeout int

	// OnIdle is called when IdleTimeout seconds pass without activity. Required
	// when IdleTimeout > 0 — Init panics otherwise (a configured idle lock with
	// no consequence would be a silent failure). The platform does NOT re-arm
	// after firing: the next activity starts a fresh period. Typical use: post
	// the logout route and reload.
	OnIdle func()

	// KeepAlive refreshes the server session while the user is genuinely active
	// (including peripheral input reported via dom.ReportUserActivity). Optional.
	KeepAlive func()

	// OnScreenShown is told the ModelName() of each screen the person opens, after it is shown. Optional: layout/app
	// passes it to the app's view.ScreenWatchers (an AI assistant, webtyp.com/webmcp).
	OnScreenShown func(id string)

	// internal state
	active              *SignalString
	deck                *layout.Deck // monta solo la pantalla activa y, durante la animación, la que sale
	menuOpen            *SignalBool
	navLocked           *SignalBool
	brandOpen           *SignalBool // the header's app panel (mark → name and version)
	expandedGroup       *SignalString
	notifications       *SignalNodes // desktop toasts (header msg-slot)
	notificationsMobile *SignalNodes // mobile toasts (msg-stack under the hamburger)
	navIcon             *SignalNodes
	navStowed           *SignalBool
	idle                *idleGuard
	busy                *busybar.BusyBar // the one waiting stripe at the top edge, fed by every rpc request
	groupActiveIcons    []groupIconSlot
	helpOpen            *SignalBool
	helpSlot            *SignalNodes
	helpPanel           *SignalNodes
	alertStrip          *SignalNodes

	// rawNotifications and helpToastID need no lock: every reader and writer — the auto-dismiss and idle timers
	// included (dom.AfterFunc) — runs on the interface's thread.
	rawNotifications []notification

	// helpToastID is the notification that shows the active module's
	// description (empty when it is not on screen).
	helpToastID string

	// lastScrollTop is the last position onScroll read; scroll events arrive on the interface's thread like
	// clicks.
	lastScrollTop float64
	scrollAnchor  float64
}

type groupIconSlot struct {
	id    string
	nodes *SignalNodes
}

func (p *Platform) getGroupIconSlot(id string) *SignalNodes {
	for _, s := range p.groupActiveIcons {
		if s.id == id {
			return s.nodes
		}
	}
	return nil
}

// scrollStowFloor is the minimum scroll offset from the top before the bar can stow.
// Keeps the bar stable near the very top of the page.
const scrollStowFloor = 24

// scrollDeltaThreshold is the intentional travel distance in either direction
// to trigger a stow or reveal. Filters out touch jitter while responding promptly.
const scrollDeltaThreshold = 12

type notification struct {
	Type msgtype.Type
	Msg  string
	ID   string
	// closable draws the small × in the corner. Only the module's help carries
	// it: a short message (one line) looks wrong with a box beside it, and a
	// tap on any message still closes it.
	closable bool
	// expiryNs is the auto-dismiss deadline; 0 = persistent. The
	// timer is stored on the notification so pause/resume can cancel and
	// re-arm it — see pauseToast/resumeToast.
	expiryNs time.Nano
	timer    time.Timer
}

// Duration is how long a notification stays before dismissing itself. A
// Duration is a DECISION, not a number: 0-as-persistent and -1-as-automatic
// Init initializes the platform state and routing.
func (p *Platform) Init(ctx Ctx) {
	p.active = NewString("")
	p.deck = layout.NewDeck(p.active)
	p.menuOpen = NewBool(false)
	pinned, _ := menuPinned.Get()
	p.navLocked = NewBool(pinned == "1")
	p.brandOpen = NewBool(false)
	p.expandedGroup = NewString("")
	p.notifications = NewNodes()
	p.notificationsMobile = NewNodes()
	p.navIcon = NewNodes()
	p.navStowed = NewBool(false)
	p.groupActiveIcons = nil
	p.helpOpen = NewBool(false)
	p.helpSlot = NewNodes()
	p.helpPanel = NewNodes()
	p.alertStrip = NewNodes()
	p.busy = &busybar.BusyBar{}
	rpc.WatchInFlight(p.busy.Track)
	if (p.Sync != nil || p.ServerConnection != nil) && p.connStatus == nil { // once: the subscription lives as long as the page
		p.connStatus = newConnectionStatus(p.Sync, p.ServerConnection, func(t msgtype.Type, msg string) { p.Notify(t, msg, Auto()) })
	}

	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok {
			p.groupActiveIcons = append(p.groupActiveIcons, groupIconSlot{
				id:    gm.ModelName(),
				nodes: NewNodes(),
			})
			for _, ch := range gm.Children() {
				if u, ok := ch.(UsesNotifier); ok {
					u.UseNotifier(p)
				}
			}
		}
		if u, ok := m.(UsesNotifier); ok {
			u.UseNotifier(p)
		}
	}

	if p.IdleTimeout > 0 && p.OnIdle == nil {
		panic("platformd: IdleTimeout requires OnIdle")
	}

	OnHashChange(func(hash string) {
		if len(hash) > 0 && hash[0] == '#' {
			p.Activate(hash[1:])
		}
	})

	// El scroll no burbujea: en captura sobre el documento es la única forma de que
	// el chasis vea el desplazamiento de un contenedor que pertenece a otro paquete.
	// (No llama a p.activity() aquí: dom.OnUserActivity, armado más abajo, ya
	// escucha "scroll" por su cuenta — llamarlo dos veces sería la misma señal
	// de presencia contada por partida doble.)
	OnScrollCapture(func(top float64) {
		p.onScroll(top)
	})

	// La presencia es un hecho del documento, no del subárbol de esta shell:
	// dom.OnUserActivity ve el movimiento del puntero, teclas, wheel y scroll
	// en cualquier parte de la página. Se registra una sola vez — Init corre
	// una sola vez por componente — así que no hace falta un flag "ya armado".
	if p.IdleTimeout > 0 {
		p.idle = newIdleGuard(p.IdleTimeout, p.OnIdle, p.KeepAlive)
		OnUserActivity(p.activity)
		p.activity() // abrir la app cuenta como presencia
	}

	hash := GetHash()
	if hash != "" && len(hash) > 0 && hash[0] == '#' {
		id := hash[1:]
		if p.isViewable(id) {
			p.Activate(id)
		} else {
			p.fallback()
		}
	} else {
		p.goHome()
	}
}

// goHome activa el módulo raíz: el mismo cálculo que Init usa cuando la app
// abre sin hash, reutilizado por el clic en la marca — pulsar el logo lleva
// al mismo sitio que abrir la app desde cero.
func (p *Platform) goHome() {
	if p.DefaultID != "" && p.isViewable(p.DefaultID) {
		p.Activate(p.DefaultID)
		return
	}
	p.fallback()
}

func (p *Platform) isViewable(id string) bool {
	if p.CanView == nil {
		return false
	}
	if p.CanView(id) {
		return true
	}
	for _, m := range p.Modules {
		if m.ModelName() == id {
			if gm, ok := m.(GroupModule); ok {
				for _, ch := range gm.Children() {
					if p.isViewable(ch.ModelName()) {
						return true
					}
				}
			}
		}
	}
	return false
}

// activeIcon es el glifo del módulo en el que estamos. iconMenu es el respaldo:
// UIModule permite que Icon() devuelva la cadena vacía, y un botón sin glifo no
// se puede pulsar porque no se ve.
func (p *Platform) activeIcon() svg.Icon {
	id := p.active.Get()
	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok {
			for _, child := range gm.Children() {
				if child.ModelName() == id {
					if ic := child.Icon(); ic != "" {
						return ic
					}
					if ic := gm.Icon(); ic != "" {
						return ic
					}
					break
				}
			}
		}
		if m.ModelName() == id {
			if ic := m.Icon(); ic != "" {
				return ic
			}
			break
		}
	}
	return iconMenu
}

// activity rearms the idle timer; called from every presence signal. The timer runs on the interface's thread
// (dom.AfterFunc), so it shares idleTimer with no lock; on the server, which has no live session, it never runs.
func (p *Platform) activity() {
	if p.idle != nil {
		p.idle.activity()
	}
}

// activeLabel returns the display label of the currently active module.
func (p *Platform) activeLabel() string {
	id := p.active.Get()
	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok {
			for _, child := range gm.Children() {
				if child.ModelName() == id {
					if l := child.Label(); l != "" {
						return l
					}
					return gm.Label()
				}
			}
		}
		if m.ModelName() == id {
			return m.Label()
		}
	}
	return ""
}

// onScroll guarda la barra de cabecera mientras el usuario baja en el contenido y la
// devuelve de inmediato en cuanto sube, siguiendo el estándar de la industria (Material 3 enterAlways / iOS Safari).
func (p *Platform) onScroll(top float64) {
	if top <= 0 {
		p.lastScrollTop = 0
		p.scrollAnchor = 0
		p.navStowed.Set(false)
		return
	}

	if top > p.lastScrollTop {
		// Moving down into content
		p.scrollAnchor = top
		if top > scrollStowFloor && top-p.lastScrollTop >= scrollDeltaThreshold {
			p.lastScrollTop = top
			p.navStowed.Set(true)
		} else {
			p.lastScrollTop = top
		}
	} else if top < p.lastScrollTop {
		// Moving up (user intends to navigate or search)
		if p.lastScrollTop-top >= scrollDeltaThreshold || top <= scrollStowFloor {
			p.lastScrollTop = top
			p.scrollAnchor = top
			p.navStowed.Set(false)
		} else {
			p.lastScrollTop = top
		}
	}
}

func (p *Platform) fallback() {
	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok {
			for _, ch := range gm.Children() {
				chID := ch.ModelName()
				if p.isViewable(chID) {
					p.Activate(chID)
					return
				}
			}
			continue
		}
		id := m.ModelName()
		if p.isViewable(id) {
			p.Activate(id)
			return
		}
	}
}

// Render builds the DOM tree (implements ViewRenderer).
// userMenu adapts the Identity contract into the component's plain props. The
// component must not know the contract: it lives below layout in the graph, and
// typing Identity there would invert the dependency.
//
// A fresh instance per call on purpose — the shell renders one for the header
// and one for the drawer, and a single *UserMenu cannot have two parents.
// brand builds the header's leading slot from the Brand contract. The mark is
// an <img> when the contract returns a URL and the default glyph otherwise —
// the avatar's exact treatment, mirrored.
// Clickable: the brand doubles as the "go home" control, the standard
// meaning of tapping a logo. It fires the same navigation Init runs when the
// app opens with no hash, on the header and the drawer alike — one behaviour
// for one glyph, wherever it is drawn.
func (p *Platform) brand() *Element {
	slot := Div().Set(clsBrand.AsAttr())
	if url := p.Brand.BrandMark(); url != "" {
		slot.Child(NewElement("img").
			Set(clsBrandMark.AsAttr()).
			Attr("src", url).
			Attr("alt", p.Brand.BrandName()).
			Attr("loading", "lazy"))
	} else {
		slot.Child(IconBrand.Render(string(clsBrandMark)))
	}
	slot.Child(Span().Set(clsBrandName.AsAttr()).Text(p.Brand.BrandName()))
	slot.OnClick(func(Event) { p.goHome() })
	return slot
}

// appMenu is the header's leading control: the app's mark, which opens a small
// panel with the app's name and version. It follows the user menu's native
// <details> pattern (no script; a viewport backdrop closes it with a tap
// anywhere else). The drawer's own brand, on a phone, stays the "go home"
// control: there the name is the head of the panel, so nothing competes.
func (p *Platform) appMenu() *Element {
	name := p.AppName
	if p.Brand != nil {
		name = p.Brand.BrandName()
	}

	trigger := Summary().Set(clsBrandTrigger.AsAttr()).Attr("aria-label", name)
	if p.Brand != nil {
		if url := p.Brand.BrandMark(); url != "" {
			trigger.Child(NewElement("img").
				Set(clsBrandMark.AsAttr()).
				Attr("src", url).
				Attr("alt", "").
				Attr("loading", "lazy"))
		} else {
			trigger.Child(IconBrand.Render(string(clsBrandMark)))
		}
	} else {
		trigger.Child(IconBrand.Render(string(clsBrandMark)))
	}

	panel := Div().Set(clsBrandPanel.AsAttr()).
		Child(Span().Set(clsBrandPanelName.AsAttr()).Text(name))
	if p.AppVersion != "" {
		panel.Child(Span().Set(clsBrandPanelVer.AsAttr()).Text(p.AppVersion))
	}

	// Mirrored into a signal because <details> writes its native `open` onto
	// itself, which the backdrop (a sibling) cannot select on — the user menu's
	// mechanism, same reason.
	backdrop := Div().Set(clsBrandBackdrop.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return p.brandOpen.Get() })

	menu := Details().Set(clsBrandMenu.AsAttr()).
		Child(trigger).
		Child(backdrop).
		Child(panel)

	// The header toggles the phone drawer on any tap: a tap that opens this
	// panel must not also open the drawer.
	menu.OnClick(func(e Event) { e.StopPropagation() })
	menu.OnToggle(func(Event) {
		if ref, ok := menu.Ref(); ok {
			p.brandOpen.Set(ref.GetAttr("open") != "<null>")
		}
	})
	backdrop.OnClick(func(Event) {
		if ref, ok := menu.Ref(); ok {
			ref.RemoveAttr("open")
		}
		p.brandOpen.Set(false)
	})

	return menu
}

func (p *Platform) userMenu() Component {
	var actions Component
	if p.UserActions != nil {
		actions = p.UserActions()
	}
	var rows []usermenu.Row
	if p.UserRows != nil {
		rows = p.UserRows()
	}
	return &usermenu.UserMenu{
		Name:     p.User.UserName(),
		Avatar:   p.User.UserAvatar(),
		Roles:    p.User.UserRoles(),
		Fallback: IconUser,
		// Theme and language are the shell's, not the app's: every platform
		// gets the same controls in the same place, and no app wires one. The
		// language picker hides itself when the page offers one language.
		Preferences: []Component{&themetoggle.ThemeToggle{}, &languagepicker.LanguagePicker{}},
		Rows:        rows,
		Actions:     actions,
	}
}

func (p *Platform) Render() *Element {
	root := Div().Set(clsRoot.AsAttr())

	// Touch swipe direction detection: enables header hide/reveal even on short
	// content or when swiping on non-scrolling areas of the mobile screen.
	var touchStartY float64
	root.OnTouchStart(func(e Event) {
		touchStartY = e.ClientY()
	})
	root.OnTouchMove(func(e Event) {
		y := e.ClientY()
		if touchStartY <= 0 || y <= 0 {
			return
		}
		delta := touchStartY - y
		if delta > 16 {
			// Swiped up -> advance into content -> stow header
			p.navStowed.Set(true)
		} else if delta < -16 {
			// Swiped down -> user intends to navigate or search -> reveal header immediately
			p.navStowed.Set(false)
		}
	})
	root.OnTouchEnd(func(Event) {
		touchStartY = 0
	})

	root.Child(p.busy)

	// ── header ───────────────────────────────────────────────────────────────
	header := Header().Set(clsHeader.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return !p.navStowed.Get() || p.menuOpen.Get() }).
		OnClick(func(Event) { p.menuOpen.Toggle() })

	// The leading slot: the app's mark. The app's NAME and version are not
	// drawn here — they compete with the module's name, which is what the
	// person is looking at — but are one tap away, in the panel the mark opens.
	if p.Brand != nil || p.AppName != "" {
		header.Child(p.appMenu())
	}

	// The module's name, large beside the app's mark on a desktop, centred on a
	// phone. It is the page's single <h1> (an accessibility contract: one h1 per
	// page); inside the content only <h2> sections exist.
	headerTitle := Div().Set(clsHeaderTitle.AsAttr()).
		Child(H1().Set(clsHeaderTitleText.AsAttr()).BindTextFunc(p.activeLabel))
	header.Child(headerTitle)

	// Chassis singleton: one per page by construction, so a stable global id is
	// the intended use of ID() (see webtyp/dom, "Element ids are owned by dom").
	// The slot only holds the header's free space; the messages ride the track
	// laid over it, so a long one wraps inside that space instead of widening
	// the slot and pushing the header onto a second row.
	msgSlot := Div().Set(clsMsgSlot.AsAttr()).ID("pd-msg-slot").
		Child(Div().Set(clsMsgTrack.AsAttr()).BindChildren(p.notifications))
	header.Child(msgSlot)

	// Optional AI assistant trigger ("✦ AI"), immediately to the left of "(i)" (D5).
	if p.Assistant != nil {
		header.Child(p.Assistant.Trigger())
	}

	// The module's help (i) sits left of the user menu on a desktop and left of
	// the menu button on a phone, where the right group is hidden. It is not in
	// the title: the title keeps only the module's name.
	header.Child(Div().Set(clsHelpSlot.AsAttr()).BindChildren(p.helpSlot))

	right := Div().Set(clsHeaderRight.AsAttr()).
		OnClick(func(e Event) { e.StopPropagation() })
	if p.connStatus != nil {
		right.Child(p.connStatus.button())
		if p.connStatus.dialog != nil {
			header.Child(p.connStatus.dialog) // in the header, not the right group: the right group is hidden on a phone
		}
	}
	if p.idle != nil && p.idle.dialog != nil {
		header.Child(p.idle.dialog)
	}
	if p.Status != nil {
		right.Child(p.Status())
	}
	if p.User != nil {
		right.Child(p.userMenu())
	}

	header.Child(right)

	mobileBadge := Span().Set(clsHamburgerBadge.AsAttr())
	if badge := p.menuBadge(); badge != nil {
		mobileBadge.BindText(badge.Count).
			BindStateFunc(widget.Open, func() bool { return badge.Visible.Get() })
	}
	header.Child(mobileBadge)
	hamburger := Button().Set(clsHamburger.AsAttr()).
		Attr("aria-label", "Menu").
		BindChildren(p.navIcon).
		ID("pd-hamburger-btn")
	header.Child(hamburger)

	root.Child(header)

	helpPanelDiv := Div().Set(clsHelpPanel.AsAttr()).
		Attr("role", "note").
		BindStateFunc(widget.Open, func() bool { return p.helpOpen.Get() }).
		BindChildren(p.helpPanel)
	root.Child(helpPanelDiv)

	// ── mobile message stack (mobile only) ─────────────────────────────────
	// The toasts' phone home, docked to the top-end.
	msgStack := Div().Set(clsMsgStack.AsAttr())
	// Open only while it holds a message: closed, it takes no room, so its
	// padding never catches a tap meant for the page under it.
	msgSlotMobile := Div().Set(clsMsgSlotMobile.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return len(p.notificationsMobile.Get()) > 0 }).
		BindChildren(p.notificationsMobile)
	msgStack.Child(msgSlotMobile)
	// Added as the root's LAST child below — see that site for why DOM order
	// matters there (the stack ties with the drawer/overlay at --z-dropdown).

	// ── nav overlay backdrop (mobile) ────────────────────────────────────────
	overlay := Div().Set(clsNavOverlay.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return p.menuOpen.Get() })
	overlay.OnClick(func(Event) {
		p.menuOpen.Set(false)
	})
	root.Child(overlay)

	// ── body (Sidebar wrapping stage and nav) ────────────────────────────────
	body := Div().Set(clsBody.AsAttr())

	// ── main stage ───────────────────────────────────────────────────────────
	stage := Main().Set(clsStage.AsAttr())

	alertStripDiv := Div().Set(clsAlertStrip.AsAttr()).Attr("role", "status").BindChildren(p.alertStrip)
	stage.Child(alertStripDiv)

	for _, m := range p.Modules {
		m := m
		if gm, ok := m.(GroupModule); ok {
			for _, child := range gm.Children() {
				child := child
				cID := child.ModelName()
				if !p.isViewable(cID) {
					continue
				}
				stage.Child(p.screenPanel(cID, child.Cards()))
			}
			continue
		}

		id := m.ModelName()
		if !p.isViewable(id) {
			continue
		}
		stage.Child(p.screenPanel(id, m.Cards()))
	}
	body.Child(stage)
	if p.Assistant != nil {
		body.Child(p.Assistant.Panel())
	}

	// ── navigation menu (rail) ───────────────────────────────────────────────
	nav := Nav().Set(clsMenu.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return p.menuOpen.Get() }).
		BindStateFunc(widget.Locked, func() bool { return p.navLocked.Get() })
	navbar := Ul().Set(clsNavbar.AsAttr())

	for _, m := range p.Modules {
		m := m
		id := m.ModelName()
		if !p.isViewable(id) {
			continue
		}

		if gm, ok := m.(GroupModule); ok {
			children := gm.Children()
			viewable := make([]UIModule, 0, len(children))
			for _, ch := range children {
				if p.isViewable(ch.ModelName()) {
					viewable = append(viewable, ch)
				}
			}
			if len(viewable) == 0 {
				continue
			}
			// A group with a single viewable screen adds an unnecessary click:
			// promote that screen to a direct top-level nav item.
			if len(viewable) == 1 {
				m = viewable[0]
				id = m.ModelName()
			} else {
				navItem := Li().Set(ClsNavItem.AsAttr()).
					BindStateFunc(widget.Open, func() bool {
						return p.expandedGroup.Get() == id
					})

				parentLink := A("#"+id).Set(clsNavParent.AsAttr()).
					Attr("data-id", id).
					BindStateFunc(widget.Open, func() bool {
						return p.expandedGroup.Get() == id
					}).
					BindStateFunc(widget.Current, func() bool {
						// Read both signals unconditionally so reactive tracking subscribes to both.
						activeID := p.active.Get()
						if p.expandedGroup.Get() == id {
							return false
						}
						for _, ch := range viewable {
							if ch.ModelName() == activeID {
								return true
							}
						}
						return false
					})

				slotNodes := p.getGroupIconSlot(id)
				if slotNodes == nil {
					slotNodes = NewNodes()
				}
				activeIconSlot := Span().Set(clsNavActiveIcon.AsAttr()).BindChildren(slotNodes)
				parentLink.Child(activeIconSlot)

				if icon := gm.Icon(); icon != "" {
					parentLink.Child(icon.Render(string(clsNavGroupIcon)))
				}
				parentLink.Child(Span().Set(clsLinkText.AsAttr()).Text(gm.Label()))
				hasBadge := false
				badgeSlot := Span().Set(clsNavParentBadge.AsAttr())
				if b, ok := m.(Badged); ok {
					if badge := b.Badge(); badge != nil {
						hasBadge = true
						badgeSlot.Child(badge.Render())
					}
				}
				badgeSlot.BindStateFunc(widget.Open, func() bool {
					return hasBadge && p.expandedGroup.Get() != id
				})
				parentLink.Child(badgeSlot)
				parentLink.Child(iconChevronDown.Render(string(clsChevron)))

				// submenuRef: the group usually sits at the bottom of a rail taller than
				// the viewport, so opening it reveals its rows below the fold; the click
				// scrolls them into view (see the OnClick below).
				var submenuRef interface{ Ref() (Reference, bool) }

				parentLink.OnClick(func(Event) {
					if p.expandedGroup.Get() == id {
						p.expandedGroup.Set("")
					} else {
						p.expandedGroup.Set(id)
						if ref, ok := submenuRef.Ref(); ok {
							ref.ScrollIntoView()
						}
						p.Activate(viewable[0].ModelName())
					}
				})

				navItem.Child(parentLink)

				submenu := Ul().Set(clsSubmenu.AsAttr()).
					BindStateFunc(widget.Open, func() bool {
						return p.expandedGroup.Get() == id
					})
				submenuRef = submenu

				for _, ch := range viewable {
					ch := ch
					chID := ch.ModelName()

					chLink := A("#"+chID).Set(clsSubnavLink.AsAttr()).
						Attr("data-id", chID).
						BindStateFunc(widget.Current, func() bool { return p.active.Get() == chID })

					if icon := ch.Icon(); icon != "" {
						chLink.Child(icon.Render(string(clsSubnavIcon)))
					}
					chLink.Child(Span().Set(clsLinkText.AsAttr()).Text(ch.Label()))
					if b, ok := ch.(Badged); ok {
						if badge := b.Badge(); badge != nil {
							chLink.Child(badge.Render())
						}
					}

					submenu.Child(Li().Set(clsSubnavItem.AsAttr()).Child(chLink))
				}

				navItem.Child(submenu)
				navbar.Child(navItem)
				continue
			}
		}

		link := A("#"+id).Set(clsNavLink.AsAttr()).
			Attr("data-id", id).
			BindStateFunc(widget.Current, func() bool { return p.active.Get() == id })

		if icon := m.Icon(); icon != "" {
			link.Child(icon.Render(string(ClsNavIcon)))
		}
		link.Child(Span().Set(clsLinkText.AsAttr()).Text(m.Label()))
		if b, ok := m.(Badged); ok {
			if badge := b.Badge(); badge != nil {
				link.Child(badge.Render())
			}
		}

		navbar.Child(Li().Set(ClsNavItem.AsAttr()).Child(link))
	}

	// The drawer's head. On a phone this is where the brand rides — there is
	// no header to hold it — and on a wide screen the header carries it while
	// this panel floats out above the rail on hover.
	// One panel holding the head and the navbar. On a wide screen the whole
	// panel is what floats out over the content on hover — if the head expanded
	// inside the rail's flow instead, the rail would widen and push the stage.
	drawerPanel := Div().Set(clsDrawerPanel.AsAttr())

	// The brand leads the drawer and doubles as its "go home" control — tap
	// the mark, land back on the root module, the same gesture the header
	// offers. Wrapped in its own OnlyOn(Mobile) part: on a wide screen the
	// header already carries the brand, top-left, at all times — showing it
	// again in the hover-revealed rail panel would say the app's own name
	// twice on screen at once. AppName is the fallback for a platform with no
	// Brand: plain text, since there is no mark to make tappable. Brand and
	// AppName never render together — a phone showing both would say the
	// app's own name twice in the same panel — and AppName deliberately has
	// no CueWithin to reveal it on a wide screen either: the drawer opens
	// wholesale on a phone so a line of text costs nothing, while in the
	// collapsed rail it would have to materialise when the rail expands and
	// push everything under it down.
	if p.Brand != nil {
		drawerPanel.Child(Div().Set(clsDrawerBrand.AsAttr()).Child(p.brand()))
	} else if p.AppName != "" {
		drawerPanel.Child(Div().Set(clsAppName.AsAttr()).Text(p.AppName))
	}

	drawerPanel.Child(navbar)

	pinBtn := Button().Set(clsNavPin.AsAttr()).
		Attr("type", "button").
		BindAttrFunc("aria-label", func() string {
			if p.navLocked.Get() {
				return lang.Translate(textNavUnpin).String()
			}
			return lang.Translate(textNavPin).String()
		}).
		BindAttrFunc("title", func() string {
			if p.navLocked.Get() {
				return lang.Translate(textNavUnpin).String()
			}
			return lang.Translate(textNavPin).String()
		}).
		BindStateFunc(widget.Current, func() bool { return p.navLocked.Get() }).
		OnClick(func(Event) {
			next := !p.navLocked.Get()
			p.navLocked.Set(next)
			var err error
			if next {
				err = menuPinned.Set("1")
			} else {
				err = menuPinned.Forget()
			}
			if err != nil {
				Log(err)
			}
		}).
		Child(pushpin.Ref.Render(string(clsNavPinIcon)))
	drawerPanel.Child(Div().Set(clsRailFooter.AsAttr()).Child(pinBtn))

	// The identity block trails the nav, not leads it: on open, what to DO
	// matters more than who is signed in. It is a second menu instance, for
	// the phone — there is no header there to hold the first one. This costs
	// nothing now that the contract returns strings — two elements built from
	// the same facts, of which exactly one is ever visible. It was impossible
	// while identity was a Component slot: one element has one parent.
	// Wrapped in a part this package can switch off: the component's own class
	// belongs to the component, and the shell needs somewhere to say "not on a
	// wide screen, where the header already has one".
	if p.connStatus != nil {
		drawerPanel.Child(Div().Set(clsDrawerSync.AsAttr()).Child(p.connStatus.button()))
	}
	if p.Status != nil { // the header's right group is hidden on a phone
		drawerPanel.Child(Div().Set(clsDrawerSync.AsAttr()).Child(p.Status()))
	}
	if p.User != nil {
		drawerPanel.Child(Div().Set(clsDrawerIdentity.AsAttr()).Child(p.userMenu()))
	}

	nav.Child(drawerPanel)
	body.Child(nav)

	root.Child(body)

	// The mobile toast stack is the root's LAST child: its Docked(Viewport)
	// ties with the drawer and the nav-overlay at --z-dropdown (platformd is
	// a Menu-kind widget, so --z-toast is not reachable from here), and the
	// cascade breaks the tie by DOM order — a toast must paint above the
	// drawer's veil, not under it.
	root.Child(msgStack)

	return root
}

// toastNodes builds one toast element per raw notification. Called twice per
// refresh with different suffixes: the same notification renders into the
// desktop header slot AND the mobile stack, and the two must be distinct
// *Elements — one element cannot have two parents — so their IDs/keys differ
// by suffix and each BindChildren reconciles its own set.
//
// Accessibility: role=status (aria-live polite) announces info/success
// without stealing focus; role=alert (assertive) is for warnings and errors,
// which are announcements, not focus grabs. This is the only thing severity
// still drives — every message shares one visual class (clsMsg, styled once
// in css.go with no per-type variant) after a reported bug where the mobile
// and desktop toasts, and the delete-confirmation dialog, each showed a
// different color because each was its own declaration. role isn't a CSS
// class, so it never risked the same drift.
//
// The module's help carries a small × in its top-end corner (see
// notification.closable); tapping any toast closes it, and the auto-dismiss
// timer keeps running alongside. Pause-on-hover lets a long message hold the
// screen; focusin/focusout mirror it for the keyboard, which reaches the ×.
func (p *Platform) toastNodes(suffix string) []*Element {

	nodes := make([]*Element, 0, len(p.rawNotifications))
	for _, n := range p.rawNotifications {
		role := "status"
		switch n.Type {
		case msgtype.Warning, msgtype.Error:
			role = "alert"
		}

		id := n.ID
		toast := Div().Set(clsMsg.AsAttr()).
			Key(id+suffix).
			Attr("role", role).
			Child(Span().Text(n.Msg)).
			Child(Button().Set(clsMsgClose.AsAttr()).
				Attr("aria-label", lang.Translate(textMsgClose).String()).
				Child(close.Ref.Render(string(clsMsgCloseIcon))).
				OnClick(func(e Event) {
					e.StopPropagation()
					p.dismiss(id)
				}))
		nodes = append(nodes, toast.
			OnClick(func(e Event) {
				e.StopPropagation()
				p.dismiss(id)
			}).
			OnMouseEnter(func(Event) { p.pauseToast(id) }).
			OnMouseLeave(func(Event) { p.resumeToast(id) }).
			OnFocusIn(func(Event) { p.pauseToast(id) }).
			OnFocusOut(func(Event) { p.resumeToast(id) }))
	}
	return nodes
}

// Notify queues a typed notification in both viewport slots (header on
// desktop, msg-stack on mobile). The duration is a decision, not a number:
// Auto() sizes it to the message, Persistent() leaves it until dismissed,
// For(ms) pins it. Errors are the one case that must not vanish on their own
// — hand them Persistent(), or a generous For().
//
// A new message replaces the module's help message.
func (p *Platform) Notify(t msgtype.Type, msg string, d Duration) {
	p.closeHelp()
	p.notify(t, msg, d, false)
}

// notify queues the notification and returns its id (the id of the identical
// one already on screen, when it is not stacked again). closable: see
// notification.closable.
func (p *Platform) notify(t msgtype.Type, msg string, d Duration, closable bool) string {
	// An error whose length was left to the platform stays until dismissed
	// (WCAG 2.2.1): a message that vanishes before it is read defeats the
	// report. An explicit For(ms) is the caller's decision and is respected.
	if t == msgtype.Error && d.IsAuto() {
		d = Persistent()
		closable = true
	}
	// The same message already on screen is not stacked again — a failing
	// auto-save would otherwise pile one identical toast per field commit.
	// A timed one gets its window restarted instead.
	for i := range p.rawNotifications {
		n := &p.rawNotifications[i]
		if n.Type != t || n.Msg != msg {
			continue
		}
		if n.timer != nil && d.HasTimer() {
			ms := d.Millis(msg)
			n.timer.Stop()
			id := n.ID
			n.expiryNs = time.NowNano() + time.Nano(ms)*nanosPerMilli
			n.timer, _ = AfterFunc(ms, func() { p.dismiss(id) })
		}
		id := n.ID
		return id
	}
	ms := 0
	if d.HasTimer() {
		ms = d.Millis(msg)
	}
	n := notification{
		Type:     t,
		Msg:      msg,
		closable: closable,
		ID:       "pd-notification-" + p.GetID() + "-" + Sprint(int64(time.NowNano())),
	}
	if ms > 0 {
		n.expiryNs = time.NowNano() + time.Nano(ms)*nanosPerMilli
		n.timer, _ = AfterFunc(ms, func() { p.dismiss(n.ID) })
	}
	p.rawNotifications = append(p.rawNotifications, n)

	p.notifications.Set(p.toastNodes(""))
	p.notificationsMobile.Set(p.toastNodes("-m"))
	return n.ID
}

// dismiss removes the notification with the given id — from a tap on the
// toast itself, or from the auto-dismiss timer firing. The timer is stopped
// on the manual path so it cannot fire later against a removed notification
// (the auto path's timer has already fired).
func (p *Platform) dismiss(id string) {
	for i, n := range p.rawNotifications {
		if n.ID == id {
			if n.timer != nil {
				n.timer.Stop()
				n.timer = nil
			}
			p.rawNotifications = append(p.rawNotifications[:i], p.rawNotifications[i+1:]...)
			p.notifications.Set(p.toastNodes(""))
			p.notificationsMobile.Set(p.toastNodes("-m"))
			return
		}
	}
}

// pauseToast stops a notification's auto-dismiss timer, remembered so the
// pause is transparent: the deadline stays fixed, and resume re-arms with
// whatever remains of it. Hovering or focusing a toast is the user saying
// "I'm still reading this" — the timer must not run through that.
func (p *Platform) pauseToast(id string) {
	for i := range p.rawNotifications {
		n := &p.rawNotifications[i]
		if n.ID != id {
			continue
		}
		if n.timer != nil {
			n.timer.Stop()
			n.timer = nil
		}
		break
	}
}

// resumeToast re-arms the auto-dismiss timer for the time remaining on the
// original deadline. A persistent notification (no deadline) or an already
// dismissed one is a no-op.
func (p *Platform) resumeToast(id string) {
	for i := range p.rawNotifications {
		n := &p.rawNotifications[i]
		if n.ID != id {
			continue
		}
		if n.expiryNs > 0 && n.timer == nil {
			if remaining := n.expiryNs - time.NowNano(); remaining > 0 {
				id := n.ID
				n.timer, _ = AfterFunc(int(remaining/nanosPerMilli), func() { p.dismiss(id) })
			}
		}
		break
	}
}

func (p *Platform) notificationCount() int {
	return len(p.rawNotifications)
}

// Activate programmatically switches to a module by ID
// (also updates window.location.hash on wasm builds).
func (p *Platform) clearErrors() {
	kept := p.rawNotifications[:0]
	changed := false
	for _, n := range p.rawNotifications {
		if n.Type == msgtype.Error {
			if n.timer != nil {
				n.timer.Stop()
				n.timer = nil
			}
			changed = true
			continue
		}
		kept = append(kept, n)
	}
	p.rawNotifications = kept
	if changed {
		p.notifications.Set(p.toastNodes(""))
		p.notificationsMobile.Set(p.toastNodes("-m"))
	}
}

func (p *Platform) Activate(moduleID string) {
	if !p.isViewable(moduleID) {
		return
	}

	// If moduleID is a GroupModule itself, activate its first viewable child instead!
	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok && m.ModelName() == moduleID {
			for _, ch := range gm.Children() {
				if p.isViewable(ch.ModelName()) {
					p.Activate(ch.ModelName())
					return
				}
			}
		}
	}

	p.clearErrors()
	var foundParentID string
	targetModule := p.moduleByID(moduleID)
	if targetModule != nil {
		for _, m := range p.Modules {
			if gm, ok := m.(GroupModule); ok {
				for _, ch := range gm.Children() {
					if ch.ModelName() == moduleID {
						foundParentID = gm.ModelName()
						break
					}
				}
			}
		}
	}

	if foundParentID != "" {
		p.expandedGroup.Set(foundParentID)
	} else {
		p.expandedGroup.Set("")
	}

	if p.active.Get() == moduleID && !p.menuOpen.Get() {
		return
	}

	p.deck.Open(moduleID)
	p.menuOpen.Set(false)

	if targetModule != nil {
		targetModule.Activate()
		p.refreshHelp(targetModule)
		p.refreshAlerts(targetModule)
		if p.OnScreenShown != nil {
			p.OnScreenShown(moduleID)
		}
	} else {
		p.closeHelp()
		p.helpSlot.Set(nil)
		p.helpPanel.Set(nil)
		p.alertStrip.Set(nil)
	}

	p.navIcon.Set([]*Element{p.activeIcon().Render(string(ClsNavIcon)).Key("hmod-" + moduleID)})

	for _, s := range p.groupActiveIcons {
		if s.id == foundParentID && targetModule != nil {
			if ic := targetModule.Icon(); ic != "" {
				s.nodes.Set([]*Element{ic.Render(string(ClsNavIcon)).Key("gact-" + s.id + "-" + moduleID)})
			} else {
				s.nodes.Set(nil)
			}
		} else {
			s.nodes.Set(nil)
		}
	}

	// Cambiar de sección reinicia el cromo: el módulo nuevo empieza desde arriba y
	// con el botón a mano.
	p.lastScrollTop = 0
	p.scrollAnchor = 0
	p.navStowed.Set(false)

	// Update window hash if needed
	if GetHash() != "#"+moduleID {
		SetHash("#" + moduleID)
	}
}

func (p *Platform) moduleByID(id string) UIModule {
	for _, m := range p.Modules {
		if gm, ok := m.(GroupModule); ok {
			for _, ch := range gm.Children() {
				if ch.ModelName() == id {
					return ch
				}
			}
		}
		if m.ModelName() == id {
			return m
		}
	}
	return nil
}

func (p *Platform) refreshHelp(m UIModule) {
	d, ok := m.(Described)
	if !ok || d.Description() == "" {
		p.closeHelp()
		p.helpSlot.Set(nil)
		p.helpPanel.Set(nil)
		return
	}

	text := lang.Translate(d.Description()).String()
	hasSteps := len(d.Steps()) > 0
	seen := welcomeSeen.For(m.ModelName())
	_, alreadySeen := seen.Get()
	// Only a browser keeps what was seen: a page drawn on the server never opens the steps by itself.
	firstVisit := hasSteps && !alreadySeen && LocalStorageAvailable()
	p.closeHelp()
	if firstVisit {
		p.openHelp(text, hasSteps)
	}

	button := Button().Set(clsHelpBtn.AsAttr()).Key("help-"+m.ModelName()).
		Attr("aria-label", lang.Translate(textHelp).String()).
		Child(circleinfo.Ref.Render(string(clsHelpIcon))).
		OnClick(func(e Event) {
			e.StopPropagation()
			if p.helpShown() {
				p.closeHelp()
				return
			}
			p.openHelp(text, hasSteps)
		})

	// The description rides the header's message slot like every other message;
	// the panel under the header only exists for the getting-started steps.
	var panelNodes []*Element
	if hasSteps {
		panelNodes = append(panelNodes, H2().Text(lang.Translate(textGettingStarted).String()))
		stepsContainer := Div().Set(clsWelcomeSteps.AsAttr())
		for _, s := range d.Steps() {
			row := Div().Set(clsWelcomeStep.AsAttr())
			if s.Done {
				row.Set(clsWelcomeStepDone.AsAttr())
				row.Child(Span().Set(clsWelcomeStepCheck.AsAttr()).Text("✓ "))
			}
			row.Child(Span().Text(lang.Translate(s.Label).String()))
			stepsContainer.Child(row)
		}
		panelNodes = append(panelNodes, stepsContainer)

		dismissBtn := Button().Set(clsWelcomeDismiss.AsAttr()).
			Text(lang.Translate(textWelcomeDismiss).String()).
			OnClick(func(e Event) {
				e.StopPropagation()
				if err := seen.Set("1"); err != nil {
					Log(err)
				}
				p.closeHelp()
			})
		panelNodes = append(panelNodes, dismissBtn)
	}

	p.helpSlot.Set([]*Element{button})
	p.helpPanel.Set(panelNodes)
}

// openHelp shows the module's description as a message like any other — same
// slot, same ×, same auto-dismiss — until it times out, is closed, another
// message replaces it or "?" is tapped again; it also opens the steps panel when the module has steps — without them the panel
// is empty and must stay closed.
func (p *Platform) openHelp(text string, withSteps bool) {
	p.helpOpen.Set(withSteps)
	id := p.notify(msgtype.Info, text, Auto(), true)
	p.helpToastID = id
}

// closeHelp removes the help message, if it is on screen, and closes the steps
// panel.
func (p *Platform) closeHelp() {
	p.helpOpen.Set(false)
	id := p.helpToastID
	p.helpToastID = ""
	if id != "" {
		p.dismiss(id)
	}
}

// helpShown reports whether the help message is still on screen — a tap on the
// message itself dismisses it without going through closeHelp.
func (p *Platform) helpShown() bool {
	for _, n := range p.rawNotifications {
		if n.ID == p.helpToastID {
			return p.helpToastID != ""
		}
	}
	return false
}

func (p *Platform) refreshAlerts(m UIModule) {
	a, ok := m.(AlertedModule)
	if !ok {
		p.alertStrip.Set(nil)
		return
	}
	alerts := a.UnseenAlerts()
	var rows []*Element
	for _, al := range alerts {
		al := al
		row := Div().Set(clsAlertRow.AsAttr()).Key("alert-" + al.ID)
		row.Child(Span().Set(clsAlertSubject.AsAttr()).Text(al.Subject))
		if al.OnView != nil {
			row.Child(Button().Set(clsAlertAction.AsAttr()).Text(lang.Translate(textAlertView).String()).OnClick(func(e Event) {
				al.OnView()
				p.refreshAlerts(m)
			}))
		}
		if al.OnSeen != nil {
			row.Child(Button().Set(clsAlertAction.AsAttr()).Text(lang.Translate(textAlertSeen).String()).OnClick(func(e Event) {
				al.OnSeen()
				p.refreshAlerts(m)
			}))
		}
		rows = append(rows, row)
	}
	p.alertStrip.Set(rows)
}

// nanosPerMilli converts the milliseconds of a toast's life (dom.AfterFunc) to the nanoseconds of its deadline.
const nanosPerMilli time.Nano = 1000000

// screenPanel es la sección de una pantalla; su vista se monta solo mientras la pantalla está activa o saliendo
// (layout.Deck).
func (p *Platform) screenPanel(id string, cards layout.Cards) *Element {
	panel := Section().Set(clsPanel.AsAttr()).
		Key(id).
		Attr("data-id", id).
		BindStateFunc(widget.Current, func() bool { return p.active.Get() == id })
	if cards.PrimaryCard == nil {
		return panel
	}
	return panel.Child(p.deck.Show(id, func() *Element {
		return Div().Set(clsScreen.AsAttr()).Child(screenCards(cards))
	}))
}
