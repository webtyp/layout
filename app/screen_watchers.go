//go:build wasm

package app

import "webtyp.com/view"

// tellScreenWatchers is the chassis' notice of each screen shown, passed on to the app's watchers with the screen the
// app declared (a developer screen arrives with only its ID). nil when nobody listens.
func tellScreenWatchers(screens []view.Screen, watchers []view.ScreenWatcher) func(id string) {
	if len(watchers) == 0 {
		return nil
	}
	return func(id string) {
		shown, ok := screenWithID(screens, id)
		if !ok {
			shown = view.Screen{ID: id}
		}
		for _, w := range watchers {
			w.ScreenShown(shown)
		}
	}
}

func screenWithID(screens []view.Screen, id string) (view.Screen, bool) {
	for _, s := range screens {
		if s.ID == id {
			return s, true
		}
		if found, ok := screenWithID(s.Children, id); ok {
			return found, true
		}
	}
	return view.Screen{}, false
}
