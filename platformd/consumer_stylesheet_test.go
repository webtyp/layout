//go:build !wasm

package platformd

import (
	"strings"

	"testing"

	platformdassets "webtyp.com/layout/platformd/buildassets"
	"webtyp.com/layout"
	"webtyp.com/msgtype"
	"webtyp.com/view"

	"webtyp.com/css"
	"webtyp.com/dom"
	. "webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/svg"
)

// twoCardsModule is a screen with both cards: primary, and a secondary card with controls, list and footer.
type twoCardsModule struct {
	mockModule
	startPrimary bool
	split        view.CardSplit
}

func (m *twoCardsModule) Cards() layout.Cards {
	var focus *view.CardFocus
	if m.startPrimary {
		focus = view.NewCardFocus()
		focus.ShowPrimary()
	}
	return layout.Cards{
		PrimaryCard:   html.Div().Text("main"),
		SecondaryCard: view.SecondaryCard{Controls: html.Div().Text("controls"), List: html.Div().Text("list"), Footer: html.Div().Text("footer"), Split: m.split},
		Focus:         focus,
	}
}

// testIdentity is the smallest thing that satisfies the Identity contract.
type testIdentity struct{}

func (testIdentity) UserName() string    { return "Tester" }
func (testIdentity) UserAvatar() string  { return "" }
func (testIdentity) UserRoles() []string { return []string{"QA", "Soporte"} }

// testBrand is the smallest thing that satisfies the Brand contract.
type testBrand struct {
	name string
	mark string
}

func (b testBrand) BrandName() string { return b.name }
func (b testBrand) BrandMark() string { return b.mark }

// ruleBlock returns the declaration block of the first rule whose selector
// contains want, or "" when absent.
func ruleBlock(cssStr, want string) string {
	i := strings.Index(cssStr, want)
	if i == -1 {
		return ""
	}
	start := strings.Index(cssStr[i:], "{")
	if start == -1 {
		return ""
	}
	body := cssStr[i+start:]
	end := strings.Index(body, "}")
	if end == -1 {
		return ""
	}
	return body[:end]
}

// TestHoverOnANavLinkDoesNotResizeIt is the net that keeps the rail from
// flickering: the hover state of a nav item must never add a border, which
// would grow the box past --rail-narrow, push it out from under the pointer,
// drop :hover, and loop. AccentHover (see platformd/css.go) carries no border
// or outline at all — only background-color and color — so there is nothing
// left that could resize the box. The outline-instead-of-border requirement
// this test used to enforce was specific to Inset, which AccentHover replaced
// as the nav-link hover treatment; a surface with no border property in the
// first place satisfies the same invariant more simply than working around
// one.
func TestHoverOnANavLinkDoesNotResizeIt(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	b := ruleBlock(cssStr, ".pd__nav-link:hover")
	if b == "" {
		t.Fatalf("expected a rule for .pd__nav-link:hover")
	}
	if Contains(b, "border:") || Contains(b, "outline:") {
		t.Errorf("hover must not paint a border or outline (would resize the box), block:\n%s", b)
	}
}

// blocksFor returns every declaration block whose selector line is exactly
// `sel {` (standalone — not part of a grouped or state selector), across all
// @layers.
func blocksFor(cssStr, sel string) []string {
	want := "\n" + sel + " {"
	var out []string
	for i := 0; ; {
		j := strings.Index(cssStr[i:], want)
		if j == -1 {
			return out
		}
		out = append(out, ruleBlock(cssStr[i+j:], sel+" {"))
		i += j + len(want)
	}
}

// TestRailIsOnePrimarySurface pins the rail's colour model: the menu IS the
// Primary surface; an available item paints nothing of its own (transparent,
// white ink inherited); only the current item and the hover cue commit to a
// distinct Accent fill — and those, being derived surfaces, emit
// `background-image: none` so a css.SetGradient rail cannot bleed its gradient
// over their amber.
func TestRailIsOnePrimarySurface(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	// The menu fills with Primary.
	menu := strings.Join(blocksFor(cssStr, ".pd__menu"), "\n---\n")
	if !Contains(menu, "background-color: "+css.ColorPrimary.LightValue()) {
		t.Errorf(".pd__menu must fill with ColorPrimary (%s), blocks:\n%s", css.ColorPrimary.LightValue(), menu)
	}
	// The rail re-angles the theme gradient to 315° so its light stop lands at
	// the edge that meets a panel frame — the join reads softer.
	if !Contains(menu, "background-image: linear-gradient(315deg, var(--color-primary-image-stops));") {
		t.Errorf(".pd__menu must re-angle the family gradient via GradientAngle(\"315deg\"), blocks:\n%s", menu)
	}
	if !Contains(menu, css.ColorOnPrimary.LightValue()) {
		t.Errorf(".pd__menu must carry ColorOnPrimary (%s) so items inherit white ink, blocks:\n%s", css.ColorOnPrimary.LightValue(), menu)
	}

	// The available item paints no fill and no border stroke — only a shared
	// rounded shape (RadiusSm), so hover/current change colour, never geometry.
	for _, b := range blocksFor(cssStr, ".pd__nav-link") {
		if Contains(b, "background-color:") || Contains(b, "background-image:") {
			t.Errorf("an available nav item must paint no background (the rail behind it is the colour), block:\n%s", b)
		}
		if Contains(b, "border:") || Contains(b, "outline:") {
			t.Errorf("an available nav item must carry no border/outline stroke, block:\n%s", b)
		}
	}
	// Desktop base rule (before the first @media) carries the shared radius.
	desktop := cssStr
	if i := strings.Index(cssStr, "@media"); i != -1 {
		desktop = cssStr[:i]
	}
	if b := strings.Join(blocksFor(desktop, ".pd__nav-link"), "\n"); !Contains(b, "border-radius: var(--radius-sm") {
		t.Errorf("the base nav item must carry the shared RadiusSm so every state is the same rounded chip, block:\n%s", b)
	}

	// The gate: current + hover fills must not let a rail gradient through.
	if cur := ruleBlock(cssStr, `.pd__nav-link[data-current="true"] {`); !Contains(cur, css.ColorAccent.LightValue()) || !Contains(cur, "background-image: none") {
		t.Errorf("current nav item must be ColorAccent bg + `background-image: none`, block:\n%s", cur)
	}
	if hov := ruleBlock(cssStr, ".pd__nav-link:hover {"); !Contains(hov, "background-image: none") {
		t.Errorf("hovered nav item must emit `background-image: none` so a rail gradient cannot overpaint its amber, block:\n%s", hov)
	}

	// Mobile: each drawer row carries a block-end hairline (DividerBelow). The
	// device rule is split across several `.pd__nav-link {` blocks inside the
	// max-width media query, so check their union.
	mobStart := strings.Index(cssStr, "@media (max-width")
	if mobStart == -1 {
		t.Fatalf("expected a mobile @media block")
	}
	mobileNav := strings.Join(blocksFor(cssStr[mobStart:], ".pd__nav-link"), "\n---\n")
	if !Contains(mobileNav, "border-block-end: 1px solid") {
		t.Errorf("mobile drawer nav rows must carry a DividerBelow hairline, blocks:\n%s", mobileNav)
	}

	// The mobile drawer slides in AND out: it parks on a transform (never
	// display:none) and the RevealedBy state is the arrived slide, so closing
	// is choreographed, not a hard cut.
	mob := cssStr[mobStart:]
	menuBase := strings.Join(blocksFor(mob, ".pd__menu"), "\n---\n")
	if !Contains(menuBase, "transform: translateX(100%)") || !Contains(menuBase, "transition: transform var(--duration-slow") {
		t.Errorf("parked mobile .pd__menu must slide from translateX(100%%) with the slow transition, blocks:\n%s", menuBase)
	}
	if Contains(menuBase, "display: none") {
		t.Errorf("the mobile drawer must not use display:none — it slides, blocks:\n%s", menuBase)
	}
	menuOpen := ruleBlock(mob, `.pd__menu[data-open="true"] {`)
	if !Contains(menuOpen, "transform: none") || !Contains(menuOpen, "transition: transform var(--duration-slow") {
		t.Errorf("revealed .pd__menu must animate to transform: none, not flip display, block:\n%s", menuOpen)
	}
}

// TestDrawerPanelFloatIsFinePointerScoped is the net that keeps the double menu
// off a phone: the floating drawer-panel must live inside
// `@media (hover: hover)` and never in the plain states layer. A touch tap
// fires :hover but never the fine-pointer capability, so a float emitted
// without that gate activates on tap and duplicates inside the Drawer.
func TestDrawerPanelFloatIsFinePointerScoped(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	mediaIdx := strings.Index(cssStr, "@media (min-width: 1024px) and (hover: hover)")
	if mediaIdx < 0 {
		t.Fatalf("expected the desktop fine-pointer gate, got:\n%s", cssStr)
	}

	const hoverSel = `.pd__menu:not([data-locked="true"]):hover .pd__drawer-panel`
	restBlock := ruleBlock(cssStr[mediaIdx:], ".pd__drawer-panel")
	if !Contains(restBlock, "position: absolute;") || !Contains(restBlock, "max-width: var(--rail-narrow,") {
		t.Errorf("expected resting clamped rail inside desktop fine-pointer gate, block:\n%s", restBlock)
	}

	hoverBlock := ruleBlock(cssStr[mediaIdx:], hoverSel)
	if hoverBlock == "" {
		t.Fatalf("expected the expanding drawer-panel rule inside the desktop fine-pointer gate, got:\n%s", cssStr[mediaIdx:])
	}
	if !Contains(hoverBlock, "box-shadow:") || !Contains(hoverBlock, "var(--duration-intent,") {
		t.Errorf("expected elevation and intent delay inside hover expansion, block:\n%s", hoverBlock)
	}

	if b := ruleBlock(cssStr[:mediaIdx], hoverSel); b != "" && !Contains(cssStr[:mediaIdx], "@media (min-width: 640px) and (max-width: 1023.98px) and (hover: hover)") {
		t.Errorf("the hover expansion must not escape into the plain states layer, block:\n%s", b)
	}
}

// TestHamburgerIsDrivenByScrollAlone pins the one rule that decides whether
// the mobile menu button is on screen: the scroll gesture, through
// navStowed/RevealedBy. Nothing about what the user is doing INSIDE the panel
// may hide it.
//
// Two :has()-from-root rules used to, and both stranded the user. The
// [data-open] one kept the menu gone for the whole select-to-edit flow, so a
// user mid-edit could not go look something up in another module. The
// :focus-within one fired on any pointer click that parked focus in the panel
// — invisible on a real phone (iOS does not focus on tap), but on a desktop
// browser or a device emulator the button vanished on arrival and came back
// only by clicking outside the page.
// TestMsgStackDockedTopEnd pins the mobile message stack: docked right under
// the header (EdgeTop + Space12 clear), spanning the screen with no side gap so
// each message can centre itself with the same margin on both sides.
func TestMsgStackDockedTopEnd(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()
	mediaIdx := strings.Index(cssStr, "@media (max-width")
	if mediaIdx == -1 {
		t.Fatal("expected a mobile (max-width) media query")
	}
	mobileRegion := cssStr[mediaIdx:]
	if next := strings.Index(mobileRegion[1:], "@media"); next != -1 {
		mobileRegion = mobileRegion[:next+1]
	}
	mb := ""
	rest := mobileRegion
	for {
		b := ruleBlock(rest, ".pd__msg-stack {")
		if b == "" {
			break
		}
		if strings.Contains(b, "position: fixed") {
			mb = b
			break
		}
		rest = rest[strings.Index(rest, b)+len(b):]
	}
	if mb == "" {
		t.Fatal("expected a mobile .pd__msg-stack block carrying the docked top-end pin")
	}
	for _, want := range []string{"position: fixed", "inset-block-start: calc(0px + var(--space-12", "inset-inline-end: 0;", "width: 100%"} {
		if !strings.Contains(mb, want) {
			t.Errorf(".pd__msg-stack should contain %q, block:\n%s", want, mb)
		}
	}
}

func TestHamburgerIsDrivenByScrollAlone(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	for _, banned := range []string{
		".pd:has(.pd__panel:focus-within) .pd__hamburger",
		`.pd:has(.pd__panel [data-open="true"]) .pd__hamburger`,
	} {
		if strings.Contains(cssStr, banned) {
			t.Errorf("the hamburger must not yield to panel state: found %q", banned)
		}
	}
	// Belt and braces: no :has() rule of any shape may reach the button.
	for i := 0; ; {
		j := strings.Index(cssStr[i:], ".pd__hamburger")
		if j == -1 {
			break
		}
		i += j
		line := cssStr[:i]
		if nl := strings.LastIndexByte(line, '\n'); nl >= 0 {
			line = line[nl+1:]
		}
		if strings.Contains(line, ":has(") {
			t.Errorf("a :has() rule still hides/reveals the hamburger: %q", line)
		}
		i += len(".pd__hamburger")
	}

	// The scroll driver: the entire header is an AppBar revealed by Open.
	if !strings.Contains(cssStr, `.pd__header[data-open="true"]`) {
		t.Errorf("expected the header to be revealed by its Open state (the scroll driver), got:\n%s", cssStr)
	}
	// The hamburger does not float independently — it rides inside the header without fixed position or floating shadow.
	if strings.Contains(cssStr, `.pd__hamburger[data-open="true"]`) {
		t.Errorf("hamburger should not have separate data-open rule; the bar owns the reveal, got:\n%s", cssStr)
	}
	// It is an in-flow bar, not a reservation: nothing pads for a floating strip.
	if Contains(cssStr, "--floating-top: calc(") {
		t.Errorf("the header must not reserve a floating strip — it is in-flow, got:\n%s", cssStr)
	}
}

// TestHamburgerIsSquare pins the mobile hamburger sizing: IconBox(IconMd) = 1.5em,
// perfectly fitting the 48px App Bar with 12px vertical clearance matching the brand mark.
func TestHamburgerIsSquare(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()
	rest := cssStr
	found := false
	for {
		mb := ruleBlock(rest, ".pd__hamburger {")
		if mb == "" {
			break
		}
		if strings.Contains(mb, "width: 1.5em") && strings.Contains(mb, "height: 1.5em") {
			found = true
			break
		}
		rest = rest[strings.Index(rest, mb)+len(mb):]
	}
	if !found {
		t.Errorf("no .pd__hamburger block boxes the exact 24px square (1.5em), got:\n%s", cssStr)
	}
}

// TestHeaderLateralIconsSymmetric verifies that on mobile .pd__brand does not have
// expanding padding (maintaining 0 padding), so that brand (24px) and hamburger (24px)
// are strictly symmetric, centering the title at exactly width/2.
func TestHeaderLateralIconsSymmetric(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()
	foundZeroPadding := false
	rest := cssStr
	for {
		mb := ruleBlock(rest, ".pd__brand {")
		if mb == "" {
			break
		}
		if strings.Contains(mb, "padding: 0") {
			foundZeroPadding = true
		}
		if strings.Contains(mb, "padding:") && strings.Contains(mb, "--space-2") {
			t.Errorf("found unwanted --space-2 padding on .pd__brand block:\n%s", mb)
		}
		rest = rest[strings.Index(rest, mb)+len(mb):]
	}
	if !foundZeroPadding {
		t.Errorf("expected mobile .pd__brand to declare padding: 0 for lateral symmetry, got:\n%s", cssStr)
	}
}

// TestNavGroupAndActiveIconStates verifies that the parent category icon is always consistently displayed:
// 1. Group icon is visible in base desktop (IconLg).
// 2. Group icon on mobile is sized to IconMd (1.5em) matching all other drawer icons.
// 3. Active icon slot is hidden, ensuring canonical category icon retention without duplication.
func TestNavGroupAndActiveIconStates(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	// nav-active-icon must be hidden
	activeRule := ruleBlock(cssStr, ".pd__nav-active-icon {")
	if !strings.Contains(activeRule, "display: none") {
		t.Errorf("expected .pd__nav-active-icon to be hidden (display: none), got:\n%s", activeRule)
	}

	// On mobile, group icon must be 1.5em (IconMd)
	foundMobileMd := false
	rest := cssStr
	for {
		mb := ruleBlock(rest, ".pd__nav-group-icon {")
		if mb == "" {
			break
		}
		if strings.Contains(mb, "width: 1.5em") && strings.Contains(mb, "height: 1.5em") {
			foundMobileMd = true
			break
		}
		rest = rest[strings.Index(rest, mb)+len(mb):]
	}
	if !foundMobileMd {
		t.Errorf("expected mobile .pd__nav-group-icon to box 1.5em (IconMd), got:\n%s", cssStr)
	}
}

func TestPlatform_StylesheetAsserts(t *testing.T) {
	// Identity, brand and the actions slot are all supplied: the class-parity
	// assertion below is two-directional, so anything left nil would read as a
	// stylesheet rule with no markup behind it.
	p := &Platform{
		CanView: func(string) bool { return true },

		AppName:     "Test App",
		AppVersion:  "v1.2.3",
		Brand:       testBrand{name: "Acme", mark: "https://example.com/logo.svg"},
		User:        testIdentity{},
		UserActions: func() dom.Component { return html.Div().Text("actions") },
		Modules: []UIModule{
			Describe(&mockModule{id: "mod1", label: "Module 1", icon: svg.Icon("home")}, "Desc", Step{Label: "Step 1", Done: true}),
			&alertedModule{
				// A view, so the open screen draws the box it sits in (pd__screen).
				mockModule: mockModule{id: "mod2", label: "Module 2", icon: svg.Icon("info"), view: html.Div().Text("screen")},
				alerts:     []ModuleAlert{{ID: "1", Subject: "Alert", OnView: func() {}, OnSeen: func() {}}},
			},
			NewGroupUIModule("group1", "Group 1", svg.Icon("folder"), []UIModule{
				&mockModule{id: "sub1", label: "Sub 1", icon: svg.Icon("file")},
				&mockModule{id: "sub2", label: "Sub 2", icon: svg.Icon("file")},
			}),
		},
	}
	p.Init(NilCtx())
	p.Activate("mod1")
	p.helpOpen.Set(true)
	p.Activate("mod2")

	// Queue notifications of all types so the class-parity check below sees
	// every toast shape that Notify can produce. Persistent: no timers
	// armed, nothing can fire mid-test.
	p.Notify(msgtype.Info, "info msg", Persistent())
	p.Notify(msgtype.Success, "success msg", Persistent())
	p.Notify(msgtype.Warning, "warning msg", Persistent())
	p.Notify(msgtype.Error, "error msg", Persistent())
	// The help message is the one that carries the × (msg-close).
	p.openHelp("Desc", false)

	// Set menuOpen to true so that data-open attribute renders in markup
	p.menuOpen.Set(true)

	sheet := platformdassets.RenderSheet()
	cssStr := platformdassets.RenderCSS().String()

	// 0. Chrome-correctness assertions (PLAN v0.2.0)
	// Header and rail are welded to the frame: the part rules must not carry a
	// radius, and EdgeToEdge's border-radius: 0 must actually win over the
	// surface's default (the layer-ordering bug that left crudview at 4px).
	if b := ruleBlock(cssStr, ".pd__header {"); Contains(b, "border-radius") {
		t.Errorf("header must not carry a radius (EdgeToEdge squares it), block:\n%s", b)
	}
	if !Contains(cssStr, "border-radius: 0;") {
		t.Error("expected EdgeToEdge to emit border-radius: 0")
	}
	// The message block is centred.
	centred := false
	for rest := cssStr; ; {
		b := ruleBlock(rest, ".pd__msg-track {")
		if b == "" {
			break
		}
		if Contains(b, "justify-content: center") {
			centred = true
			break
		}
		rest = rest[strings.Index(rest, ".pd__msg-track {")+1:]
	}
	if !centred {
		t.Error("msg-track must centre its content")
	}
	// The active nav item wears AccentInverse (white icon on the fully
	// committed amber fill), matching the mobile hamburger and crudview's
	// open action -- one "current" language across the whole chassis
	// instead of the rail alone staying on Primary blue. Hover wears
	// AccentHover: the same white icon on a weaker (70%) amber, so the two
	// states are told apart by intensity rather than by icon color --
	// AccentWash's 85%-faded tint was tried and rejected here specifically
	// because it fades too close to the page background for white to read.
	if b := ruleBlock(cssStr, `.pd__nav-link[data-current="true"] {`); !Contains(b, css.ColorAccent.LightValue()) || !Contains(b, css.ColorOnPrimary.LightValue()) {
		t.Errorf("current nav item must use Accent bg + white (ColorOnPrimary) icon, block:\n%s", b)
	}
	// The adaptive half is now a var() reference; the color-mix() that
	// defines it lives at :root, where an app's Theme(Set(...)) can reach it.
	if b := ruleBlock(cssStr, ".pd__nav-link:hover {"); !Contains(b, css.ColorAccentHover.EnhancedVar()) || !Contains(b, css.ColorAccentHover.LightValue()) {
		t.Errorf("nav hover must be the weaker AccentHover tint, block:\n%s", b)
	}
	if b := ruleBlock(cssStr, ".pd__nav-link:hover {"); !Contains(b, css.ColorOnPrimary.LightValue()) {
		t.Errorf("nav hover must keep the same white icon as current, block:\n%s", b)
	}

	// 1. Check "!important"
	if Contains(cssStr, "!important") {
		t.Error("stylesheet contains forbidden !important directive")
	}

	// 2. Check @layer order
	expectedLayers := "@layer tokens, primitives, widgets, states;"
	if !Contains(cssStr, expectedLayers) {
		t.Errorf("expected stylesheet to declare layers in order %q", expectedLayers)
	}

	// 3. Extract markup and match classes starting with "pd"
	allHTML := p.Render().String()

	// pd__app-name is Brand's mutually-exclusive fallback (see Platform.Render):
	// with a Brand set, as p has above, AppName never reaches markup, but its
	// rule is still in cssStr — platformdassets.RenderSheet() is one fixed stylesheet for the
	// widget type, not tailored to this instance's fields. A second render
	// with no Brand is what actually exercises it, needed for the
	// stylesheet-to-markup direction of the class-parity check below.
	pNoBrand := &Platform{
		CanView: func(string) bool { return true },

		AppName: "Test App",
		User:    testIdentity{},
		Sync:    &fakeSync{},
		Modules: p.Modules,
	}
	pNoBrand.Init(NilCtx())
	allHTML += pNoBrand.Render().String()

	// A screen with two cards (main + side card with its three bands) draws the split and the side card's
	// bands; the screens above have one card each.
	pTwoCards := &Platform{
		CanView:   func(string) bool { return true },
		AppName:   "Test App",
		DefaultID: "two",
		Modules:   []UIModule{&twoCardsModule{mockModule: mockModule{id: "two", label: "Two", icon: svg.Icon("file")}}},
	}
	pTwoCards.Init(NilCtx())
	allHTML += pTwoCards.Render().String()

	for _, variant := range []struct {
		id           string
		split        view.CardSplit
		startPrimary bool
	}{
		{"two-primary", view.SplitTwoThirds, true},
		{"two-half", view.SplitHalf, false},
		{"two-half-primary", view.SplitHalf, true},
		{"two-3q", view.SplitThreeQuarters, false},
		{"two-3q-primary", view.SplitThreeQuarters, true},
		{"two-third", view.SplitOneThird, false},
		{"two-third-primary", view.SplitOneThird, true},
	} {
		pSplit := &Platform{
			CanView:   func(string) bool { return true },
			AppName:   "Test App",
			DefaultID: variant.id,
			Modules:   []UIModule{&twoCardsModule{mockModule: mockModule{id: variant.id, label: variant.id, icon: svg.Icon("file")}, startPrimary: variant.startPrimary, split: variant.split}},
		}
		pSplit.Init(NilCtx())
		allHTML += pSplit.Render().String()
	}

	// Extract classes from HTML
	extractClasses := func(html string) map[string]bool {
		classes := make(map[string]bool)
		// We look for class='...' attributes
		// HTML strings use single quotes for attributes in webtyp/dom.
		for i := 0; i < len(html); i++ {
			if strings.HasPrefix(html[i:], "class='") {
				start := i + len("class='")
				end := start
				for end < len(html) && html[end] != '\'' {
					end++
				}
				clsGroup := html[start:end]
				// split by space in case of multiple classes
				for _, cls := range strings.Fields(clsGroup) {
					if strings.HasPrefix(cls, "pd") {
						classes[cls] = true
					}
				}
			}
		}
		return classes
	}
	importMatches := extractClasses(allHTML)

	// Extract classes from CSS
	cssClasses := func() map[string]bool {
		classes := make(map[string]bool)
		// We search for class selectors: e.g. .pd or .pd__something
		for i := 0; i < len(cssStr); i++ {
			if cssStr[i] == '.' {
				start := i + 1
				end := start
				for end < len(cssStr) && ((cssStr[end] >= 'a' && cssStr[end] <= 'z') ||
					(cssStr[end] >= 'A' && cssStr[end] <= 'Z') ||
					(cssStr[end] >= '0' && cssStr[end] <= '9') ||
					cssStr[end] == '-' || cssStr[end] == '_') {
					end++
				}
				cls := cssStr[start:end]
				if strings.HasPrefix(cls, "pd") {
					classes[cls] = true
				}
			}
		}
		return classes
	}()

	// Verify all markup classes exist in CSS
	for c := range importMatches {
		if !cssClasses[c] {
			t.Errorf("class %q present in markup but missing in stylesheet", c)
		}
	}

	// Verify all CSS classes exist in markup
	for c := range cssClasses {
		if !importMatches[c] {
			t.Errorf("class %q present in stylesheet but missing in markup", c)
		}
	}

	// 4. State-attribute parity
	for _, kv := range sheet.StateAttrs() {
		want := kv.Key + "='" + kv.Value + "'"
		if !Contains(allHTML, want) {
			t.Errorf("stylesheet selects on %q but no element in the markup ever writes it", want)
		}
	}
}

// Every notification wears the SAME identity, the inverse surface (body ink as
// the fill, the page colour as the text), whatever its severity and on every
// device: it is visible over the primary header, over white content and in the
// dark theme, which a brand colour is not (the primary toast was lost on the
// primary header). Severity travels in role="status"/"alert" (toastNodes in
// go), never in colour. What this test pins down is that there is ONE
// source for the colours: the base rule carries them, the phone rule only adds
// elevation and padding and cannot drift from it.
func TestMessageColorHasOnlyOneSource(t *testing.T) {
	p := &Platform{
		CanView: func(string) bool { return true },
	}
	p.Init(NilCtx())
	p.Notify(msgtype.Info, "i", Persistent())
	p.Notify(msgtype.Success, "s", Persistent())
	p.Notify(msgtype.Warning, "w", Persistent())
	p.Notify(msgtype.Error, "e", Persistent())

	cssStr := platformdassets.RenderCSS().String()

	// Nothing left to disagree: no per-severity selector exists at all.
	for _, sel := range []string{
		".pd__msg-info {", ".pd__msg-success {", ".pd__msg-warning {", ".pd__msg-error {",
	} {
		if Contains(cssStr, sel) {
			t.Errorf("found %q — severity-specific message styling must not exist; "+
				"style .pd__msg once and let every device reinterpret the same "+
				"identity for its own background", sel)
		}
	}

	base := ruleBlock(cssStr, ".pd__msg {")
	if base == "" {
		t.Fatal("expected a base rule for .pd__msg")
	}
	if !Contains(base, "background-color: var(--color-on-surface)") || !Contains(base, "color: var(--color-background)") {
		t.Errorf(".pd__msg must be the inverse surface (ink fill, page-colour text), block:\n%s", base)
	}

	maxWIdx := strings.Index(cssStr, "@media (max-width")
	if maxWIdx == -1 {
		t.Fatal("expected a mobile (max-width) media query")
	}
	mobileRegion := cssStr[maxWIdx:]
	if next := strings.Index(mobileRegion[1:], "@media"); next != -1 {
		mobileRegion = mobileRegion[:next+1]
	}
	if mobile := ruleBlock(mobileRegion, ".pd__msg {"); mobile != "" {
		if Contains(mobile, "color:") || Contains(mobile, "background") {
			t.Errorf(".pd__msg (mobile) must not redeclare colours, block:\n%s", mobile)
		}
	}
}

func TestDrawerSync_OnlyUnderMobile(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()
	maxWIdx := strings.Index(cssStr, "@media (max-width")
	if maxWIdx == -1 {
		t.Fatal("expected a mobile (max-width) media query")
	}
	base := ruleBlock(cssStr[:maxWIdx], ".pd__drawer-sync {")
	if base == "" || !Contains(base, "display: none") {
		t.Fatalf(".pd__drawer-sync outside mobile must be display: none, got:\n%s", base)
	}
	mobileRegion := cssStr[maxWIdx:]
	if next := strings.Index(mobileRegion[1:], "@media"); next != -1 {
		mobileRegion = mobileRegion[:next+1]
	}
	if !Contains(mobileRegion, ".pd__drawer-sync") {
		t.Fatalf("expected .pd__drawer-sync inside mobile media query:\n%s", mobileRegion)
	}
}
