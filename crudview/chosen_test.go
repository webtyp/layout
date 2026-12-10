package crudview

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/input"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// chosenOnlyModel has both read-only fields (status) and one editable widget (receipt),
// like Accrual in agreement_manager.
var chosenOnlyModel = model.Definition{
	Name: "accrual_stub",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "tenant_id", Type: model.Text()},
		{Name: "status", Type: model.Text(), Label: "Status"},
		{Name: "receipt", Type: input.Text(), Label: "Receipt"},
	},
}

type AccrualStub struct {
	Id, TenantId, Status, Receipt string
}

func (r *AccrualStub) ModelName() string     { return "accrual_stub" }
func (r *AccrualStub) Schema() []model.Field { return chosenOnlyModel.Fields }
func (r *AccrualStub) Pointers() []any       { return []any{&r.Id, &r.TenantId, &r.Status, &r.Receipt} }
func (r *AccrualStub) IsNil() bool           { return r == nil }
func (r *AccrualStub) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("tenant_id", r.TenantId)
	w.String("status", r.Status)
	w.String("receipt", r.Receipt)
}
func (r *AccrualStub) DecodeFields(rd model.FieldReader) {
	r.Id, _ = rd.String("id")
	r.TenantId, _ = rd.String("tenant_id")
	r.Status, _ = rd.String("status")
	r.Receipt, _ = rd.String("receipt")
}
func (r *AccrualStub) Item() model.Item { return model.Item{ID: r.Id, Label: r.Status} }

// noDeleteLister mirrors Accrual / AlertRecord: List + Update + ActionRunner, no Delete.
type noDeleteLister struct {
	fl *conformance.FakeLister
}

func (l *noDeleteLister) List(args crud.ReadArgs, done func([]view.Record, error)) {
	l.fl.List(args, done)
}
func (l *noDeleteLister) Page() view.Page        { return l.fl.Page() }
func (l *noDeleteLister) Records() *view.Records { return l.fl.Records() }
func (l *noDeleteLister) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	l.fl.Update(ids, rec, fields, done)
}
func (l *noDeleteLister) Actions() []view.Action { return l.fl.Actions() }
func (l *noDeleteLister) RunAction(op router.Operation, args model.Encodable, done func(error)) {
	l.fl.RunAction(op, args, done)
}

func TestChosenButton_WidgetlessRecordOpensShowsDetailAndRuns(t *testing.T) {
	opResolve := router.Operation{Module: "m", Entity: "audit_row", Action: model.Update}
	fl := &conformance.FakeLister{
		Rows: []view.Record{&AuditRow{Id: "a1", What: "Disk almost full"}},
	}
	var gotID string
	p := view.New(&noDeleteLister{fl: fl}, &AuditRow{},
		view.PeopleDoNotCreate(),
		view.WithButtonForChosen(view.ChosenButton{
			Operation: opResolve,
			Label:     "Resolve",
			Args: func(chosen model.Model) model.Encodable {
				gotID = chosen.(*AuditRow).Id
				return chosen
			},
		}),
	)

	v, err := New(Config{Can: everyoneCan, ParentID: "alerts", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if v.Form != nil {
		t.Fatal("widget-less chosen screen must have no form")
	}
	v.Init(&fakeCtx{})
	v.Reload(nil)

	html := screenHTML(v)
	if strings.Contains(html, "name='cv-crudtoggle'") || strings.Contains(html, "name='cv-crudedit'") {
		t.Errorf("chosen-only screen must not render + or bulk-edit buttons:\n%s", html)
	}
	if !strings.Contains(html, "name='cv-chosen-m.audit_row.update'") {
		t.Errorf("chosen button missing from markup:\n%s", html)
	}
	if v.chosenButtonEnabled(opResolve) {
		t.Fatal("chosen button must be disabled before a record is selected")
	}

	v.selectAction(model.Item{ID: "a1", Label: "Disk almost full"})
	if len(v.chosenFields) != 1 || v.chosenFields[0].value.Get() != "Disk almost full" {
		t.Fatalf("chosen detail = %+v, want [Disk almost full]", v.chosenFields)
	}
	if !v.chosenButtonEnabled(opResolve) {
		t.Fatal("chosen button must be enabled once a record is selected")
	}

	v.chosenButtonRequest(v.chosenButtons()[0])
	if gotID != "a1" {
		t.Fatalf("Args received id %q, want a1", gotID)
	}
	if len(fl.Ran) != 1 || fl.Ran[0] != opResolve {
		t.Fatalf("Ran = %v, want [%v]", fl.Ran, opResolve)
	}
}

func TestChosenButton_SyncsWidgetInputWithoutAutoSave(t *testing.T) {
	opSettle := router.Operation{Module: "m", Entity: "accrual_stub", Action: model.Update}
	fl := &conformance.FakeLister{
		Rows: []view.Record{&AccrualStub{Id: "acc1", TenantId: "t1", Status: "pending"}},
	}
	var gotAcc *AccrualStub
	p := view.New(fl, &AccrualStub{},
		view.PeopleDoNotCreate(),
		view.WithButtonForChosen(view.ChosenButton{
			Operation: opSettle,
			Label:     "Settle",
			Confirm:   "Settle this accrual?",
			Args: func(chosen model.Model) model.Encodable {
				a := *chosen.(*AccrualStub)
				gotAcc = &a
				return &crud.UpdateArgs{IDs: []string{a.Id}, Fields: []string{"status", "receipt"}, Record: &a}
			},
		}),
	)

	v, err := New(Config{Can: everyoneCan, ParentID: "accruals", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if v.Form == nil {
		t.Fatal("expected form for the editable receipt field")
	}
	v.Init(&fakeCtx{})
	v.Reload(nil)
	v.selectAction(model.Item{ID: "acc1", Label: "pending"})

	// Only "status" should be in read-only detail (id, tenant_id, and widget field receipt are excluded).
	if len(v.chosenFields) != 1 || v.chosenFields[0].label != "Status" || v.chosenFields[0].value.Get() != "pending" {
		t.Fatalf("chosenFields = %+v, want [Status=pending]", v.chosenFields)
	}

	// Editing the widget must NOT auto-save (Update is not called on blur).
	if err := v.form.LoadValues(&AccrualStub{Id: "acc1", TenantId: "t1", Status: "pending", Receipt: "1234"}); err != nil {
		t.Fatalf("LoadValues: %v", err)
	}
	if len(fl.UpdatedIDs) != 0 {
		t.Fatalf("editing receipt triggered Update: %v", fl.UpdatedIDs)
	}

	// Clicking Settle opens confirm modal first, then runs with both id/status and receipt="1234".
	v.chosenButtonRequest(v.chosenButtons()[0])
	if len(fl.Ran) != 0 {
		t.Fatalf("ran before confirmation: %v", fl.Ran)
	}
	v.confirmActionRun()
	if len(fl.Ran) != 1 || fl.Ran[0] != opSettle {
		t.Fatalf("Ran = %v, want [%v]", fl.Ran, opSettle)
	}
	if gotAcc == nil || gotAcc.Id != "acc1" || gotAcc.Receipt != "1234" || gotAcc.Status != "pending" {
		t.Fatalf("gotAcc = %+v, want id=acc1 status=pending receipt=1234", gotAcc)
	}
}
