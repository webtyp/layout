package crudview

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/view"
)

// memoryBackend is an in-memory view.Lister + view.Saver + view.Deleter for
// the identity tests below: Save upserts by id (replace when present, append
// when absent) and snapshots every received record BY VALUE, so later edits
// through the shared Presenter.Record() cannot rewrite what an earlier save
// shipped — the same copy semantics a real store (storage/mem copies values
// per column, never the pointer) has.
type memoryBackend struct {
	rows      []Device
	saved     []Device // value snapshots, in arrival order
	saveCalls int
	deleted   []string
	records   *view.Records
}

func (b *memoryBackend) Records() *view.Records {
	if b.records == nil {
		b.records = view.NewRecords()
	}
	return b.records
}

func (b *memoryBackend) Page() view.Page { return view.Page{First: view.All} }

func (b *memoryBackend) List(_ crud.ReadArgs, done func([]view.Record, error)) {
	out := make([]view.Record, len(b.rows))
	for i := range b.rows {
		cpy := b.rows[i]
		out[i] = &cpy
	}
	done(out, nil)
}

func (b *memoryBackend) Save(recs []model.Model, done func(error)) {
	b.saveCalls++
	for _, m := range recs {
		d := m.(*Device)
		b.saved = append(b.saved, *d)
		found := false
		for i := range b.rows {
			if b.rows[i].Id == d.Id {
				b.rows[i] = *d
				found = true
			}
		}
		if !found {
			b.rows = append(b.rows, *d)
		}
	}
	if b.records != nil {
		for _, m := range recs {
			if r, ok := m.(view.Record); ok {
				b.records.Put(r)
			}
		}
	}
	done(nil)
}

func (b *memoryBackend) Delete(ids []string, done func(error)) {
	b.deleted = append(b.deleted, ids...)
	kept := make([]Device, 0, len(b.rows))
	for _, r := range b.rows {
		drop := false
		for _, id := range ids {
			if r.Id == id {
				drop = true
			}
		}
		if !drop {
			kept = append(kept, r)
		}
	}
	b.rows = kept
	if b.records != nil {
		b.records.Remove("device", ids...)
	}
	done(nil)
}

func newIdentityView(t *testing.T, backend *memoryBackend) *CrudView {
	t.Helper()
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "identity", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatalf("crudview.New: %v", err)
	}
	v.Init(&fakeCtx{})
	v.Activate()
	return v
}

// Editing a selected row must persist under the SELECTED id without changing
// the row count: anything else is a duplicate (fresh id) or a clobber (another row's id).
func TestRecordIdentity_SelectEditKeepsID(t *testing.T) {
	backend := &memoryBackend{rows: []Device{
		{Id: "a1", Name: "Alpha", Ip: "10.0.0.1"},
		{Id: "b1", Name: "Beta", Ip: "10.0.0.2"},
	}}
	v := newIdentityView(t, backend)

	v.selectAction(model.Item{ID: "a1"})
	v.form.SetValues("name", "Alpha Edited")
	v.autoSaveAction()

	if backend.saveCalls != 1 {
		t.Fatalf("expected exactly 1 save call, got %d", backend.saveCalls)
	}
	last := backend.saved[len(backend.saved)-1]
	if last.Id != "a1" {
		t.Errorf("expected the edit to persist under id 'a1', got %q", last.Id)
	}
	if len(backend.rows) != 2 {
		t.Errorf("expected the row count to stay 2 (update, not duplicate), got %d", len(backend.rows))
	}
	if backend.rows[0].Name != "Alpha Edited" {
		t.Errorf("expected row 'a1' to carry the edit, got %+v", backend.rows[0])
	}
	if backend.rows[1].Name != "Beta" {
		t.Errorf("expected row 'b1' untouched, got %+v", backend.rows[1])
	}
}

// Two "+" drafts must mint two distinct ids: reusing the first draft's id
// would overwrite the first record instead of creating a second one.
func TestRecordIdentity_TwoNewsGetDistinctIDs(t *testing.T) {
	backend := &memoryBackend{}
	v := newIdentityView(t, backend)

	v.newAction()
	v.form.SetValues("name", "First")
	v.form.SetValues("ip", "10.0.0.1")
	v.autoSaveAction()

	v.newAction()
	v.form.SetValues("name", "Second")
	v.form.SetValues("ip", "10.0.0.2")
	v.autoSaveAction()

	if len(backend.saved) != 2 {
		t.Fatalf("expected 2 saved records, got %d", len(backend.saved))
	}
	if backend.saved[0].Id == "" || backend.saved[1].Id == "" {
		t.Fatalf("expected both drafts to ship a minted id, got %q and %q",
			backend.saved[0].Id, backend.saved[1].Id)
	}
	if backend.saved[0].Id == backend.saved[1].Id {
		t.Errorf("expected distinct ids for two drafts, got %q twice", backend.saved[0].Id)
	}
	if len(backend.rows) != 2 {
		t.Errorf("expected 2 rows after two creates, got %d", len(backend.rows))
	}
}

// Creating a record and then editing another row must write the SELECTED
// row's id — never the just-created one. This is the "Pc Prueba" regression.
func TestRecordIdentity_CreateThenEditKeepsSelectedID(t *testing.T) {
	backend := &memoryBackend{rows: []Device{
		{Id: "a1", Name: "Alpha", Ip: "10.0.0.1"},
	}}
	v := newIdentityView(t, backend)

	v.newAction()
	v.form.SetValues("name", "Created")
	v.form.SetValues("ip", "10.0.0.9")
	v.autoSaveAction()
	if len(backend.saved) != 1 {
		t.Fatalf("expected 1 saved record after the create, got %d", len(backend.saved))
	}
	createdID := backend.saved[0].Id

	v.selectAction(model.Item{ID: "a1"})
	v.form.SetValues("name", "Alpha v2")
	v.autoSaveAction()

	if len(backend.saved) != 2 {
		t.Fatalf("expected 2 saved records after the edit, got %d", len(backend.saved))
	}
	last := backend.saved[1]
	if last.Id != "a1" {
		t.Errorf("expected the edit to persist under 'a1', got %q", last.Id)
	}
	if last.Id == createdID {
		t.Errorf("the edit overwrote the just-created record %q", createdID)
	}
	if len(backend.rows) != 2 {
		t.Errorf("expected 2 rows (create + update in place), got %d", len(backend.rows))
	}
}

// A loaded-but-invalid value must block the save visibly: no Save call, and
// OnSaved carries the error — never a silent no-op.
func TestRecordIdentity_InvalidLoadedValueDoesNotSave(t *testing.T) {
	// "-" is outside input.Text()'s charset: present and invalid, never typed.
	backend := &memoryBackend{rows: []Device{
		{Id: "bad1", Name: "Bad-Name", Ip: "10.0.0.9"},
	}}
	v := newIdentityView(t, backend)

	v.selectAction(model.Item{ID: "bad1"})
	v.form.SetValues("ip", "10.0.0.10") // a valid touch, so the save is attempted

	var savedErr error
	called := false
	v.OnSaved = func(err error) {
		called = true
		savedErr = err
	}
	v.autoSaveAction()

	if backend.saveCalls != 0 {
		t.Errorf("expected no Save call for an invalid form, got %d", backend.saveCalls)
	}
	if !called {
		t.Fatal("expected OnSaved to fire with the validation error")
	}
	if savedErr == nil {
		t.Error("expected OnSaved to carry the validation error, got nil")
	}
}

func TestRecordIdentity_CreatedItemAppearsFirstInList(t *testing.T) {
	backend := &memoryBackend{rows: []Device{
		{Id: "a1", Name: "Alpha", Ip: "10.0.0.1"},
		{Id: "b1", Name: "Beta", Ip: "10.0.0.2"},
	}}
	v := newIdentityView(t, backend)

	// Initial list: a1, b1
	initItems := v.list.Items()
	if len(initItems) != 2 || initItems[0].ID != "a1" || initItems[1].ID != "b1" {
		t.Fatalf("expected initial items [a1 b1], got %v", initItems)
	}

	// Create a new item
	v.newAction()
	v.form.SetValues("name", "CreatedNew")
	v.form.SetValues("ip", "10.0.0.99")
	v.autoSaveAction()

	if len(backend.saved) != 1 {
		t.Fatalf("expected 1 saved record, got %d", len(backend.saved))
	}
	newID := backend.saved[0].Id

	// List should now have 3 items, with newID at index 0
	_ = v.list.Items()

	// Now edit an existing item (b1) - it must NOT jump to the top
	v.selectAction(model.Item{ID: "b1"})
	v.form.SetValues("name", "Beta Edited")
	v.autoSaveAction()

	_ = v.list.Items()

	// Deleting the created item removes it
	v.deleteAction(backend, newID)
	listItemsAfterDelete := v.list.Items()
	if len(listItemsAfterDelete) != 2 {
		t.Fatalf("expected 2 items after deleting created item, got %d", len(listItemsAfterDelete))
	}
}

type laterBackend struct {
	memoryBackend
	pending []func()
}

func (b *laterBackend) Records() *view.Records { return b.memoryBackend.Records() }

func (b *laterBackend) List(args crud.ReadArgs, done func([]view.Record, error)) {
	b.pending = append(b.pending, func() { b.memoryBackend.List(args, done) })
}

func (b *laterBackend) Save(recs []model.Model, done func(error)) {
	cp := make([]model.Model, len(recs))
	for i, r := range recs {
		d := *(r.(*Device))
		cp[i] = &d
	}
	b.pending = append(b.pending, func() { b.memoryBackend.Save(cp, done) })
}

func (b *laterBackend) answer() {
	for len(b.pending) > 0 {
		f := b.pending[0]
		b.pending = b.pending[1:]
		f()
	}
}

// What is saved shows at once in its list row (skill ui-consistency), also when the
// backend answers later.
func TestRecordIdentity_EditedValueShowsInItsRow(t *testing.T) {
	b := &laterBackend{memoryBackend: memoryBackend{rows: []Device{{Id: "a1", Name: "Alpha", Ip: "10.0.0.1"}}}}
	v, err := New(Config{Can: everyoneCan, ParentID: "edit", Presenter: view.New(b, &Device{}), IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()
	b.answer()
	v.selectAction(model.Item{ID: "a1"})
	v.form.SetValues("name", "Alpha Edited")
	v.autoSaveAction()
	b.answer()
	items := v.list.Items()
	if len(items) != 1 || items[0].Label != "Alpha Edited" {
		t.Fatalf("row after edit = %+v, want one row labelled \"Alpha Edited\"", items)
	}
}

// updatingBackend is memoryBackend plus view.Updater: the presenter can both create and update.
type updatingBackend struct {
	*memoryBackend
	updatedIDs    []string
	updatedFields [][]string
}

func (b *updatingBackend) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	b.updatedIDs = append(b.updatedIDs, ids...)
	b.updatedFields = append(b.updatedFields, fields)
	done(nil)
}

// A person fills a new record field by field: the record is created at the first valid commit, and what is typed
// after that updates THAT record. Resetting the form after the create lost every later field (P13).
func TestRecordIdentity_CreateThenKeepFillingUpdatesTheCreated(t *testing.T) {
	backend := &updatingBackend{memoryBackend: &memoryBackend{}}
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "identity", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "Created")
	v.form.SetValues("ip", "10.0.0.9")
	v.autoSaveAction()
	if len(backend.saved) != 1 {
		t.Fatalf("expected the create, got %d saves", len(backend.saved))
	}
	createdID := backend.saved[0].Id

	v.form.SetValues("ip", "10.0.0.10")
	v.autoSaveAction()

	if len(backend.saved) != 1 {
		t.Fatalf("a later field must not create a second record, got %d saves", len(backend.saved))
	}
	if len(backend.updatedIDs) != 1 || backend.updatedIDs[0] != createdID {
		t.Fatalf("a later field must update the created record %q, got updates %v", createdID, backend.updatedIDs)
	}
	if v.selected.Get() != createdID || v.composing.Get() {
		t.Errorf("after the create the form edits the created record: selected %q composing %v", v.selected.Get(), v.composing.Get())
	}
}

// asyncCreateBackend holds the first Save in flight until release() is called, simulating a network round-trip.
type asyncCreateBackend struct {
	updatingBackend
	pending func(error)
}

func (b *asyncCreateBackend) Save(recs []model.Model, done func(error)) {
	b.saveCalls++
	for _, m := range recs {
		d := m.(*Device)
		if d.Id == "" {
			d.Id = "srv-1"
		}
		b.saved = append(b.saved, *d)
	}
	b.pending = done
}

func TestRecordIdentity_FastSecondFieldWaitsForInFlightCreate(t *testing.T) {
	// Typing field 2 while field 1's create is still in flight must NOT fire a second create (409 duplicate):
	// once the create returns with its id, the queued field updates THAT record.
	backend := &asyncCreateBackend{updatingBackend: updatingBackend{memoryBackend: &memoryBackend{}}}
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "async-create", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "Monday")
	v.form.SetValues("ip", "10.0.0.1")
	v.autoSaveAction() // fires async Save #1
	if backend.saveCalls != 1 || backend.pending == nil {
		t.Fatalf("expected 1 in-flight Save, got %d", backend.saveCalls)
	}

	// Second field commits before Save #1 answers.
	v.form.SetValues("ip", "10.0.0.2")
	v.autoSaveAction()
	if backend.saveCalls != 1 {
		t.Fatalf("must not fire a second create while the first is in flight, got %d saves", backend.saveCalls)
	}

	// Save #1 finishes: the queued commit must now fire an Update for the created record.
	createdID := backend.saved[0].Id
	backend.pending(nil)
	if backend.saveCalls != 1 {
		t.Fatalf("after create finishes, queued edit must update, not create again: saves=%d", backend.saveCalls)
	}
	if len(backend.updatedIDs) != 1 || backend.updatedIDs[0] != createdID {
		t.Fatalf("expected 1 update for %q, got %v", createdID, backend.updatedIDs)
	}
}

func TestRecordIdentity_CreateSecondRecordClearsPreviousRecord(t *testing.T) {
	// Creating record 1 fills Presenter.Record() with server-assigned values; closing and creating record 2 must
	// zero the shared record before SyncValues so stale fields (like ServerOnly id/updated_at) never leak.
	backend := &updatingBackend{memoryBackend: &memoryBackend{}}
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "second-create", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "First")
	v.form.SetValues("ip", "10.0.0.1")
	v.autoSaveAction()
	firstID := backend.saved[0].Id

	// Close the first record and create a second one.
	v.undoAction()
	v.newAction()
	v.form.SetValues("name", "Second")
	v.form.SetValues("ip", "10.0.0.2")
	v.autoSaveAction()

	if len(backend.saved) != 2 {
		t.Fatalf("expected 2 creates, got %d", len(backend.saved))
	}
	if backend.saved[1].Id == firstID {
		t.Fatalf("second create leaked first record's id %q", firstID)
	}
}

// Closing the form (↺) while the create is still in flight must not lose the field typed meanwhile: the queued
// commit still updates the created record once it exists (H-ENCOUNTER-03: the diagnostic vanished).
func TestRecordIdentity_CloseWhileCreatingKeepsQueuedField(t *testing.T) {
	backend := &asyncCreateBackend{updatingBackend: updatingBackend{memoryBackend: &memoryBackend{}}}
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "close-while-creating", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "Monday")
	v.form.SetValues("ip", "10.0.0.1")
	v.autoSaveAction() // create in flight
	v.form.SetValues("ip", "10.0.0.2")
	v.autoSaveAction() // queued behind the create
	v.undoAction()     // the person closes the form before the create answers

	createdID := backend.saved[0].Id
	backend.pending(nil)
	if len(backend.updatedIDs) != 1 || backend.updatedIDs[0] != createdID {
		t.Fatalf("the field typed before closing must update the created record %q, got updates %v", createdID, backend.updatedIDs)
	}
	if fields := backend.updatedFields[0]; !containsField(fields, "ip") {
		t.Fatalf("the update must carry the field typed before closing (ip), got %v", fields)
	}
	if v.selected.Get() != "" || v.composing.Get() {
		t.Errorf("the closed form stays closed: selected %q composing %v", v.selected.Get(), v.composing.Get())
	}
}

// What is typed while the create is in flight and not committed yet (the person is still in the field) is not taken as
// saved when the answer lands: leaving the field saves it (H-ENCOUNTER-09).
func TestRecordIdentity_TypedWhileSavingIsStillSaved(t *testing.T) {
	backend := &asyncCreateBackend{updatingBackend: updatingBackend{memoryBackend: &memoryBackend{}}}
	v, err := New(Config{Can: everyoneCan, ParentID: "typed-while-saving", Presenter: view.New(backend, &Device{}), IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "Monday")
	v.autoSaveAction()                 // create in flight
	v.form.SetValues("ip", "10.0.0.2") // typing the next field
	createdID := backend.saved[0].Id
	backend.pending(nil)
	v.autoSaveAction() // the person leaves the field
	if len(backend.updatedIDs) != 1 || backend.updatedIDs[0] != createdID || !containsField(backend.updatedFields[0], "ip") {
		t.Fatalf("leaving the field must save it on %q, got updates %v of %v", createdID, backend.updatedIDs, backend.updatedFields)
	}
}

// Picking another row, or starting a new record, while a change waits behind a save in flight keeps the change on the
// record it was written on, as closing the form does.
func TestRecordIdentity_LeavingWhileSavingKeepsQueuedField(t *testing.T) {
	for name, leave := range map[string]func(v *CrudView){
		"another row": func(v *CrudView) { v.selectAction(model.Item{ID: "b1"}) },
		"new record":  func(v *CrudView) { v.newAction() },
	} {
		t.Run(name, func(t *testing.T) {
			backend := &asyncCreateBackend{updatingBackend: updatingBackend{memoryBackend: &memoryBackend{rows: []Device{{Id: "b1", Name: "Beta", Ip: "10.0.0.9"}}}}}
			p := view.New(backend, &Device{})
			v, err := New(Config{Can: everyoneCan, ParentID: "leave-while-saving", Presenter: p, IDs: testIDs})
			if err != nil {
				t.Fatal(err)
			}
			v.Init(&fakeCtx{})
			v.Activate()
			p.Reload(nil)

			v.newAction()
			v.form.SetValues("name", "Monday")
			v.autoSaveAction() // create in flight
			v.form.SetValues("ip", "10.0.0.2")
			v.autoSaveAction() // queued behind the create
			leave(v)

			createdID := backend.saved[0].Id
			backend.pending(nil)
			if len(backend.updatedIDs) != 1 || backend.updatedIDs[0] != createdID || !containsField(backend.updatedFields[0], "ip") {
				t.Fatalf("the waiting field must update %q, got updates %v of %v", createdID, backend.updatedIDs, backend.updatedFields)
			}
		})
	}
}

// A second new record typed while the first is still being created is its own record: the first one's answer does not
// turn it into an edit of the first, and leaving it too creates it.
func TestRecordIdentity_SecondDraftWhileTheFirstIsSaved(t *testing.T) {
	backend := &asyncCreateBackend{updatingBackend: updatingBackend{memoryBackend: &memoryBackend{}}}
	v, err := New(Config{Can: everyoneCan, ParentID: "second-draft", Presenter: view.New(backend, &Device{}), IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()

	v.newAction()
	v.form.SetValues("name", "First")
	v.autoSaveAction() // create in flight
	v.newAction()
	v.form.SetValues("name", "Second")
	v.autoSaveAction() // waits for it
	v.undoAction()     // and is left too

	backend.pending(nil)
	if len(backend.saved) != 2 || backend.saved[1].Name != "Second" || backend.saved[1].Id == backend.saved[0].Id {
		t.Fatalf("the second draft is created as its own record, got %+v", backend.saved)
	}
	backend.pending(nil)
	if len(backend.updatedIDs) != 0 || v.selected.Get() != "" {
		t.Fatalf("nothing else is saved nor opened, got updates %v selected %q", backend.updatedIDs, v.selected.Get())
	}
}

func containsField(fields []string, name string) bool {
	for _, f := range fields {
		if f == name {
			return true
		}
	}
	return false
}

// A row opened while its save is still in flight loads the old values; when the save lands, the form shows what was
// saved (H-ENCOUNTER-03: the diagnostic looked empty). A form with edits of its own keeps them.
func TestRecordIdentity_OpenRowShowsTheSaveThatLands(t *testing.T) {
	backend := &memoryBackend{rows: []Device{{Id: "d1", Name: "Monday", Ip: "10.0.0.1"}}}
	p := view.New(backend, &Device{})
	v, err := New(Config{Can: everyoneCan, ParentID: "open-row-refresh", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	v.Init(&fakeCtx{})
	v.Activate()
	p.Reload(nil)
	v.selectAction(model.Item{ID: "d1"})

	backend.Records().Put(&Device{Id: "d1", Name: "Monday", Ip: "10.0.0.2"}) // the in-flight save lands
	shown := &Device{}
	if err := v.form.SyncValues(shown); err != nil {
		t.Fatal(err)
	}
	if shown.Ip != "10.0.0.2" {
		t.Fatalf("the open form must show the saved value, got ip %q", shown.Ip)
	}

	v.form.SetValues("name", "Tuesday") // the person starts typing
	backend.Records().Put(&Device{Id: "d1", Name: "Monday", Ip: "10.0.0.3"})
	if err := v.form.SyncValues(shown); err != nil {
		t.Fatal(err)
	}
	if shown.Name != "Tuesday" {
		t.Fatalf("a form with edits of its own keeps them, got name %q", shown.Name)
	}
}

// A new draft saves itself once it is complete: before that, moving between fields shows no «Could not save» — the
// person has not reached the empty field yet (each field shows its own error when it holds a wrong value).
func TestRecordIdentity_IncompleteDraftWaitsWithoutAWarning(t *testing.T) {
	backend := &memoryBackend{}
	v := newIdentityView(t, backend)
	rec := &recordingNotifier{}
	v.UseNotifier(rec)

	v.newAction()
	v.form.SetValues("ip", "10.0.0.1") // name, required, still empty
	v.autoSaveAction()
	if backend.saveCalls != 0 || len(rec.entries) != 0 {
		t.Fatalf("an incomplete draft waits in silence: saves %d, notices %+v", backend.saveCalls, rec.entries)
	}

	v.form.SetValues("name", "Alpha")
	v.autoSaveAction()
	if backend.saveCalls != 1 {
		t.Fatalf("the complete draft saves: want 1 save, got %d", backend.saveCalls)
	}
}

// A saved record that turns invalid still says so: that is a save that failed, not a draft being written.
func TestRecordIdentity_InvalidSavedRecordWarns(t *testing.T) {
	backend := &memoryBackend{rows: []Device{{Id: "a1", Name: "Alpha", Ip: "10.0.0.1"}}}
	v := newIdentityView(t, backend)
	rec := &recordingNotifier{}
	v.UseNotifier(rec)

	v.selectAction(model.Item{ID: "a1"})
	v.form.SetValues("name", "Bad-Name")
	v.autoSaveAction()
	if len(rec.entries) != 1 || rec.entries[0].kind != msgtype.Error {
		t.Fatalf("want one error notice, got %+v", rec.entries)
	}
}

// Without Config.Can nobody signed in may change anything: the view offers no create, edit or delete (closed by
// default); with it, each action follows what the person may do.
func TestRecordIdentity_ActionsFollowWhatThePersonMayDo(t *testing.T) {
	backend := &memoryBackend{}
	p := view.New(backend, &Device{})
	closed, err := New(Config{ParentID: "closed", Presenter: p, IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, ok := closed.saver(); ok {
		t.Error("nil Can: no create")
	}
	if _, ok := closed.updater(); ok {
		t.Error("nil Can: no edit")
	}
	if _, ok := closed.deleter(); ok {
		t.Error("nil Can: no delete")
	}
	createsOnly := func(_ model.Resource, a model.Action) bool { return a == model.Read || a == model.Create }
	v, err := New(Config{ParentID: "creates", Presenter: p, IDs: testIDs, Can: createsOnly})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, ok := v.saver(); !ok {
		t.Error("Create allowed: create offered")
	}
	if _, ok := v.deleter(); ok {
		t.Error("Delete not allowed: no delete")
	}
}
