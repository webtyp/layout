package landing_test

import (
	"strings"
	"testing"

	landingassets "webtyp.com/layout/landing/buildassets"
)

func TestRenderCSS(t *testing.T) {
	stylesheet := landingassets.RenderCSS()

	cssStr := stylesheet.String()

	if !strings.Contains(cssStr, "@layer tokens, primitives, widgets, states;") {
		t.Errorf("expected stylesheet to declare layer order @layer tokens, primitives, widgets, states;")
	}

	if strings.Contains(cssStr, "!important") {
		t.Errorf("stylesheet must not contain !important")
	}
}
