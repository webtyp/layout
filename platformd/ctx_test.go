package platformd

import . "webtyp.com/dom"

// mockCtx is the drawing context of a test: nothing to clean up.
type mockCtx struct{}

func (m *mockCtx) OnCleanup(fn func()) {}

func NilCtx() Ctx {
	return &mockCtx{}
}
