package crudview

import (
	"webtyp.com/crud"
	"webtyp.com/document"
	"webtyp.com/input"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
)

// An exam is a visit that, when booked as a procedure, holds one report written in place of its notes.
var examModel = model.Definition{
	Name:  "exam",
	Allow: model.Read | model.Create | model.Update,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "kind", Type: model.Text()},
		{Name: "notes", Type: input.Text(), Label: "Notes", Item: model.ItemLabel},
		{Name: "rx", Type: input.Text(), Label: "Rx", KeptBesideChild: true}, // stays beside the report
	},
}

var examReportModel = model.Definition{
	Name:  "exam_report",
	Allow: model.Read | model.Create | model.Update,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "exam_id", Type: model.Text(), Ref: &examModel, ShownInParentForm: true, OneRowPerParent: true},
		{Name: "findings", Type: input.Text(), Label: "Findings", Item: model.ItemLabel},
	},
}

const examKindProcedure = "procedure"

type Exam struct{ Id, Kind, Notes, Rx string }

func (r *Exam) ModelName() string     { return "exam" }
func (r *Exam) Schema() []model.Field { return examModel.Fields }
func (r *Exam) Pointers() []any       { return []any{&r.Id, &r.Kind, &r.Notes, &r.Rx} }
func (r *Exam) IsNil() bool           { return r == nil }
func (r *Exam) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("kind", r.Kind)
	w.String("notes", r.Notes)
	w.String("rx", r.Rx)
}
func (r *Exam) DecodeFields(rd model.FieldReader) {
	if v, ok := rd.String("id"); ok {
		r.Id = v
	}
	if v, ok := rd.String("kind"); ok {
		r.Kind = v
	}
	if v, ok := rd.String("notes"); ok {
		r.Notes = v
	}
	if v, ok := rd.String("rx"); ok {
		r.Rx = v
	}
}
func (r *Exam) Item() model.Item { return model.Item{ID: r.Id, Label: r.Notes} }
func (*Exam) Children() []model.Child {
	return []model.Child{{Definition: &examReportModel, ParentField: "exam_id", NewList: func() model.TableSlice { return &examReportList{} }}}
}

// ShowsChild: only a procedure shows its report.
func (r *Exam) ShowsChild(c model.Child) bool {
	return c.Definition != &examReportModel || r.Kind == examKindProcedure
}

// The exam prints its own document from its notes (a prescription): parent is nil, it is the record on screen.
func (r *Exam) DocumentName() lang.Text { return "Prescription" }
func (r *Exam) Document(parent model.Model, photos []string) *document.Doc {
	if parent != nil {
		return nil
	}
	return &document.Doc{Keeps: document.FixedCopy, Paper: document.Letter, Blocks: []document.Block{
		{Kind: document.BlockKindText, Text: "Rp. " + r.Notes},
	}}
}

type ExamReport struct{ Id, ExamId, Findings string }

func (r *ExamReport) ModelName() string     { return "exam_report" }
func (r *ExamReport) Schema() []model.Field { return examReportModel.Fields }
func (r *ExamReport) Pointers() []any       { return []any{&r.Id, &r.ExamId, &r.Findings} }
func (r *ExamReport) IsNil() bool           { return r == nil }
func (r *ExamReport) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("exam_id", r.ExamId)
	w.String("findings", r.Findings)
}
func (r *ExamReport) DecodeFields(rd model.FieldReader) {
	if v, ok := rd.String("id"); ok {
		r.Id = v
	}
	if v, ok := rd.String("exam_id"); ok {
		r.ExamId = v
	}
	if v, ok := rd.String("findings"); ok {
		r.Findings = v
	}
}
func (r *ExamReport) Item() model.Item { return model.Item{ID: r.Id, Label: r.Findings} }

// StartFrom starts a new report from its exam (model.StartsFromParent): the findings begin as "Normal <notes>".
func (r *ExamReport) StartFrom(parent model.Model) {
	if e, ok := parent.(*Exam); ok && r.Findings == "" {
		r.Findings = "Normal " + e.Notes
	}
}

func (r *ExamReport) DocumentName() lang.Text { return "Report" }

// Document prints the findings under the exam's notes.
func (r *ExamReport) Document(parent model.Model, photos []string) *document.Doc {
	return &document.Doc{Keeps: document.FixedCopy, Paper: document.Letter, Blocks: []document.Block{
		{Kind: document.BlockKindText, Text: parent.(*Exam).Notes},
		{Kind: document.BlockKindText, Text: r.Findings},
	}}
}

type examList []*Exam

func (l *examList) Allow() model.Action            { return examModel.Allow }
func (l *examList) IsNil() bool                    { return l == nil }
func (l *examList) Len() int                       { return len(*l) }
func (l *examList) At(i int) model.Fielder         { return (*l)[i] }
func (l *examList) Append() model.Fielder          { r := &Exam{}; *l = append(*l, r); return r }
func (l *examList) EncodeFields(model.FieldWriter) {}
func (l *examList) DecodeFields(model.FieldReader) {}

type examReportList []*ExamReport

func (l *examReportList) Allow() model.Action            { return examReportModel.Allow }
func (l *examReportList) IsNil() bool                    { return l == nil }
func (l *examReportList) Len() int                       { return len(*l) }
func (l *examReportList) At(i int) model.Fielder         { return (*l)[i] }
func (l *examReportList) Append() model.Fielder          { r := &ExamReport{}; *l = append(*l, r); return r }
func (l *examReportList) EncodeFields(model.FieldWriter) {}
func (l *examReportList) DecodeFields(model.FieldReader) {}

// examCaller answers three exams (e1 and e3 procedures, e2 a consultation) and the reports in reports; it keeps every
// report created and every report update (the ids and the fields sent).
type examCaller struct {
	reports []ExamReport
	exams   []Exam // exams created
	created []ExamReport
	updated [][]string          // the fields of each update
	changed []ExamReport        // what each update carried, under the id it was sent to
	hold    func(answer func()) // set: the server answers a write only when hold calls answer
}

func (c *examCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	switch op.Action {
	case model.Read:
		switch l := into.(type) {
		case *examList:
			*l.Append().(*Exam) = Exam{Id: "e1", Kind: examKindProcedure, Notes: "Panendoscopy"}
			*l.Append().(*Exam) = Exam{Id: "e2", Notes: "Control"}
			*l.Append().(*Exam) = Exam{Id: "e3", Kind: examKindProcedure, Notes: "Colonoscopy"}
		case *examReportList:
			exam := args.(*crud.ReadArgs).Filter.(*ExamReport).ExamId
			for _, r := range c.reports {
				if r.ExamId == exam {
					*l.Append().(*ExamReport) = r
				}
			}
		}
	case model.Create:
		if a, ok := args.(*crud.CreateArgs); ok {
			for _, rec := range a.Records {
				if e, ok := rec.(*Exam); ok {
					e.Id = "e-new"
					c.exams = append(c.exams, *e)
				}
				if r, ok := rec.(*ExamReport); ok {
					r.Id = "r-new"
					if r.Findings == "" {
						r.Findings = "Normal" // the module's Create rule starts the report
					}
					c.created = append(c.created, *r)
					c.reports = append(c.reports, *r)
				}
				answer(rec, into) // the server answers what it stored: its id
			}
		}
	case model.Update:
		if a, ok := args.(*crud.UpdateArgs); ok {
			c.updated = append(c.updated, a.Fields)
			if r, ok := a.Record.(*ExamReport); ok {
				sent := *r
				sent.Id = a.IDs[0]
				c.changed = append(c.changed, sent)
			}
		}
	}
	if c.hold != nil && op.Action != model.Read {
		c.hold(func() { done(nil) })
		return
	}
	done(nil)
}

// answer decodes rec into into, as the transport decodes the server's answer.
func answer(rec model.Encodable, into model.Decodable) {
	if into == nil {
		return
	}
	var raw []byte
	if err := json.Encode(rec, &raw); err != nil {
		panic(err)
	}
	if err := json.Decode(raw, into); err != nil {
		panic(err)
	}
}

func (c *examCaller) Dispatch(router.Operation, model.Encodable) {}
