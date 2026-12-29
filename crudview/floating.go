package crudview

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/sidedrawer"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const (
	floatingTabMain      = "main"
	floatingTabCompanion = "companion"
	textFloatingMain     lang.Text = "Items"
)

var (
	clsFloating     = NameCrudView.Class("floating")
	clsFloatingPane = NameCrudView.Class("floating-pane")
	clsFloatingList = NameCrudView.Class("floating-list")
)

// FloatingEditor composes a components/sidedrawer over stage.Stage with main's list and form (and an optional
// companion CrudView tab, e.g. site settings) inside the floating right-hand drawer.
func FloatingEditor(main *CrudView, stage *view.FloatingStage, companion *CrudView) Component {
	activeTab := NewString(floatingTabMain)
	if stage.OnReady != nil {
		stage.OnReady(func(id string) {
			activeTab.Set(floatingTabMain)
			main.SelectID(id)
		})
	}
	return &floatingEditor{
		main:      main,
		companion: companion,
		stage:     stage,
		activeTab: activeTab,
	}
}

type floatingEditor struct {
	Element
	main      *CrudView
	companion *CrudView
	stage     *view.FloatingStage
	activeTab *SignalString
}

// Init initializes the embedded main and companion CRUD controllers before Render builds their bands.
func (f *floatingEditor) Init(ctx Ctx) {
	if f.main != nil {
		f.main.Init(ctx)
	}
	if f.companion != nil {
		f.companion.Init(ctx)
	}
}

// Badge forwards the Stage's menu notification bubble (e.g. unpublished changes count) to the nav rail.
func (f *floatingEditor) Badge() *countbadge.CountBadge {
	if b, ok := f.stage.Stage.(layout.Badged); ok {
		return b.Badge()
	}
	return nil
}

// UseNotifier forwards toast notifications to both the main and companion CRUD controllers.
func (f *floatingEditor) UseNotifier(n view.Notifier) {
	if f.main != nil {
		f.main.UseNotifier(n)
	}
	if f.companion != nil {
		f.companion.UseNotifier(n)
	}
}

func (f *floatingEditor) Render() *Element {
	// Render main FIRST so CrudView populates asideControls / asideList / asideFooter before we place the list above the form.
	if f.main.selected == nil {
		f.main.Init(nil)
	}
	mainForm := f.main.Render()

	drawer := Div().Set(clsFloating.AsAttr())
	mainPane := Div().Set(clsFloatingPane.AsAttr())
	if f.main.asideControls != nil || f.main.asideList != nil || f.main.asideFooter != nil {
		listBox := Div().Set(clsFloatingList.AsAttr())
		if f.main.asideControls != nil {
			listBox.Child(f.main.asideControls)
		}
		if f.main.asideList != nil {
			listBox.Child(f.main.asideList)
		}
		if f.main.asideFooter != nil {
			listBox.Child(f.main.asideFooter)
		}
		mainPane.Child(listBox)
	}
	mainPane.Child(mainForm)

	if f.companion != nil && f.stage.Companion != nil {
		if f.companion.selected == nil {
			f.companion.Init(nil)
		}
		mainLabel := f.stage.MainLabel
		if mainLabel == "" {
			mainLabel = textFloatingMain
		}
		showMain := DeriveBool(func() bool { return f.activeTab.Get() == floatingTabMain })
		showComp := DeriveBool(func() bool { return f.activeTab.Get() == floatingTabCompanion })
		mainPane.BindState(widget.Open, showMain)

		compPane := Div().Set(clsFloatingPane.AsAttr()).BindState(widget.Open, showComp).
			Child(f.companion.Render())

		tabs := &segmentedcontrol.SegmentedControl{
			Selected: floatingTabMain,
			Options: []segmentedcontrol.Option{
				{Value: floatingTabMain, Label: mainLabel},
				{Value: floatingTabCompanion, Label: f.stage.Companion.Label},
			},
			OnChange: func(v string) { f.activeTab.Set(v) },
		}
		drawer.Child(tabs, mainPane, compPane)
	} else {
		mainPane.SetState(widget.Open)
		drawer.Child(mainPane)
	}

	sd := &sidedrawer.SideDrawer{
		Stage:    f.stage.Stage,
		Drawer:   drawer,
		TabLabel: f.stage.TabLabel,
		Open:     f.stage.Open,
	}
	return sd.Render()
}
