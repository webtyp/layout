package crudview

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/sidedrawer"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/model"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const (
	floatingTabMain            = "main"
	textFloatingMain lang.Text = "Items"
	textFloatingAdd  lang.Text = "Add"

	backName = "cv-back"
	addName  = "cv-add"
)

var (
	clsFloating     = NameCrudView.Class("floating")
	clsFloatingPane = NameCrudView.Class("floating-pane")
	clsFloatingList = NameCrudView.Class("floating-list")
	clsFloatingNote = NameCrudView.Class("floating-note")
	clsFloatingFoot = NameCrudView.Class("floating-foot")
	clsFloatingForm = NameCrudView.Class("floating-form")
	clsFloatingTop  = NameCrudView.Class("floating-top")
	clsFloatingAdd  = NameCrudView.Class("floating-add")
	clsFloatingOpen = NameCrudView.Class("floating-open")
	clsFloatingBack = NameCrudView.Class("floating-back")
	clsFloatingName = NameCrudView.Class("floating-name")
)

// FloatingEditor composes a components/sidedrawer over stage.Stage with main inside the right-hand drawer, one step at a
// time: the list, and once a record is open its form alone, under a fixed line that names it and goes back to the list.
// The tabs and that line never scroll. companions holds the content of each of stage.Companions, in the same order: the CrudView of its
// Presenter, or its Card.
func FloatingEditor(main *CrudView, stage *view.FloatingStage, companions ...Component) Component {
	activeTab := NewString(floatingTabMain)
	if stage.OnReady != nil {
		stage.OnReady(func(id string) {
			activeTab.Set(floatingTabMain)
			main.SelectID(id)
		})
	}
	follow(main, stage.OnChosen)
	return &floatingEditor{
		main:       main,
		companions: companions,
		stage:      stage,
		activeTab:  activeTab,
	}
}

type floatingEditor struct {
	Element
	main       *CrudView
	companions []Component
	stage      *view.FloatingStage
	activeTab  *SignalString
}

// Init initializes the embedded CRUD controllers before Render builds their bands.
func (f *floatingEditor) Init(ctx Ctx) {
	if f.main != nil {
		f.main.Init(ctx)
	}
	for _, c := range f.companions {
		if v, ok := c.(*CrudView); ok {
			v.Init(ctx)
		}
	}
}

// Badge forwards the Stage's menu notification bubble (e.g. unpublished changes count) to the nav rail.
func (f *floatingEditor) Badge() *countbadge.CountBadge {
	if b, ok := f.stage.Stage.(layout.Badged); ok {
		return b.Badge()
	}
	return nil
}

// UseNotifier forwards toast notifications to every tab of the drawer and to its footer.
func (f *floatingEditor) UseNotifier(n view.Notifier) {
	if u, ok := f.stage.Footer.(view.UsesNotifier); ok {
		u.UseNotifier(n)
	}
	if f.main != nil {
		f.main.UseNotifier(n)
	}
	for _, c := range f.companions {
		if u, ok := c.(view.UsesNotifier); ok {
			u.UseNotifier(n)
		}
	}
}

func (f *floatingEditor) Render() *Element {
	mainLabel := f.stage.MainLabel
	if mainLabel == "" {
		mainLabel = textFloatingMain
	}
	main := f.main
	steps := []*floatingSteps{{view: main, tab: floatingTabMain, label: mainLabel, add: f.stage.MainAdd, note: f.stage.MainNote,
		noteShown: func() bool { return !main.composing.Get() }}} // it speaks of the records there are

	top := Div().Set(clsFloatingTop.AsAttr())
	drawer := Div().Set(clsFloating.AsAttr())

	if len(f.companions) > 0 && len(f.companions) == len(f.stage.Companions) {
		options := []segmentedcontrol.Option{{Value: floatingTabMain, Label: mainLabel}}
		mainPane := steps[0].render().BindState(widget.Open, f.showing(floatingTabMain))
		panes := []*Element{mainPane}
		for i, c := range f.companions {
			tab, declared := fmt.Sprint(i), f.stage.Companions[i]
			options = append(options, segmentedcontrol.Option{Value: tab, Label: declared.Label})
			var pane *Element
			if v, ok := c.(*CrudView); ok {
				s := &floatingSteps{view: v, tab: tab, label: declared.Label, add: declared.Add, note: declared.Note,
					noteShown: func() bool { return !v.active() }}
				follow(v, declared.OnChosen)
				pane = s.render()
				steps = append(steps, s)
			} else {
				pane = Div().Key("pane-" + tab).Set(clsFloatingPane.AsAttr()).Child(c)
			}
			panes = append(panes, pane.BindState(widget.Open, f.showing(tab)))
		}
		top.Child(&segmentedcontrol.SegmentedControl{
			Selected: floatingTabMain,
			Options:  options,
			OnChange: func(v string) {
				f.activeTab.Set(v)
				for i := range options { // a tab opens at its beginning, wherever the one before was left
					if options[i].Value == v {
						showInDrawer(panes[i])
					}
				}
			},
		})
		for _, pane := range panes {
			drawer.Child(pane)
		}
	} else {
		drawer.Child(steps[0].render().SetState(widget.Open))
	}
	for _, s := range steps {
		if s.view.asideList != nil {
			top.Child(s.renderOpenRecord(f.activeTab))
		}
	}

	sd := &sidedrawer.SideDrawer{
		Stage:    f.stage.Stage,
		Top:      top,
		Footer:   f.stage.Footer,
		Badge:    f.Badge(),
		Drawer:   drawer,
		TabLabel: f.stage.TabLabel,
		Open:     f.stage.Open,
	}
	return sd.Render()
}

// floatingSteps is one tab of records, one step at a time: the list, and once a record is open its form alone.
type floatingSteps struct {
	view      *CrudView
	tab       string
	label     lang.Text // what the list is called: the way back says it
	add       lang.Text
	note      Component // above both steps, while noteShown
	noteShown func() bool
}

// render draws the pane of the tab.
func (s *floatingSteps) render() *Element {
	if s.view.selected == nil {
		s.view.Init(nil)
	}
	// The view FIRST, so it populates asideControls / asideList / asideFooter before the list is drawn.
	form := s.view.Render()
	pane := Div().Key("pane-" + s.tab).Set(clsFloatingPane.AsAttr())
	if s.note != nil {
		pane.Child(Div().Set(clsFloatingNote.AsAttr()).BindStateFunc(widget.Open, s.noteShown).Child(s.note))
	}
	// Keyed, or dom gives them no identity and showInDrawer finds nothing on screen.
	formBox := Div().Key("form-" + s.tab).Set(clsFloatingForm.AsAttr()).Child(form)
	if s.view.asideList == nil { // a record with no list: its form is all there is
		formBox.SetState(widget.Open)
		pane.Child(formBox)
	} else {
		pane.Child(s.renderList(), formBox.BindStateFunc(widget.Open, s.view.active))
	}
	s.view.cardFocus().ConnectCards(func() { showInDrawer(pane) }, func() { showInDrawer(pane) })
	return pane
}

// renderList draws the first step: the list, and the button that adds a record to it. The footer of a record screen
// shows only while rows are being selected: at rest its one button would add too, with no words.
func (s *floatingSteps) renderList() *Element {
	list := Div().Set(clsFloatingList.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return !s.view.active() })
	if s.view.asideControls != nil {
		list.Child(s.view.asideControls)
	}
	list.Child(s.view.asideList)
	selecting := func() bool { return s.view.mode.Get() != string(modeNormal) }
	if _, canCreate := s.view.saver(); canCreate {
		list.Child(Button().Attr("type", "button").Attr("name", addName).Set(clsFloatingAdd.AsAttr()).
			BindStateFunc(widget.Open, func() bool { return !selecting() }).
			Text("+ " + lang.Translate(s.addLabel()).String()).
			OnClick(func(Event) { s.view.newAction() }))
	}
	if s.view.asideFooter != nil {
		// The footer fills the band it is drawn in: a box of its own, or it takes the whole column from the list.
		list.Child(Div().Set(clsFloatingFoot.AsAttr()).
			BindStateFunc(widget.Open, selecting).
			Child(s.view.asideFooter))
	}
	return list
}

// renderOpenRecord draws the line over the form: the way back, called by the list it goes to, and which record is open.
// What was written is saved already, so going back undoes nothing.
func (s *floatingSteps) renderOpenRecord(activeTab *SignalString) *Element {
	renamed := NewBool(false) // flips when the records change, so a new title shows here too
	s.view.Presenter.OnChange(renamed.Toggle)
	name := func() string {
		_ = renamed.Get()
		id := s.view.selected.Get()
		for _, it := range s.view.Presenter.Items() {
			if id != "" && it.ID == id {
				return it.Label
			}
		}
		return lang.Translate(s.addLabel()).String()
	}
	return Div().Set(clsFloatingOpen.AsAttr()).
		BindStateFunc(widget.Open, func() bool {
			tab, open := activeTab.Get(), s.view.active()
			return tab == s.tab && open
		}).
		Child(
			Button().Attr("type", "button").Attr("name", backName).Set(clsFloatingBack.AsAttr()).
				Text("‹ "+lang.Translate(s.label).String()).
				OnClick(func(Event) { s.view.undoAction() }),
			Span().Set(clsFloatingName.AsAttr()).Attr("role", "status").BindTextFunc(name),
		)
}

func (s *floatingSteps) addLabel() lang.Text {
	if s.add != "" {
		return s.add
	}
	return textFloatingAdd
}

// follow tells chosen which record of v is open in its form; "" = none.
func follow(v *CrudView, chosen func(id string)) {
	if chosen == nil {
		return
	}
	previous := v.OnSelect
	v.OnSelect = func(it model.Item) {
		chosen(it.ID)
		if previous != nil {
			previous(it)
		}
	}
	cancelled := v.OnCancel
	v.OnCancel = func() {
		chosen("")
		if cancelled != nil {
			cancelled()
		}
	}
	saved := v.OnSaved
	v.OnSaved = func(err error) {
		if err == nil && v.selected != nil {
			chosen(v.selected.Get()) // a record just created is now the open one
		}
		if saved != nil {
			saved(err)
		}
	}
}

// showing reports whether tab is the one on screen.
func (f *floatingEditor) showing(tab string) *SignalBool {
	return DeriveBool(func() bool { return f.activeTab.Get() == tab })
}

// showInDrawer scrolls the drawer to one of its parts.
func showInDrawer(part *Element) {
	if ref, ok := part.Ref(); ok {
		ref.ScrollToTop()
	}
}
