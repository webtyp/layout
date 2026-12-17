package crudview

import (
	"webtyp.com/model"
)

// closedEdit is what the person typed while a save was still in flight and then closed the form (↺) before it
// answered. The close resets the form, so the values travel apart from it and update the record once the save
// lands; dropping them lost the field without a word (H-ENCOUNTER-03: the diagnostic vanished).
type closedEdit struct {
	id     string   // the record they belong to ("" = the id the in-flight create assigns)
	fields []string // the fields the person edited
	values []any    // the record's values with those edits, in Pointers() order
}

// keepQueuedEdit takes the queued edit out of the form before clearSelection resets it.
func (v *CrudView) keepQueuedEdit() {
	dirty := v.form.DirtyFields()
	if len(dirty) == 0 {
		return
	}
	if err := v.form.Validate(); err != nil {
		v.reportSave(err)
		return
	}
	record := v.Presenter.Record()
	before := model.ReadValues(record.Schema(), record.Pointers())
	if err := v.form.SyncValues(record); err != nil {
		model.WriteValues(record.Schema(), record.Pointers(), before)
		v.reportSave(err)
		return
	}
	v.pendingClosed = &closedEdit{id: record.Item().ID, fields: dirty, values: model.ReadValues(record.Schema(), record.Pointers())}
	model.WriteValues(record.Schema(), record.Pointers(), before)
}

// applyClosedEdit runs when the in-flight save answers. A failed save already told the person; the kept edit has
// no record to update then, so it is dropped with it.
func (v *CrudView) applyClosedEdit(saveErr error) {
	p := v.pendingClosed
	v.pendingClosed = nil
	if p == nil || saveErr != nil {
		return
	}
	updater, ok := v.updater()
	if !ok {
		return
	}
	record := v.Presenter.Record()
	before := model.ReadValues(record.Schema(), record.Pointers())
	model.WriteValues(record.Schema(), record.Pointers(), p.values)
	id := p.id
	if id == "" {
		id = record.Item().ID
	}
	if id == "" {
		model.WriteValues(record.Schema(), record.Pointers(), before)
		return
	}
	v.saving = true
	// The transport encodes the record inside Update (the same contract Save relies on: the record is shared),
	// so the values the form now holds come back right after the call.
	updater.Update([]string{id}, record, p.fields, func(err error) {
		v.saving = false
		defer v.runSaveWaiters()
		queued := v.saveQueued
		v.saveQueued = false
		v.reportSave(err)
		if err == nil {
			v.Presenter.Reload(func(error) {})
		}
		if queued {
			v.autoSaveAction()
		}
	})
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
