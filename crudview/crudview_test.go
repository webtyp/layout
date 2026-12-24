//go:build !wasm

package crudview

import (
	"errors"
	"strings"
	"testing"

	"webtyp.com/dom"
	. "webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

func TestCrudView_Render_Basic(t *testing.T) {
	v := &CrudView{can: everyoneCan,
		Form: Div().Text("The Form"),
	}
	v.Init(&mockCtx{})

	html := screenHTML(v)

	if !Contains(html, "The Form") {
		t.Error("expected form")
	}
	// No presenter → no source → no side card at all.
	if v.Cards().HasSecondary() {
		t.Error("did not expect a side card without source")
	}
}

func TestCrudView_Render_WithSource(t *testing.T) {
	fb := &conformance.FakeLister{}
	p := view.New(fb, &Device{})

	v := &CrudView{can: everyoneCan,
		Presenter: p,
		OnNew:     func() {},
	}
	v.Init(&mockCtx{})

	html := screenHTML(v)

	if !v.Cards().HasSecondary() {
		t.Error("expected a side card with a source")
	}
	if !Contains(html, "name='cv-crudtoggle'") {
		t.Error("expected the single crud toggle button (+/↺)")
	}
	// Delete/Edit no longer render as buttons here — they live in each
	// targetlist row's ⋮ menu (Editar/Eliminar).
	if Contains(html, "name='btn_cruddel'") {
		t.Error("did not expect a separate delete button")
	}
	// There is no back button: on a phone a sliver of the list stays visible
	// at the trailing edge of the swipe strip, and cancelling returns there
	// on its own (undoAction).
	if Contains(html, "name='cv-back'") {
		t.Error("did not expect a back-to-list button")
	}
	// The list and the footer are bands of the side card.
	if !Contains(html, markList) || !Contains(html, markFooter) {
		t.Error("expected the list and footer bands of the side card")
	}
}

type mockCtx struct{}

func (m *mockCtx) OnCleanup(fn func()) {}

type stubList struct {
	items    []model.Item
	selected *dom.SignalString
}

func (s *stubList) GetID() string                  { return "" }
func (s *stubList) SetID(id string)                {}
func (s *stubList) String() string                 { return "" }
func (s *stubList) Render() *dom.Element           { return nil }
func (s *stubList) Children() []dom.Component      { return nil }
func (s *stubList) SetItems(items []model.Item)    { s.items = items }
func (s *stubList) Items() []model.Item            { return s.items }
func (s *stubList) Count() int                     { return len(s.items) }
func (s *stubList) SetSelectMode(on bool)          {}
func (s *stubList) SetDanger(on bool)              {}
func (s *stubList) CheckedIDs() []string           { return nil }
func (s *stubList) OnCheckedChange(fn func(n int)) {}

func TestOnAfterReload_FiresWithList(t *testing.T) {
	fb := fakeListBackend()
	p := view.New(fb, &Device{})

	var capturedList ListView
	sList := &stubList{}

	v := &CrudView{can: everyoneCan,
		Presenter: p,
		List: func(selected *dom.SignalString, onSelect func(model.Item)) ListView {
			sList.selected = selected
			return sList
		},
		OnAfterReload: func(list ListView) {
			capturedList = list
		},
	}
	v.Init(&mockCtx{})
	v.Activate()

	if capturedList != ListView(sList) {
		t.Errorf("expected capturedList to be sList, got %v", capturedList)
	}
}

func TestOnAfterReload_AfterSetItems(t *testing.T) {
	fb := fakeListBackend()
	p := view.New(fb, &Device{})

	var countInHook int
	sList := &stubList{}

	v := &CrudView{can: everyoneCan,
		Presenter: p,
		List: func(selected *dom.SignalString, onSelect func(model.Item)) ListView {
			sList.selected = selected
			return sList
		},
		OnAfterReload: func(list ListView) {
			countInHook = len(list.Items())
		},
	}
	v.Init(&mockCtx{})
	v.Activate()

	if countInHook != len(fb.Rows) {
		t.Errorf("expected countInHook == %d, got %d", len(fb.Rows), countInHook)
	}
}

func TestOnAfterReload_NilNoop(t *testing.T) {
	fb := &conformance.FakeLister{}
	p := view.New(fb, &Device{})

	v := &CrudView{can: everyoneCan,
		Presenter: p,
	}
	v.Init(&mockCtx{})

	var rerr error
	v.Reload(func(err error) { rerr = err })
	if rerr != nil {
		t.Fatalf("unexpected error on Reload: %v", rerr)
	}
}

type mockNotifier struct {
	lastType msgtype.Type
	lastMsg  string
}

func (n *mockNotifier) Notify(t msgtype.Type, msg string, dur view.Duration) {
	n.lastType = t
	n.lastMsg = msg
}

func TestCrudView_UsesNotifier(t *testing.T) {
	fb := &conformance.FakeLister{}
	p := view.New(fb, &Device{})

	cfg := Config{Can: everyoneCan,
		ParentID:  "test-id",
		Presenter: p,
		IDs:       testIDs,
	}
	v, err := New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v.Init(&fakeCtx{})

	n := &mockNotifier{}
	v.UseNotifier(n)

	// reportSave(nil) triggers success toast
	v.reportSave(nil)
	if n.lastType != msgtype.Success || n.lastMsg != "Saved" {
		t.Errorf("expected success toast 'Saved', got %v: %s", n.lastType, n.lastMsg)
	}

	// reportSave(err) triggers error toast
	v.reportSave(Err("save failed"))
	if n.lastType != msgtype.Error || n.lastMsg != "Could not save: save failed" {
		t.Errorf("expected an error toast naming the action and the cause, got %v: %s", n.lastType, n.lastMsg)
	}
}

type typingFilter struct {
	fakeFilter
	typing func()
}

func (f *typingFilter) OnFilterTyping(fn func()) { f.typing = fn }

// A bar that searches on Enter says so the first time the person types, and
// only that once for the screen.
func TestCrudView_PressEnterHintShownOnce(t *testing.T) {
	f := &typingFilter{}
	v, err := New(Config{Can: everyoneCan, ParentID: "hint", Presenter: view.New(&conformance.FakeLister{}, &Device{}), IDs: testIDs, Filter: f})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	n := &countNotifier{}
	v.UseNotifier(n)
	f.typing()
	f.typing()
	if n.count != 1 || n.last != "Press Enter to search" {
		t.Fatalf("hint shown %d times (%q), want once", n.count, n.last)
	}
}

type countNotifier struct {
	count int
	last  string
}

func (n *countNotifier) Notify(_ msgtype.Type, msg string, _ view.Duration) {
	n.count++
	n.last = msg
}

// A screen's own read beside the list (C18: the doctor's agenda) reports its
// error through the same notifier as the list, never an empty view in silence.
func TestCrudView_NotifyErrorReachesTheChassis(t *testing.T) {
	n := &mockNotifier{}
	v := &CrudView{can: everyoneCan}
	v.UseNotifier(n)
	v.NotifyError(ActionLoad, errors.New("loopback: 404 record not found"))
	if n.lastType != msgtype.Error || !strings.Contains(n.lastMsg, "loopback: 404 record not found") {
		t.Fatalf("notice = %v %q, want an error naming the cause", n.lastType, n.lastMsg)
	}
}
