//go:build !wasm

package crudview

import (
	"testing"

	"webtyp.com/router"
	"webtyp.com/rpc"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

type fakeSecondFactor struct {
	verified bool
}

func (f *fakeSecondFactor) Verify(done func(error)) {
	f.verified = true
	if done != nil {
		done(nil)
	}
}

func (f *fakeSecondFactor) Enroll(string, func(error)) {}

func TestCrudView_Reload_MFARequiredShowsSecondFactorAction(t *testing.T) {
	p := view.New(&conformance.FakeLister{
		Err: &rpc.Error{Status: 401, Challenge: router.ChallengeMFARequired},
	}, &Device{})
	n := &mockNotifier{}
	sf := &fakeSecondFactor{}
	v := &CrudView{can: everyoneCan, Presenter: p, SecondFactor: sf}
	v.UseNotifier(n)
	v.Init(&mockCtx{})
	v.Activate()

	if n.lastMsg != "This section requires a second factor" {
		t.Fatalf("lastMsg = %q, want %q", n.lastMsg, "This section requires a second factor")
	}
}
