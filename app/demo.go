//go:build wasm

package app

import (
	"webtyp.com/components/usermenu"
	"webtyp.com/crud"
	"webtyp.com/document"
	. "webtyp.com/dom"
	filesmem "webtyp.com/files/mem"
	"webtyp.com/fmt"
	gamepadfrontend "webtyp.com/gamepad/frontend"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/platformd"
	mediafrontend "webtyp.com/media/frontend"
	"webtyp.com/model"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

// queryCase is the address's parameter that names the case open (?case=1): the first case when it is absent.
const queryCase = "case"

// Demo draws a module's demo with the chassis, as the case the address names (?case=N, the first by default): the
// module's operations through a loopback signed in as that case's ActingAs (uploaded files kept in memory, set before
// build so the seed can upload its own), the devices the case simulates, its screens, and the developer tools from
// its operations and migrations. With several cases the person's menu lists them and switches. It never returns.
// The webtyp daemon generates the only caller:  func main() { layoutapp.Demo(seed.Demo) }
func Demo(build func() (view.Demo, error)) {
	crud.SetDefaultFiles(filesmem.New()) // a demo keeps its files in memory, as the seed keeps its records
	d, err := build()
	if err == nil {
		err = d.Validate()
	}
	if err != nil {
		Append("body", P().Text(err.Error())) // a broken demo says why on the page, never a blank screen
		select {}
	}
	ids, err := unixid.NewUnixID()
	if err != nil {
		panic(err) // never fails in the browser
	}
	zone, err := time.LoadZone(d.Timezone)
	if err != nil {
		Append("body", P().Text(err.Error()))
		select {}
	}
	open := openCase(len(d.Cases))
	c := d.Cases[open]
	if c.Devices.SimulatesCamera {
		mediafrontend.SimulateCamera()
	}
	if c.Devices.SimulatesJoystick {
		gamepadfrontend.SimulateJoystick()
	}
	caller := view.NewRecords().Caller(crud.LoopbackActingAs(nil, c.ActingAs, d.Modules...))
	everyoneCan := func(model.Resource, model.Action) bool { return true } // a module's demo has no sign-in: it shows every action
	documents := document.NewCatalog(d.Letterhead, d.DocumentEngines...)
	screens := d.Screens(view.BrowserDeps{Caller: caller, Zone: zone, Countries: d.Countries, IDs: ids, Can: everyoneCan, Documents: documents})
	tools, err := LocalTools(d.Modules, d.Migrations...)
	if err == nil {
		err = documents.Err() // a screen asked for an engine the demo did not give
	}
	if err == nil {
		var menu Menu
		menu, err = BuildMenu(screens, ids, everyoneCan, tools)
		if err == nil {
			check := newPeripheralCheck(menu)
			p := &platformd.Platform{
				Brand:    appBrand{name: d.Label + " — demo"},
				Modules:  menu.Modules,
				CanView:  menu.CanView,
				User:     demoUser{id: c.ActingAs},
				UserRows: func() []usermenu.Row { return append(caseRows(d.Cases, open), check.rows()...) },
			}
			p.Init(nil)
			Append("body", p)
			if check != nil {
				Append("body", check.dialog)
			}
			select {}
		}
	}
	Append("body", P().Text(err.Error()))
	select {}
}

// openCase is the index of the case the address names (?case=N); the first when it names none of the count cases.
func openCase(count int) int {
	asked, ok := GetQuery(queryCase)
	if !ok {
		return 0
	}
	i, err := fmt.Convert(asked).Int()
	if err != nil || i < 0 || i >= count {
		return 0
	}
	return i
}

// caseRows lists the cases in the person's menu, the open one marked; choosing another opens the demo again as that
// case, on the same screen. A demo of one case lists none.
func caseRows(cases []view.DemoCase, open int) []usermenu.Row {
	if len(cases) < 2 {
		return nil
	}
	rows := make([]usermenu.Row, len(cases))
	for i, c := range cases {
		address := "?" + queryCase + "=" + fmt.Convert(i).String()
		rows[i] = usermenu.Row{
			Icon:    platformd.IconUser,
			Label:   lang.Translate(c.Name).String(),
			Detail:  c.ActingAs,
			Current: i == open,
			Choose:  func() { Navigate(address + hashOf(GetHash())) },
		}
	}
	return rows
}

// hashOf is the screen part of the address ("#visits"), "" when there is none.
func hashOf(h string) string {
	if h == "" || h[0] == '#' {
		return h
	}
	return "#" + h
}

type demoUser struct{ id string }

func (u demoUser) UserName() string    { return u.id }
func (u demoUser) UserAvatar() string  { return "" }
func (u demoUser) UserRoles() []string { return nil }
