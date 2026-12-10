---
PLAN: "feat: crudview adds rows of a text child table from the parent's form, and follows ChildChooser for every child (D28)"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark F4·6a 🟢 local in the F4 row of
> `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` and stop. Never push, tag or publish (skill `master-plan`
> «Local execution»). Keep the local work of other waves.

# layout/crudview — rows of text under the record (offline-first F4·6a)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D28). Independent of the other F4 plans. Next:
F4·6b (`clinical_encounter`) declares the addendum as such a child.

## Why

**D28** A completed visit only takes addenda: a child table of the visit (`ShownInParentForm`) whose rows are text,
added one by one and never edited, shown only on a completed visit. Today `crudview` draws a child table that is not
a file with its form's submit hidden and no way to save (only files are added, by dropping them), it hides the list
of rows while the person may add, and `model.ChildChooser` decides only the one-row children (`onerow.go`).

So, for a child whose rows are not files and whose presenter saves (`view.Saver`): the section lists the rows and its
form gets an «Add» button that creates one row of the selected record; and every child section follows
`ChildChooser` (a record without one, or no record, shows them as today).

## Design gate

1. **Prior art:** the file child (`upload`: `presenter.NewRecord()` carries the parent's id); `onerow.go`'s
   `showsChild`.
2. **Novice-name test:** nothing public; the child's definition says it all (as the section's comment promises).
3. **Complexity ledger:** 2 fields and 2 private funcs in `childSection`; 1 text key.
4. **Where it belongs:** `crudview`, which draws the children.
5. **What it deletes:** nothing; `childSection.show()` gains the record it follows.

## Stage 1 — `crudview/children.go` (apply exactly)

The text constants of the file gain `textAddRow lang.Text = "Add"` (reuse the key if `lang.json` already has «Add»).

`type childSection struct` gains:

```go
	child model.Child // the table it draws
	shown *SignalBool // the record on screen shows this child (model.ChildChooser)
```

`newChildSections`: the `s := &childSection{…}` line gains `child: c, shown: NewBool(true),`. The line `f.HideSubmit()`
is replaced by:

```go
		if save, ok := s.presenter.(view.Saver); ok && !holdsFile(c.Definition) {
			// rows of text: the form adds one row of the selected record (an addendum, D28)
			f.SubmitLabel(lang.Translate(textAddRow).String())
			f.OnSubmit(func(typed model.Fielder, done func(error)) { s.add(save, typed, done) })
		} else {
			f.HideSubmit()
		}
```

Append to the file:

```go
// add creates the row typed in the section's form as a row of the selected record: the key and the parent's id come
// from the presenter's new record, the rest from what was typed. The form clears itself once saved.
func (s *childSection) add(save view.Saver, typed model.Fielder, done func(error)) {
	if s.parent.Selected() == "" {
		done(errSaveRecordFirst)
		return
	}
	rec := s.presenter.NewRecord()
	schema := rec.Schema()
	vals := model.ReadValues(schema, typed.Pointers())
	for i, f := range schema {
		if f.IsPK() || f.Name == s.child.ParentField {
			vals[i] = nil // WriteValues leaves them as NewRecord set them
		}
	}
	model.WriteValues(schema, rec.Pointers(), vals)
	save.Save([]model.Model{rec}, done)
}
```

`show` takes the record on screen; its first line:

```go
func (s *childSection) show(rec model.Model) {
	s.shown.Set(model.IsNil(rec) || showsChild(rec, s.child))
```

(the rest of its body stays). `Render` is renamed `body`, and a new `Render`:

```go
func (s *childSection) Render() *Element { return Show(s.shown, s.body) }
```

In `body`, the `if s.form != nil { … }` block becomes:

```go
	if s.form != nil { // the person may add rows
		if s.strip == nil && !holdsFile(s.child.Definition) { // rows of text: the rows, then the form that adds one
			return root.Child(Show(s.hasRows, func() *Element { return Div().Child(s.list) })).
				Child(s.form).Child(Show(s.waiting, hint))
		}
		return root.Child(s.form).Child(Show(s.waiting, hint)) // files: one box with the ways to add and the files
	}
```

## Stage 2 — `crudview/crudview.go` (apply exactly)

`showChildren` becomes:

```go
// showChildren makes every child table follow the presenter's selected record (or the new draft).
func (v *CrudView) showChildren() {
	if v.recordStored != nil {
		v.recordStored.Set(v.Presenter.Selected() != "")
	}
	var rec model.Model = v.draft
	if id := v.Presenter.Selected(); id != "" {
		rec = v.Presenter.Select(id)
	}
	for _, c := range v.children {
		c.show(rec)
	}
	for _, r := range v.oneRows {
		r.show(rec)
	}
}
```

Any other call of a `childSection`'s `show()` (`grep -n "\.show()" *.go`) passes the same record.

## Stage 3 — tests

`children_fixtures_test.go`, append:

```go
// chart is a parent whose notes (rows of text) show only once it is done, like a visit's addenda.
var chartModel = model.Definition{
	Name:  "chart",
	Allow: model.Read | model.Create | model.Update,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "reason", Type: input.Text(), Label: "Reason", Item: model.ItemLabel},
		{Name: "status", Type: model.Text()},
	},
}

var noteModel = model.Definition{
	Name:  "note",
	Allow: model.Read | model.Create,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "chart_id", Type: model.Text(), Ref: &chartModel, ShownInParentForm: true},
		{Name: "text", Type: input.Text(), Label: "Text", Item: model.ItemLabel},
	},
}

type Chart struct{ Id, Reason, Status string }

func (r *Chart) ModelName() string                { return "chart" }
func (r *Chart) Schema() []model.Field            { return chartModel.Fields }
func (r *Chart) Pointers() []any                  { return []any{&r.Id, &r.Reason, &r.Status} }
func (r *Chart) IsNil() bool                      { return r == nil }
func (r *Chart) EncodeFields(w model.FieldWriter) { w.String("id", r.Id) }
func (r *Chart) DecodeFields(model.FieldReader)   {}
func (r *Chart) Item() model.Item                 { return model.Item{ID: r.Id, Label: r.Reason} }
func (*Chart) Children() []model.Child {
	return []model.Child{{Definition: &noteModel, ParentField: "chart_id", NewList: func() model.TableSlice { return &noteList{} }}}
}
func (r *Chart) ShowsChild(c model.Child) bool { return c.Definition != &noteModel || r.Status == "done" }

type Note struct{ Id, ChartId, Text string }

func (r *Note) ModelName() string     { return "note" }
func (r *Note) Schema() []model.Field { return noteModel.Fields }
func (r *Note) Pointers() []any       { return []any{&r.Id, &r.ChartId, &r.Text} }
func (r *Note) IsNil() bool           { return r == nil }
func (r *Note) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("chart_id", r.ChartId)
	w.String("text", r.Text)
}
func (r *Note) DecodeFields(model.FieldReader) {}
func (r *Note) Item() model.Item               { return model.Item{ID: r.Id, Label: r.Text} }

type chartList []*Chart

func (l *chartList) Allow() model.Action            { return chartModel.Allow }
func (l *chartList) IsNil() bool                    { return l == nil }
func (l *chartList) Len() int                       { return len(*l) }
func (l *chartList) At(i int) model.Fielder         { return (*l)[i] }
func (l *chartList) Append() model.Fielder          { r := &Chart{}; *l = append(*l, r); return r }
func (l *chartList) EncodeFields(model.FieldWriter) {}
func (l *chartList) DecodeFields(model.FieldReader) {}

type noteList []*Note

func (l *noteList) Allow() model.Action            { return noteModel.Allow }
func (l *noteList) IsNil() bool                    { return l == nil }
func (l *noteList) Len() int                       { return len(*l) }
func (l *noteList) At(i int) model.Fielder         { return (*l)[i] }
func (l *noteList) Append() model.Fielder          { r := &Note{}; *l = append(*l, r); return r }
func (l *noteList) EncodeFields(model.FieldWriter) {}
func (l *noteList) DecodeFields(model.FieldReader) {}

// chartCaller lists an open chart and a done one, and keeps the note it is asked to create.
type chartCaller struct{ created *Note }

func (c *chartCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Read {
		if l, ok := into.(*chartList); ok {
			*l.Append().(*Chart) = Chart{Id: "c1", Reason: "open", Status: "open"}
			*l.Append().(*Chart) = Chart{Id: "c2", Reason: "done", Status: "done"}
		}
	}
	if op.Action == model.Create {
		c.created = args.(*crud.CreateArgs).Records[0].(*Note)
	}
	done(nil)
}
func (c *chartCaller) Dispatch(router.Operation, model.Encodable) {}
```

`children_wasm_test.go` (the file's existing tag stays: the side debt of `layout` is its own plan), append:

```go
// A child of text rows shows only on the record whose ChildChooser allows it, and «Add» creates one row of the
// selected record with what was typed (an addendum on a completed visit, D28).
func TestChildren_TextRowIsAddedToTheSelectedRecord(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "cv-note-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	caller := &chartCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &chartList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-note", Presenter: view.New(lister, &Chart{}), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&mockCtxWasm{})
	if err := renderScreen("cv-note-root", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	v.Presenter.Reload(nil)
	if len(v.children) != 1 || v.children[0].form == nil {
		t.Fatal("the notes must have a section with a form that adds a row")
	}
	notes := v.children[0]

	v.selectAction(model.Item{ID: "c1"})
	if notes.shown.Get() {
		t.Fatal("an open chart must not show its notes (ChildChooser)")
	}
	v.selectAction(model.Item{ID: "c2"})
	if !notes.shown.Get() {
		t.Fatal("a done chart shows its notes")
	}

	notes.form.SetValues("text", "Control en 7 días")
	if err := notes.form.Submit(); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	deadline := gotime.Now().Add(2 * gotime.Second)
	for caller.created == nil && gotime.Now().Before(deadline) {
		gotime.Sleep(20 * gotime.Millisecond)
	}
	if caller.created == nil || caller.created.ChartId != "c2" || caller.created.Text != "Control en 7 días" {
		t.Fatalf("«Add» must create a note of c2 with the text, got %+v", caller.created)
	}
}
```

`docs/TESTS.md`: its row.

## Stage 4 — docs

`crudview` README (or `docs/ARCHITECTURE.md`, where child tables are described): «A child table whose rows are not
files lists its rows and adds one with «Add» when its presenter saves; rows are never edited there. Every child
follows the record's `model.ChildChooser`.» `lang.json`: `langc sync` and the translations of «Add» if new.

## Delivery check

```bash
gotest    # in layout/ ✅ (TestChildren_TextRowIsAddedToTheSelectedRecord; TestChildren_FileDroppedBecomesARowOfTheSelectedRecord still passes)
```
