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
		{Name: "file", Type: input.ScanFile(1 << 20), Label: "Attachments", Item: model.ItemLabel},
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

type Photo struct{ Id, VisitId, File string }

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
func (r *Photo) Item() model.Item                  { return model.Item{ID: r.Id, Label: r.File} }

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
	done(nil)
}
