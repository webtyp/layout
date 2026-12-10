//go:build wasm

package app

import (
	"webtyp.com/components/modaldialog"
	peripheralcheck "webtyp.com/components/peripheralcheck/frontend"
	"webtyp.com/components/usermenu"
	"webtyp.com/icons/camera"
	"webtyp.com/lang"
)

var (
	textPeripherals     = lang.Text("Peripherals")
	textTestPeripherals = lang.Text("Test")
)

// peripheralCheck is the dialog the person's menu opens with its «Peripherals» row: the camera and the joystick
// tested side by side (peripheralcheck.PeripheralCheck), large enough to read from the machine. An app gets it when
// one of its views offers the camera (Menu.OffersCamera); nothing is configured by the module.
type peripheralCheck struct {
	dialog *modaldialog.ModalDialog
}

// newPeripheralCheck builds the check when the menu offers the camera (Menu.OffersCamera), nil otherwise.
func newPeripheralCheck(menu Menu) *peripheralCheck {
	if !menu.OffersCamera {
		return nil
	}
	return &peripheralCheck{dialog: &modaldialog.ModalDialog{
		Title: textPeripherals, FillsScreen: true, Content: &peripheralcheck.PeripheralCheck{},
	}}
}

// rows is the «Peripherals» row of the person's menu; none when the app does not use the camera (c is nil).
func (c *peripheralCheck) rows() []usermenu.Row {
	if c == nil {
		return nil
	}
	return []usermenu.Row{{
		Icon:   camera.Ref,
		Label:  lang.Translate(textPeripherals).String(),
		Detail: lang.Translate(textTestPeripherals).String(),
		Choose: c.dialog.Open,
	}}
}
