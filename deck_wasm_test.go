//go:build wasm

package layout

import (
	"testing"
	gotime "time"

	. "webtyp.com/dom"
)

// En el navegador, al abrir otra vista, la anterior sigue montada durante la animación y luego se suelta; la nueva
// queda montada.
func TestDeck_ReleasesTheLeavingViewAfterTheAnimation(t *testing.T) {
	d := NewDeck(NewString("plan"))
	mounted := func(id string) bool { return d.current.Get() == id || d.leaving.Get() == id }

	d.Open("spaces")
	if !mounted("spaces") || !mounted("plan") {
		t.Fatalf("during the animation both views stay: spaces=%v plan=%v", mounted("spaces"), mounted("plan"))
	}
	gotime.Sleep((leaveMillis + 100) * gotime.Millisecond)
	if mounted("plan") {
		t.Fatal("the leaving view must be released after the animation")
	}
	if !mounted("spaces") {
		t.Fatal("the current view must stay mounted")
	}
}
