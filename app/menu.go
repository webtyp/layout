package app

import (
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/dom"
	"webtyp.com/erd"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/icons/terminal"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/layout/apiexplorer"
	"webtyp.com/layout/crudview"
	"webtyp.com/layout/schemaview"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/rpc"
	"webtyp.com/svg"
	"webtyp.com/view"
)

// idDevTools is the menu id of the «Developer tools» group. A group has no permission of its own.
const idDevTools = "devtools"

const (
	labelDevTools lang.Text = "Developer tools"
	helpDevTools  lang.Text = "Tools to inspect how this app is built."
)

// Tools are the developer screens under «Developer tools», handed in already chosen: layout/app names no tool, so an
// app built without them (devtools without -tags dev hands Tools{}) never carries their code. Tools{} leaves the
// whole group out.
// Example (an app with a server): app.Tools{Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer()), schemaview.Screen(schemaview.FromServer())}}
type Tools struct {
	Screens   []layout.DevScreen
	ViewAs    *ViewAsConfig
	Assistant layout.Assistant // optional in-browser AI assistant handed in already built (D5, rule 9)
	// ScreenWatchers are told each screen the person opens (an AI assistant, webtyp.com/webmcp). Optional.
	ScreenWatchers []view.ScreenWatcher
}

// LocalTools builds the tools of a page with no server — a module's demo — with
// the pieces the server uses: the routes its operations declare (rpc.Routes)
// and its migration steps (erd.ReadSteps). No modules leaves the explorer out;
// no steps leaves the diagram out.
// Example: tools, err := app.LocalTools([]crud.Module{mod}, ddl.Step{Name: "shop", Run: migrate.Migrate})
func LocalTools(modules []crud.Module, steps ...ddl.Step) (Tools, error) {
	var t Tools
	if len(modules) > 0 {
		routes, err := rpc.Routes(rpc.DefaultPrefix, nil, modules...)
		if err != nil {
			return Tools{}, err
		}
		t.Screens = append(t.Screens, apiexplorer.Screen(apiexplorer.FromTable(router.Table(routes, nil))))
	}
	if len(steps) > 0 {
		d, err := erd.ReadSteps(steps...)
		if err != nil {
			return Tools{}, err
		}
		t.Screens = append(t.Screens, schemaview.Screen(schemaview.FromReport(d.Report())))
	}
	return t, nil
}

// Menu is what layout/app hands to any layout chassis (such as platformd or a custom layout):
// the modules and the visibility rule.
type Menu struct {
	Modules    []layout.UIModule
	CanView    func(id string) bool
	OpenRecord func(entity, recordID string)
	// OffersCamera: one view of the app offers the camera (a list screen, or a card a module built with
	// crudview.New), so the person's menu offers the «Peripherals» check.
	OffersCamera bool
}

// cameraOffer is a card that can say whether it offers the camera (crudview.CrudView).
type cameraOffer interface{ OffersCamera() bool }

// offersCamera says whether a list screen built (leaves) or a card of screens, at any depth, offers the camera.
func offersCamera(screens []view.Screen, leaves []leafView) bool {
	for _, l := range leaves {
		if l.view != nil && l.view.OffersCamera() {
			return true
		}
	}
	var walk func([]view.Screen) bool
	walk = func(screens []view.Screen) bool {
		for _, s := range screens {
			if c, ok := s.PrimaryCard.(cameraOffer); ok && c.OffersCamera() {
				return true
			}
			if walk(s.Children) {
				return true
			}
		}
		return false
	}
	return walk(screens)
}

type screenPerm struct {
	id         string
	permission model.Resource
}

const errNoOptionSource = "layout/app: a field takes its options from a model no screen lists: "

// leafView pairs a built list screen with its CrudView, so selects can be wired after
// every screen exists. buildScreen appends one per list leaf.
type leafView struct {
	view *crudview.CrudView
	pres view.Presenter
}

// wireOptions fills every select of every list screen from the presenter that lists the
// field's Ref/Options model, and keeps it in step: the source's OnChange refills it.
func wireOptions(leaves []leafView) error {
	for _, target := range leaves {
		if target.view == nil {
			continue
		}
		for _, f := range target.pres.Record().Schema() {
			src := f.Options
			if src == nil {
				src = f.Ref
			}
			if src == nil {
				continue
			}
			source, ok := sourceFor(leaves, src.Name)
			if !ok {
				return fmt.Err(errNoOptionSource + target.pres.Record().ModelName() + "." + f.Name + " → " + src.Name)
			}
			fill := func(v *crudview.CrudView, field string, s view.Presenter) func() {
				return func() {
					items := s.Items()
					opts := make([]fmt.KeyValue, 0, len(items))
					for _, it := range items {
						opts = append(opts, fmt.KeyValue{Key: it.ID, Value: it.Label})
					}
					v.SetOptions(field, opts...)
				}
			}(target.view, f.Name, source)
			source.OnChange(fill)
			fill()
		}
	}
	return nil
}

func sourceFor(leaves []leafView, modelName string) (view.Presenter, bool) {
	for _, l := range leaves {
		if l.pres.Record().ModelName() == modelName {
			return l.pres, true
		}
	}
	return nil, false
}

// BuildMenu validates every screen and builds its layout.UIModule tree. can answers whether the signed-in user may do
// an action on a resource (in an app: user.Can): the menu shows the screens they may read, and each list screen offers
// only the actions they may do.
// tools configures the «Developer tools» group, added last; the group appears only with at least one tool.
func BuildMenu(screens []view.Screen, ids model.IDGenerator, can func(model.Resource, model.Action) bool, tools Tools) (Menu, error) {
	return buildMenu(screens, ids, can, tools, nil)
}

func buildMenu(screens []view.Screen, ids model.IDGenerator, can func(model.Resource, model.Action) bool, tools Tools, notices events.Subscriber) (Menu, error) {
	for _, s := range screens {
		if err := s.Validate(); err != nil {
			return Menu{}, err
		}
	}

	var perms []screenPerm
	leaves := make([]leafView, 0)
	mods := make([]layout.UIModule, 0, len(screens))
	for _, s := range screens {
		m, err := buildScreen(s, ids, can, &perms, &leaves, notices)
		if err != nil {
			return Menu{}, err
		}
		mods = append(mods, m)
	}

	if err := wireOptions(leaves); err != nil {
		return Menu{}, err
	}

	var devs []layout.UIModule
	for _, d := range tools.Screens {
		m, err := d.Build()
		if err != nil {
			return Menu{}, err
		}
		devs = append(devs, m)
		perms = append(perms, screenPerm{id: m.ModelName(), permission: d.Permission})
	}
	if tools.ViewAs != nil && (len(tools.ViewAs.Uses) > 0 || len(tools.ViewAs.Roles) > 0) {
		va := newViewAsModule(tools.ViewAs)
		devs = append(devs, layout.Describe(va, helpViewAs))
		perms = append(perms, screenPerm{id: va.ModelName(), permission: router.ResourceIntrospection})
	}
	if len(devs) > 0 {
		devtools := layout.NewGroupUIModule(idDevTools, lang.Translate(labelDevTools).String(), terminal.Ref, devs)
		mods = append(mods, layout.Describe(devtools, helpDevTools))
	}

	canView := func(id string) bool {
		if can == nil {
			return false
		}
		for _, p := range perms {
			if p.id == id {
				return can(p.permission, model.Read)
			}
		}
		return false
	}

	openRecord := func(entity, recordID string) {
		for _, l := range leaves {
			if l.view != nil && l.pres.Record().ModelName() == entity {
				l.view.SelectID(recordID)
				return
			}
		}
	}

	return Menu{
		Modules:      mods,
		CanView:      canView,
		OpenRecord:   openRecord,
		OffersCamera: offersCamera(screens, leaves),
	}, nil
}

func buildScreen(s view.Screen, ids model.IDGenerator, can func(model.Resource, model.Action) bool, perms *[]screenPerm, leaves *[]leafView, notices events.Subscriber) (layout.UIModule, error) {
	if len(s.Children) > 0 {
		children := make([]layout.UIModule, 0, len(s.Children))
		for _, c := range s.Children {
			ch, err := buildScreen(c, ids, can, perms, leaves, notices)
			if err != nil {
				return nil, err
			}
			children = append(children, ch)
		}
		grp := layout.NewGroupUIModule(s.ID, lang.Translate(s.Label).String(), svg.Icon(s.Icon), children)
		return layout.Describe(grp, s.Help), nil
	}

	if s.PrimaryCard != nil {
		*perms = append(*perms, screenPerm{id: s.ID, permission: s.Permission})
		m := layout.NewUIModule(s.ID, lang.Translate(s.Label).String(), svg.Icon(s.Icon), layout.Cards{PrimaryCard: s.PrimaryCard, SecondaryCard: s.SecondaryCard, Focus: s.Focus})
		return layout.Describe(m, s.Help), nil
	}

	v, err := crudview.New(crudview.Config{
		ParentID:  s.ID,
		Presenter: s.Presenter,
		IDs:       ids,
		Can:       can,
	})
	if err != nil {
		return nil, err
	}

	*leaves = append(*leaves, leafView{view: v, pres: s.Presenter})
	for _, optSrc := range s.OptionSources {
		if optSrc != nil {
			*leaves = append(*leaves, leafView{pres: optSrc})
		}
	}

	var companions []dom.Component     // the content of each tab, in the order the screen declares them
	var compViews []*crudview.CrudView // the ones that list records
	if s.FloatingOver != nil {
		for i, c := range s.FloatingOver.Companions {
			if c.Presenter == nil {
				companions = append(companions, c.Card)
				continue
			}
			compView, err := crudview.New(crudview.Config{
				ParentID:  s.ID + ".companion" + fmt.Sprint(i),
				Presenter: c.Presenter,
				IDs:       ids,
				Can:       can,
			})
			if err != nil {
				return nil, err
			}
			companions, compViews = append(companions, compView), append(compViews, compView)
			*leaves = append(*leaves, leafView{view: compView, pres: c.Presenter})
		}
	}

	activated := false
	activate := func() {
		activated = true
		for _, f := range s.Presenter.Record().Schema() {
			src := f.Options
			if src == nil {
				src = f.Ref
			}
			if src == nil {
				continue
			}
			if _, isInput := f.Type.(input.Input); !isInput {
				continue
			}
			source, ok := sourceFor(*leaves, src.Name)
			if ok {
				source.Reload(nil)
			}
		}
		v.Activate()
		for _, compView := range compViews {
			compView.Activate()
		}
		if s.FloatingOver != nil {
			if a, ok := s.FloatingOver.Stage.(interface{ Activate() }); ok {
				a.Activate()
			}
		}
	}
	if notices != nil {
		if topic := crud.EntityChangedTopic(s.Presenter.Record().ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) {
				if activated {
					v.ReloadExternal(nil)
				}
			})
		}
		for _, compView := range compViews {
			if topic := crud.EntityChangedTopic(compView.Presenter.Record().ModelName()); topic != "" {
				notices.Subscribe(topic, func(events.Event) {
					if activated {
						compView.ReloadExternal(nil)
					}
				})
			}
		}
	}

	*perms = append(*perms, screenPerm{id: s.ID, permission: s.Permission})
	cards := v.Cards()
	if s.FloatingOver != nil {
		cards = layout.Cards{PrimaryCard: crudview.FloatingEditor(v, s.FloatingOver, companions...)}
	}
	m := layout.NewUIModule(s.ID, lang.Translate(s.Label).String(), svg.Icon(s.Icon), cards, activate)
	if desc := s.Presenter.Description(); desc != "" {
		m = layout.Describe(m, desc)
	}
	return m, nil
}
