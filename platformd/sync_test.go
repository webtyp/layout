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
	v := newSyncView(src, func(msgtype.Type, string) {})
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
	newSyncView(src, func(kind msgtype.Type, _ string) { said = append(said, kind) })
	src.set(view.SyncStatus{Online: true, Pending: 2})
	src.set(view.SyncStatus{Online: true, Pending: 0})
	if len(said) != 2 || said[0] != msgtype.Info || said[1] != msgtype.Success {
		t.Fatalf("messages = %v, want Syncing (Info) then All synced (Success)", said)
	}
}
