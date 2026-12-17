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
	textOffline          = lang.Text("Offline")
	textOfflineSince     = lang.Text("Offline since")
	textSyncing          = lang.Text("Syncing")
	textAllSynced        = lang.Text("All synced")
	textSaved            = lang.Text("Saved")
	textSavedHere        = lang.Text("Saved on this device")
	textChange           = lang.Text("change")
	textChanges          = lang.Text("changes")
	textChangeSavedHere  = lang.Text("change saved on this device")
	textChangesSavedHere = lang.Text("changes saved on this device")
	textChangeRefused    = lang.Text("change refused")
	textChangesRefused   = lang.Text("changes refused")
	textRefusedTitle     = lang.Text("Refused changes")
	textNoRefused        = lang.Text("No refused changes")
	textDismiss          = lang.Text("Dismiss")
	textMayErase         = lang.Text("This browser may erase what is saved on this device when the disk runs short: install the app.")
)

// syncView is this device's offline work in the chassis (D6, D9, D10, D12, D13, D15): a status button for the header
// and one for the drawer over the same signals, the tray of refused changes, and the messages when the connection
// comes back. Its signals change from the sync goroutine.
type syncView struct {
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

func newSyncView(src view.Sync, connection view.ServerConnection, notify func(msgtype.Type, string)) *syncView {
	v := &syncView{src: src, connection: connection, notify: notify,
		label: NewString(""), detail: NewString(""), count: NewString(""),
		shown: NewBool(false), refusedNow: NewBool(false), reason: NewString(""), keeps: NewBool(true)}
	v.tray = &inboxlist.InboxList{Empty: textNoRefused, OnSelect: v.choose}
	dismiss := &actionbutton.ActionButton{Text: textDismiss, Variant: actionbutton.Secondary, OnClick: func(Event) { go v.dismiss() }}
	v.dialog = &modaldialog.ModalDialog{Title: textRefusedTitle, Content: Div().
		Child(P().Text(lang.Translate(textMayErase).String()).BindAttrBoolFunc("hidden", func() bool { return v.keeps.Get() })).
		Child(v.tray).
		Child(P().BindText(v.reason)).
		Child(dismiss)}
	first := src.Status()
	v.mu.Lock()
	v.last = first
	v.mu.Unlock()
	v.show(first)
	src.OnStatus(v.changed)
	return v
}

// button is one status button over the shared signals: the header and the drawer each draw their own.
func (v *syncView) button() *statusbutton.StatusButton {
	return &statusbutton.StatusButton{Label: v.label, Detail: v.detail, Badge: v.badge(), OnClick: v.open}
}

// badge is the bubble: red with the refused count while the server refused something, amber otherwise.
func (v *syncView) badge() *countbadge.CountBadge {
	return &countbadge.CountBadge{Count: v.count, Visible: v.shown, Level: func() countbadge.Level {
		if v.refusedNow.Get() {
			return countbadge.Error
		}
		return countbadge.Warning
	}}
}

func (v *syncView) changed(s view.SyncStatus) {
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

// show puts s in words (D9, D12): refused changes first, then offline, then waiting; nothing when all is well.
func (v *syncView) show(s view.SyncStatus) {
	v.keeps.Set(s.Persisted)
	waiting := ""
	if s.Pending > 0 {
		waiting = lang.Translate(s.Pending, plural(s.Pending, textChangeSavedHere, textChangesSavedHere)).String()
	}
	switch {
	case s.Refused > 0:
		label := lang.Translate(s.Refused, plural(s.Refused, textChangeRefused, textChangesRefused)).String()
		v.set(label, label, fmt.Sprint(s.Refused), true, true)
	case !s.Online:
		if v.connection != nil && !v.connection.IsConnected() {
			v.set("", "", "", false, false)
			return
		}
		label := lang.Translate(textOffline).String()
		if s.LastSync > 0 {
			label = lang.Translate(textOfflineSince, time.MachineZone().Clock(s.LastSync.Unix())).String()
		}
		detail, count := label, ""
		if waiting != "" {
			detail, count = label+": "+waiting, fmt.Sprint(s.Pending)
		}
		v.set(label, detail, count, true, false)
	case s.Pending > 0:
		label := lang.Translate(textSyncing).String()
		v.set(label, label+": "+waiting, fmt.Sprint(s.Pending), true, false)
	default:
		v.set("", "", "", false, false)
	}
}

func (v *syncView) set(label, detail, count string, shown, refused bool) {
	v.label.Set(label)
	v.detail.Set(detail)
	v.count.Set(count)
	v.shown.Set(shown)
	v.refusedNow.Set(refused)
}

func (v *syncView) open() {
	v.dialog.Open()
	go v.reload()
}

// reload reads the refused changes (it blocks: never on a JavaScript event).
func (v *syncView) reload() {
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

func (v *syncView) choose(id string) {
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

func (v *syncView) dismiss() {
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
	if p.syncView != nil {
		badges = append(badges, p.syncView.badge())
	}
	return layout.SumOf(badges)
}

var _ view.SaveNotifier = (*Platform)(nil)
