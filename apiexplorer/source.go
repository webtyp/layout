package apiexplorer

import (
	"webtyp.com/fetch"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/router"

	. "webtyp.com/fmt"
)

const errNoSource = "apiexplorer: no source: use FromServer or FromTable"

// helpScreen is what «Developer tools» says of the explorer.
const helpScreen lang.Text = "Every operation of this app: who may call it, and a form to try it."

// Screen is the explorer as a screen of «Developer tools», shown to whoever may read the app's introspection.
// Example: app.Tools{Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer())}}
func Screen(cfg *Config) layout.DevScreen {
	return layout.DevScreen{Permission: router.ResourceIntrospection, Build: func() (layout.UIModule, error) {
		e, err := New(cfg)
		if err != nil {
			return nil, err
		}
		return layout.Describe(e, helpScreen), nil
	}}
}

// Config says where the explorer reads its route table and whether a route can
// be tried. Build it with FromServer or FromTable.
type Config struct {
	load   func(done func(router.RouteTable, error))
	canTry bool
}

// FromServer reads the table the app's server serves at router.IntrospectionPath;
// each route can be tried against that server.
// Example: apiexplorer.Screen(apiexplorer.FromServer())
func FromServer() *Config {
	return &Config{load: fetchRoutes(router.IntrospectionPath), canTry: true}
}

// FromTable shows a table built in process — a module's demo, which has no
// server, so routes cannot be tried.
// Example: apiexplorer.FromTable(router.Table(routes, nil))
func FromTable(t router.RouteTable) *Config {
	return &Config{load: func(done func(router.RouteTable, error)) { done(t, nil) }}
}

func fetchRoutes(url string) func(done func(router.RouteTable, error)) {
	return func(done func(router.RouteTable, error)) {
		fetch.Get(url).Send(func(resp *fetch.Response, err error) {
			if err != nil {
				done(router.RouteTable{}, err)
				return
			}
			if resp.Status == 401 || resp.Status == 403 {
				done(router.RouteTable{}, Err(lang.Translate("you need permission to view the API").String()))
				return
			}
			if resp.Status != 200 {
				done(router.RouteTable{}, Err(lang.Translate("Error").String()+" "+Sprintf("%d", resp.Status)))
				return
			}
			var table router.RouteTable
			if err := json.Decode(resp.Body(), &table); err != nil {
				done(router.RouteTable{}, Err(lang.Translate("Failed to decode routes").String()+": "+err.Error()))
				return
			}
			done(table, nil)
		})
	}
}
