package platformd

import (
	"webtyp.com/components/statusbutton"
	. "webtyp.com/dom"
	"webtyp.com/lang"
	"webtyp.com/view"
)

const textReconnecting = lang.Text("Reconnecting to the server…")

type reconnectingNotice struct {
	shown *SignalBool
}

func newReconnectingNotice(conn view.ServerConnection) *reconnectingNotice {
	v := &reconnectingNotice{shown: NewBool(!conn.IsConnected())}
	conn.OnConnectionChange(func(connected bool) {
		v.shown.Set(!connected)
	})
	return v
}

func (v *reconnectingNotice) render() *Element {
	btn := &statusbutton.StatusButton{
		Label: NewString(lang.Translate(textReconnecting).String()),
	}
	return Show(v.shown, btn.Render)
}
