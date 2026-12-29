package crudview

import (
	"errors"
	"strings"
	"testing"

	"webtyp.com/document"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/view"
)

// printEngine is a document.Engine that keeps the last document it drew; with fails set it answers with that error,
// as the PDF Worker does when it cannot draw (no fonts, a crash).
type printEngine struct {
	last  *document.Doc
	fails error
}

func (e *printEngine) Supports(document.Retention, document.Paper) bool { return true }
func (e *printEngine) Render(doc *document.Doc, done func(document.Rendered, error)) {
	e.last = doc
	if e.fails != nil {
		done(document.Rendered{}, e.fails)
		return
	}
	done(document.Rendered{Format: document.FormatPDF, Bytes: []byte("%PDF-1.7")}, nil)
}

func newExamView(t *testing.T, caller *examCaller, documents *document.Catalog) *CrudView {
	t.Helper()
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-exam", Presenter: view.New(lister, &Exam{}), IDs: testIDs, Documents: documents})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&fakeCtx{})
	v.Presenter.Reload(nil)
	return v
}

// A procedure shows its report's fields in place of its own, filled with the report it holds; a consultation shows
// its own fields and no report.
func TestOneRow_TheRecordChoosesWhetherItsReportReplacesItsFields(t *testing.T) {
	caller := &examCaller{reports: []ExamReport{{Id: "r1", ExamId: "e1", Findings: "Normal mucosa"}}}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]

	v.selectAction(model.Item{ID: "e1"})
	if !r.shown.Get() || !v.showsOneRow() {
		t.Fatal("a procedure shows its report")
	}
	if r.rowID != "r1" {
		t.Fatalf("the report of e1 must be loaded, got row %q", r.rowID)
	}
	if got := r.row().(*ExamReport).Findings; got != "Normal mucosa" {
		t.Fatalf("the report's fields hold its findings, got %q", got)
	}
	if !strings.Contains(screenHTML(v), "Findings") {
		t.Error("the report's fields must be drawn")
	}
	if got := strings.Count(v.form.String(), "data-hidden='true'"); got != 1 {
		t.Errorf("beside the report only the exam's notes are out of sight, its Rx stays: want 1 hidden field, got %d", got)
	}

	v.selectAction(model.Item{ID: "e2"})
	if r.shown.Get() || v.showsOneRow() {
		t.Fatal("a consultation shows its own fields, not a report")
	}
	if strings.Contains(v.form.String(), "data-hidden='true'") {
		t.Error("a consultation draws all its own fields")
	}
}

// The first change of a procedure without a report creates it with the exam's id; the next ones update only the
// fields that changed.
func TestOneRow_FirstChangeCreatesTheRowThenUpdates(t *testing.T) {
	caller := &examCaller{}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]
	v.selectAction(model.Item{ID: "e1"})
	if r.rowID != "" {
		t.Fatalf("e1 has no report yet, got row %q", r.rowID)
	}

	r.form.SetValues("findings", "Gastritis")
	r.commit()
	if len(caller.created) != 1 || caller.created[0].ExamId != "e1" || caller.created[0].Findings != "Gastritis" {
		t.Fatalf("the first change creates the report of e1, got %+v", caller.created)
	}
	if r.rowID == "" {
		t.Fatal("once created, the row is the one updated")
	}

	r.form.SetValues("findings", "Gastritis, mild")
	r.commit()
	if len(caller.updated) != 1 || len(caller.updated[0]) != 1 || caller.updated[0][0] != "findings" {
		t.Fatalf("a later change updates only findings, got %v", caller.updated)
	}
}

// A record whose report prints a document needs the app's engines: without them New says so.
func TestOneRow_PrintableReportNeedsDocuments(t *testing.T) {
	lister := view.NewCallerLister(view.NewRecords().Caller(&examCaller{}), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	if _, err := New(Config{Can: everyoneCan, ParentID: "cv-exam", Presenter: view.New(lister, &Exam{}), IDs: testIDs}); err != errNoDocumentEngines {
		t.Fatalf("want errNoDocumentEngines, got %v", err)
	}
}

// The «Report» draws the document from the exam and the report as the form holds it, with the app's letterhead.
func TestOneRow_ReportDrawsTheDocumentWithTheLetterhead(t *testing.T) {
	engine := &printEngine{}
	caller := &examCaller{reports: []ExamReport{{Id: "r1", ExamId: "e1", Findings: "Normal mucosa"}}}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{Unit: "Endoscopy unit"}, engine))
	v.selectAction(model.Item{ID: "e1"})

	v.reports[1].draw(false)
	if engine.last == nil {
		t.Fatal("the report must be drawn")
	}
	if engine.last.HeaderRight != "Endoscopy unit" {
		t.Errorf("the letterhead goes on the report, got %q", engine.last.HeaderRight)
	}
	if got := engine.last.Blocks[0].Text + "|" + engine.last.Blocks[1].Text; got != "Panendoscopy|Normal mucosa" {
		t.Errorf("the document holds the exam and its report, got %q", got)
	}
}

// A document the engine cannot draw is never a silent viewer that does not open: the person sees why.
func TestOneRow_ReportTheEngineCannotDrawShowsTheError(t *testing.T) {
	engine := &printEngine{fails: errors.New("/pdf.wasm stopped: Roboto-Regular.ttf not found")}
	caller := &examCaller{reports: []ExamReport{{Id: "r1", ExamId: "e1", Findings: "Normal mucosa"}}}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, engine))
	rec := &recordingNotifier{}
	v.UseNotifier(rec)
	v.selectAction(model.Item{ID: "e1"})

	v.reports[1].draw(true)
	if len(rec.entries) != 1 || rec.entries[0].kind != msgtype.Error || !strings.Contains(rec.entries[0].msg, "Roboto-Regular.ttf not found") {
		t.Fatalf("want one error notice carrying the engine's error, got %+v", rec.entries)
	}
}

// The exam prints its own document too: one tile per document, the record's first, each drawn from its own record —
// the exam as saved, with no parent — and told apart in the viewer.
func TestOneRow_TheRecordPrintsItsOwnDocumentBesideItsReport(t *testing.T) {
	engine := &printEngine{}
	caller := &examCaller{reports: []ExamReport{{Id: "r1", ExamId: "e1", Findings: "Normal mucosa"}}}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, engine))
	if v.recordStored.Get() {
		t.Error("nothing is on screen: the exam's document has no tile yet")
	}
	v.selectAction(model.Item{ID: "e1"})

	if len(v.reports) != 2 {
		t.Fatalf("the exam and its report each print a document, got %d tiles", len(v.reports))
	}
	if !v.recordStored.Get() {
		t.Error("a saved exam on screen shows its document's tile")
	}
	if v.reports[0].source.name != "Prescription" || v.reports[1].source.name != "Report" {
		t.Errorf("the tiles are named by their records, got %q, %q", v.reports[0].source.name, v.reports[1].source.name)
	}
	if v.reports[0].source.key == v.reports[1].source.key {
		t.Error("the viewer tells the two documents apart")
	}
	v.reports[0].draw(false)
	if engine.last == nil || engine.last.Blocks[0].Text != "Rp. Panendoscopy" {
		t.Fatalf("the exam's document is drawn from the exam as saved, got %+v", engine.last)
	}
}

// A new procedure shows its report already started from it and saves nothing: picking the wrong patient leaves no
// empty visit behind. The first change saves the exam (its own fields are hidden: the screen filled them) and then
// creates the report for the new exam with what the form holds.
func TestOneRow_DraftShowsTheStartedReportAndSavesOnTheFirstChange(t *testing.T) {
	caller := &examCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "clinic"}, func() model.TableSlice { return &examList{} })
	v, err := New(Config{Can: everyoneCan, ParentID: "cv-exam", Presenter: view.New(lister, &Exam{}), IDs: testIDs,
		Documents: document.NewCatalog(document.Letterhead{}, &printEngine{}),
		NewRecord: func() model.Model { return &Exam{Kind: examKindProcedure, Notes: "Panendoscopy"} }})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&fakeCtx{})
	v.Presenter.Reload(nil)
	r := v.oneRows[0]

	v.New()
	if !r.shown.Get() {
		t.Fatal("a new procedure shows its report")
	}
	if got := r.row().(*ExamReport).Findings; got != "Normal Panendoscopy" {
		t.Fatalf("the report starts from the exam before anything is saved, got %q", got)
	}
	if len(caller.exams) != 0 || len(caller.created) != 0 {
		t.Fatalf("opening a new procedure saves nothing, got exams %+v reports %+v", caller.exams, caller.created)
	}
	if r.stored.Get() {
		t.Error("no «Report» tile before the exam is saved")
	}

	r.form.SetValues("findings", "Gastritis")
	r.commit()
	if len(caller.exams) != 1 || caller.exams[0].Notes != "Panendoscopy" {
		t.Fatalf("the first change saves the exam, with what the screen filled, got %+v", caller.exams)
	}
	if len(caller.created) != 1 || caller.created[0].ExamId != "e-new" || caller.created[0].Findings != "Gastritis" {
		t.Fatalf("then the report is created for the new exam with what the form holds, got %+v", caller.created)
	}
	if !r.stored.Get() {
		t.Error("once the new exam is saved, its «Report» tile is offered (a signal: the tile was drawn before the save)")
	}
}

// An exam saved before it had a report shows the report started from it; the first change creates it.
func TestOneRow_ExistingExamWithoutReportShowsItStarted(t *testing.T) {
	caller := &examCaller{}
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]
	v.selectAction(model.Item{ID: "e1"})
	if got := r.row().(*ExamReport).Findings; got == "" || got[:6] != "Normal" {
		t.Fatalf("the report of e1 starts from e1, got %q", got)
	}
	if len(caller.created) != 0 {
		t.Fatalf("showing it saves nothing, got %+v", caller.created)
	}
}

// heldWrites makes the caller keep each write unanswered; the function it gives answers the oldest one.
func heldWrites(caller *examCaller) (answer func()) {
	var waiting []func()
	caller.hold = func(a func()) { waiting = append(waiting, a) }
	return func() {
		next := waiting[0]
		waiting = waiting[1:]
		next()
	}
}

// What the person types while the row is being created stays in the field when the server answers, and leaving the
// field saves it (H-ENCOUNTER-09: the conclusion vanished, the answer had filled the form again).
func TestOneRow_TypedWhileCreatingStaysAndIsSaved(t *testing.T) {
	caller := &examCaller{}
	answer := heldWrites(caller)
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]
	v.selectAction(model.Item{ID: "e1"})
	r.form.SetValues("findings", "Gastritis")
	r.commit() // the create is in flight

	r.form.SetValues("findings", "Gastritis, mild") // typing: the field was not left yet
	answer()
	if got := r.row().(*ExamReport).Findings; got != "Gastritis, mild" {
		t.Fatalf("the answer must not erase what the person is typing, got %q", got)
	}
	r.commit()
	if len(caller.changed) != 1 || caller.changed[0].Id != "r-new" || caller.changed[0].Findings != "Gastritis, mild" {
		t.Fatalf("leaving the field saves it, got updates %+v", caller.changed)
	}
}

// The same while an update is in flight: its answer covers what was sent, never what was typed after.
func TestOneRow_TypedWhileUpdatingIsSaved(t *testing.T) {
	caller := &examCaller{reports: []ExamReport{{Id: "r1", ExamId: "e1", Findings: "Normal mucosa"}}}
	answer := heldWrites(caller)
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]
	v.selectAction(model.Item{ID: "e1"})
	r.form.SetValues("findings", "Gastritis")
	r.commit()
	r.form.SetValues("findings", "Gastritis, mild")
	answer()
	r.commit()
	if len(caller.changed) != 2 || caller.changed[1].Findings != "Gastritis, mild" {
		t.Fatalf("what was typed after the send is still to be saved, got updates %+v", caller.changed)
	}
}

// Choosing another exam while the report is being created: the change that waited reaches the report it was written
// on, and the report of the exam now on screen is its own row.
func TestOneRow_AnotherRecordChosenWhileSavingKeepsEachRowsChanges(t *testing.T) {
	caller := &examCaller{reports: []ExamReport{{Id: "r3", ExamId: "e3", Findings: "Normal colon"}}}
	answer := heldWrites(caller)
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	r := v.oneRows[0]
	v.selectAction(model.Item{ID: "e1"})
	r.form.SetValues("findings", "Gastritis")
	r.commit() // the create of e1's report is in flight
	r.form.SetValues("findings", "Gastritis, mild")
	r.commit() // waits for it

	v.selectAction(model.Item{ID: "e3"})
	answer()
	if len(caller.changed) != 1 || caller.changed[0].Id != "r-new" || caller.changed[0].ExamId != "e1" || caller.changed[0].Findings != "Gastritis, mild" {
		t.Fatalf("the change that waited belongs to e1's report, got updates %+v", caller.changed)
	}
	if got := r.row().(*ExamReport).Findings; r.rowID != "r3" || got != "Normal colon" {
		t.Fatalf("the screen shows e3's report, got row %q with %q", r.rowID, got)
	}
	r.form.SetValues("findings", "Polyp")
	r.commit()
	if last := caller.changed[len(caller.changed)-1]; last.Id != "r3" || last.ExamId != "e3" || last.Findings != "Polyp" {
		t.Fatalf("a change on e3 goes to e3's report, got %+v", last)
	}
}

// A report typed on a new exam, and another exam chosen before the new one is saved: the report is created on the new
// exam, never on the one chosen.
func TestOneRow_AnotherRecordChosenWhileTheDraftIsSavedKeepsItsReport(t *testing.T) {
	caller := &examCaller{}
	answer := heldWrites(caller)
	v := newExamView(t, caller, document.NewCatalog(document.Letterhead{}, &printEngine{}))
	v.NewRecord = func() model.Model { return &Exam{Kind: examKindProcedure, Notes: "Panendoscopy"} }
	r := v.oneRows[0]
	v.New()
	r.form.SetValues("findings", "Gastritis")
	r.commit() // the new exam is being created; its report waits for the id

	v.selectAction(model.Item{ID: "e3"})
	answer()
	if len(caller.created) != 1 || caller.created[0].ExamId != "e-new" || caller.created[0].Findings != "Gastritis" {
		t.Fatalf("the report belongs to the new exam, got created %+v", caller.created)
	}
	if v.selected.Get() != "e3" || r.row().(*ExamReport).Findings != "Normal Colonoscopy" {
		t.Fatalf("the screen stays on e3, got %q with %q", v.selected.Get(), r.row().(*ExamReport).Findings)
	}
}
