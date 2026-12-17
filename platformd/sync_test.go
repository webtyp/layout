package platformd

import (
	"testing"

	"webtyp.com/msgtype"
	"webtyp.com/view"
)

type fakeSync struct {
	st      view.SyncStatus
	fns     []func(view.SyncStatus)
	refused []view.RefusedWrite
}

func (f *fakeSync) Status() view.SyncStatus               { return f.st }
func (f *fakeSync) OnStatus(fn func(view.SyncStatus))     { f.fns = append(f.fns, fn) }
func (f *fakeSync) Refused() ([]view.RefusedWrite, error) { return f.refused, nil }
func (f *fakeSync) Dismiss(id string) error               { return nil }
func (f *fakeSync) set(s view.SyncStatus) {
	f.st = s
	for _, fn := range f.fns {
		fn(s)
	}
}

type fakeServerConnection struct {
	connected bool
	listeners []func(bool)
}

func (f *fakeServerConnection) IsConnected() bool                { return f.connected }
func (f *fakeServerConnection) OnConnectionChange(fn func(bool)) { f.listeners = append(f.listeners, fn) }
func (f *fakeServerConnection) disconnect() {
	f.connected = false
	for _, fn := range f.listeners {
		fn(false)
	}
}
func (f *fakeServerConnection) reconnect() {
	f.connected = true
	for _, fn := range f.listeners {
		fn(true)
	}
}

// Nothing to say when all is well; offline with pending shows count; offline with 0 pending hides count; refused turns red.
func TestSyncBubbleFollowsTheDevice(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: true, Persisted: true}}
	v := newConnectionStatus(src, nil, func(msgtype.Type, string) {})
	if v.shown.Get() {
		t.Fatal("online with nothing waiting: no pill")
	}
	src.set(view.SyncStatus{Online: false, Pending: 2, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "2" || v.refusedNow.Get() || v.label.Get() == "" {
		t.Fatalf("offline with 2 waiting: shown=%v count=%q refused=%v label=%q", v.shown.Get(), v.count.Get(), v.refusedNow.Get(), v.label.Get())
	}
	src.set(view.SyncStatus{Online: false, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "" {
		t.Fatalf("offline with nothing waiting: shown without count, got shown=%v count=%q", v.shown.Get(), v.count.Get())
	}
	src.set(view.SyncStatus{Online: true, Refused: 1, Persisted: true})
	if !v.refusedNow.Get() || v.count.Get() != "1" {
		t.Fatalf("one refused: red with 1, got refused=%v count=%q", v.refusedNow.Get(), v.count.Get())
	}
}

// Coming back with work to send says «Syncing…», and «All synced» once nothing waits (D10).
func TestSyncSaysWhenTheConnectionComesBack(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: false, Pending: 2}}
	var said []msgtype.Type
	newConnectionStatus(src, nil, func(kind msgtype.Type, _ string) { said = append(said, kind) })
	src.set(view.SyncStatus{Online: true, Pending: 2})
	src.set(view.SyncStatus{Online: true, Pending: 0})
	if len(said) != 2 || said[0] != msgtype.Info || said[1] != msgtype.Success {
		t.Fatalf("messages = %v, want Syncing (Info) then All synced (Success)", said)
	}
}

func TestSyncSaysAllSyncedWhenDeliveredInSameTransition(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: false, Pending: 2}}
	var said []msgtype.Type
	var msgs []string
	newConnectionStatus(src, nil, func(kind msgtype.Type, msg string) {
		said = append(said, kind)
		msgs = append(msgs, msg)
	})
	src.set(view.SyncStatus{Online: true, Pending: 0})
	if len(said) != 1 || said[0] != msgtype.Success || msgs[0] != "All synced" {
		t.Fatalf("messages = (%v, %v), want [Success: All synced]", said, msgs)
	}
}

func TestConnectionStatus_ReconnectingOnly(t *testing.T) {
	conn := &fakeServerConnection{connected: true}
	v := newConnectionStatus(nil, conn, func(msgtype.Type, string) {})
	if v.shown.Get() {
		t.Fatal("shown = true while connected, want false")
	}
	conn.disconnect()
	if !v.shown.Get() || v.label.Get() != "Reconnecting…" || v.count.Get() != "" {
		t.Fatalf("after disconnect: shown=%v label=%q count=%q", v.shown.Get(), v.label.Get(), v.count.Get())
	}
	if v.detail.Get() == "" || v.detail.Get() == v.label.Get() {
		t.Fatalf("detail must add context beyond label: label=%q detail=%q", v.label.Get(), v.detail.Get())
	}
	conn.reconnect()
	if v.shown.Get() || v.label.Get() != "" {
		t.Fatalf("after reconnect: shown=%v label=%q", v.shown.Get(), v.label.Get())
	}
}

// Live transitions between ServerConnection and Sync never produce two pills and always keep pending counts visible.
func TestConnectionStatus_UnifiedTransitions(t *testing.T) {
	conn := &fakeServerConnection{connected: true}
	src := &fakeSync{st: view.SyncStatus{Online: false, Pending: 3}}
	v := newConnectionStatus(src, conn, func(msgtype.Type, string) {})
	if v.label.Get() != "Offline" || v.count.Get() != "3" {
		t.Fatalf("initial offline: label=%q count=%q", v.label.Get(), v.count.Get())
	}
	// Server drops while already offline with pending writes: switches to Reconnecting… and keeps count.
	conn.disconnect()
	if v.label.Get() != "Reconnecting…" || v.count.Get() != "3" {
		t.Fatalf("while reconnecting with pending: label=%q count=%q", v.label.Get(), v.count.Get())
	}
	// Server reconnects while sync is still offline: switches back to Offline.
	conn.reconnect()
	if v.label.Get() != "Offline" || v.count.Get() != "3" {
		t.Fatalf("after reconnect while sync offline: label=%q count=%q", v.label.Get(), v.count.Get())
	}
	// Refused wins over Reconnecting….
	conn.disconnect()
	src.set(view.SyncStatus{Online: false, Refused: 1})
	if !v.refusedNow.Get() || v.count.Get() != "1" {
		t.Fatalf("refused must override reconnecting: refused=%v count=%q", v.refusedNow.Get(), v.count.Get())
	}
}
