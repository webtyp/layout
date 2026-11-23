//go:build !wasm

package layout

import (
	"testing"

	. "webtyp.com/dom"
)

// En el servidor no hay interfaz viva ni animación: al abrir otra vista, la anterior se suelta en el acto, y ningún
// temporizador queda tocando señales desde otra goroutine mientras se dibuja la página.
func TestDeck_OnTheServerReleasesTheLeavingViewAtOnce(t *testing.T) {
	d := NewDeck(NewString("plan"))
	d.Open("spaces")
	if d.leaving.Get() != "" || d.current.Get() != "spaces" {
		t.Fatalf("current=%q leaving=%q", d.current.Get(), d.leaving.Get())
	}
}

// Abrir la vista que ya es la actual no suelta nada.
func TestDeck_OpeningTheCurrentViewKeepsIt(t *testing.T) {
	d := NewDeck(NewString("plan"))
	d.Open("plan")
	if d.leaving.Get() != "" || d.current.Get() != "plan" {
		t.Fatalf("current=%q leaving=%q", d.current.Get(), d.leaving.Get())
	}
}

// Un paso dentro de una pantalla no se anima: el anterior se suelta en el momento, nunca se ven dos apilados.
func TestStepDeck_ReleasesThePreviousStepAtOnce(t *testing.T) {
	d := NewStepDeck(NewString("0"))
	d.Open("1")
	if d.leaving.Get() != "" || d.current.Get() != "1" {
		t.Fatalf("current=%q leaving=%q", d.current.Get(), d.leaving.Get())
	}
}
