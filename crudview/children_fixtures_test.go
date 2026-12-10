package crudview

import (
	"webtyp.com/crud"
	"webtyp.com/input"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view/conformance"
)

var visitModel = model.Definition{
	Name:  "visit",
	Allow: model.Read | model.Create | model.Update,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "reason", Type: input.Text(), Label: "Reason", Item: model.ItemLabel},
	},
}

var photoModel = model.Definition{
	Name:  "photo",
	Allow: model.Read | model.Create | model.Delete,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "visit_id", Type: model.Text(), Ref: &visitModel, ShownInParentForm: true},
		{Name: "file", Type: input.ScanFile(1 << 20).KeepsFullQuality(), Label: "Attachments", Item: model.ItemLabel},
	},
}

// Visit is the parent: its generated Children() would list photo (photo.visit_id is ShownInParentForm).
type Visit struct{ Id, Reason string }

func (r *Visit) ModelName() string     { return "visit" }
func (r *Visit) Schema() []model.Field { return visitModel.Fields }
func (r *Visit) Pointers() []any       { return []any{&r.Id, &r.Reason} }
func (r *Visit) IsNil() bool           { return r == nil }
func (r *Visit) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("reason", r.Reason)
}
func (r *Visit) DecodeFields(rd model.FieldReader) {}
func (r *Visit) Item() model.Item                  { return model.Item{ID: r.Id, Label: r.Reason} }
func (*Visit) Children() []model.Child {
	return []model.Child{{Definition: &photoModel, ParentField: "visit_id", NewList: func() model.TableSlice { return &photoList{} }}}
}

// Photo's Number is its place among the visit's files, as a module numbers them (Item.Badge); not a column here.
type Photo struct{ Id, VisitId, File, Number string }

func (r *Photo) ModelName() string     { return "photo" }
func (r *Photo) Schema() []model.Field { return photoModel.Fields }
func (r *Photo) Pointers() []any       { return []any{&r.Id, &r.VisitId, &r.File} }
func (r *Photo) IsNil() bool           { return r == nil }
func (r *Photo) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("visit_id", r.VisitId)
	w.String("file", r.File)
}
func (r *Photo) DecodeFields(rd model.FieldReader) {}
func (r *Photo) Item() model.Item                  { return model.Item{ID: r.Id, Label: r.File, Badge: r.Number} }

type visitList []*Visit

func (l *visitList) Allow() model.Action            { return visitModel.Allow }
func (l *visitList) IsNil() bool                    { return l == nil }
func (l *visitList) Len() int                       { return len(*l) }
func (l *visitList) At(i int) model.Fielder         { return (*l)[i] }
func (l *visitList) Append() model.Fielder          { r := &Visit{}; *l = append(*l, r); return r }
func (l *visitList) EncodeFields(model.FieldWriter) {}
func (l *visitList) DecodeFields(model.FieldReader) {}

type photoList []*Photo

func (l *photoList) Allow() model.Action            { return photoModel.Allow }
func (l *photoList) IsNil() bool                    { return l == nil }
func (l *photoList) Len() int                       { return len(*l) }
func (l *photoList) At(i int) model.Fielder         { return (*l)[i] }
func (l *photoList) Append() model.Fielder          { r := &Photo{}; *l = append(*l, r); return r }
func (l *photoList) EncodeFields(model.FieldWriter) {}
func (l *photoList) DecodeFields(model.FieldReader) {}

// clinicCaller answers one visit (v7) with the photos in photos, keeps the visit asked for in every photo read, the
// uploaded file and the ids deleted, and serves each photo's bytes from files.
type clinicCaller struct {
	photos     []Photo
	files      [][]byte // files[i] is the content of photos[i]
	photoReads []string
	sentVisit  string
	sentFile   []byte
	deleted    []string
	hold       func(answer func()) // set: the server answers a sent file only when hold calls answer
}

func (c *clinicCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Read {
		switch l := into.(type) {
		case *visitList:
			l.Append().(*Visit).Id = "v7"
		case *photoList:
			c.photoReads = append(c.photoReads, args.(*crud.ReadArgs).Filter.(*Photo).VisitId)
			for _, p := range c.photos {
				*l.Append().(*Photo) = p
			}
		}
	}
	if op.Action == model.Delete {
		c.deleted = append(c.deleted, args.(*crud.DeleteArgs).IDs...)
	}
	done(nil)
}
func (c *clinicCaller) FetchFile(op router.Operation, id string, done func(file []byte, mime string, err error)) {
	for i, p := range c.photos {
		if p.Id == id {
			done(c.files[i], "", nil)
			return
		}
	}
	done(nil, "", crud.ErrRecordNotFound)
}
func (c *clinicCaller) Dispatch(router.Operation, model.Encodable) {}
func (c *clinicCaller) SendFile(op router.Operation, fields model.Encodable, file []byte, into model.Decodable, done func(err error)) {
	c.sentFile = file
	for _, kv := range conformance.Payload(fields) {
		if kv.Key == "visit_id" {
			c.sentVisit = kv.Value
		}
	}
	// The server gives the new row its id, as a real one does: the row the file became.
	if saved, ok := into.(*Photo); ok {
		saved.Id = "p-sent"
		saved.VisitId = c.sentVisit
		saved.File = "p-sent.jpg"
		c.photos = append(c.photos, *saved)
		c.files = append(c.files, file)
	}
	if c.hold != nil {
		c.hold(func() { done(nil) })
		return
	}
	done(nil)
}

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
