package platformd

import (
	"sync"

	"webtyp.com/components/actionbutton"
	"webtyp.com/components/countbadge"
	"webtyp.com/components/inboxlist"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/statusbutton"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/view"
)

const (
	textReconnecting       = lang.Text("Reconnecting…")
	textReconnectingDetail = lang.Text("Reconnecting to the server automatically. You can keep working.")
	textOffline            = lang.Text("Offline")
	textOfflineDetail      = lang.Text("Your changes are saved on this device and will be sent when the connection returns.")
	textOfflineSince       = lang.Text("Offline since")
	textSyncing            = lang.Text("Syncing")
	textSyncingDetail      = lang.Text("Sending changes saved on this device…")
	textAllSynced          = lang.Text("All synced")
	textSaved              = lang.Text("Saved")
	textSavedHere          = lang.Text("Saved on this device")
	textChange             = lang.Text("change")
	textChanges            = lang.Text("changes")
	textChangeSavedHere    = lang.Text("change saved on this device")
	textChangesSavedHere   = lang.Text("changes saved on this device")
	textChangeRefused      = lang.Text("save could not be sent")
	textChangesRefused     = lang.Text("saves could not be sent")
	textRefusedDetail      = lang.Text("Click to review the changes the server could not accept.")
	textRefusedTitle     = lang.Text("Could not send saved changes")
	textRefusedExplain   = lang.Text("These changes were saved on this device, but the server could not accept them. Review the reason and dismiss them once resolved.")
	textNoRefused        = lang.Text("No pending send errors")
	textDismiss          = lang.Text("Dismiss")
	textMayErase         = lang.Text("This app is not installed on this device yet: install it so your saved work is not erased when disk space runs low.")
)

// connectionStatus owns the single header/drawer status pill for both server link and offline sync,
// the tray of refused changes, and the connection recovery messages.
type connectionStatus struct {
	src        view.Sync
	connection view.ServerConnection
	notify     func(t msgtype.Type, msg string)

	label, detail, count *SignalString
	shown, refusedNow    *SignalBool
	reason               *SignalString // the selected refused change's whole reason
	keeps                *SignalBool   // the browser promised to keep the device's data (D13)

	tray   *inboxlist.InboxList
	dialog *modaldialog.ModalDialog

	mu       sync.Mutex
	last     view.SyncStatus
	syncing  bool // «Syncing…» was said: «All synced» follows
	refused  []view.RefusedWrite
	selected string
}

func newConnectionStatus(src view.Sync, connection view.ServerConnection, notify func(msgtype.Type, string)) *connectionStatus {
	v := &connectionStatus{
		src: src, connection: connection, notify: notify,
		label: NewString(""), detail: NewString(""), count: NewString(""),
		shown: NewBool(false), refusedNow: NewBool(false), reason: NewString(""), keeps: NewBool(true),
	}
	first := view.SyncStatus{Online: true, Persisted: true}
	if src != nil {
		v.tray = &inboxlist.InboxList{Empty: textNoRefused, OnSelect: v.choose}
		dismiss := &actionbutton.ActionButton{Text: textDismiss, Variant: actionbutton.Secondary, OnClick: func(Event) { go v.dismiss() }}
		v.dialog = &modaldialog.ModalDialog{Title: textRefusedTitle, Content: Div().
			Child(P().Text(lang.Translate(textRefusedExplain).String())).
			Child(P().Text(lang.Translate(textMayErase).String()).BindAttrBoolFunc("hidden", func() bool { return v.keeps.Get() })).
			Child(v.tray).
			Child(P().BindText(v.reason)).
			Child(dismiss)}
		first = src.Status()
	}
	v.mu.Lock()
	v.last = first
	v.mu.Unlock()
	v.show(first)
	if src != nil {
		src.OnStatus(v.changed)
	}
	if connection != nil {
		connection.OnConnectionChange(func(bool) {
			v.mu.Lock()
			s := v.last
			v.mu.Unlock()
			v.show(s)
		})
	}
	return v
}

func (v *connectionStatus) level() countbadge.Level {
	if v.refusedNow.Get() {
		return countbadge.Error
	}
	return countbadge.Warning
}

// button is one status pill over the shared signals: the header and the drawer each draw their own.
func (v *connectionStatus) button() *statusbutton.StatusButton {
	var onClick func()
	if v.src != nil {
		onClick = v.open
	}
	return &statusbutton.StatusButton{
		Label:    v.label,
		Detail:   v.detail,
		Count:    v.count,
		Level:    v.level,
		OnClick:  onClick,
		CanClick: v.refusedNow,
	}
}

// badge is the mobile hamburger bubble: red with the refused count while the server refused something, amber otherwise.
func (v *connectionStatus) badge() *countbadge.CountBadge {
	return &countbadge.CountBadge{Count: v.count, Visible: v.shown, Level: v.level}
}

func (v *connectionStatus) changed(s view.SyncStatus) {
	v.mu.Lock()
	prev := v.last
	v.last = s
	announce := ""
	kind := msgtype.Info
	switch {
	case s.Online && !prev.Online && s.Pending > 0: // the connection came back with work to send (D10)
		v.syncing = true
		announce = lang.Translate(textSyncing, s.Pending, plural(s.Pending, textChange, textChanges)).String() + "…"
	case s.Online && !prev.Online && prev.Pending > 0 && s.Pending == 0:
		kind, announce = msgtype.Success, lang.Translate(textAllSynced).String()
	case v.syncing && s.Online && s.Pending == 0:
		v.syncing = false
		kind, announce = msgtype.Success, lang.Translate(textAllSynced).String()
	}
	reload := s.Refused != prev.Refused
	v.mu.Unlock()
	v.show(s)
	if announce != "" {
		v.notify(kind, announce)
	}
	if reload {
		v.reload()
	}
}

// show resolves one status pill by priority: refused > reconnecting > offline > syncing > hidden.
func (v *connectionStatus) show(s view.SyncStatus) {
	v.keeps.Set(s.Persisted)
	waiting := ""
	if s.Pending > 0 {
		waiting = lang.Translate(s.Pending, plural(s.Pending, textChangeSavedHere, textChangesSavedHere)).String()
	}
	connected := v.connection == nil || v.connection.IsConnected()
	switch {
	case s.Refused > 0:
		label := lang.Translate(s.Refused, plural(s.Refused, textChangeRefused, textChangesRefused)).String()
		v.set(label, lang.Translate(textRefusedDetail).String(), fmt.Sprint(s.Refused), true, true)
	case !connected:
		label := lang.Translate(textReconnecting).String()
		detail, count := lang.Translate(textReconnectingDetail).String(), ""
		if waiting != "" {
			detail, count = detail+" "+waiting+".", fmt.Sprint(s.Pending)
		}
		v.set(label, detail, count, true, false)
	case v.src != nil && !s.Online:
		label := lang.Translate(textOffline).String()
		if s.LastSync > 0 {
			label = lang.Translate(textOfflineSince, time.MachineZone().Clock(s.LastSync.Unix())).String()
		}
		detail, count := lang.Translate(textOfflineDetail).String(), ""
		if waiting != "" {
			detail, count = waiting+". "+detail, fmt.Sprint(s.Pending)
		}
		v.set(label, detail, count, true, false)
	case s.Pending > 0:
		label := lang.Translate(textSyncing).String()
		detail := lang.Translate(textSyncingDetail).String()
		if waiting != "" {
			detail = waiting + " — " + detail
		}
		v.set(label, detail, fmt.Sprint(s.Pending), true, false)
	default:
		v.set("", "", "", false, false)
	}
}

func (v *connectionStatus) set(label, detail, count string, shown, refused bool) {
	v.label.Set(label)
	v.detail.Set(detail)
	v.count.Set(count)
	v.shown.Set(shown)
	v.refusedNow.Set(refused)
}

func (v *connectionStatus) open() {
	if v.dialog == nil {
		return
	}
	v.dialog.Open()
	go v.reload()
}

// reload reads the refused changes (it blocks: never on a JavaScript event).
func (v *connectionStatus) reload() {
	if v.src == nil {
		return
	}
	refused, err := v.src.Refused()
	if err != nil {
		v.notify(msgtype.Error, err.Error())
		return
	}
	rows := make([]inboxlist.Row, 0, len(refused))
	for _, r := range refused {
		rows = append(rows, inboxlist.Row{ID: r.ID, Title: r.Op, Preview: r.Reason, Time: time.MachineZone().DateTime(r.At.Unix())})
	}
	v.mu.Lock()
	v.refused, v.selected = refused, ""
	v.mu.Unlock()
	v.reason.Set("")
	v.tray.SetRows(rows)
}

func (v *connectionStatus) choose(id string) {
	v.mu.Lock()
	v.selected = id
	reason := ""
	for _, r := range v.refused {
		if r.ID == id {
			reason = r.Reason
		}
	}
	v.mu.Unlock()
	v.reason.Set(reason)
}

func (v *connectionStatus) dismiss() {
	if v.src == nil {
		return
	}
	v.mu.Lock()
	id := v.selected
	v.mu.Unlock()
	if id == "" {
		return
	}
	if err := v.src.Dismiss(id); err != nil {
		v.notify(msgtype.Error, err.Error())
		return
	}
	v.reload()
}

func plural(n int, one, many lang.Text) lang.Text {
	if n == 1 {
		return one
	}
	return many
}

// NotifySaved says where a save landed (D10): only on this device while it cannot reach the server.
func (p *Platform) NotifySaved() {
	if p.Sync != nil && !p.Sync.Status().Online {
		p.Notify(msgtype.Success, lang.Translate(textSavedHere).String(), Auto())
		return
	}
	p.Notify(msgtype.Success, lang.Translate(textSaved).String(), Auto())
}

// menuBadge is the phone's menu button bubble: the modules' and this device's offline work, the most urgent wins.
func (p *Platform) menuBadge() *countbadge.CountBadge {
	var badges []*countbadge.CountBadge
	if b := layout.SumBadges(p.Modules); b != nil {
		badges = append(badges, b)
	}
	if p.connStatus != nil {
		badges = append(badges, p.connStatus.badge())
	}
	return layout.SumOf(badges)
}

var _ view.SaveNotifier = (*Platform)(nil)
