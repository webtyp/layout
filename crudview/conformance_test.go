package crudview

import (
	"testing"

	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

func TestViewConformance(t *testing.T) {
	conformance.Run(t, conformance.Factory{
		New: func(t *testing.T, p view.Presenter) conformance.Driver {
			v, err := New(Config{Can: everyoneCan, ParentID: "conformance", Presenter: p, IDs: testIDs})
			if err != nil {
				t.Fatalf("crudview.New: %v", err)
			}
			v.Init(&fakeCtx{})

			// Skip validation on form inputs during conformance tests because MockRecord
			// fields (like Name "Bob" with ID "2" or Name "X") violate standard form validation
			// defaults (like Text's default 2-character minimum). Doing this here keeps our
			// production code completely free of test-aware validation-bypass logic.
			if v.form != nil {
				for _, inp := range v.form.Inputs {
					if skipper, ok := inp.(interface{ SetSkipValidation(bool) }); ok {
						skipper.SetSkipValidation(true)
					}
				}
			}

			return conformance.Driver{
				Mount:  func() { v.Reload(nil) },
				Labels: func() []string { return cardLabels(v) },
				Select: func(id string) { v.selectAction(model.Item{ID: id}) },
				SetField: func(name, value string) {
					// A driver that "sets" a field the form never rendered
					// (e.g. the hidden PK) would pass while proving nothing —
					// fail loudly instead.
					if v.form.Input(name) == nil {
						t.Fatalf("SetField: form has no input %q (hidden PK?)", name)
					}
					v.form.SetValues(name, value)
				},
				Save: func() {
					if s, ok := p.(view.Saver); ok {
						v.saveAction(s)
					}
				},
				Delete: func() {
					if d, ok := p.(view.Deleter); ok {
						v.deleteAction(d, v.selected.Get())
					}
				},
				New:    func() { v.newAction() },
				Edit:   func(id string) { editRecord(v, id) },
				Cancel: func() { v.undoAction() },
				FocusedFieldID: func() string {
					if v.form == nil {
						return ""
					}
					return v.form.FocusedFieldID()
				},
				ActionLabels: func() []string {
					band, ok := v.renderActions()
					if !ok {
						return nil
					}
					return buttonTexts(band)
				},
				ActionEnabled: func(op router.Operation) bool { return v.actionEnabled(op) },
				ClickAction: func(op router.Operation) {
					if a, ok := p.(view.Actioner); ok {
						for _, act := range a.Actions() {
							if act.Operation == op {
								v.actionRequest(act)
								return
							}
						}
					}
				},
				ConfirmAction: func() { v.confirmActionRun() },
			}
		},
	})
}

// cardLabels returns the label of each row the targetlist is currently showing.
func cardLabels(v *CrudView) []string {
	items := v.list.Items()
	labels := make([]string, 0, len(items))
	for _, it := range items {
		labels = append(labels, it.Label)
	}
	return labels
}

// editRecord is what the conformance suite's "edit_focuses_first_field" clause drives: the record is loaded and its
// first field takes the focus, synchronously (see newAction for why focus is never deferred).
func editRecord(v *CrudView, id string) {
	v.selectAction(model.Item{ID: id})
	if v.form != nil {
		v.form.Focus()
	}
}
