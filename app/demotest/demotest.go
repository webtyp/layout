// Package demotest checks a module's demo in a test browser: every case of it opens and shows its screens. A module
// calls it from a wasm test beside seed/demo.go, so a case that cannot open (a seed that fails for that user, a
// device it simulates that breaks the screen) fails gotest instead of the person who opens the demo.
//
//	func TestDemo_EveryCaseOpens(t *testing.T) { demotest.EveryCase(t, seed.Demo) }
package demotest

import (
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/fmt"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/layout/platformd"
	"webtyp.com/view"
)

// openWait is how long a case has to show its screens: the seed runs in memory, so a few seconds is plenty.
const openWait = 10 * time.Second

// EveryCase opens the demo build returns once per case, as the address ?case=N does, and fails t for each case that
// does not show the chassis with its screens (a broken demo shows its reason on the page instead: that reason is the
// failure message). The page keeps one case at a time: the nodes a case added are removed before the next.
func EveryCase(t *testing.T, build func() (view.Demo, error)) {
	t.Helper()
	d, err := build()
	if err != nil {
		t.Fatalf("the demo cannot be built: %v", err)
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("the demo is not valid: %v", err)
	}
	for i, c := range d.Cases {
		t.Run(caseName(i, c), func(t *testing.T) { openCase(t, i, build) })
	}
}

// caseName names a case's subtest: its Name, or its position when it has none (a demo of one case).
func caseName(i int, c view.DemoCase) string {
	if c.Name != "" {
		return string(c.Name)
	}
	return "case " + fmt.Convert(i).String()
}

func openCase(t *testing.T, i int, build func() (view.Demo, error)) {
	t.Helper()
	window := js.Global()
	body := window.Get("document").Get("body")
	before := body.Get("childElementCount").Int()
	window.Get("history").Call("replaceState", nil, "", "?case="+fmt.Convert(i).String())
	t.Cleanup(func() {
		for body.Get("childElementCount").Int() > before {
			body.Get("lastElementChild").Call("remove")
		}
	})

	go layoutapp.Demo(build)

	chassis := "." + platformd.NamePlatform.Root().String()
	for deadline := time.Now().Add(openWait); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if !body.Call("querySelector", chassis).IsNull() {
			return
		}
		if reason := body.Call("querySelector", ":scope > p"); !reason.IsNull() {
			t.Fatalf("the case does not open: %s", reason.Get("textContent").String())
		}
	}
	t.Fatalf("the case did not show its screens within %v", openWait)
}
