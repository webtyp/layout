package layout

import "webtyp.com/model"

// DevScreen is one screen of «Developer tools»: Build makes it when the menu is built, and only whoever holds
// Permission sees it. Each tool package hands out its own (apiexplorer.Screen, schemaview.Screen), so a layout that
// is handed none never links any tool into the browser.
//
//	app.Tools{Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer())}}
type DevScreen struct {
	Permission model.Resource
	Build      func() (UIModule, error)
}
