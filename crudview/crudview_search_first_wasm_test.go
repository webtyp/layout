//go:build wasm

package crudview

import (
	"strings"
	"testing"

	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// searchFirstDevice is Device declared with ListsOnlyAfterSearch.
type searchFirstDevice struct{ Device }

func (*searchFirstDevice) ListsOnlyAfterSearch() bool { return true }

type searchFirstDeviceList []*searchFirstDevice

func (l *searchFirstDeviceList) Len() int               { return len(*l) }
func (l *searchFirstDeviceList) At(i int) model.Fielder { return (*l)[i] }
func (l *searchFirstDeviceList) Allow() model.Action {
	return model.Read | model.Create | model.Update
}
func (l *searchFirstDeviceList) DecodeFields(_ model.FieldReader) {}
func (l *searchFirstDeviceList) IsNil() bool                      { return l == nil }
func (l *searchFirstDeviceList) Append() model.Fielder {
	item := &searchFirstDevice{}
	*l = append(*l, item)
	return item
}

type searchFirstCaller struct{}

func (c *searchFirstCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Create && into != nil {
		_ = json.Decode([]byte(`{"id":"d1","name":"Ana Rojas","ip":"10.0.0.1"}`), into)
	}
	if done != nil {
		done(nil)
	}
}

func (c *searchFirstCaller) Dispatch(router.Operation, model.Encodable) {}

func TestCrudView_Wasm_SearchFirstSaysTypeToSearch(t *testing.T) {
	fb := &conformance.FakeLister{PageSize: view.Page{First: 0, Size: 20}}
	p := view.New(fb, &searchFirstDevice{}, view.WithTitle("Wasm Test"), view.WithEmpty("No items msg"))
	v := &CrudView{can: everyoneCan, Presenter: p}
	v.Init(&mockCtxWasm{})
	v.Reload(nil)

	rendered := screenHTML(v)
	if strings.Contains(rendered, `data-open='true'>No items msg</p>`) {
		t.Errorf("the empty message must stay closed while waiting for text")
	}

	v.search.Set("does-not-exist")
	v.filter()
	rendered = screenHTML(v)
	if !strings.Contains(rendered, `data-open='true'>No items msg</p>`) {
		t.Errorf("with text and no rows, the empty message must show. Got:\n%s", rendered)
	}
}

func TestCrudView_Wasm_SearchFirstCreatedRecordAppearsInList(t *testing.T) {
	lister := view.NewCallerLister(
		view.NewRecords().Caller(&searchFirstCaller{}),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}},
		func() model.TableSlice { return &searchFirstDeviceList{} },
	)
	p := view.New(lister, &searchFirstDevice{}, view.WithTitle("Wasm Test"), view.WithEmpty("No items msg"))
	v, err := New(Config{Can: everyoneCan, Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	v.Reload(nil)
	_ = screenHTML(v)

	v.New()
	v.form.SetValues("name", "Ana Rojas", "ip", "10.0.0.1")
	v.autoSaveAction()

	if items := v.list.Count(); items != 1 {
		t.Fatalf("list.Count() = %d, want 1 (presenter items=%+v)", items, p.Items())
	}
	rendered := screenHTML(v)
	if !strings.Contains(rendered, "Ana Rojas") {
		t.Errorf("created record label must appear in search-first list even with empty search. Got:\n%s", rendered)
	}
}
