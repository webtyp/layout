package crudview

import (
	"testing"

	"webtyp.com/view/conformance"
)

// Regression test for layout.Deck remounts: leaving a CrudView screen and
// returning to it calls Init+Render a second time. Reusing a cached *dom.Element
// inside ModalDialog.Content panicked with "element div is already a child of another element".
func TestCrudView_RemountDoesNotPanic(t *testing.T) {
	v, _ := newActionView(t, &conformance.FakeLister{})
	for pass := 0; pass < 2; pass++ {
		v.Init(noopCtx{})
		_ = v.Render()
		v.confirmDelete.Init(noopCtx{})
		_ = v.confirmDelete.Render()
		v.confirmAction.Init(noopCtx{})
		_ = v.confirmAction.Render()
	}
}
