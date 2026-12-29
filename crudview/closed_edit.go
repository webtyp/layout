package crudview

import (
	"webtyp.com/model"
)

// closedEdit is what a record still had to save when the person left it (closed the form, opened another row, started
// a new one) with a save in flight. The form moves on to the next record, so the values travel apart from it and are
// saved once the save in flight ends; dropping them lost the field without a word (H-ENCOUNTER-03: the diagnostic
// vanished), and leaving them queued saved them on the record opened next.
type closedEdit struct {
	id      string   // the record they belong to; "" while it is not created
	created bool     // the save in flight is creating the record: it brings the id
	fields  []string // the fields the person edited
	values  []any    // the record's values with those edits, in Pointers() order
	// rows save what was typed in the children the record holds once, under its id.
	rows []func(parentID string)
}

// leaveRecord runs before the screen holds another record, or none: what the one on screen still has to save is kept
// apart, and the answers of its saves stop touching the screen.
func (v *CrudView) leaveRecord() {
	if v.saving && v.form != nil {
		v.keepUnsavedEdit()
	}
	v.saveQueued = false
	for _, r := range v.oneRows {
		r.leave()
	}
	v.turn++
}

// keepUnsavedEdit takes the edit that waits for the save in flight out of the form before it holds another record.
func (v *CrudView) keepUnsavedEdit() {
	edit := &closedEdit{}
	if v.composing.Get() {
		edit.created = v.savingTurn == v.turn
		if !edit.created && !v.saveQueued {
			return // a draft nobody asked to save yet
		}
	} else {
		edit.id = v.selected.Get()
	}
	for _, r := range v.oneRows {
		if save := r.takePending(); save != nil {
			edit.rows = append(edit.rows, save)
		}
	}
	if v.saveQueued {
		edit.fields = v.form.DirtyFields()
	}
	if len(edit.fields) == 0 && len(edit.rows) == 0 {
		return
	}
	if err := v.form.Validate(); err != nil {
		v.reportSave(err)
		return
	}
	record := v.Presenter.Record()
	before := model.ReadValues(record.Schema(), record.Pointers())
	err := v.form.SyncValues(record)
	edit.values = model.ReadValues(record.Schema(), record.Pointers())
	model.WriteValues(record.Schema(), record.Pointers(), before)
	if err != nil {
		v.reportSave(err)
		return
	}
	v.closedEdits = append(v.closedEdits, edit)
}

// noTurn is the turn of a save whose record already left the screen.
const noTurn = -1

// startSaving marks a save in flight, of the record shown at turn (noTurn: a closedEdit's).
func (v *CrudView) startSaving(turn int) {
	v.saving = true
	v.savingTurn = turn
}

// saveEnded runs when the save in flight answers, for every save: id is its record, onScreen updates the screen when
// that record is still there. Then the next save that waited starts.
func (v *CrudView) saveEnded(err error, id string, onScreen func()) {
	v.saving = false
	defer v.runSaveWaiters()
	v.nameCreated(err, id)
	if err == nil {
		if v.savingTurn == v.turn {
			onScreen()
		} else {
			v.Presenter.Reload(func(error) {})
		}
	}
	v.reportSave(err)
	v.saveNext()
}

// nameCreated gives the created record's id to the edits that waited for it. A failed create already told the person;
// the edits have no record to update then, so they are dropped with it.
func (v *CrudView) nameCreated(err error, id string) {
	kept := v.closedEdits[:0]
	for _, e := range v.closedEdits {
		if e.created {
			if err != nil || id == "" {
				continue
			}
			e.id, e.created = id, false
		}
		kept = append(kept, e)
	}
	v.closedEdits = kept
}

// saveNext starts the save that waited longest: the records left first, then the one on screen.
func (v *CrudView) saveNext() {
	for !v.saving && len(v.closedEdits) > 0 {
		e := v.closedEdits[0]
		v.closedEdits = v.closedEdits[1:]
		v.saveClosed(e)
	}
	if !v.saving && v.saveQueued {
		v.saveQueued = false
		v.autoSaveAction()
	}
}

// saveClosed saves the edit of a record that left the screen: a draft not saved yet is created, a saved one updated.
func (v *CrudView) saveClosed(e *closedEdit) {
	saveRows := func(id string) {
		for _, save := range e.rows {
			save(id)
		}
	}
	record := v.Presenter.Record()
	if e.id == "" {
		saver, ok := v.saver()
		if !ok {
			return
		}
		zeroRecord(record)
		model.WriteValues(record.Schema(), record.Pointers(), e.values)
		v.startSaving(noTurn)
		saver.Save([]model.Model{record}, func(err error) {
			id := record.Item().ID
			if err == nil && id != "" {
				saveRows(id)
			}
			v.saveEnded(err, id, nil)
		})
		return
	}
	saveRows(e.id)
	updater, ok := v.updater()
	if !ok || len(e.fields) == 0 {
		return
	}
	before := model.ReadValues(record.Schema(), record.Pointers())
	model.WriteValues(record.Schema(), record.Pointers(), e.values)
	v.startSaving(noTurn)
	// The transport encodes the record inside Update (the same contract Save relies on: the record is shared),
	// so the values the form now holds come back right after the call.
	updater.Update([]string{e.id}, record, e.fields, func(err error) { v.saveEnded(err, e.id, nil) })
	model.WriteValues(record.Schema(), record.Pointers(), before)
}

// refreshLoaded shows in the form what was just saved of the record it holds. A row opened while its save was still
// in flight loaded the old values; once the save lands the form must not keep showing them. A form with edits of its
// own, or a new-record draft, is left alone: what the person is typing wins.
func (v *CrudView) refreshLoaded() {
	if v.composing.Get() {
		return
	}
	id := v.selected.Get()
	if id == "" {
		return
	}
	rec := v.Presenter.Select(id)
	if rec == nil {
		return
	}
	v.loadChosenDetail(rec)
	if v.form != nil && !v.form.IsDirty() {
		_ = v.form.LoadValues(rec)
	}
}
