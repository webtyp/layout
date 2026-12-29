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
	if stage.OnChosen != nil {
		previous := main.OnSelect
		main.OnSelect = func(it model.Item) {
			stage.OnChosen(it.ID)
			if previous != nil {
				previous(it)
			}
		}
		cancelled := main.OnCancel
		main.OnCancel = func() {
			stage.OnChosen("")
			if cancelled != nil {
				cancelled()
			}
		}
		saved := main.OnSaved
		main.OnSaved = func(err error) {
			if err == nil && main.selected != nil {
				stage.OnChosen(main.selected.Get()) // a record just created is now the open one
			}
			if saved != nil {
				saved(err)
			}
		}
	}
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
	// Render main FIRST so CrudView populates asideControls / asideList / asideFooter before the list is drawn.
	if f.main.selected == nil {
		f.main.Init(nil)
	}
	mainForm := f.main.Render()

	top := Div().Set(clsFloatingTop.AsAttr())
	drawer := Div().Set(clsFloating.AsAttr())
	mainPane := Div().Key("pane").Set(clsFloatingPane.AsAttr())
	if f.stage.MainNote != nil {
		mainPane.Child(Div().Set(clsFloatingNote.AsAttr()).
			BindStateFunc(widget.Open, func() bool { return !f.main.composing.Get() }). // it speaks of the records there are
			Child(f.stage.MainNote))
	}
	// Keyed, or dom gives them no identity and showInDrawer finds nothing on screen.
	formBox := Div().Key("form").Set(clsFloatingForm.AsAttr()).Child(mainForm)
	mainLabel := f.stage.MainLabel
	if mainLabel == "" {
		mainLabel = textFloatingMain
	}

	if f.main.asideList == nil { // a record with no list: its form is all there is
		formBox.SetState(widget.Open)
		mainPane.Child(formBox)
	} else {
		mainPane.Child(f.renderList(), formBox.BindStateFunc(widget.Open, f.main.active))
	}
	f.main.cardFocus().ConnectCards(func() { showInDrawer(mainPane) }, func() { showInDrawer(mainPane) })

	if len(f.companions) > 0 && len(f.companions) == len(f.stage.Companions) {
		mainPane.BindState(widget.Open, f.showing(floatingTabMain))
		panes := []*Element{mainPane}
		options := []segmentedcontrol.Option{{Value: floatingTabMain, Label: mainLabel}}
		for i, c := range f.companions {
			if v, ok := c.(*CrudView); ok && v.selected == nil {
				v.Init(nil)
			}
			tab := fmt.Sprint(i)
			options = append(options, segmentedcontrol.Option{Value: tab, Label: f.stage.Companions[i].Label})
			panes = append(panes, Div().Key("pane-"+tab).Set(clsFloatingPane.AsAttr()).BindState(widget.Open, f.showing(tab)).Child(c))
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
		mainPane.SetState(widget.Open)
		drawer.Child(mainPane)
	}
	if f.main.asideList != nil {
		top.Child(f.renderOpenRecord(mainLabel))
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

// renderList draws the first step: main's list, and the button that adds a record to it. The footer of a record screen
// shows only while rows are being selected: at rest its one button would add too, with no words.
func (f *floatingEditor) renderList() *Element {
	list := Div().Set(clsFloatingList.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return !f.main.active() })
	if f.main.asideControls != nil {
		list.Child(f.main.asideControls)
	}
	list.Child(f.main.asideList)
	selecting := func() bool { return f.main.mode.Get() != string(modeNormal) }
	if _, canCreate := f.main.saver(); canCreate {
		list.Child(Button().Attr("type", "button").Attr("name", addName).Set(clsFloatingAdd.AsAttr()).
			BindStateFunc(widget.Open, func() bool { return !selecting() }).
			Text("+ " + lang.Translate(f.addLabel()).String()).
			OnClick(func(Event) { f.main.newAction() }))
	}
	if f.main.asideFooter != nil {
		// The footer fills the band it is drawn in: a box of its own, or it takes the whole column from the list.
		list.Child(Div().Set(clsFloatingFoot.AsAttr()).
			BindStateFunc(widget.Open, selecting).
			Child(f.main.asideFooter))
	}
	return list
}

// renderOpenRecord draws the line over the form: the way back, called by the list it goes to, and which record is open.
// What was written is saved already, so going back undoes nothing.
func (f *floatingEditor) renderOpenRecord(list lang.Text) *Element {
	renamed := NewBool(false) // flips when the records change, so a new title shows here too
	f.main.Presenter.OnChange(renamed.Toggle)
	name := func() string {
		_ = renamed.Get()
		id := f.main.selected.Get()
		for _, it := range f.main.Presenter.Items() {
			if id != "" && it.ID == id {
				return it.Label
			}
		}
		return lang.Translate(f.addLabel()).String()
	}
	return Div().Set(clsFloatingOpen.AsAttr()).
		BindStateFunc(widget.Open, func() bool {
			tab, open := f.activeTab.Get(), f.main.active()
			return tab == floatingTabMain && open
		}).
		Child(
			Button().Attr("type", "button").Attr("name", backName).Set(clsFloatingBack.AsAttr()).
				Text("‹ "+lang.Translate(list).String()).
				OnClick(func(Event) { f.main.undoAction() }),
			Span().Set(clsFloatingName.AsAttr()).Attr("role", "status").BindTextFunc(name),
		)
}

func (f *floatingEditor) addLabel() lang.Text {
	if f.stage.MainAdd != "" {
		return f.stage.MainAdd
	}
	return textFloatingAdd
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
