//go:build !wasm

package layout

import (
	"testing"

	"webtyp.com/css"
	. "webtyp.com/fmt"
)

// La pantalla que sale se suelta cuando termina su animación: leaveMillis debe ser css.DurationBase.
func TestLeaveMillis_IsTheScreenChangeDuration(t *testing.T) {
	if want := Sprint(leaveMillis) + "ms"; css.DurationBase.Dark != want {
		t.Fatalf("leaveMillis = %s, css.DurationBase = %s", want, css.DurationBase.Dark)
	}
}
