//go:build wasm

package tests

import (
	"strings"
	"testing"
	"time"
	"webtyp.com/js"

	wfmt "webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/json"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/model"
	"webtyp.com/router"
	wtime "webtyp.com/time"
	"webtyp.com/view"
)

type sfAfterFailPerson struct {
	ID   string
	Rut  string
	Name string
}

func (p *sfAfterFailPerson) ModelName() string          { return "person" }
func (p *sfAfterFailPerson) ListsOnlyAfterSearch() bool { return true }
func (p *sfAfterFailPerson) IsNil() bool                { return p == nil }
func (p *sfAfterFailPerson) Pointers() []any            { return []any{&p.ID, &p.Rut, &p.Name} }
func (p *sfAfterFailPerson) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "rut", Type: input.Text(), Label: "RUT", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '.'}, Maximum: 30}},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel},
	}
}
func (p *sfAfterFailPerson) Item() model.Item {
	return model.Item{ID: p.ID, Label: p.Name}
}
func (p *sfAfterFailPerson) EncodeFields(w model.FieldWriter) {
	w.String("id", p.ID)
	w.String("rut", p.Rut)
	w.String("name", p.Name)
}
func (p *sfAfterFailPerson) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("id"); ok {
		p.ID = v
	}
	if v, ok := r.String("rut"); ok {
		p.Rut = v
	}
	if v, ok := r.String("name"); ok {
		p.Name = v
	}
}

type sfAfterFailPersonList []*sfAfterFailPerson

func newSfAfterFailPersonList() model.TableSlice { return &sfAfterFailPersonList{} }

func (l *sfAfterFailPersonList) Len() int               { return len(*l) }
func (l *sfAfterFailPersonList) At(i int) model.Fielder { return (*l)[i] }
func (l *sfAfterFailPersonList) Allow() model.Action {
	return model.Read | model.Create | model.Update | model.Delete
}
func (l *sfAfterFailPersonList) DecodeFields(_ model.FieldReader) {}
func (l *sfAfterFailPersonList) IsNil() bool                      { return l == nil }
func (l *sfAfterFailPersonList) Append() model.Fielder {
	item := &sfAfterFailPerson{}
	*l = append(*l, item)
	return item
}

type sfAfterFailCaller struct {
	createCalls int
	savedIDs    []string
}

func (c *sfAfterFailCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Create {
		c.createCalls++
		var req sfAfterFailPerson
		if args != nil {
			var b []byte
			if err := json.Encode(args, &b); err == nil {
				_ = json.Decode(b, &req)
			}
		}
		if c.createCalls == 1 {
			c.savedIDs = append(c.savedIDs, req.ID)
			if done != nil {
				done(&model.FieldError{Field: "rut", Err: wfmt.Err("Digit Invalid")})
			}
			return
		}
		if into != nil {
			_ = json.Decode([]byte(`{"id":"p2","rut":"22333444-K","name":"María Paz González"}`), into)
		}
		c.savedIDs = append(c.savedIDs, "p2(req:"+req.ID+")")
	}
	if done != nil {
		done(nil)
	}
}

func (c *sfAfterFailCaller) Dispatch(op router.Operation, args model.Encodable) {}

func setFieldAndBlur(t *testing.T, doc js.Value, name, value string) {
	t.Helper()
	inp := doc.Call("querySelector", "input[name='"+name+"']")
	if inp.IsNull() {
		t.Fatalf("input[name='%s'] not found", name)
	}
	inp.Set("value", value)
	inp.Call("dispatchEvent", js.Global().Get("Event").New("input", map[string]any{"bubbles": true}))
	inp.Call("dispatchEvent", js.Global().Get("Event").New("change", map[string]any{"bubbles": true}))
	inp.Call("dispatchEvent", js.Global().Get("Event").New("blur"))
}

func TestCrudView_Wasm_SearchFirstCreateShowsInList_AfterFailedSave(t *testing.T) {
	freshAppRoot(t)
	zone, err := wtime.LoadZone("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	caller := &sfAfterFailCaller{}
	b := view.NewCallerLister(view.NewRecords().Caller(caller),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newSfAfterFailPersonList)
	p := view.New(b, &sfAfterFailPerson{}, view.WithDescription("Personas."))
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

	toggle := doc.Call("querySelector", "button[name='cv-crudtoggle']")
	if toggle.IsNull() {
		t.Fatal("button[name='cv-crudtoggle'] not found")
	}
	if !toggle.Call("hasAttribute", "data-open").Bool() {
		toggle.Call("click")
	}

	// 1er guardado: RUT inválido -> error de campo en rut ("Could not save")
	setFieldAndBlur(t, doc, "rut", "12345678-0")
	setFieldAndBlur(t, doc, "name", "María Paz González")
	waitForText(t, "Could not save")

	// Pulsa cv-crudtoggle dos veces (cierra y abre)
	toggle = doc.Call("querySelector", "button[name='cv-crudtoggle']")
	toggle.Call("click")
	toggle.Call("click")

	// 2do guardado: RUT válido y mismo nombre
	setFieldAndBlur(t, doc, "rut", "22333444-K")
	setFieldAndBlur(t, doc, "name", "María Paz González")

	deadline := time.Now().Add(2 * time.Second)
	var text string
	for time.Now().Before(deadline) {
		text = doc.Get("body").Get("innerText").String()
		if strings.Contains(text, "María Paz González") && strings.Contains(text, "0 / 1") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("after 2nd save (calls=%d, savedIDs=%v, presenterItems=%v), expected María Paz González and 0 / 1 in page text; got:\n%s",
		caller.createCalls, caller.savedIDs, p.Items(), text)
}
