package crudview

import "webtyp.com/view"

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
	before := copyValues(record.Pointers())
	if err := v.form.SyncValues(record); err != nil {
		writeValues(record.Pointers(), before)
		v.reportSave(err)
		return
	}
	v.pendingClosed = &closedEdit{id: record.Item().ID, fields: dirty, values: copyValues(record.Pointers())}
	writeValues(record.Pointers(), before)
}

// applyClosedEdit runs when the in-flight save answers. A failed save already told the person; the kept edit has
// no record to update then, so it is dropped with it.
func (v *CrudView) applyClosedEdit(saveErr error) {
	p := v.pendingClosed
	v.pendingClosed = nil
	if p == nil || saveErr != nil {
		return
	}
	updater, ok := v.Presenter.(view.Updater)
	if !ok {
		return
	}
	record := v.Presenter.Record()
	before := copyValues(record.Pointers())
	writeValues(record.Pointers(), p.values)
	id := p.id
	if id == "" {
		id = record.Item().ID
	}
	if id == "" {
		writeValues(record.Pointers(), before)
		return
	}
	v.saving = true
	// The transport encodes the record inside Update (the same contract Save relies on: the record is shared),
	// so the values the form now holds come back right after the call.
	updater.Update([]string{id}, record, p.fields, func(err error) {
		v.saving = false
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
	writeValues(record.Pointers(), before)
}

// copyValues reads the value behind each field pointer of a record.
func copyValues(ptrs []any) []any {
	out := make([]any, len(ptrs))
	for i, ptr := range ptrs {
		switch p := ptr.(type) {
		case *string:
			out[i] = *p
		case *int64:
			out[i] = *p
		case *float64:
			out[i] = *p
		case *bool:
			out[i] = *p
		case *[]byte:
			out[i] = append([]byte(nil), (*p)...)
		}
	}
	return out
}

// writeValues puts back what copyValues read.
func writeValues(ptrs []any, values []any) {
	for i, ptr := range ptrs {
		if i >= len(values) {
			return
		}
		switch p := ptr.(type) {
		case *string:
			if v, ok := values[i].(string); ok {
				*p = v
			}
		case *int64:
			if v, ok := values[i].(int64); ok {
				*p = v
			}
		case *float64:
			if v, ok := values[i].(float64); ok {
				*p = v
			}
		case *bool:
			if v, ok := values[i].(bool); ok {
				*p = v
			}
		case *[]byte:
			if v, ok := values[i].([]byte); ok {
				*p = v
			}
		}
	}
}

// refreshLoaded shows in the form what was just saved of the record it holds. A row opened while its save was still
// in flight loaded the old values; once the save lands the form must not keep showing them. A form with edits of its
// own, or a new-record draft, is left alone: what the person is typing wins.
func (v *CrudView) refreshLoaded() {
	if v.form == nil || v.composing.Get() || v.form.IsDirty() {
		return
	}
	id := v.selected.Get()
	if id == "" {
		return
	}
	if rec := v.Presenter.Select(id); rec != nil {
		_ = v.form.LoadValues(rec)
	}
}
