package tests

import (
	"strings"
	"testing"

	platformdassets "webtyp.com/layout/platformd/buildassets"
)

func TestMenu_Scrolls(t *testing.T) {
	cssStr := platformdassets.RenderCSS().String()

	if d := declsFor(cssStr, ".pd__drawer-panel"); !strings.Contains(d, "overflow-y: auto;") {
		t.Errorf(".pd__drawer-panel must be the scroll region, decls:\n%s", d)
	}
	if d := declsFor(cssStr, ".pd__navbar"); !strings.Contains(d, "overflow-y: auto;") {
		t.Errorf(".pd__navbar must be the scroll region, decls:\n%s", d)
	}
}
