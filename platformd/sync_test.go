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

func (f *fakeSync) Status() view.SyncStatus                 { return f.st }
func (f *fakeSync) OnStatus(fn func(view.SyncStatus))       { f.fns = append(f.fns, fn) }
func (f *fakeSync) Refused() ([]view.RefusedWrite, error)   { return f.refused, nil }
func (f *fakeSync) Dismiss(id string) error                 { return nil }
func (f *fakeSync) set(s view.SyncStatus) {
	f.st = s
	for _, fn := range f.fns {
		fn(s)
	}
}

// Nothing to say when all is well; offline the bubble is amber with what waits here; a refused change turns it red.
func TestSyncBubbleFollowsTheDevice(t *testing.T) {
	src := &fakeSync{st: view.SyncStatus{Online: true, Persisted: true}}
	v := newSyncView(src, nil, func(msgtype.Type, string) {})
	if v.shown.Get() {
		t.Fatal("online with nothing waiting: no bubble")
	}
	src.set(view.SyncStatus{Online: false, Pending: 2, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "2" || v.refusedNow.Get() || v.label.Get() == "" {
		t.Fatalf("offline with 2 waiting: shown=%v count=%q refused=%v label=%q", v.shown.Get(), v.count.Get(), v.refusedNow.Get(), v.label.Get())
	}
	src.set(view.SyncStatus{Online: false, Persisted: true})
	if !v.shown.Get() || v.count.Get() != "" {
		t.Fatalf("offline with nothing waiting: a dot, got shown=%v count=%q", v.shown.Get(), v.count.Get())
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
	newSyncView(src, nil, func(kind msgtype.Type, _ string) { said = append(said, kind) })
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
	newSyncView(src, nil, func(kind msgtype.Type, msg string) {
		said = append(said, kind)
		msgs = append(msgs, msg)
	})
	src.set(view.SyncStatus{Online: true, Pending: 0})
	if len(said) != 1 || said[0] != msgtype.Success || msgs[0] != "All synced" {
		t.Fatalf("messages = (%v, %v), want [Success: All synced]", said, msgs)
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

func TestReconnectingNotice_HiddenWhileConnected(t *testing.T) {
	conn := &fakeServerConnection{connected: true}
	n := newReconnectingNotice(conn)
	if n.shown.Get() {
		t.Fatal("shown = true while connected, want false")
	}
}

func TestReconnectingNotice_ShownWhileDisconnected(t *testing.T) {
	conn := &fakeServerConnection{connected: true}
	n := newReconnectingNotice(conn)
	conn.disconnect()
	if !n.shown.Get() {
		t.Fatal("shown = false after disconnect, want true")
	}
	conn.reconnect()
	if n.shown.Get() {
		t.Fatal("shown = true after reconnect, want false")
	}
}

func TestSyncView_OfflineHiddenWhileReconnecting(t *testing.T) {
	conn := &fakeServerConnection{connected: false}
	src := &fakeSync{st: view.SyncStatus{Online: false}}
	v := newSyncView(src, conn, func(msgtype.Type, string) {})
	if v.label.Get() != "" {
		t.Fatalf("label = %q while server is down, want empty", v.label.Get())
	}
	conn.reconnect()
	v.show(view.SyncStatus{Online: false})
	if v.label.Get() == "" {
		t.Fatal("label = empty while server is up and device is offline, want Offline")
	}
}
