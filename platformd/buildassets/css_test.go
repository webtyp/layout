package buildassets

import (
	"strings"
	"testing"
)

func TestRenderCSS_NonEmpty(t *testing.T) {
	cssStr := RenderCSS().String()
	if cssStr == "" {
		t.Fatal("RenderCSS() returned empty string")
	}
	if !strings.Contains(cssStr, ".pd") {
		t.Errorf("expected CSS to contain .pd")
	}
}

func TestPlatform_SubmenuRevealedAtRest(t *testing.T) {
	cssStr := RenderCSS().String()
	if !strings.Contains(cssStr, `.pd__submenu[data-open="true"]`) {
		t.Errorf("expected CSS to reveal open submenu at rest, got:\n%s", cssStr)
	}
	if strings.Contains(cssStr, `.pd__menu:hover .pd__submenu[data-open="true"]`) {
		t.Errorf("submenu must not be gated on :hover (causes vertical jump on desktop)")
	}
}
