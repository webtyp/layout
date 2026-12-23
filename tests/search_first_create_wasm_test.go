//go:build wasm

package tests

import (
	"strings"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/input"
	"webtyp.com/json"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/model"
	"webtyp.com/router"
	wtime "webtyp.com/time"
	"webtyp.com/view"
)

type searchFirstPerson struct {
	ID   string
	Name string
}

func (p *searchFirstPerson) ModelName() string          { return "person" }
func (p *searchFirstPerson) ListsOnlyAfterSearch() bool { return true }
func (p *searchFirstPerson) IsNil() bool                { return p == nil }
func (p *searchFirstPerson) Pointers() []any            { return []any{&p.ID, &p.Name} }
func (p *searchFirstPerson) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel},
	}
}
func (p *searchFirstPerson) Item() model.Item {
	return model.Item{ID: p.ID, Label: p.Name}
}
func (p *searchFirstPerson) EncodeFields(w model.FieldWriter) {
	w.String("id", p.ID)
	w.String("name", p.Name)
}
func (p *searchFirstPerson) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("id"); ok {
		p.ID = v
	}
	if v, ok := r.String("name"); ok {
		p.Name = v
	}
}

type searchFirstPersonList []*searchFirstPerson

func newSearchFirstPersonList() model.TableSlice { return &searchFirstPersonList{} }

func (l *searchFirstPersonList) Len() int               { return len(*l) }
func (l *searchFirstPersonList) At(i int) model.Fielder { return (*l)[i] }
func (l *searchFirstPersonList) Allow() model.Action {
	return model.Read | model.Create | model.Update | model.Delete
}
func (l *searchFirstPersonList) DecodeFields(_ model.FieldReader) {}
func (l *searchFirstPersonList) IsNil() bool                      { return l == nil }
func (l *searchFirstPersonList) Append() model.Fielder {
	item := &searchFirstPerson{}
	*l = append(*l, item)
	return item
}

type searchFirstCreateCaller struct {
	createCalls int
}

func (c *searchFirstCreateCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Create {
		c.createCalls++
		if into != nil {
			_ = json.Decode([]byte(`{"id":"p1","name":"María Paz González"}`), into)
		}
	}
	if done != nil {
		done(nil)
	}
}

func (c *searchFirstCreateCaller) Dispatch(op router.Operation, args model.Encodable) {}

func TestCrudView_Wasm_SearchFirstCreateShowsInList(t *testing.T) {
	freshAppRoot(t)
	zone, err := wtime.LoadZone("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	caller := &searchFirstCreateCaller{}
	b := view.NewCallerLister(view.NewRecords().Caller(caller),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newSearchFirstPersonList)
	p := view.New(b, &searchFirstPerson{}, view.WithDescription("Personas."))
	s := view.Session{
		Name: "acme",
		User: view.User{ID: "u1", Name: "Ana", Grants: []model.Grant{{Resource: "person", Actions: model.Read | model.Create}}},
		Zone: zone,
		Screens: []view.Screen{{
			ID: "person", Label: "Pacientes", Icon: "person", Permission: "person", Presenter: p,
		}},
		Log: func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)

	waitForText(t, "Pacientes")
	doc := js.Global().Get("document")
	inp := doc.Call("querySelector", "input[name='name']")
	if inp.IsNull() {
		t.Fatal("input[name='name'] not found")
	}
	inp.Set("value", "María Paz González")
	inp.Call("dispatchEvent", js.Global().Get("Event").New("input", map[string]any{"bubbles": true}))
	inp.Call("dispatchEvent", js.Global().Get("Event").New("change", map[string]any{"bubbles": true}))
	inp.Call("dispatchEvent", js.Global().Get("Event").New("blur"))

	deadline := time.Now().Add(2 * time.Second)
	var text string
	for time.Now().Before(deadline) {
		text = doc.Get("body").Get("innerText").String()
		if strings.Contains(text, "María Paz González") && strings.Contains(text, "0 / 1") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	if caller.createCalls == 0 {
		t.Fatalf("create was never called; page text:\n%s", text)
	}
	t.Fatalf("after create (calls=%d), expected María Paz González and 0 / 1 in page text; got:\n%s", caller.createCalls, text)
}
