//go:build wasm

package tests

import (
	"strings"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/components/usermenu"
	"webtyp.com/crud"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/layout/app/demotest"
	"webtyp.com/layout/platformd"
	"webtyp.com/view"
)

// clinicDemo is a demo of two cases: a doctor in the gastroscopy room (with a simulated joystick) and reception.
func clinicDemo() (view.Demo, error) {
	return view.Demo{
		Label: "Clinic", Timezone: "UTC",
		Cases: []view.DemoCase{
			{Name: "Gastroscopy room", ActingAs: "doc-luis", Devices: view.DemoDevices{SimulatesJoystick: true}},
			{Name: "Reception", ActingAs: "rec-ana"},
		},
		Modules: []crud.Module{fakeOpMod{}},
		Screens: func(view.BrowserDeps) []view.Screen {
			return []view.Screen{{ID: "inventory", Label: "Inventario", Icon: "inventory", Permission: "inventory", Help: "Shows the inventory.", PrimaryCard: &screenBody{}}}
		},
	}, nil
}

// Every case of a demo opens and shows its screens: what a module's own demo test checks with demotest.EveryCase.
func TestDemo_EveryCaseOpens(t *testing.T) {
	demotest.EveryCase(t, clinicDemo)
}

// openDemoAt opens clinicDemo at address (?case=1) and waits for the chassis; the page is cleaned when the test ends.
func openDemoAt(t *testing.T, address string) js.Value {
	t.Helper()
	window := js.Global()
	body := window.Get("document").Get("body")
	before := body.Get("childElementCount").Int()
	window.Get("history").Call("replaceState", nil, "", address)
	t.Cleanup(func() {
		for body.Get("childElementCount").Int() > before {
			body.Get("lastElementChild").Call("remove")
		}
		window.Get("history").Call("replaceState", nil, "", "?")
	})
	go layoutapp.Demo(clinicDemo)
	chassis := "." + platformd.NamePlatform.Root().String()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if !body.Call("querySelector", chassis).IsNull() {
			return body
		}
	}
	t.Fatal("the demo did not show its chassis")
	return body
}

// The address picks the case: ?case=1 is reception, acting as its user, and the person's menu lists both cases with
// reception marked as the one open.
func TestDemo_TheAddressPicksTheCaseAndTheMenuListsThem(t *testing.T) {
	body := openDemoAt(t, "?case=1")
	name := "." + usermenu.NameUserMenu.Class(usermenu.PartName).String()
	if got := body.Call("querySelector", name).Get("textContent").String(); got != "rec-ana" {
		t.Errorf("the person's menu names %q, want the case's user rec-ana", got)
	}
	rows := body.Call("querySelectorAll", "."+usermenu.NameUserMenu.Class(usermenu.PartRow).String())
	var labels, current []string
	for i := 0; i < rows.Length(); i++ {
		row := rows.Index(i)
		label := row.Get("textContent").String()
		labels = append(labels, label)
		if row.Call("getAttribute", "aria-current").Truthy() {
			current = append(current, label)
		}
	}
	text := strings.Join(labels, " | ")
	if !strings.Contains(text, "Gastroscopy room") || !strings.Contains(text, "Reception") {
		t.Errorf("menu rows = %q, want both cases", text)
	}
	if len(current) == 0 || !strings.Contains(current[0], "Reception") {
		t.Errorf("rows marked current = %q, want Reception", current)
	}
}

// A case that simulates the joystick makes the J key a joystick button, so the case works on a laptop.
func TestDemo_ACaseSimulatesItsJoystick(t *testing.T) {
	openDemoAt(t, "?case=0")
	doc := js.Global().Get("document")
	for _, kind := range []string{"keydown", "keyup"} {
		opts := js.Global().Get("Object").New()
		opts.Set("key", "j")
		opts.Set("bubbles", true)
		doc.Call("dispatchEvent", js.Global().Get("KeyboardEvent").New(kind, opts))
	}
	pads := js.Global().Get("navigator").Call("getGamepads")
	found := false
	for i := 0; i < pads.Length(); i++ {
		if p := pads.Index(i); p.Truthy() && strings.Contains(p.Get("id").String(), "Simulated") {
			found = true
		}
	}
	if !found {
		t.Fatal("after J the browser must list the simulated joystick")
	}
}
