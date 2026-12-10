package platformd_test

import (
	"strings"
	"testing"

	platformdassets "webtyp.com/layout/platformd/buildassets"
)

func TestPlatform_IconSvg_HasRequiredIcons(t *testing.T) {
	sprite := platformdassets.IconSvg()
	if sprite == nil {
		t.Fatal("IconSvg() returned nil")
	}

	// Content icons (home, products, info) live with their module packages —
	// the chassis only draws its own chrome glyphs.
	s := sprite.String()
	required := []string{"pd-user", "pd-brand", "pd-menu"}
	for _, id := range required {
		if !strings.Contains(s, `id="`+id+`"`) {
			t.Errorf("missing icon: %s", id)
		}
	}
}

func TestPlatform_IconSvg_HasCurrentColor(t *testing.T) {
	sprite := platformdassets.IconSvg()
	s := sprite.String()
	if !strings.Contains(s, "currentColor") {
		t.Error("icons must use fill=currentColor or stroke=currentColor")
	}
}
